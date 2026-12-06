// starterdev serves a local disposable database. Schema and accounts are offline operations.
package main

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	starterdb "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/dbopen"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtime"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http"
	"os"
)

func openDatabase(dsn string) (*gorm.DB, error) {
	return gorm.Open(starterdb.SQLite(dsn), &gorm.Config{Logger: logger.Discard})
}

func run() error {
	dsn := os.Getenv("STARTER_DATABASE_DSN")
	if dsn == "" {
		return fmt.Errorf("STARTER_DATABASE_DSN must select a disposable local SQLite database")
	}
	key := os.Getenv("STARTER_JWT_KEY")
	if len(key) < 32 {
		return fmt.Errorf("STARTER_JWT_KEY requires at least 32 bytes")
	}
	db, err := openDatabase(dsn)
	if err != nil {
		return fmt.Errorf("database unavailable")
	}
	if err = migrate.Check(context.Background(), db); err != nil {
		return err
	}
	cfg := config.Server{System: config.System{DbType: "sqlite", DisableAutoMigrate: true}, JWT: config.JWT{SigningKey: key, Issuer: "starterdev"}, Captcha: config.Captcha{KeyLong: 6, ImgWidth: 240, ImgHeight: 80, OpenCaptcha: 5, OpenCaptchaTimeOut: 900}, Starter: config.Starter{Environment: "development", Projects: true, HeaderOnly: true, Customers: true, Attachments: true, MemberManagement: true, Modules: []string{"workorders"}}}
	if err = cfg.ValidateStarter(); err != nil {
		return err
	}
	engine, err := runtime.New(db, cfg, zap.NewNop())
	if err != nil {
		return err
	}
	return http.ListenAndServe("127.0.0.1:8888", engine)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
