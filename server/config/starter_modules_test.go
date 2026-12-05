package config

import "testing"

func TestStarterModuleConfigFailsClosed(t *testing.T) {
	base := Server{Starter: Starter{Environment: "development", Projects: true}, System: System{DbType: "sqlite"}}
	for _, names := range [][]string{{"missing"}, {"workorders", "workorders"}} {
		s := base
		s.Starter.Modules = names
		if s.ValidateStarter() == nil {
			t.Fatalf("accepted unsupported modules: %v", names)
		}
	}
	s := base
	s.Starter.Modules = []string{"workorders"}
	if err := s.ValidateStarter(); err != nil {
		t.Fatal(err)
	}
	s.Starter.Projects = false
	if s.ValidateStarter() == nil {
		t.Fatal("module without membership discovery accepted")
	}
}
