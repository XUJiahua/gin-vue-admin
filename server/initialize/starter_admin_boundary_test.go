package initialize

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/adminaccess"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacytools"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	pluginUtils "github.com/flipped-aurora/gin-vue-admin/server/plugin/plugin-tool/utils"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type adminFixture struct {
	db             *gorm.DB
	subject, token string
	config         config.Server
}

func newAdminFixture(t *testing.T, enabled bool) *adminFixture {
	t.Helper()
	oldCfg, oldDB, oldLog, oldCache, oldRoutes := global.GVA_CONFIG, global.GVA_DB, global.GVA_LOG, global.BlackCache, global.GVA_ROUTERS
	t.Cleanup(func() {
		global.GVA_CONFIG = oldCfg
		global.GVA_DB = oldDB
		global.GVA_LOG = oldLog
		global.BlackCache = oldCache
		global.GVA_ROUTERS = oldRoutes
	})
	gin.SetMode(gin.TestMode)
	db := testutil.Open(t)
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Hour))
	cfg := config.Server{Starter: config.Starter{Environment: "production", LegacyAdmin: enabled}, JWT: config.JWT{SigningKey: "admin-boundary-test-only-key-at-least-32-bytes", Issuer: "admin-boundary", ExpiresTime: "1h", BufferTime: "0s"}, System: config.System{DbType: "sqlite", DisableAutoMigrate: true}, Local: config.Local{StorePath: "uploads/file"}}
	global.GVA_CONFIG = cfg
	mustAdmin(t, migrate.Apply(context.Background(), db))
	mustAdmin(t, db.Exec("CREATE TABLE sys_users (id BIGINT PRIMARY KEY, uuid VARCHAR(36), enable INTEGER, authority_id BIGINT, deleted_at TIMESTAMP)").Error)
	mustAdmin(t, db.Exec("CREATE TABLE casbin_rule (id BIGINT PRIMARY KEY, ptype VARCHAR(10), v0 VARCHAR(100), v1 VARCHAR(200), v2 VARCHAR(10))").Error)
	uid := uuid.New()
	mustAdmin(t, db.Exec("INSERT INTO sys_users (id,uuid,enable,authority_id) VALUES (1,?,1,888)", uid.String()).Error)
	for i, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"} {
		mustAdmin(t, db.Exec("INSERT INTO casbin_rule (id,ptype,v0,v1,v2) VALUES (?,'p','888','/*',?)", i+1, method).Error)
	}
	claims := utils.NewJWT().CreateClaims(request.BaseClaims{UUID: uid, ID: 1, AuthorityId: 888})
	token, err := utils.NewJWT().CreateToken(claims)
	mustAdmin(t, err)
	return &adminFixture{db: db, subject: "gva:" + uid.String(), token: token, config: cfg}
}
func mustAdmin(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func adminCall(t *testing.T, engine http.Handler, method, path, token string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("x-token", token)
	}
	req.Header.Set("x-role", "admin")
	req.Header.Set("x-platform-admin", "true")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s want %d got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	return w
}

var legacyCanaries = []struct{ method, path string }{
	{"GET", "/api/freshCasbin"}, {"POST", "/sysError/createSysError"},
	{"GET", "/sysExportTemplate/exportExcelByToken?token=forged"}, {"GET", "/sysExportTemplate/exportTemplateByToken?token=forged"},
	{"GET", "/info/getInfoPublic"}, {"GET", "/info/getInfoDataSource"},
	{"POST", "/api/getApiList"}, {"POST", "/user/admin_register"}, {"POST", "/authority/createAuthority"},
	{"POST", "/fileUploadAndDownload/upload"}, {"GET", "/uploads/file/secret.txt"},
}

