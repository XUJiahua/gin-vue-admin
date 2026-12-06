package externalauth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type fakeIDP struct {
	host           *httptest.Server
	key            *rsa.PrivateKey
	codes          map[string]url.Values
	active         bool
	bad            string
	introspections int
}

func newIDP(t *testing.T) *fakeIDP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIDP{key: key, codes: map[string]url.Values{}, active: true}
	f.host = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.host.Close)
	return f
}
func (f *fakeIDP) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"issuer": f.host.URL, "authorization_endpoint": f.host.URL + "/authorize", "token_endpoint": f.host.URL + "/token", "jwks_uri": f.host.URL + "/keys", "introspection_endpoint": f.host.URL + "/introspect", "id_token_signing_alg_values_supported": []string{"RS256"}})
	case "/keys":
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"keys": []interface{}{map[string]interface{}{"kty": "RSA", "kid": "test-key", "alg": "RS256", "use": "sig", "n": base64.RawURLEncoding.EncodeToString(f.key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(f.key.E)).Bytes())}}})
	case "/token":
		client, secret, _ := r.BasicAuth()
		if client != "starter-web" || secret != "test-secret" {
			w.WriteHeader(401)
			return
		}
		_ = r.ParseForm()
		params, ok := f.codes[r.Form.Get("code")]
		delete(f.codes, r.Form.Get("code"))
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != params.Get("code_challenge") {
			w.WriteHeader(400)
			return
		}
		claims := jwt.MapClaims{"iss": f.host.URL, "aud": "starter-web", "sub": "external-alice", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "nonce": params.Get("nonce"), "email": "alice@example.com", "realm_access": map[string]interface{}{"roles": []string{"admin"}}}
		switch f.bad {
		case "issuer":
			claims["iss"] = "https://other.example.com"
		case "audience":
			claims["aud"] = "other-app"
		case "expiry":
			claims["exp"] = time.Now().Add(-time.Hour).Unix()
		case "nonce":
			claims["nonce"] = "wrong"
		case "unbound":
			claims["sub"] = "unbound-user"
		case "signature":
		case "azp":
			claims["azp"] = "other-client"
		case "multi-audience":
			claims["aud"] = []string{"starter-web", "other-client"}
		case "at-hash":
			claims["at_hash"] = "wrong-hash"
		}
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = "test-key"
		key := f.key
		if f.bad == "signature" {
			key, _ = rsa.GenerateKey(rand.Reader, 2048)
		}
		signed, _ := token.SignedString(key)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"access_token": "access-token-must-stay-secret", "token_type": "Bearer", "expires_in": 3600, "id_token": signed})
	case "/introspect":
		f.introspections++
		client, secret, _ := r.BasicAuth()
		if client != "starter-web" || secret != "test-secret" {
			w.WriteHeader(401)
			return
		}
		if f.bad == "outage" {
			w.WriteHeader(503)
			return
		}
		_ = r.ParseForm()
		if r.Form.Get("token") != "access-token-must-stay-secret" {
			w.WriteHeader(400)
			return
		}
		result := map[string]interface{}{"active": f.active, "iss": f.host.URL, "sub": "external-alice", "client_id": "starter-web", "aud": []string{"starter-web"}, "exp": time.Now().Add(time.Hour).Unix()}
		if f.bad == "access-audience" {
			result["aud"] = []string{"other-app"}
		}
		if f.bad == "access-subject" {
			result["sub"] = "other-user"
		}
		_ = json.NewEncoder(w).Encode(result)
	default:
		w.WriteHeader(404)
	}
}
func (f *fakeIDP) config(id string) ProviderConfig {
	return ProviderConfig{ID: id, Issuer: f.host.URL, ClientID: "starter-web", ClientSecret: "test-secret"}
}
func setupAuth(t *testing.T) (*Service, *fakeIDP, *gorm.DB, string) {
	t.Helper()
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Install(ctx, db); err != nil {
		t.Fatal(err)
	}
	userUUID := uuid.NewString()
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable,username,password,nick_name,created_at,updated_at) VALUES (1,?,1,'fixture-' || CAST(1 AS TEXT),'fixture-password','Fixture',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", userUUID).Error; err != nil {
		t.Fatal(err)
	}
	f := newIDP(t)
	s, err := New(ctx, Options{DB: db, Providers: []ProviderConfig{f.config("keycloak")}, PublicBaseURL: "http://127.0.0.1:18080/api", SessionTTL: 15 * time.Minute, EncryptionKey: []byte(strings.Repeat("x", 32))})
	if err != nil {
		t.Fatal(err)
	}
	if err := Bind(ctx, db, f.host.URL, "external-alice", "gva:"+userUUID, false); err != nil {
		t.Fatal(err)
	}
	return s, f, db, userUUID
}
func startCode(t *testing.T, s *Service, f *fakeIDP, id string) (string, string, *http.Cookie) {
	t.Helper()
	target, cookie, err := s.start(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	if params.Get("code_challenge_method") != "S256" || params.Get("nonce") == "" || params.Get("state") == "" {
		t.Fatalf("missing protection: %s", target)
	}
	code := random()
	f.codes[code] = params
	return params.Get("state"), code, cookie
}
func login(t *testing.T, s *Service, f *fakeIDP) *http.Cookie {
	t.Helper()
	state, code, flowCookie := startCode(t, s, f, "keycloak")
	cookie, err := s.callback(context.Background(), "keycloak", state, code, flowCookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	return cookie
}
func requestWithCookie(cookie *http.Cookie) *http.Request {
	r := httptest.NewRequest("GET", "http://127.0.0.1:18080/api/starter/me", nil)
	r.AddCookie(cookie)
	return r
}

func TestCodeFlowSessionAndLiveRevocation(t *testing.T) {
	s, f, db, userUUID := setupAuth(t)
	ctx := context.Background()
	cookie := login(t, s, f)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge > 900 || cookie.Value == "" || cookie.Secure {
		t.Fatalf("cookie policy: %+v", cookie)
	}
	r := requestWithCookie(cookie)
	for i := 0; i < 2; i++ {
		p, err := s.Authenticate(ctx, r)
		if err != nil || p.Subject != "gva:"+userUUID {
			t.Fatalf("principal: %+v %v", p, err)
		}
	}
	if f.introspections != 3 {
		t.Fatalf("introspection must run every time: %d", f.introspections)
	}
	var row session
	if err := db.Take(&row).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row.AccessCipher, "access-token") || row.TokenHash == cookie.Value {
		t.Fatal("plaintext secret stored")
	}
	if err := db.Exec("UPDATE sys_users SET enable=2 WHERE uuid=?", userUUID).Error; err != nil {
		t.Fatal(err)
	}
	_, err := s.Authenticate(ctx, r)
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("disabled account: %v", err)
	}
	db.Exec("UPDATE sys_users SET enable=1 WHERE uuid=?", userUUID)
	f.active = false
	_, err = s.Authenticate(ctx, r)
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("inactive external token: %v", err)
	}
	f.active = true
	f.bad = "outage"
	_, err = s.Authenticate(ctx, r)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("outage: %v", err)
	}
	f.bad = ""
	if err := Unbind(ctx, db, f.host.URL, "external-alice"); err != nil {
		t.Fatal(err)
	}
	_, err = s.Authenticate(ctx, r)
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("unbind: %v", err)
	}
}

