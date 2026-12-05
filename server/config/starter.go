package config

import (
	"fmt"
	"strings"
)

// Starter controls the downstream application boundary. The zero value is production.
type Starter struct {
	Operations        bool        `mapstructure:"operations" json:"operations" yaml:"operations"`
	ObserveTokenEnv   string      `mapstructure:"observe-token-env" json:"observe-token-env" yaml:"observe-token-env"`
	WebUI             bool        `mapstructure:"web-ui" json:"web-ui" yaml:"web-ui"`
	HeaderOnly        bool        `mapstructure:"header-only" json:"header-only" yaml:"header-only"`
	TrustedProxies    []string    `mapstructure:"trusted-proxies" json:"trusted-proxies" yaml:"trusted-proxies"`
	Customers         bool        `mapstructure:"customers" json:"customers" yaml:"customers"`
	LegacySchemaCheck bool        `mapstructure:"legacy-schema-check" json:"legacy-schema-check" yaml:"legacy-schema-check"`
	Attachments       bool        `mapstructure:"attachments" json:"attachments" yaml:"attachments"`
	MemberManagement  bool        `mapstructure:"member-management" json:"member-management" yaml:"member-management"`
	LegacyAdmin       bool        `mapstructure:"legacy-admin" json:"legacy-admin" yaml:"legacy-admin"`
	Modules           []string    `mapstructure:"modules" json:"modules" yaml:"modules"`
	OIDC              StarterOIDC `mapstructure:"oidc" json:"oidc" yaml:"oidc"`
	Environment       string      `mapstructure:"environment" json:"environment" yaml:"environment"`
	DevelopmentTools  bool        `mapstructure:"development-tools" json:"development-tools" yaml:"development-tools"`
	Bootstrap         bool        `mapstructure:"bootstrap" json:"bootstrap" yaml:"bootstrap"`
	Projects          bool        `mapstructure:"projects" json:"projects" yaml:"projects"`
}

func (s Starter) IsProduction() bool       { return s.Environment == "" || s.Environment == "production" }
func (s Starter) ToolsEnabled() bool       { return s.Environment == "development" && s.DevelopmentTools }
func (s Starter) LegacyToolsEnabled() bool { return s.LegacyAdmin && s.ToolsEnabled() }
func (s Starter) BootstrapEnabled() bool   { return s.Environment == "development" && s.Bootstrap }

func (s Server) ValidateStarter() error {
	if s.Starter.Environment != "" && s.Starter.Environment != "development" && s.Starter.Environment != "production" {
		return fmt.Errorf("starter.environment must be development or production")
	}
	if s.Starter.IsProduction() {
		if s.Starter.DevelopmentTools || s.Starter.Bootstrap {
			return fmt.Errorf("production forbids development-tools and bootstrap")
		}
		if len(strings.TrimSpace(s.JWT.SigningKey)) < 32 || s.JWT.SigningKey == "qmPlus" {
			return fmt.Errorf("production requires a private JWT signing key of at least 32 bytes")
		}
		if strings.TrimSpace(s.JWT.Issuer) == "" {
			return fmt.Errorf("production requires a JWT issuer")
		}
		if !s.System.DisableAutoMigrate {
			return fmt.Errorf("production requires system.disable-auto-migrate: true")
		}
	}
	if (s.Starter.Projects || s.Starter.LegacyAdmin) && s.System.DbType != "pgsql" && s.System.DbType != "sqlite" {
		return fmt.Errorf("Starter business and platform schema support pgsql and sqlite only")
	}
	if s.Starter.LegacySchemaCheck {
		if s.System.DbType != "pgsql" && s.System.DbType != "sqlite" {
			return fmt.Errorf("legacy-schema-check supports pgsql/sqlite only")
		}
		if !s.System.DisableAutoMigrate {
			return fmt.Errorf("legacy-schema-check requires disable-auto-migrate")
		}
		prefix, singular := s.Sqlite.Prefix, s.Sqlite.Singular
		if s.System.DbType == "pgsql" {
			prefix, singular = s.Pgsql.Prefix, s.Pgsql.Singular
		}
		if prefix != "" || singular {
			return fmt.Errorf("legacy-schema-check requires standard table names (no prefix/singular)")
		}
	}
	if s.Starter.Operations && (!s.Starter.Projects || s.Starter.ObserveTokenEnv == "") {
		return fmt.Errorf("operations requires projects and observe-token-env")
	}
	if s.Starter.WebUI && (!s.Starter.Projects || s.System.RouterPrefix != "/api") {
		return fmt.Errorf("web-ui requires projects and /api router prefix")
	}
	if s.Starter.Customers && !s.Starter.Projects {
		return fmt.Errorf("starter.customers requires starter.projects")
	}
	if s.Starter.Attachments && !s.Starter.Projects {
		return fmt.Errorf("starter.attachments requires starter.projects")
	}
	if s.Starter.MemberManagement && !s.Starter.Projects {
		return fmt.Errorf("starter.member-management requires starter.projects")
	}
	if len(s.Starter.Modules) > 0 && !s.Starter.Projects {
		return fmt.Errorf("starter.modules requires starter.projects for shared membership discovery")
	}
	seen := map[string]bool{}
	for _, name := range s.Starter.Modules {
		if (name != "workorders" && name != "stockreservation") || seen[name] {
			return fmt.Errorf("unknown or duplicate starter module: %s", name)
		}
		seen[name] = true
	}
	if (s.Starter.DevelopmentTools || s.Starter.Bootstrap) && !s.Starter.LegacyAdmin {
		return fmt.Errorf("development-tools/bootstrap require explicit starter.legacy-admin: true")
	}
	return s.validateOIDC()
}
