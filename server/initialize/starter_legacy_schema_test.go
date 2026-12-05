package initialize

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"gorm.io/gorm"
)

func TestLegacySchemaStartupGateIsReadOnlyAndRejectsDrift(t *testing.T) {
	for _, mode := range []string{"ready", "ready-admin", "no-ledger", "missing-table", "wrong-index"} {
		t.Run(mode, func(t *testing.T) {
			f := newAdminFixture(t, false)
			mustAdmin(t, f.db.Exec("DROP TABLE sys_users").Error)
			mustAdmin(t, f.db.Exec("DROP TABLE casbin_rule").Error)
			_, err := legacyschema.Apply(context.Background(), f.db)
			mustAdmin(t, err)
			global.GVA_CONFIG.Starter.LegacySchemaCheck = true
			if mode == "ready-admin" {
				global.GVA_CONFIG.Starter.LegacyAdmin = true
			}
			switch mode {
			case "no-ledger":
				mustAdmin(t, f.db.Exec("DROP TABLE starter_legacy_schema_migrations").Error)
			case "missing-table":
				mustAdmin(t, f.db.Exec("DROP TABLE sys_users").Error)
			case "wrong-index":
				mustAdmin(t, f.db.Exec("DROP INDEX idx_sys_users_uuid").Error)
			}
			var writes atomic.Int64
			fail := func(tx *gorm.DB) { writes.Add(1); tx.AddError(errors.New("startup attempted mutation")) }
			mustAdmin(t, f.db.Callback().Create().Before("gorm:create").Register("test:no-schema-create", fail))
			mustAdmin(t, f.db.Callback().Update().Before("gorm:update").Register("test:no-schema-update", fail))
			mustAdmin(t, f.db.Callback().Delete().Before("gorm:delete").Register("test:no-schema-delete", fail))
			mustAdmin(t, f.db.Callback().Raw().Before("gorm:raw").Register("test:no-schema-exec", fail))
			// Remove guards before testutil's PostgreSQL DROP SCHEMA cleanup, while
			// keeping all startup assertions and read-only enforcement intact.
			defer f.db.Callback().Create().Remove("test:no-schema-create")
			defer f.db.Callback().Update().Remove("test:no-schema-update")
			defer f.db.Callback().Delete().Remove("test:no-schema-delete")
			defer f.db.Callback().Raw().Remove("test:no-schema-exec")
			setting, reset := "PRAGMA query_only=ON", "PRAGMA query_only=OFF"
			if f.db.Dialector.Name() == "postgres" {
				setting = "SET default_transaction_read_only=on"
				reset = "SET default_transaction_read_only=off"
			}
			// Exec is prohibited after startup begins. Use database/sql for the test role.
			conn, err := f.db.DB()
			mustAdmin(t, err)
			_, err = conn.Exec(setting)
			mustAdmin(t, err)
			defer func() {
				_, err := conn.Exec(reset)
				if err != nil {
					t.Error(err)
				}
			}()
			panicked := false
			func() {
				defer func() {
					if recover() != nil {
						panicked = true
					}
				}()
				Routers()
			}()
			if panicked != (mode != "ready" && mode != "ready-admin") {
				t.Fatal("unexpected startup gate result", mode, panicked)
			}
			if writes.Load() != 0 {
				t.Fatal("startup attempted writes", writes.Load())
			}
		})
	}
}
