package legacyschema

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/flipped-aurora/gin-vue-admin/server/model/example"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	announcement "github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/model"
	auto "github.com/flipped-aurora/gin-vue-admin/server/plugin/auto/model"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// This inventory is test-only. Production migration executes committed SQL and
// never imports legacy models, global config or a GORM schema generator.
func models() []any {
	return []any{
		&system.SysApi{}, &system.SysIgnoreApi{}, &system.SysUser{}, &system.SysBaseMenu{}, &system.JwtBlacklist{}, &system.SysAuthority{}, &system.SysDictionary{}, &system.SysOperationRecord{}, &system.SysAutoCodeHistory{}, &system.SysDictionaryDetail{}, &system.SysBaseMenuParameter{}, &system.SysBaseMenuBtn{}, &system.SysAuthorityBtn{}, &system.SysAutoCodePackage{}, &system.SysExportTemplate{}, &system.Condition{}, &system.JoinTemplate{}, &system.SysParams{}, &system.SysVersion{}, &system.SysError{}, &system.SysApiToken{}, &system.SysLoginLog{}, &system.SysAIWorkflowSession{},
		&example.ExaFile{}, &example.ExaCustomer{}, &example.ExaFileChunk{}, &example.ExaFileUploadAndDownload{}, &example.ExaAttachmentCategory{}, &adapter.CasbinRule{}, &announcement.Info{},
	}
}

type capture struct {
	logger.Interface
	statements []string
}

func (c *capture) Trace(_ context.Context, _ time.Time, fc func() (string, int64), err error) {
	sql, _ := fc()
	if err == nil && !strings.HasPrefix(sql, "COMMENT ON") {
		c.statements = append(c.statements, sql)
	}
}
func modelDDL(t *testing.T, dialect string) string {
	t.Helper()
	capture := &capture{Interface: logger.Discard}
	conn, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := conn.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	var driver gorm.Dialector = sqlite.Open(":memory:")
	if dialect == "postgres" {
		driver = postgres.New(postgres.Config{Conn: sqlDB})
	}
	db, err := gorm.Open(driver, &gorm.Config{DryRun: true, DisableAutomaticPing: true, DisableForeignKeyConstraintWhenMigrating: true, IgnoreRelationshipsWhenMigrating: true, Logger: capture})
	if err != nil {
		t.Fatal(err)
	}
	if dialect == "sqlite" {
		c, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
	}
	values := models()
	joins := map[string]any{}
	for _, value := range values {
		stmt := &gorm.Statement{DB: db}
		if err = stmt.Parse(value); err != nil {
			t.Fatal(err)
		}
		for _, rel := range stmt.Schema.Relationships.Relations {
			if rel.JoinTable != nil {
				joins[rel.JoinTable.Table] = reflect.New(rel.JoinTable.ModelType).Interface()
			}
		}
	}
	if err = db.Migrator().CreateTable(values...); err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range joins {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err = db.Table(name).Migrator().CreateTable(joins[name]); err != nil {
			t.Fatal(err)
		}
	}
	// Core and installed plugin aliases must describe the same physical tables.
	for _, alias := range []any{&auto.SysAutoCodeHistory{}, &auto.SysAutoCodePackage{}, &auto.SysAIWorkflowSession{}} {
		before := len(capture.statements)
		if err = db.Migrator().CreateTable(alias); err != nil {
			t.Fatal(err)
		}
		for _, s := range capture.statements[before:] {
			found := false
			for _, original := range capture.statements[:before] {
				if s == original {
					found = true
					break
				}
			}
			if !found {
				t.Fatal("plugin/model schema mismatch", s)
			}
		}
		capture.statements = capture.statements[:before]
	}
	capture.statements = append(capture.statements, `CREATE UNIQUE INDEX "idx_casbin_rule" ON "casbin_rule" ("ptype","v0","v1","v2","v3","v4","v5")`)
	sort.SliceStable(capture.statements, func(i, j int) bool {
		a, b := capture.statements[i], capture.statements[j]
		ca, cb := strings.HasPrefix(a, "CREATE TABLE"), strings.HasPrefix(b, "CREATE TABLE")
		if ca != cb {
			return ca
		}
		return a < b
	})
	return strings.Join(capture.statements, ";\n") + ";\n"
}
func TestModelsMatchReviewedSQL(t *testing.T) {
	for _, dialect := range []string{"sqlite", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			actual := modelDDL(t, dialect)
			path := "sql/0001_legacy_" + dialect + ".sql"
			expected, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(expected) != actual {
				t.Fatal(fmt.Sprintf("models changed: review an append-only migration; baseline %s must remain immutable", path))
			}
		})
	}
}
