package legacyschema

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func exec(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatal(err)
	}
}
func existingDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.Open(t)
	b, err := load(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range strings.Split(b.sql, ";") {
		if strings.TrimSpace(sql) != "" {
			exec(t, db, sql)
		}
	}
	return db
}
func report(t *testing.T, db *gorm.DB) Report {
	t.Helper()
	r, err := Inspect(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func requireNoLedger(t *testing.T, db *gorm.DB) {
	t.Helper()
	objects, _, err := catalog(db)
	if err != nil {
		t.Fatal(err)
	}
	if objects[ledgerName] != "" {
		t.Fatal("failed operation left ledger")
	}
}
func TestEmptyDatabaseAppliesCompleteBaselineAndReplays(t *testing.T) {
	db := testutil.Open(t)
	r := report(t, db)
	if r.Status != "empty" || r.Compatible {
		t.Fatal(r.Status)
	}
	if Check(context.Background(), db) == nil {
		t.Fatal("empty startup passed")
	}
	got, err := Apply(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "managed" || !got.Compatible || len(got.Tables) != 33 {
		t.Fatal(got.Status, got.Issues)
	}
	before := got.SnapshotSHA256
	again, err := Apply(context.Background(), db)
	if err != nil || again.SnapshotSHA256 != before {
		t.Fatal("not idempotent", err)
	}
	if err = Check(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"sys_users", "sys_authorities", "sys_apis", "casbin_rule", "sys_authority_menus", "sys_user_authority", "gva_announcements_info", "exa_customers"} {
		var n int64
		if err = db.Table(table).Count(&n).Error; err != nil || n != 0 {
			t.Fatal("schema apply seeded data", table, n, err)
		}
	}
	var rows []migration
	if err = db.Find(&rows).Error; err != nil || len(rows) != 1 || rows[0].Mode != "create" {
		t.Fatal(rows, err)
	}
}
func TestExistingSchemaRequiresReviewedAdoptionAndPreservesData(t *testing.T) {
	db := existingDB(t)
	id := uuid.New()
	exec(t, db, "INSERT INTO sys_users(uuid,username,enable,authority_id) VALUES(?,?,1,888)", id.String(), "kept-user")
	exec(t, db, "INSERT INTO casbin_rule(ptype,v0,v1,v2) VALUES('p','888','/kept','GET')")
	before := report(t, db)
	if before.Status != "unmanaged" || !before.Compatible {
		t.Fatal(before.Status, before.Issues)
	}
	if _, err := Apply(context.Background(), db); err == nil {
		t.Fatal("apply silently adopted existing tables")
	}
	requireNoLedger(t, db)
	for _, sha := range []string{"", strings.Repeat("0", 64)} {
		if _, err := Adopt(context.Background(), db, sha); err == nil {
			t.Fatal("adopt without exact reviewed snapshot")
		}
		requireNoLedger(t, db)
	}
	adopted, err := Adopt(context.Background(), db, before.SnapshotSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if adopted.Status != "managed" || adopted.SnapshotSHA256 != before.SnapshotSHA256 {
		t.Fatal("adoption changed legacy schema", adopted)
	}
	if _, err = Adopt(context.Background(), db, before.SnapshotSHA256); err != nil {
		t.Fatal("adopt replay failed", err)
	}
	var user legacyUser
	if err = db.Where("uuid=?", id.String()).Take(&user).Error; err != nil || user.Username != "kept-user" || user.AuthorityId != 888 {
		t.Fatal("user changed", err)
	}
	var n int64
	if err = db.Table("casbin_rule").Where("v1='/kept'").Count(&n).Error; err != nil || n != 1 {
		t.Fatal("policy changed", err)
	}
	var row migration
	if err = db.Take(&row).Error; err != nil || row.Mode != "adopt" {
		t.Fatal(row, err)
	}
}
func TestCheckWorksOnReadOnlyDatabase(t *testing.T) {
	db := testutil.Open(t)
	if _, err := Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	on, off := "PRAGMA query_only=ON", "PRAGMA query_only=OFF"
	if db.Dialector.Name() == "postgres" {
		on = "SET default_transaction_read_only=on"
		off = "SET default_transaction_read_only=off"
	}
	exec(t, db, on)
	defer db.Exec(off)
	if err := Check(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	got := report(t, db)
	if got.Status != "managed" {
		t.Fatal(got)
	}
}
func replaceTable(t *testing.T, db *gorm.DB, name string, change func(string) string) {
	t.Helper()
	b, err := load(db)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, "DROP TABLE "+quote(name))
	var indexes []string
	created := false
	for _, sql := range strings.Split(b.sql, ";") {
		sql = strings.TrimSpace(sql)
		if strings.HasPrefix(sql, "CREATE TABLE") && strings.Contains(strings.SplitN(sql, " (", 2)[0], name) {
			exec(t, db, change(sql))
			created = true
		}
		if strings.Contains(sql, "INDEX") && (strings.Contains(sql, " ON `"+name+"`") || strings.Contains(sql, " ON \""+name+"\"")) {
			indexes = append(indexes, sql)
		}
	}
	if !created {
		t.Fatal("fixture missing baseline table", name)
	}
	for _, sql := range indexes {
		exec(t, db, sql)
	}
}
func TestDriftRefusesAdoptionAndStartupWithoutRepair(t *testing.T) {
	for _, mode := range []string{"partial", "missing-column", "type", "nullability", "default", "primary-key", "auto-key", "index-columns", "partial-index", "unique-index", "view"} {
		t.Run(mode, func(t *testing.T) {
			db := existingDB(t)
			switch mode {
			case "partial":
				exec(t, db, "DROP TABLE sys_users")
			case "missing-column":
				exec(t, db, "ALTER TABLE sys_users RENAME COLUMN phone TO previous_phone")
			case "type":
				replaceTable(t, db, "sys_users", func(s string) string { return strings.Replace(s, "`uuid` text", "`uuid` integer", 1) })
				if db.Dialector.Name() == "postgres" {
					exec(t, db, "ALTER TABLE sys_users ALTER COLUMN uuid TYPE bigint USING uuid::bigint")
				}
			case "nullability":
				replaceTable(t, db, "sys_users", func(s string) string {
					typ := "integer"
					q := "`"
					if db.Dialector.Name() == "postgres" {
						typ = "bigint"
						q = "\""
					}
					return strings.Replace(s, q+"enable"+q+" "+typ+" DEFAULT 1", q+"enable"+q+" "+typ+" NOT NULL DEFAULT 1", 1)
				})
			case "default":
				replaceTable(t, db, "sys_users", func(s string) string { return strings.Replace(s, "DEFAULT 1,", "DEFAULT 2,", 1) })
			case "primary-key":
				replaceTable(t, db, "sys_users", func(s string) string {
					if db.Dialector.Name() == "postgres" {
						return strings.Replace(s, ",PRIMARY KEY (\"id\")", "", 1)
					}
					return strings.Replace(s, "PRIMARY KEY AUTOINCREMENT", "", 1)
				})
			case "auto-key":
				replaceTable(t, db, "sys_users", func(s string) string {
					if db.Dialector.Name() == "postgres" {
						return strings.Replace(s, "bigserial", "bigint", 1)
					}
					s = strings.Replace(s, "AUTOINCREMENT", "", 1)
					return s[:len(s)-1] + ", test_marker TEXT DEFAULT 'AUTOINCREMENT')"
				})
			case "index-columns":
				exec(t, db, "DROP INDEX idx_sys_users_username")
				exec(t, db, "CREATE INDEX idx_sys_users_username ON sys_users(email)")
			case "partial-index":
				exec(t, db, "DROP INDEX idx_sys_users_username")
				exec(t, db, "CREATE INDEX idx_sys_users_username ON sys_users(username) WHERE deleted_at IS NULL")
			case "unique-index":
				exec(t, db, "DROP INDEX idx_casbin_rule")
				exec(t, db, "CREATE INDEX idx_casbin_rule ON casbin_rule(ptype,v0,v1,v2,v3,v4,v5)")
			case "view":
				exec(t, db, "DROP TABLE sys_users")
				exec(t, db, "CREATE VIEW sys_users AS SELECT 1 AS id")
			}
			r := report(t, db)
			if r.Compatible || r.Status != "drift" || len(r.Issues) == 0 {
				t.Fatal("drift accepted", mode, r)
			}
			if _, err := Adopt(context.Background(), db, r.SnapshotSHA256); err == nil {
				t.Fatal("adopt repaired or ignored drift")
			}
			requireNoLedger(t, db)
			if _, err := Apply(context.Background(), db); err == nil {
				t.Fatal("apply repaired existing schema")
			}
			requireNoLedger(t, db)
			if err := Check(context.Background(), db); err == nil {
				t.Fatal("startup accepted drift")
			}
		})
	}
}
func TestSnapshotBindsReviewedExtensionsWithoutDeletingThem(t *testing.T) {
	db := existingDB(t)
	before := report(t, db)
	exec(t, db, "ALTER TABLE sys_users ADD COLUMN enterprise_note TEXT")
	exec(t, db, "CREATE INDEX enterprise_note_idx ON sys_users(enterprise_note)")
	exec(t, db, "CREATE TABLE enterprise_owned_records(id BIGINT PRIMARY KEY)")
	after := report(t, db)
	if !after.Compatible || after.SnapshotSHA256 == before.SnapshotSHA256 {
		t.Fatal("extension not included in snapshot", after)
	}
	if _, err := Adopt(context.Background(), db, before.SnapshotSHA256); err == nil {
		t.Fatal("old reviewed snapshot accepted")
	}
	requireNoLedger(t, db)
	if _, err := Adopt(context.Background(), db, after.SnapshotSHA256); err != nil {
		t.Fatal(err)
	}
	if got := report(t, db); got.SnapshotSHA256 != after.SnapshotSHA256 {
		t.Fatal("extensions changed")
	}
}
func TestDDLAndLedgerFailuresRollBack(t *testing.T) {
	for _, mode := range []string{"index-collision", "create-ledger", "adopt-ledger"} {
		t.Run(mode, func(t *testing.T) {
			db := testutil.Open(t)
			if mode == "adopt-ledger" {
				db = existingDB(t)
			}
			if mode == "index-collision" {
				exec(t, db, "CREATE TABLE custom_data(id INTEGER)")
				exec(t, db, "INSERT INTO custom_data(id) VALUES(42)")
				exec(t, db, "CREATE INDEX idx_sys_users_username ON custom_data(id)")
			} else {
				if err := db.Callback().Create().Before("gorm:create").Register("test:ledger-unavailable", func(tx *gorm.DB) {
					if tx.Statement.Table == ledgerName {
						tx.AddError(errors.New("ledger unavailable"))
					}
				}); err != nil {
					t.Fatal(err)
				}
				defer db.Callback().Create().Remove("test:ledger-unavailable")
			}
			if mode == "adopt-ledger" {
				before := report(t, db)
				if _, err := Adopt(context.Background(), db, before.SnapshotSHA256); err == nil {
					t.Fatal("ledger fault ignored")
				}
				after := report(t, db)
				if after.SnapshotSHA256 != before.SnapshotSHA256 {
					t.Fatal("failed adopt changed schema")
				}
			} else {
				if _, err := Apply(context.Background(), db); err == nil {
					t.Fatal("fault ignored")
				}
				r := report(t, db)
				if r.Status != "empty" {
					t.Fatal("partial DDL committed", r.Status)
				}
			}
			requireNoLedger(t, db)
			if mode == "index-collision" {
				var n int
				if err := db.Raw("SELECT id FROM custom_data").Scan(&n).Error; err != nil || n != 42 {
					t.Fatal("unrelated source changed", n, err)
				}
			}
		})
	}
}
func TestUnknownOrChangedLedgerNeverReapplies(t *testing.T) {
	for _, mode := range []string{"checksum", "unknown", "removed", "mode"} {
		t.Run(mode, func(t *testing.T) {
			db := testutil.Open(t)
			if _, err := Apply(context.Background(), db); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "checksum":
				exec(t, db, "UPDATE "+ledgerName+" SET checksum=?", strings.Repeat("0", 64))
			case "unknown":
				exec(t, db, "UPDATE "+ledgerName+" SET version='9999_unknown'")
			case "removed":
				exec(t, db, "DELETE FROM "+ledgerName)
			case "mode":
				exec(t, db, "UPDATE "+ledgerName+" SET mode='repair'")
			}
			r := report(t, db)
			if r.Status != "drift" || r.Compatible {
				t.Fatal("bad ledger accepted")
			}
			if _, err := Apply(context.Background(), db); err == nil {
				t.Fatal("bad ledger silently recovered")
			}
			if _, err := Adopt(context.Background(), db, r.SnapshotSHA256); err == nil {
				t.Fatal("bad ledger silently adopted")
			}
		})
	}
}
func TestBaselineSupportsActualModelsAndJSON(t *testing.T) {
	db := testutil.Open(t)
	if _, err := Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	user := legacyUser{UUID: uuid.New(), Username: "roundtrip", Password: "test-only", Enable: 1, OriginSetting: map[string]any{"theme": "dark"}}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	var got legacyUser
	if err := db.First(&got, user.ID).Error; err != nil || got.OriginSetting["theme"] != "dark" {
		t.Fatal("JSON user roundtrip", err)
	}
	session := legacySession{UserID: user.ID, Title: "fixture", Settings: map[string]any{"enabled": true}, Messages: []legacyMessage{{ID: "one", Role: "user", Content: "fixture"}}}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	var read legacySession
	if err := db.First(&read, session.ID).Error; err != nil || len(read.Messages) != 1 || read.Settings["enabled"] != true {
		t.Fatal("plugin JSON roundtrip", err)
	}
	if err := db.Delete(&got).Error; err != nil {
		t.Fatal(err)
	}
	if r := report(t, db); r.Status != "managed" {
		t.Fatal("data writes changed schema contract", r.Issues)
	}
	if db.Dialector.Name() == "postgres" {
		exec(t, db, "ALTER TABLE sys_users ALTER COLUMN id SET DEFAULT 0")
		if r := report(t, db); r.Compatible {
			t.Fatal("owned sequence hid a replaced generated-key default")
		}
	}
}
func TestCatalogInventoryAndCancelledWork(t *testing.T) {
	db := testutil.Open(t)
	b, err := load(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Tables) != 33 {
		t.Fatal("incomplete legacy inventory")
	}
	columns, indexes := 0, 0
	for _, table := range b.Tables {
		columns += len(table.Columns)
		indexes += len(table.Indexes)
	}
	if columns != 289 || indexes != 32 {
		t.Fatal(columns, indexes)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = Apply(ctx, db); err == nil {
		t.Fatal("cancelled apply wrote")
	}
	requireNoLedger(t, db)
	if _, err = Inspect(ctx, db); err == nil {
		t.Fatal("cancelled check accepted")
	}
	if _, err = Inspect(context.Background(), nil); err == nil {
		t.Fatal("nil database accepted")
	}
}

func TestAdoptionRechecksAfterLedgerWriteAndRollsBackUnexpectedDDL(t *testing.T) {
	db := existingDB(t)
	before := report(t, db)
	if err := db.Callback().Create().After("gorm:create").Register("test:concurrent-schema-change", func(tx *gorm.DB) {
		if tx.Statement.Table == ledgerName {
			tx.AddError(tx.Exec("ALTER TABLE sys_users ADD COLUMN unexpected_change TEXT").Error)
		}
	}); err != nil {
		t.Fatal(err)
	}
	defer db.Callback().Create().Remove("test:concurrent-schema-change")
	if _, err := Adopt(context.Background(), db, before.SnapshotSHA256); err == nil {
		t.Fatal("post-check schema change accepted")
	}
	requireNoLedger(t, db)
	if after := report(t, db); after.SnapshotSHA256 != before.SnapshotSHA256 {
		t.Fatal("failed adoption did not roll back")
	}
}

// Test-only representations preserve real historical data/JSON round trips after retiring platform models.
type legacyUser struct {
	ID                 uint `gorm:"primaryKey"`
	UUID               uuid.UUID
	Username, Password string
	Enable             int
	AuthorityId        uint
	OriginSetting      map[string]any `gorm:"serializer:json"`
}

func (legacyUser) TableName() string { return "sys_users" }

type legacyMessage struct{ ID, Role, Content string }
type legacySession struct {
	ID       uint `gorm:"primaryKey"`
	UserID   uint
	Title    string
	Settings map[string]any  `gorm:"serializer:json"`
	Messages []legacyMessage `gorm:"serializer:json"`
}

func (legacySession) TableName() string { return "sys_ai_workflow_sessions" }