func TestStarterDefaultSurfaceOmitsLegacy(t *testing.T) {
	for _, prefix := range []string{"", "/api"} {
		t.Run("prefix"+prefix, func(t *testing.T) {
			f := newAdminFixture(t, false)
			global.GVA_CONFIG.System.RouterPrefix = prefix
			engine := Routers()
			engine.GET(prefix+"/future-plugin/public", func(c *gin.Context) { t.Error("unclassified handler ran"); c.Status(200) })
			for _, tc := range legacyCanaries {
				adminCall(t, engine, tc.method, prefix+tc.path, f.token, 404)
			}
			adminCall(t, engine, "GET", prefix+"/future-plugin/public", f.token, 404)
			for _, route := range engine.Routes() {
				if !strings.HasPrefix(route.Path, prefix+"/starter/") && route.Path != prefix+"/health" && route.Path != prefix+"/base/login" && route.Path != prefix+"/base/captcha" && route.Path != prefix+"/init/checkdb" && route.Path != prefix+"/future-plugin/public" {
					t.Fatalf("unexpected default route: %s %s", route.Method, route.Path)
				}
			}
			adminCall(t, engine, "GET", prefix+"/health", "", 200)
		})
	}
}
func TestStarterEveryLegacyRouteNeedsIndependentPlatformGrant(t *testing.T) {
	f := newAdminFixture(t, true)
	engine := Routers()
	// A real tenant-wide membership plus unrestricted legacy role policies is still insufficient.
	mustAdmin(t, f.db.Exec("INSERT INTO starter_memberships (tenant_id,subject,read_scope,write_scope) VALUES ('alpha',?,'tenant','tenant')", f.subject).Error)
	for _, tc := range legacyCanaries {
		if legacytools.Contains(strings.SplitN(tc.path, "?", 2)[0]) {
			adminCall(t, engine, tc.method, tc.path, f.token, 404)
			adminCall(t, engine, tc.method, tc.path, "", 404)
			continue
		}
		adminCall(t, engine, tc.method, tc.path, f.token, 403)
		adminCall(t, engine, tc.method, tc.path, "", 401)
	}
	tested := 0
	for _, route := range engine.Routes() {
		if strings.HasPrefix(route.Path, "/starter/") || route.Path == "/health" || strings.HasPrefix(route.Path, "/base/") || route.Path == "/init/checkdb" {
			continue
		}
		path := strings.ReplaceAll(route.Path, "/*filepath", "/secret.txt")
		path = strings.ReplaceAll(path, ":id", uuid.NewString())
		adminCall(t, engine, route.Method, path, f.token, 403)
		tested++
	}
	if tested < 80 {
		t.Fatalf("route audit unexpectedly small: %d", tested)
	}
	t.Logf("audited %d registered legacy routes", tested)
}
func TestStarterLivePlatformAccountRoleAndPolicy(t *testing.T) {
	f := newAdminFixture(t, true)
	engine := Routers()
	engine.GET("/future-safe-probe", func(c *gin.Context) { c.String(200, "authorized") })
	path := "/future-safe-probe"
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
	adminCall(t, engine, "GET", path, f.token, 200)
	req := httptest.NewRequest("GET", path, nil)
	req.AddCookie(&http.Cookie{Name: "x-token", Value: f.token})
	req.AddCookie(&http.Cookie{Name: "starter_session", Value: "forged"})
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("ambient cookie admitted: %d", w.Code)
	}
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, false))
	adminCall(t, engine, "GET", path, f.token, 403)
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
	adminCall(t, engine, "GET", path, f.token, 200)
	mustAdmin(t, f.db.Exec("UPDATE sys_users SET authority_id=999 WHERE id=1").Error)
	adminCall(t, engine, "GET", path, f.token, 403)
	mustAdmin(t, f.db.Exec("UPDATE sys_users SET authority_id=888 WHERE id=1").Error)
	mustAdmin(t, f.db.Exec("DELETE FROM casbin_rule WHERE v2='GET'").Error)
	adminCall(t, engine, "GET", path, f.token, 403)
	mustAdmin(t, f.db.Exec("INSERT INTO casbin_rule (id,ptype,v0,v1,v2) VALUES (100,'p','888','/*','GET')").Error)
	mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=2 WHERE id=1").Error)
	adminCall(t, engine, "GET", path, f.token, 401)
	mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=1, deleted_at=? WHERE id=1", time.Now()).Error)
	adminCall(t, engine, "GET", path, f.token, 401)
}
func TestStarterRoutersStartWithDatabaseWritesForbidden(t *testing.T) {
	f := newAdminFixture(t, true)
	// A missing legacy/plugin table must never be silently created at startup.
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
	if os.Getenv("STARTER_TEST_POSTGRES_DSN") != "" {
		mustAdmin(t, f.db.Exec("SET default_transaction_read_only=on").Error)
		defer func() { mustAdmin(t, f.db.Exec("SET default_transaction_read_only=off").Error) }()
	} else {
		mustAdmin(t, f.db.Exec("PRAGMA query_only=ON").Error)
		defer func() { mustAdmin(t, f.db.Exec("PRAGMA query_only=OFF").Error) }()
	}
	var attempts atomic.Int64
	reject := func(tx *gorm.DB) { attempts.Add(1); tx.AddError(errors.New("startup write attempted")) }
	mustAdmin(t, f.db.Callback().Create().Before("gorm:create").Register("starter-startup-write", reject))
	mustAdmin(t, f.db.Callback().Update().Before("gorm:update").Register("starter-startup-write", reject))
	mustAdmin(t, f.db.Callback().Delete().Before("gorm:delete").Register("starter-startup-write", reject))
	mustAdmin(t, f.db.Callback().Raw().Before("gorm:raw").Register("starter-startup-write", func(tx *gorm.DB) {
		sql := strings.ToUpper(strings.TrimSpace(tx.Statement.SQL.String()))
		if !strings.HasPrefix(sql, "SELECT ") && !strings.HasPrefix(sql, "PRAGMA ") && !strings.HasPrefix(sql, "SET ") {
			reject(tx)
		}
	}))
	t.Cleanup(func() {
		f.db.Callback().Create().Remove("starter-startup-write")
		f.db.Callback().Update().Remove("starter-startup-write")
		f.db.Callback().Delete().Remove("starter-startup-write")
		f.db.Callback().Raw().Remove("starter-startup-write")
	})
	global.GVA_CONFIG.Starter.Environment = "development"
	global.GVA_CONFIG.Starter.DevelopmentTools = true
	engine := Routers()
	engine.GET("/read-only-probe", func(c *gin.Context) { c.Status(200) })
	adminCall(t, engine, "GET", "/read-only-probe", f.token, 200)
	apis, menus, _ := pluginUtils.GetPluginData("auto")
	if len(apis) == 0 || len(menus) == 0 {
		t.Fatal("legacy tooling catalog lost while removing startup seed")
	}
	if attempts.Load() != 0 {
		t.Fatalf("startup/authorization attempted %d DB writes", attempts.Load())
	}
	for _, name := range []string{"sys_apis", "sys_base_menus", "infos", "sys_auto_code_histories"} {
		if f.db.Migrator().HasTable(name) {
			t.Errorf("startup created %s", name)
		}
	}
}
func TestStarterFilesAreRootedDownloads(t *testing.T) {
	f := newAdminFixture(t, true)
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.txt")
	mustAdmin(t, os.WriteFile(filepath.Join(root, "inside.html"), []byte("<script>secret</script>"), 0600))
	mustAdmin(t, os.WriteFile(outside, []byte("outside-secret"), 0600))
	mustAdmin(t, os.Symlink(outside, filepath.Join(root, "escape.txt")))
	global.GVA_CONFIG.Local.StorePath = root
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
	engine := Routers()
	w := adminCall(t, engine, "GET", root+"/inside.html", f.token, 200)
	if w.Header().Get("Content-Type") != "application/octet-stream" || w.Header().Get("Content-Disposition") != "attachment" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("active attachment served inline")
	}
	for _, suffix := range []string{"/", "/escape.txt", "/../outside.txt", "/%2e%2e/outside.txt"} {
		adminCall(t, engine, "GET", root+suffix, f.token, 404)
	}
	adminCall(t, engine, "GET", root+"/inside.html", "", 401)
	// Any missing authorization table fails closed without database details.
	mustAdmin(t, f.db.Exec("DROP TABLE starter_platform_admins").Error)
	w = adminCall(t, engine, "GET", root+"/inside.html", f.token, 503)
	if strings.Contains(w.Body.String(), "starter_platform_admins") {
		t.Fatal("database detail leaked")
	}
}

