package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"gorm.io/gorm"
	"strings"
	"testing"
)

func TestProductionLocalLogoutAndAuditRollback(t *testing.T) {
	for _, fault := range []bool{false, true} {
		t.Run(map[bool]string{false: "revoke", true: "audit_rollback"}[fault], func(t *testing.T) {
			f := attachmentSetup(t)
			mustAdmin(t, f.db.AutoMigrate(&system.JwtBlacklist{}))
			global.GVA_CONFIG.Starter.HeaderOnly = true
			global.GVA_CONFIG.Starter.Operations = true
			global.GVA_CONFIG.Starter.ObserveTokenEnv = "STARTER_TEST_OBSERVER"
			t.Setenv("STARTER_TEST_OBSERVER", strings.Repeat("s", 40))
			f.engine = Routers()
			if fault {
				mustAdmin(t, f.db.Callback().Create().Before("gorm:create").Register("reject_logout_audit", func(tx *gorm.DB) {
					if tx.Statement.Table == "starter_audit_events" {
						tx.AddError(gorm.ErrInvalidTransaction)
					}
				}))
			}
			status := 200
			if fault {
				status = 500
			}
			w := f.call(t, 0, "POST", "/starter/auth/logout", "", status)
			if w.Header().Get("X-Request-ID") == "" {
				t.Fatal("missing correlation")
			}
			var count int64
			mustAdmin(t, f.db.Table("jwt_blacklists").Count(&count).Error)
			if fault {
				if count != 0 {
					t.Fatal("partial blacklist write")
				}
				f.call(t, 0, "GET", "/starter/me", "", 200)
			} else {
				if count != 1 {
					t.Fatal("logout did not persist")
				}
				// Drop the local cache to prove revocation is persisted and independent of process cache.
				global.BlackCache.Delete(f.tokens[0])
				f.call(t, 0, "GET", "/starter/me", "", 401)
				var a projects.AuditEvent
				mustAdmin(t, f.db.Where("action = ?", "session.logout").Take(&a).Error)
				if a.RequestID != w.Header().Get("X-Request-ID") || a.TraceID == "" {
					t.Fatal(a)
				}
			}
		})
	}
}

func TestGeneratedWorkorderSharesRequestAuditContext(t *testing.T) {
	f := attachmentSetup(t)
	global.GVA_CONFIG.Starter.Modules = []string{"workorders"}
	global.GVA_CONFIG.Starter.Operations = true
	global.GVA_CONFIG.Starter.ObserveTokenEnv = "STARTER_TEST_OBSERVER"
	t.Setenv("STARTER_TEST_OBSERVER", strings.Repeat("s", 40))
	f.engine = Routers()
	w := f.call(t, 0, "POST", "/starter/tenants/alpha/workorders", `{"title":"Correlation","status":"open","priority":1,"urgent":false}`, 200)
	var a projects.AuditEvent
	mustAdmin(t, f.db.Where("action = ?", "workorders.create").Take(&a).Error)
	if a.RequestID == "" || a.RequestID != w.Header().Get("X-Request-ID") || a.TraceID == "" || a.SpanID == "" {
		t.Fatal(a)
	}
}
