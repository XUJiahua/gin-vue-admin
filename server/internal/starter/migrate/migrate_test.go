package migrate

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"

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

func TestExistingMembershipUpgradePreservesScopesAndAddsVersion(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	// Reproduce the deployed 0001..0004 ledger/schema, then upgrade through Apply.
	if err := db.Exec(`CREATE TABLE starter_schema_migrations (version VARCHAR(100) PRIMARY KEY,checksum VARCHAR(64) NOT NULL,applied_at TIMESTAMP NOT NULL)`).Error; err != nil {
		t.Fatal(err)
	}
	names, _ := fs.Glob(source, "sql/*.sql")
	for _, name := range names {
		if name >= "sql/0005_" {
			continue
		}
		data, err := source.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, statement := range strings.Split(string(data), ";") {
			if strings.TrimSpace(statement) != "" {
				if err := db.Exec(statement).Error; err != nil {
					t.Fatal(err)
				}
			}
		}
		sum := sha256.Sum256(data)
		if err := db.Create(&entry{Version: name, Checksum: fmt.Sprintf("%x", sum[:]), AppliedAt: time.Now().UTC()}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec("INSERT INTO starter_memberships (tenant_id,subject,read_scope,write_scope) VALUES ('existing','gva:preserved','tenant','none')").Error; err != nil {
		t.Fatal(err)
	}
	if err := Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	var row struct {
		ReadScope, WriteScope string
		Version               int64
	}
	if err := db.Table("starter_memberships").Where("tenant_id = ?", "existing").Take(&row).Error; err != nil || row.ReadScope != "tenant" || row.WriteScope != "none" || row.Version != 1 {
		t.Fatalf("upgrade changed authorization: %+v %v", row, err)
	}
	if err := Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
}
