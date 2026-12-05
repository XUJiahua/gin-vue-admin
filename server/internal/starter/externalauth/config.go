// Package externalauth adapts explicitly configured OIDC providers to local GVA
// identities. External tokens never grant legacy admin or tenant permissions.
package externalauth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ProviderConfig struct {
	ID           string
	Label        string
	Issuer       string
	ClientID     string
	ClientSecret string
}

type Options struct {
	DB            *gorm.DB
	Providers     []ProviderConfig
	PublicBaseURL string
	SecureCookies bool
	SessionTTL    time.Duration
	EncryptionKey []byte
	HTTPClient    *http.Client
}

type provider struct {
	config           ProviderConfig
	oauth            oauth2.Config
	verifier         *oidc.IDTokenVerifier
	introspectionURL string
}

type Service struct {
	db        *gorm.DB
	providers map[string]*provider
	ordered   []ProviderInfo
	client    *http.Client
	origin    string
	uiURL     string
	secure    bool
	ttl       time.Duration
	cipher    cipher.AEAD
}

type ProviderInfo struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	LoginURL string `json:"loginUrl"`
}

var providerID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,49}$`)

// SafeURL permits HTTP only for loopback development. It never relaxes TLS verification.
func SafeURL(raw string, secure bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	return !secure && u.Scheme == "http" && (host == "localhost" || (ip != nil && ip.IsLoopback()))
}

func New(ctx context.Context, opts Options) (*Service, error) {
	s := &Service{db: opts.DB, providers: map[string]*provider{}, ordered: []ProviderInfo{}, secure: opts.SecureCookies}
	if opts.DB != nil {
		// GORM SQL tracing must not print short-lived PKCE verifiers or encrypted-token parameters.
		s.db = opts.DB.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	}
	if len(opts.Providers) == 0 {
		return s, nil
	}
	if opts.DB == nil || !SafeURL(opts.PublicBaseURL, opts.SecureCookies) || strings.HasSuffix(opts.PublicBaseURL, "/") {
		return nil, fmt.Errorf("invalid OIDC database or public base URL")
	}
	if len(opts.EncryptionKey) != 32 {
		return nil, fmt.Errorf("OIDC session encryption key must decode to exactly 32 bytes")
	}
	block, err := aes.NewCipher(opts.EncryptionKey)
	if err != nil {
		return nil, err
	}
	s.cipher, err = cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	s.ttl = opts.SessionTTL
	if s.ttl == 0 {
		s.ttl = 15 * time.Minute
	}
	if s.ttl < time.Minute || s.ttl > time.Hour {
		return nil, fmt.Errorf("OIDC session TTL must be between 60 and 3600 seconds")
	}
	public, _ := url.Parse(opts.PublicBaseURL)
	s.origin = public.Scheme + "://" + public.Host
	s.uiURL = s.origin + "/#/starter/projects"
	s.client = opts.HTTPClient
	if s.client == nil {
		s.client = &http.Client{Timeout: 5 * time.Second}
	}
	// Refuse redirects on server-to-server requests: a provider must not redirect credentials.
	clientCopy := *s.client
	clientCopy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	s.client = &clientCopy
	clientCtx := oidc.ClientContext(ctx, s.client)
	for _, cfg := range opts.Providers {
		if !providerID.MatchString(cfg.ID) || cfg.ClientID == "" || cfg.ClientSecret == "" || !SafeURL(cfg.Issuer, opts.SecureCookies) || s.providers[cfg.ID] != nil {
			return nil, fmt.Errorf("invalid or duplicate OIDC provider configuration")
		}
		discovered, err := oidc.NewProvider(clientCtx, cfg.Issuer)
		if err != nil {
			return nil, fmt.Errorf("OIDC discovery failed for provider %s", cfg.ID)
		}
		var metadata struct {
			IntrospectionURL string `json:"introspection_endpoint"`
		}
		if err := discovered.Claims(&metadata); err != nil {
			return nil, fmt.Errorf("invalid OIDC metadata")
		}
		endpoint := discovered.Endpoint()
		var keys struct {
			JWKSURL string `json:"jwks_uri"`
		}
		_ = discovered.Claims(&keys)
		for _, target := range []string{endpoint.AuthURL, endpoint.TokenURL, metadata.IntrospectionURL, keys.JWKSURL} {
			if !SafeURL(target, opts.SecureCookies) {
				return nil, fmt.Errorf("provider endpoints require HTTPS (or loopback development)")
			}
		}
		endpoint.AuthStyle = oauth2.AuthStyleInHeader
		p := &provider{config: cfg, introspectionURL: metadata.IntrospectionURL, oauth: oauth2.Config{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, RedirectURL: opts.PublicBaseURL + "/starter/auth/oidc/" + cfg.ID + "/callback", Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID}}, verifier: discovered.Verifier(&oidc.Config{ClientID: cfg.ClientID, SupportedSigningAlgs: []string{oidc.RS256}})}
		s.providers[cfg.ID] = p
		label := cfg.Label
		if label == "" {
			label = cfg.ID
		}
		s.ordered = append(s.ordered, ProviderInfo{ID: cfg.ID, Label: label, LoginURL: opts.PublicBaseURL + "/starter/auth/oidc/" + cfg.ID + "/login"})
	}
	return s, nil
}
