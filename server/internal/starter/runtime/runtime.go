// Package runtime composes the independent Starter HTTP application.
package runtime

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/routecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtimehttp"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/webui"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"io"
	"net/http"
	"os"
)

type Runtime struct {
	DB     *gorm.DB
	Config config.Server
	Log    *zap.Logger
	Local  *localauth.Service
}

func New(db *gorm.DB, cfg config.Server, log *zap.Logger) (*gin.Engine, error) {
	if cfg.Starter.LegacySchemaCheck && !migrate.IsV2(db) {
		if err := legacyschema.Check(context.Background(), db); err != nil {
			return nil, err
		}
	}
	if err := migrate.Check(context.Background(), db); err != nil {
		return nil, err
	}
	r := &Runtime{DB: db, Config: cfg, Log: log, Local: localauth.New(db, cfg.JWT.SigningKey, cfg.JWT.Issuer)}
	r.Local.ReadCookies = !cfg.Starter.HeaderOnly
	engine := gin.New()
	engine.NoRoute(func(c *gin.Context) { c.AbortWithStatus(404) })
	if err := engine.SetTrustedProxies(cfg.Starter.TrustedProxies); err != nil {
		return nil, err
	}
	engine.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) { c.AbortWithStatusJSON(500, gin.H{"code": 500, "msg": "request failed"}) }))
	var observer *runtimehttp.Observer
	if cfg.Starter.Operations {
		var err error
		observer, err = runtimehttp.New(os.Getenv(cfg.Starter.ObserveTokenEnv), log)
		if err != nil {
			return nil, err
		}
		engine.Use(observer.Middleware())
	}
	routes, err := modules.Routes(db, cfg.Starter.Modules)
	if err != nil {
		return nil, err
	}
	public := engine.Group(cfg.System.RouterPrefix)
	public.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, "ok") })
	cp := cfg.Captcha
	r.Local.Register(public.Group("/base"), localauth.CaptchaConfig{Threshold: cp.OpenCaptcha, TTLSeconds: cp.OpenCaptchaTimeOut, Length: cp.KeyLong, Width: cp.ImgWidth, Height: cp.ImgHeight})
	r.registerStarter(engine, routes)
	if err := routecontract.CheckRegistered(engine, cfg.System.RouterPrefix+"/starter", routes); err != nil {
		return nil, err
	}
	if observer != nil {
		observer.Register(engine, r.starterReady)
	}
	if cfg.Starter.WebUI {
		static, err := webui.Routes()
		if err != nil {
			return nil, err
		}
		webui.Register(engine, static)
	}
	return engine, nil
}
