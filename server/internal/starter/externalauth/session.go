package externalauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

func random() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func digest(raw string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(raw))) }
func (s *Service) sessionName() string {
	if s.secure {
		return "__Host-starter_session"
	}
	return "starter_session"
}
func (s *Service) flowName() string {
	if s.secure {
		return "__Host-starter_oidc_flow"
	}
	return "starter_oidc_flow"
}
func (s *Service) cookie(name, value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
}
func (s *Service) HasSession(r *http.Request) bool {
	_, err := r.Cookie(s.sessionName())
	return err == nil
}

func (s *Service) start(ctx context.Context, id string) (string, *http.Cookie, error) {
	p := s.providers[id]
	if p == nil {
		return "", nil, ErrInvalid
	}
	state, nonce, verifier := random(), random(), oauth2.GenerateVerifier()
	now := time.Now().UTC()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("expires_at <= ?", now).Delete(&flow{}).Error; err != nil {
			return err
		}
		return tx.Create(&flow{StateHash: digest(state), ProviderID: id, Nonce: nonce, Verifier: verifier, ExpiresAt: now.Add(5 * time.Minute)}).Error
	})
	if err != nil {
		return "", nil, err
	}
	return p.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), s.cookie(s.flowName(), state, 300), nil
}

func (s *Service) callback(ctx context.Context, id, state, code, browserState string) (*http.Cookie, error) {
	p := s.providers[id]
	if p == nil || state == "" || code == "" || subtle.ConstantTimeCompare([]byte(state), []byte(browserState)) != 1 {
		return nil, ErrUnauthenticated
	}
	var f flow
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Where("state_hash = ? AND provider_id = ? AND expires_at > ?", digest(state), id, time.Now().UTC()).Take(&f).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUnauthenticated
		}
		if err != nil {
			return err
		}
		deleted := tx.Where("state_hash = ?", f.StateHash).Delete(&flow{})
		if deleted.Error != nil {
			return deleted.Error
		}
		if deleted.RowsAffected != 1 {
			return ErrUnauthenticated
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	clientCtx := oidc.ClientContext(ctx, s.client)
	token, err := p.oauth.Exchange(clientCtx, code, oauth2.VerifierOption(f.Verifier))
	if err != nil {
		return nil, ErrUnauthenticated
	}
	rawID, ok := token.Extra("id_token").(string)
	if !ok || rawID == "" || token.AccessToken == "" || !strings.EqualFold(token.TokenType, "bearer") {
		return nil, ErrUnauthenticated
	}
	idToken, err := p.verifier.Verify(clientCtx, rawID)
	if err != nil || idToken.Subject == "" || idToken.Nonce == "" || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(f.Nonce)) != 1 {
		return nil, ErrUnauthenticated
	}
	var claims struct {
		AuthorizedParty string `json:"azp"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, ErrUnauthenticated
	}
	if idToken.Issuer != p.config.Issuer || (len(idToken.Audience) > 1 && claims.AuthorizedParty == "") || (claims.AuthorizedParty != "" && claims.AuthorizedParty != p.config.ClientID) || idToken.IssuedAt.IsZero() || idToken.IssuedAt.After(time.Now().Add(time.Minute)) {
		return nil, ErrUnauthenticated
	}
	if idToken.AccessTokenHash != "" {
		if err := idToken.VerifyAccessToken(token.AccessToken); err != nil {
			return nil, ErrUnauthenticated
		}
	}
	b, err := boundAccount(ctx, s.db, p.config.Issuer, idToken.Subject)
	if err != nil {
		return nil, err
	}
	accessExpiry, err := s.introspect(ctx, p, token.AccessToken, idToken.Subject)
	if err != nil {
		return nil, err
	}
	expiry := time.Now().UTC().Add(s.ttl)
	for _, limit := range []time.Time{idToken.Expiry, token.Expiry, accessExpiry} {
		if limit.IsZero() {
			return nil, ErrUnauthenticated
		}
		if limit.Before(expiry) {
			expiry = limit
		}
	}
	if !expiry.After(time.Now()) {
		return nil, ErrUnauthenticated
	}
	opaque := random()
	hash := digest(opaque)
	nonce := make([]byte, s.cipher.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	encrypted := s.cipher.Seal(nonce, nonce, []byte(token.AccessToken), []byte(hash))
	row := session{TokenHash: hash, ProviderID: id, BindingID: b.ID, BindingGeneration: b.Generation, AccessCipher: base64.RawURLEncoding.EncodeToString(encrypted), ExpiresAt: expiry.UTC()}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("expires_at <= ?", time.Now().UTC()).Delete(&session{}).Error; err != nil {
			return err
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		return nil, err
	}
	return s.cookie(s.sessionName(), opaque, int(time.Until(expiry).Seconds())), nil
}

type audience []string

func (a *audience) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*a = []string{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*a = many
	return nil
}

func (s *Service) introspect(ctx context.Context, p *provider, accessToken, subject string) (time.Time, error) {
	body := url.Values{"token": {accessToken}, "token_type_hint": {"access_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.introspectionURL, strings.NewReader(body.Encode()))
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	req.SetBasicAuth(p.config.ClientID, p.config.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return time.Time{}, ErrUnavailable
	}
	var result struct {
		Active   bool     `json:"active"`
		Issuer   string   `json:"iss"`
		Subject  string   `json:"sub"`
		ClientID string   `json:"client_id"`
		Audience audience `json:"aud"`
		Expiry   int64    `json:"exp"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result); err != nil {
		return time.Time{}, ErrUnavailable
	}
	audOK := false
	for _, a := range result.Audience {
		if a == p.config.ClientID {
			audOK = true
		}
	}
	if !result.Active || result.Issuer != p.config.Issuer || result.Subject != subject || result.ClientID != p.config.ClientID || !audOK || result.Expiry <= time.Now().Unix() {
		return time.Time{}, ErrUnauthenticated
	}
	return time.Unix(result.Expiry, 0).UTC(), nil
}