func TestStateNonceSignatureAndClaims(t *testing.T) {
	for _, bad := range []string{"issuer", "audience", "expiry", "nonce", "signature", "unbound", "access-audience", "access-subject", "azp", "multi-audience", "at-hash"} {
		t.Run(bad, func(t *testing.T) {
			s, f, _, _ := setupAuth(t)
			f.bad = bad
			state, code, cookie := startCode(t, s, f, "keycloak")
			_, err := s.callback(context.Background(), "keycloak", state, code, cookie.Value)
			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf("bad %s: %v", bad, err)
			}
		})
	}
	s, f, _, _ := setupAuth(t)
	state, code, cookie := startCode(t, s, f, "keycloak")
	for _, args := range [][4]string{{"unknown", state, code, cookie.Value}, {"keycloak", state, code, "foreign-browser"}, {"keycloak", "", code, cookie.Value}} {
		_, err := s.callback(context.Background(), args[0], args[1], args[2], args[3])
		if !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("state accepted: %v", err)
		}
	}
	if _, err := s.callback(context.Background(), "keycloak", state, code, cookie.Value); err != nil {
		t.Fatal(err)
	}
	if _, err := s.callback(context.Background(), "keycloak", state, code, cookie.Value); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("replay: %v", err)
	}
	state, code, cookie = startCode(t, s, f, "keycloak")
	r := s.db.Model(&flow{}).Where("state_hash = ?", digest(state)).Update("expires_at", time.Now().UTC().Add(-time.Hour))
	if r.Error != nil || r.RowsAffected != 1 {
		t.Fatalf("expire flow: %v %d", r.Error, r.RowsAffected)
	}
	if _, err := s.callback(context.Background(), "keycloak", state, code, cookie.Value); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expired state: %v", err)
	}
}

