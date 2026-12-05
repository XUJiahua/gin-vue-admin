package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type StarterOIDC struct {
	PublicBaseURL     string                `mapstructure:"public-base-url" json:"public-base-url" yaml:"public-base-url"`
	SessionKeyEnv     string                `mapstructure:"session-key-env" json:"session-key-env" yaml:"session-key-env"`
	SessionTTLSeconds int                   `mapstructure:"session-ttl-seconds" json:"session-ttl-seconds" yaml:"session-ttl-seconds"`
	Providers         []StarterOIDCProvider `mapstructure:"providers" json:"providers" yaml:"providers"`
}

type StarterOIDCProvider struct {
	ID              string `mapstructure:"id" json:"id" yaml:"id"`
	Label           string `mapstructure:"label" json:"label" yaml:"label"`
	Issuer          string `mapstructure:"issuer" json:"issuer" yaml:"issuer"`
	ClientID        string `mapstructure:"client-id" json:"client-id" yaml:"client-id"`
	ClientSecretEnv string `mapstructure:"client-secret-env" json:"client-secret-env" yaml:"client-secret-env"`
}

func (s Server) validateOIDC() error {
	cfg := s.Starter.OIDC
	if len(cfg.Providers) == 0 {
		return nil
	}
	if !s.Starter.Projects || cfg.PublicBaseURL == "" || cfg.SessionKeyEnv == "" {
		return fmt.Errorf("OIDC requires projects, public-base-url and session-key-env")
	}
	if cfg.SessionTTLSeconds != 0 && (cfg.SessionTTLSeconds < 60 || cfg.SessionTTLSeconds > 3600) {
		return fmt.Errorf("OIDC session-ttl-seconds must be 60..3600")
	}
	base, err := url.Parse(cfg.PublicBaseURL)
	if err != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || strings.HasSuffix(cfg.PublicBaseURL, "/") {
		return fmt.Errorf("invalid OIDC public-base-url")
	}
	ids := map[string]bool{}
	pattern := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,49}$`)
	for _, p := range cfg.Providers {
		if !pattern.MatchString(p.ID) || ids[p.ID] || p.ClientID == "" || p.ClientSecretEnv == "" || p.Issuer == "" {
			return fmt.Errorf("invalid or duplicate OIDC provider")
		}
		ids[p.ID] = true
	}
	return nil
}
