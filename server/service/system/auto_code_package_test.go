package system

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	model "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func generatorFixture(t *testing.T) string {
	t.Helper()
	oldConfig, oldDB := global.GVA_CONFIG, global.GVA_DB
	t.Cleanup(func() { global.GVA_CONFIG = oldConfig; global.GVA_DB = oldDB })
	root := t.TempDir()
	source, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"resource", "api", "router", "service", "plugin"} {
		if err := os.CopyFS(filepath.Join(root, "server", dir), os.DirFS(filepath.Join(source, dir))); err != nil {
			t.Fatal(err)
		}
	}
	global.GVA_CONFIG.AutoCode = config.Autocode{Root: root, Server: "server", Web: "web/src", Module: "github.com/flipped-aurora/gin-vue-admin/server"}
	db, err := gorm.Open(sqlite.Open(filepath.Join(root, "fixture.sqlite")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	conn, _ := db.DB()
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.AutoMigrate(&model.SysAutoCodePackage{}); err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	return root
}

func TestAutoCodePackageCreatesIsolatedSources(t *testing.T) {
	for _, template := range []string{"package", "plugin"} {
		t.Run(template, func(t *testing.T) {
			root := generatorFixture(t)
			info := &request.SysAutoCodePackageCreate{Template: template, PackageName: "fixture"}
			if err := AutoCodePackage.Create(context.Background(), info); err != nil {
				t.Fatal(err)
			}
			if err := AutoCodePackage.Create(context.Background(), info); err == nil {
				t.Fatal("duplicate package accepted")
			}
			target := filepath.Join(root, "server/service/fixture/enter.go")
			if template == "plugin" {
				target = filepath.Join(root, "server/plugin/fixture/plugin.go")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), target, nil, parser.AllErrors); err != nil {
				t.Fatal(err)
			}
		})
	}
}
