package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStarterAuthenticatedHTTPBoundary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldLog := global.GVA_LOG
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() { global.GVA_LOG = oldLog })
	oldConfig, oldDB, oldCache := global.GVA_CONFIG, global.GVA_DB, global.BlackCache
	t.Cleanup(func() { global.GVA_CONFIG = oldConfig; global.GVA_DB = oldDB; global.BlackCache = oldCache })
	global.GVA_CONFIG.JWT = config.JWT{SigningKey: "integration-test-only-key-with-32-bytes", Issuer: "starter-tests", ExpiresTime: "1h", BufferTime: "0s"}
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Hour))
	db := testutil.Open(t)
	global.GVA_DB = db
	if err := migrate.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE sys_users (id BIGINT PRIMARY KEY, uuid VARCHAR(36), enable INTEGER, deleted_at TIMESTAMP)").Error; err != nil {
		t.Fatal(err)
	}
	userID := uuid.New()
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable) VALUES (1,?,1)", userID.String()).Error; err != nil {
		t.Fatal(err)
	}
	principal := identity.GVA(userID.String())
	for _, tenant := range []string{"alpha", "beta"} {
		if err := projects.Grant(context.Background(), db, projects.Membership{TenantID: tenant, Subject: principal.Subject, ReadScope: "own", WriteScope: "own"}); err != nil {
			t.Fatal(err)
		}
	}
	tokenFor := func(change func(*request.CustomClaims), method jwt.SigningMethod) string {
		claims := utils.NewJWT().CreateClaims(request.BaseClaims{UUID: userID, ID: 1, AuthorityId: 888})
		if change != nil {
			change(&claims)
		}
		token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(global.GVA_CONFIG.JWT.SigningKey))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	token := tokenFor(nil, jwt.SigningMethodHS256)
	engine := gin.New()
	group := engine.Group("/starter")
	auth, err := externalauth.New(context.Background(), externalauth.Options{DB: db})
	if err != nil {
		t.Fatal(err)
	}
	group.Use(middleware.StarterAuthentication(auth)...)
	projects.Register(group, projects.New(db))
	mixed := httptest.NewRequest("GET", "/starter/me", nil)
	mixed.Header.Set("x-token", token)
	mixed.AddCookie(&http.Cookie{Name: "starter_session", Value: "forged-external-session"})
	mixedResult := httptest.NewRecorder()
	engine.ServeHTTP(mixedResult, mixed)
	if mixedResult.Code != 401 {
		t.Fatalf("external cookie fell back to valid JWT: %d", mixedResult.Code)
	}

	call := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-token", token)
		req.Header.Set("x-user-id", "999")
		req.Header.Set("x-tenant-id", "beta")
		req.Header.Set("x-role", "admin")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		return w
	}
	for _, body := range []string{`{"title":"x","tenantId":"beta"}`, `{"title":"x","ownerId":"other"}`, `{"title":"x"} {"title":"y"}`} {
		w := call("POST", "/starter/tenants/alpha/projects", body, token)
		if w.Code != 400 {
			t.Fatalf("injected body: %d %s", w.Code, w.Body.String())
		}
	}
	w := call("POST", "/starter/tenants/alpha/projects", `{"title":"First project"}`, token)
	if w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		Data projects.Project `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.OwnerID != principal.Subject || created.Data.TenantID != "alpha" {
		t.Fatalf("ownership: %+v", created.Data)
	}
	id := created.Data.ID
	w = call("GET", "/starter/me", "", token)
	var me struct {
		Data struct {
			Principal   identity.Principal    `json:"principal"`
			Memberships []projects.Membership `json:"memberships"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil || w.Code != 200 || me.Data.Principal.Subject != principal.Subject || len(me.Data.Memberships) != 2 {
		t.Fatalf("me contract: %d %s %v", w.Code, w.Body.String(), err)
	}
	w = call("GET", "/starter/tenants/alpha/projects", "", token)
	var list struct {
		Data []projects.Project `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != 200 || len(list.Data) != 1 || list.Data[0].ID != id {
		t.Fatalf("list contract: %d %s %v", w.Code, w.Body.String(), err)
	}
	cases := []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/starter/tenants/beta/projects/" + id, "", 404},
		{"PATCH", "/starter/tenants/beta/projects/" + id, `{"title":"stolen","version":1}`, 404},
		{"DELETE", "/starter/tenants/beta/projects/" + id, `{"version":1}`, 404},
		{"GET", "/starter/tenants/unjoined/projects", "", 403},
		{"GET", "/starter/tenants/alpha/projects?limit=101", "", 400},
		{"PATCH", "/starter/tenants/alpha/projects/" + id, `{"title":"Updated","version":1}`, 200},
		{"PATCH", "/starter/tenants/alpha/projects/" + id, `{"title":"Stale","version":1}`, 409},
	}
	for _, tc := range cases {
		w := call(tc.method, tc.path, tc.body, token)
		if w.Code != tc.status {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
	invalid := []string{"", "invalid", tokenFor(nil, jwt.SigningMethodHS384), tokenFor(func(c *request.CustomClaims) { c.Issuer = "wrong" }, jwt.SigningMethodHS256), tokenFor(func(c *request.CustomClaims) { c.Audience = jwt.ClaimStrings{"wrong"} }, jwt.SigningMethodHS256), tokenFor(func(c *request.CustomClaims) { c.ExpiresAt = nil }, jwt.SigningMethodHS256), tokenFor(func(c *request.CustomClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour)) }, jwt.SigningMethodHS256)}
	for i, token := range invalid {
		w := call("GET", "/starter/me", "", token)
		if w.Code != 401 {
			t.Fatalf("invalid token %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	if err := db.Exec("UPDATE sys_users SET enable=2 WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	w = call("GET", "/starter/me", "", token)
	if w.Code != 401 {
		t.Fatalf("disabled account: %d", w.Code)
	}
	if err := db.Exec("UPDATE sys_users SET enable=1, deleted_at=? WHERE id=1", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	w = call("GET", "/starter/me", "", token)
	if w.Code != 401 {
		t.Fatalf("deleted account: %d", w.Code)
	}
}