// Authenticate never refreshes, caches introspection, or falls back to local JWT.
func (s *Service) Authenticate(ctx context.Context, r *http.Request) (identity.Principal, error) {
	raw, err := r.Cookie(s.sessionName())
	if err != nil || len(raw.Value) != 43 || s.db == nil || s.cipher == nil {
		return identity.Principal{}, ErrUnauthenticated
	}
	var row session
	err = s.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", digest(raw.Value), time.Now().UTC()).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return identity.Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return identity.Principal{}, err
	}
	p := s.providers[row.ProviderID]
	if p == nil {
		return identity.Principal{}, ErrUnauthenticated
	}
	var b Binding
	err = s.db.WithContext(ctx).Where("id = ? AND generation = ? AND enabled = ? AND issuer = ?", row.BindingID, row.BindingGeneration, true, p.config.Issuer).Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return identity.Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return identity.Principal{}, err
	}
	if err := activeAccount(ctx, s.db, b.UserUUID); err != nil {
		return identity.Principal{}, err
	}
	encrypted, err := base64.RawURLEncoding.DecodeString(row.AccessCipher)
	if err != nil || len(encrypted) < s.cipher.NonceSize() {
		return identity.Principal{}, ErrUnauthenticated
	}
	nonce := encrypted[:s.cipher.NonceSize()]
	access, err := s.cipher.Open(nil, nonce, encrypted[s.cipher.NonceSize():], []byte(row.TokenHash))
	if err != nil {
		return identity.Principal{}, ErrUnauthenticated
	}
	if _, err := s.introspect(ctx, p, string(access), b.ExternalSubject); err != nil {
		return identity.Principal{}, err
	}
	return identity.GVA(b.UserUUID), nil
}

func (s *Service) RequireOrigin(r *http.Request) bool {
	return s.origin != "" && r.Header.Get("Origin") == s.origin
}
func (s *Service) Logout(ctx context.Context, r *http.Request) error {
	cookie, err := r.Cookie(s.sessionName())
	if err != nil || s.db == nil {
		return nil
	}
	return s.db.WithContext(ctx).Where("token_hash = ?", digest(cookie.Value)).Delete(&session{}).Error
}