func TestStarterAdminControllersReceiveLiveRole(t *testing.T) {
	f := newAdminFixture(t, true)
	mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
	engine := Routers()
	// A legacy plugin may still install its own JWT/Casbin pair. It must not restore
	// a stale token role after the engine has applied the live authorization result.
	group := engine.Group("/legacy-probe")
	group.Use(middleware.JWTAuth(), middleware.CasbinHandler())
	group.GET("/role", func(c *gin.Context) {
		value, _ := c.Get("claims")
		claims := value.(*request.CustomClaims)
		c.JSON(200, gin.H{"authority": claims.AuthorityId})
	})
	mustAdmin(t, f.db.Exec("UPDATE sys_users SET authority_id=999 WHERE id=1").Error)
	mustAdmin(t, f.db.Exec("INSERT INTO casbin_rule (id,ptype,v0,v1,v2) VALUES (100,'p','999','/legacy-probe/role','GET')").Error)
	w := adminCall(t, engine, "GET", "/legacy-probe/role", f.token, 200)
	if strings.TrimSpace(w.Body.String()) != `{"authority":999}` {
		t.Fatalf("controller received stale authority: %s", w.Body.String())
	}
	// Duplicate legacy UUIDs must not choose an arbitrary platform role.
	mustAdmin(t, f.db.Exec("INSERT INTO sys_users (id,uuid,enable,authority_id) VALUES (2,?,1,888)", strings.TrimPrefix(f.subject, "gva:")).Error)
	adminCall(t, engine, "GET", "/legacy-probe/role", f.token, 403)
}
