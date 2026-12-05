package migrate

import (
	"context"
	"io/fs"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
)

func TestApplyReplayAndTamperDetection(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	if err := Check(ctx, db); err == nil {
		t.Fatal("unmigrated database accepted")
	}
	for i := 0; i < 2; i++ {
		if err := Apply(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	if err := Check(ctx, db); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&entry{}).Count(&count)
	names, _ := fs.Glob(source, "sql/*.sql")
	if count != int64(len(names)) {
		t.Fatalf("ledger rows %d", count)
	}
	if err := db.Model(&entry{}).Where("version = ?", "sql/0001_projects.sql").Update("checksum", "tampered").Error; err != nil {
		t.Fatal(err)
	}
	if err := Check(ctx, db); err == nil {
		t.Fatal("modified migration accepted")
	}
	if err := Apply(ctx, db); err == nil {
		t.Fatal("tampered ledger accepted")
	}
}
func TestFailedMigrationRollsBackLedgerAndDDL(t *testing.T) {
	db := testutil.Open(t)
	if err := db.Exec("CREATE TABLE starter_projects (id TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), db); err == nil {
		t.Fatal("conflicting migration accepted")
	}
	if db.Migrator().HasTable("starter_memberships") {
		t.Fatal("partial DDL committed")
	}
	if db.Migrator().HasTable("starter_schema_migrations") {
		t.Fatal("ledger committed on failure")
	}
}
