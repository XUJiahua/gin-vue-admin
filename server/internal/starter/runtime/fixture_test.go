package runtime

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Suite-local test state replaces legacy process globals. Tests do not run in parallel.
var suiteConfig config.Server
var suiteDB *gorm.DB

type adminFixture struct {
	db             *gorm.DB
	subject, token string
	config         config.Server
}

func mustAdmin(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func newAdminFixture(t *testing.T, enabled bool) *adminFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	oldCfg, oldDB := suiteConfig, suiteDB
	t.Cleanup(func() { suiteConfig, suiteDB = oldCfg, oldDB })
	db := testutil.Open(t)
	suiteDB = db
	suiteConfig = config.Server{Starter: config.Starter{Environment: "production", LegacyAdmin: enabled}, JWT: config.JWT{SigningKey: "fixture-key-at-least-32-bytes-long", Issuer: "fixture"}, System: config.System{DbType: "sqlite", DisableAutoMigrate: true}}
	mustAdmin(t, migrate.Install(context.Background(), db))

	uid := uuid.New()
	mustAdmin(t, insertFixtureUser(db, 1, uid.String(), 1))
	token, err := issueToken(db, 1, uid)
	mustAdmin(t, err)
	return &adminFixture{db: db, subject: "gva:" + uid.String(), token: token, config: suiteConfig}
}
func Routers() *gin.Engine {
	engine, err := New(suiteDB, suiteConfig, zap.NewNop())
	if err != nil {
		panic(err)
	}
	return engine
}
func issueToken(db *gorm.DB, id uint, uid uuid.UUID) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, localauth.Claims{UUID: uid, ID: id, AuthorityId: 888, RegisteredClaims: jwt.RegisteredClaims{Issuer: suiteConfig.JWT.Issuer, Audience: jwt.ClaimStrings{"GVA"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).SignedString([]byte(suiteConfig.JWT.SigningKey))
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
func platformFixtureGrant(ctx context.Context, db *gorm.DB, subject string, enabled bool) error {
	var n access.Space
	if err := db.Where("id=?", "platform").Take(&n).Error; err != nil {
		if !enabled {
			return err
		}
		seed, e := testfixture.Bootstrap(ctx, db, modules.Catalog(), "", nil, nil)
		if e != nil {
			return e
		}
		return testfixture.BindRole(ctx, db, modules.Catalog(), "", subject, seed.AdminRole, enabled)
	}
	var role access.Role
	if err := db.Where("namespace=? AND administrative=TRUE AND deleted=FALSE", "platform").Order("id").Take(&role).Error; err != nil {
		return err
	}
	return testfixture.BindRole(ctx, db, modules.Catalog(), "", subject, role.ID, enabled)
}
func insertFixtureUser(db *gorm.DB, id uint, uid string, enable int) error {
	now := time.Now().UTC()
	if err := db.Table("sys_users").Create(map[string]any{"id": id, "uuid": uid, "username": "fixture." + uid, "password": "not-a-login-credential", "nick_name": "Fixture", "enable": enable, "created_at": now, "updated_at": now}).Error; err != nil {
		return err
	}
	if db.Dialector.Name() == "postgres" {
		return db.Exec("SELECT setval(pg_get_serial_sequence('sys_users','id'),(SELECT MAX(id) FROM sys_users),true)").Error
	}
	return nil
}

// Deliberately corrupt a disposable schema to retain the independent ambiguous
// live-account assertion despite the current catalog normally forbidding duplicates.
func allowDuplicateFixtureAccounts(t *testing.T, db *gorm.DB) {
	t.Helper()
	mustAdmin(t, db.Exec("ALTER TABLE sys_users RENAME TO fixture_unique_users").Error)
	mustAdmin(t, db.Exec("CREATE TABLE sys_users AS SELECT * FROM fixture_unique_users").Error)
}

func passwordHash(raw string) string {
	v, _ := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	return string(v)
}

type fixtureUser struct {
	ID          uint `gorm:"primaryKey"`
	UUID        uuid.UUID
	Username    string `json:"userName"`
	Password    string
	NickName    string
	Enable      int
	AuthorityId uint
	Authorities []string `gorm:"-"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (fixtureUser) TableName() string { return "sys_users" }