func TestBindingReplacementAndAuditRollback(t *testing.T) {
	s, f, db, _ := setupAuth(t)
	ctx := context.Background()
	cookie := login(t, s, f)
	other := uuid.NewString()
	db.Exec("INSERT INTO sys_users (id,uuid,enable,username,password,nick_name,created_at,updated_at) VALUES (2,?,1,'fixture-' || CAST(2 AS TEXT),'fixture-password','Fixture',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", other)
	if err := Bind(ctx, db, f.host.URL, "external-alice", "gva:"+other, false); !errors.Is(err, ErrBindingConflict) {
		t.Fatalf("silent rebind: %v", err)
	}
	if err := Bind(ctx, db, f.host.URL, "external-alice", "gva:"+other, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, requestWithCookie(cookie)); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("old session survived replacement: %v", err)
	}
	fresh := login(t, s, f)
	p, err := s.Authenticate(ctx, requestWithCookie(fresh))
	if err != nil || p != identity.GVA(other) {
		t.Fatalf("new binding: %+v %v", p, err)
	}
	if err := testfixture.FailAuditWrites(db); err != nil {
		t.Fatal(err)
	}
	if err := Unbind(ctx, db, f.host.URL, "external-alice"); err == nil {
		t.Fatal("audit failure accepted")
	}
	if _, err := s.Authenticate(ctx, requestWithCookie(fresh)); err != nil {
		t.Fatalf("unbind did not roll back: %v", err)
	}
}

func TestLogoutExpiryAndCipherIntegrity(t *testing.T) {
	s, f, db, _ := setupAuth(t)
	ctx := context.Background()
	cookie := login(t, s, f)
	r := requestWithCookie(cookie)
	if err := s.Logout(ctx, r); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, r); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("logged out session accepted: %v", err)
	}
	cookie = login(t, s, f)
	r = requestWithCookie(cookie)
	expired := db.Model(&session{}).Where("token_hash = ?", digest(cookie.Value)).Update("expires_at", time.Now().UTC().Add(-time.Hour))
	if expired.Error != nil || expired.RowsAffected != 1 {
		t.Fatalf("expire session: %v %d", expired.Error, expired.RowsAffected)
	}
	if _, err := s.Authenticate(ctx, r); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expired session accepted: %v", err)
	}
	cookie = login(t, s, f)
	r = requestWithCookie(cookie)
	db.Model(&session{}).Where("token_hash=?", digest(cookie.Value)).Update("access_cipher", "corrupt")
	if _, err := s.Authenticate(ctx, r); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("corrupt ciphertext accepted: %v", err)
	}
	if s.RequireOrigin(r) {
		t.Fatal("missing Origin accepted")
	}
	r.Header.Set("Origin", "https://foreign.example")
	if s.RequireOrigin(r) {
		t.Fatal("foreign Origin accepted")
	}
	r.Header.Set("Origin", "http://127.0.0.1:18080")
	if !s.RequireOrigin(r) {
		t.Fatal("trusted Origin rejected")
	}
	secure := &Service{secure: true}
	c := secure.cookie(secure.sessionName(), "opaque", 60)
	if !c.Secure || !strings.HasPrefix(c.Name, "__Host-") || c.Path != "/" || c.Domain != "" {
		t.Fatal("production cookie policy")
	}
}

