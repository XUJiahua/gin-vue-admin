package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRetiredSchemaCommandsNeverOpenDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "must-not-exist.sqlite")
	t.Setenv("STARTER_DATABASE_DSN", path)
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	for _, command := range []string{"legacy-schema-check", "legacy-schema-apply", "legacy-schema-adopt", "admin-grant", "admin-revoke", "legacy-plugins"} {
		os.Args = []string{"starterctl", command, "-driver", "sqlite"}
		if run() == nil {
			t.Fatal("retired command accepted", command)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("retired command touched database", command, err)
		}
	}
}
