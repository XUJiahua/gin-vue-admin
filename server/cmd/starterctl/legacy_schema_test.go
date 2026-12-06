package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	starterdb "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/dbopen"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestLegacySchemaCLIIsExplicitAndKeepsJSONReports(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	t.Setenv("STARTER_DATABASE_DSN", path)
	oldArgs, oldOut := os.Args, os.Stdout
	t.Cleanup(func() { os.Args = oldArgs; os.Stdout = oldOut })
	// A real file avoids pipe backpressure for the full catalog JSON report.
	output, err := os.CreateTemp(t.TempDir(), "report-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	os.Stdout = output
	invoke := func(command string, args ...string) error {
		os.Args = append([]string{"starterctl", command, "-driver", "sqlite"}, args...)
		return run()
	}
	if err = invoke("legacy-schema-check"); err == nil {
		t.Fatal("empty schema unexpectedly ready")
	}
	if err = invoke("legacy-schema-adopt"); err == nil {
		t.Fatal("adopt without snapshot accepted")
	}
	if err = invoke("legacy-schema-apply"); err != nil {
		t.Fatal(err)
	}
	if err = invoke("legacy-schema-check"); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(starterdb.SQLite(path), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = db.Exec("DROP TABLE starter_legacy_schema_migrations").Error; err != nil {
		t.Fatal(err)
	}
	r, err := legacyschema.Inspect(context.Background(), db)
	if err != nil || r.Status != "unmanaged" {
		t.Fatal(r.Status, err)
	}
	if err = invoke("legacy-schema-apply"); err == nil {
		t.Fatal("CLI silently adopted")
	}
	if err = invoke("legacy-schema-adopt", "-snapshot-sha256", strings.Repeat("0", 64)); err == nil {
		t.Fatal("wrong snapshot accepted")
	}
	if err = invoke("legacy-schema-adopt", "-snapshot-sha256", r.SnapshotSHA256); err != nil {
		t.Fatal(err)
	}
	if err = invoke("legacy-schema-adopt", "-snapshot-sha256", r.SnapshotSHA256); err != nil {
		t.Fatal(err)
	}
	if err = legacyschema.Check(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err = invoke("legacy-schema-check", "-snapshot-sha256", r.SnapshotSHA256, "extra"); err == nil {
		t.Fatal("unexpected CLI args accepted")
	}
}
