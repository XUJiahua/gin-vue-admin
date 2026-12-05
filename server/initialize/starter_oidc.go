package initialize

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
)

func starterOIDC() (*externalauth.Service, error) {
	cfg := global.GVA_CONFIG.Starter.OIDC
	opts := externalauth.Options{DB: global.GVA_DB, SecureCookies: global.GVA_CONFIG.Starter.IsProduction()}
	if len(cfg.Providers) == 0 {
		return externalauth.New(context.Background(), opts)
	}
	opts.PublicBaseURL = cfg.PublicBaseURL
	opts.SessionTTL = time.Duration(cfg.SessionTTLSeconds) * time.Second
	key, err := base64.StdEncoding.DecodeString(os.Getenv(cfg.SessionKeyEnv))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("OIDC session key environment variable must contain base64 of 32 bytes")
	}
	opts.EncryptionKey = key
	for _, p := range cfg.Providers {
		secret := os.Getenv(p.ClientSecretEnv)
		if secret == "" {
			return nil, fmt.Errorf("OIDC client secret environment variable is missing for provider %s", p.ID)
		}
		opts.Providers = append(opts.Providers, externalauth.ProviderConfig{ID: p.ID, Label: p.Label, Issuer: p.Issuer, ClientID: p.ClientID, ClientSecret: secret})
	}
	return externalauth.New(context.Background(), opts)
}