func TestMultipleIssuersDoNotShareBindings(t *testing.T) {
	s, first, db, user := setupAuth(t)
	second := newIDP(t)
	opts := Options{DB: db, Providers: []ProviderConfig{first.config("first"), second.config("second")}, PublicBaseURL: "http://127.0.0.1:18080/api", EncryptionKey: []byte(strings.Repeat("x", 32))}
	multi, err := New(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	state, code, cookie := startCode(t, multi, second, "second")
	if _, err := multi.callback(context.Background(), "second", state, code, cookie.Value); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("issuer reused binding: %v", err)
	}
	if err := Bind(context.Background(), db, second.host.URL, "external-alice", "gva:"+user, false); err != nil {
		t.Fatal(err)
	}
	state, code, cookie = startCode(t, multi, second, "second")
	if _, err := multi.callback(context.Background(), "second", state, code, cookie.Value); err != nil {
		t.Fatal(err)
	}
	if s.providers["second"] != nil {
		t.Fatal("unconfigured issuer became trusted")
	}
}

func TestSessionHTTPOriginAndLogout(t *testing.T) {
	s, f, _, _ := setupAuth(t)
	cookie := login(t, s, f)
	engine := gin.New()
	s.Register(engine.Group("/starter/auth"))
	for _, origin := range []string{"", "https://foreign.example", "http://127.0.0.1:18080"} {
		r := httptest.NewRequest("POST", "/starter/auth/logout", nil)
		r.AddCookie(cookie)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, r)
		want := 403
		if origin == "http://127.0.0.1:18080" {
			want = 200
		}
		if w.Code != want {
			t.Fatalf("origin %q: %d %s", origin, w.Code, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("auth response can be cached")
		}
	}
	if _, err := s.Authenticate(context.Background(), requestWithCookie(cookie)); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("HTTP logout did not invalidate session: %v", err)
	}
}

func TestProviderConfigurationFailsClosed(t *testing.T) {
	s, f, db, _ := setupAuth(t)
	cases := []Options{
		{DB: db, Providers: []ProviderConfig{f.config("keycloak")}, PublicBaseURL: "http://app.example", EncryptionKey: []byte(strings.Repeat("x", 32))},
		{DB: db, Providers: []ProviderConfig{f.config("keycloak")}, PublicBaseURL: "https://app.example", SecureCookies: true, EncryptionKey: []byte(strings.Repeat("x", 32))},
		{DB: db, Providers: []ProviderConfig{f.config("keycloak")}, PublicBaseURL: "http://127.0.0.1:18080", EncryptionKey: []byte("short")},
		{DB: db, Providers: []ProviderConfig{f.config("same"), f.config("same")}, PublicBaseURL: "http://127.0.0.1:18080", EncryptionKey: []byte(strings.Repeat("x", 32))},
	}
	for i, opts := range cases {
		if _, err := New(context.Background(), opts); err == nil {
			t.Fatalf("unsafe configuration %d accepted", i)
		}
	}
	if _, _, err := s.start(context.Background(), "https://attacker.example"); !errors.Is(err, ErrInvalid) {
		t.Fatal("unconfigured provider accepted")
	}
}

func TestAuthDatabaseDoesNotLogPKCEOrTokens(t *testing.T) {
	_, f, db, _ := setupAuth(t)
	var output bytes.Buffer
	traced := db.Session(&gorm.Session{Logger: logger.New(log.New(&output, "", 0), logger.Config{LogLevel: logger.Info})})
	s, err := New(context.Background(), Options{DB: traced, Providers: []ProviderConfig{f.config("keycloak")}, PublicBaseURL: "http://127.0.0.1:18080/api", EncryptionKey: []byte(strings.Repeat("x", 32))})
	if err != nil {
		t.Fatal(err)
	}
	cookie := login(t, s, f)
	if _, err := s.Authenticate(context.Background(), requestWithCookie(cookie)); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatal("authentication queries were logged")
	}
}
