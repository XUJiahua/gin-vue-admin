package runtime

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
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
	mustAdmin(t, migrate.Apply(context.Background(), db))
	for _, q := range []string{"CREATE TABLE sys_users (id BIGINT PRIMARY KEY,uuid VARCHAR(36),enable INTEGER,authority_id BIGINT,deleted_at TIMESTAMP)", "CREATE TABLE casbin_rule (id BIGINT PRIMARY KEY,ptype VARCHAR(10),v0 VARCHAR(100),v1 VARCHAR(200),v2 VARCHAR(10))", "CREATE TABLE jwt_blacklists (id INTEGER PRIMARY KEY,jwt TEXT,created_at TIMESTAMP,updated_at TIMESTAMP,deleted_at TIMESTAMP)"} {
		if db.Dialector.Name() == "postgres" && strings.HasPrefix(q, "CREATE TABLE jwt_blacklists") {
			q = strings.Replace(q, "id INTEGER PRIMARY KEY", "id BIGSERIAL PRIMARY KEY", 1)
		}
		mustAdmin(t, db.Exec(q).Error)
	}
	uid := uuid.New()
	mustAdmin(t, db.Exec("INSERT INTO sys_users(id,uuid,enable,authority_id) VALUES(1,?,1,888)", uid.String()).Error)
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
	return db.WithContext(ctx).Exec("INSERT INTO starter_platform_admins(subject,enabled,version,created_at,updated_at) VALUES(?,?,1,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", subject, enabled).Error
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
}

func (fixtureUser) TableName() string { return "sys_users" }
