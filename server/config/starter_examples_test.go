package config

import (
	"github.com/spf13/viper"
	"testing"
)

func TestCheckedInExamplesKeepLegacyClosedAndValidate(t *testing.T) {
	for _, path := range []string{"../config.yaml", "../config.docker.yaml"} {
		t.Run(path, func(t *testing.T) {
			v := viper.New()
			v.SetConfigFile(path)
			if err := v.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			var s Server
			if err := v.Unmarshal(&s); err != nil {
				t.Fatal(err)
			}
			if s.Starter.LegacyAdmin || s.Starter.Bootstrap || s.Starter.DevelopmentTools || s.Starter.MemberManagement || s.Starter.Customers || s.Starter.Attachments || s.Starter.LegacySchemaCheck {
				t.Fatal("example opens legacy administration/bootstrap/tools")
			}
			if err := s.ValidateStarter(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
