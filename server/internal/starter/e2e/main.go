//go:build starter_e2e

// A disposable loopback-only browser test fixture. Excluded from production builds.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/router"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	root, err := os.MkdirTemp("", "starter-browser-")
	must(err)
	defer os.RemoveAll(root)
	db, err := gorm.Open(sqlite.Open(filepath.Join(root, "fixture.sqlite")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	must(err)
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	global.GVA_CONFIG.JWT = config.JWT{SigningKey: "browser-fixture-test-only-key-32-bytes", Issuer: "fixture", ExpiresTime: "1h", BufferTime: "0s"}
	global.GVA_CONFIG.Captcha = config.Captcha{OpenCaptcha: 99999, OpenCaptchaTimeOut: 60, KeyLong: 6, ImgWidth: 240, ImgHeight: 80}
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Hour))
	must(db.AutoMigrate(&system.SysUser{}, &system.SysBaseMenu{}, &system.SysLoginLog{}))
	must(migrate.Apply(context.Background(), db))
	service := projects.New(db)
	orders := workorders.New(db)
	var aliceUUID string
	for _, name := range []string{"alice", "bob", "reader"} {
		user := system.SysUser{UUID: uuid.New(), Username: name, Password: utils.BcryptHash("starter-e2e-password"), Enable: 1}
		must(db.Create(&user).Error)
		p := identity.GVA(user.UUID.String())
		read, write := "own", "own"
		if name == "reader" {
			read = "tenant"
			write = "none"
		}
		must(projects.Grant(context.Background(), db, projects.Membership{TenantID: "alpha", Subject: p.Subject, ReadScope: read, WriteScope: write}))
		ctx := identity.WithPrincipal(context.Background(), p)
		if name == "bob" {
			_, err = service.Create(ctx, "alpha", "Bob private")
			must(err)
			title, status, priority, urgent := "Bob private order", "open", int64(2), false
			_, err = orders.Create(ctx, "alpha", workorders.Input{Title: &title, Status: &status, Priority: &priority, Urgent: &urgent})
			must(err)
		}
		if name == "alice" {
			aliceUUID = user.UUID.String()
			must(db.Model(&user).Update("email", "alice@example.com").Error)
			must(projects.Grant(ctx, db, projects.Membership{TenantID: "beta", Subject: p.Subject, ReadScope: "own", WriteScope: "own"}))
			title, status, priority, urgent := "Beta private order", "open", int64(2), false
			_, err = orders.Create(ctx, "beta", workorders.Input{Title: &title, Status: &status, Priority: &priority, Urgent: &urgent})
			must(err)
			_, err = service.Create(ctx, "beta", "Beta confidential")
			must(err)
		}
	}
	opts := externalauth.Options{DB: db, PublicBaseURL: "http://127.0.0.1:18080/api", EncryptionKey: []byte("0123456789abcdef0123456789abcdef")}
	if issuer := os.Getenv("STARTER_E2E_KEYCLOAK_ISSUER"); issuer != "" {
		opts.Providers = []externalauth.ProviderConfig{{ID: "keycloak", Label: "Keycloak", Issuer: issuer, ClientID: "starter-web", ClientSecret: "starter-e2e-client-secret"}}
		must(externalauth.Bind(context.Background(), db, issuer, "00000000-0000-0000-0000-000000000001", "gva:"+aliceUUID, false))
	}
	auth, err := externalauth.New(context.Background(), opts)
	must(err)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	router.RouterGroupApp.System.InitBaseRouter(engine.Group(""))
	router.RouterGroupApp.System.InitInitRouter(engine.Group(""))
	auth.Register(engine.Group("/starter/auth"))
	group := engine.Group("/starter")
	group.Use(middleware.StarterAuthentication(auth)...)
	projects.Register(group, service)
	workorders.Register(group, orders)
	engine.GET("/health", func(c *gin.Context) { c.String(200, "ok") })
	log.Fatal(http.ListenAndServe("127.0.0.1:18888", engine))
}
