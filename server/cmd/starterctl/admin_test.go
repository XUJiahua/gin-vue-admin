package main

import (
	starterdb "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/dbopen"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"path/filepath"
	"testing"
)

func TestAdminCommandsAgainstDisposableDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "operator.sqlite")
	t.Setenv("STARTER_DATABASE_DSN", path)
	old := os.Args
	t.Cleanup(func() { os.Args = old })
	invoke := func(command string, args ...string) error {
		os.Args = append([]string{"starterctl", command, "-driver", "sqlite"}, args...)
		return run()
	}
	if err := invoke("migrate"); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(starterdb.SQLite(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.Exec("CREATE TABLE sys_users (id INTEGER PRIMARY KEY, uuid TEXT, enable INTEGER, deleted_at TIMESTAMP)").Error; err != nil {
		t.Fatal(err)
	}
	uid := uuid.NewString()
	subject := "gva:" + uid
	if err := invoke("admin-grant", "-subject", subject); err == nil {
		t.Fatal("CLI granted missing account")
	}
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable) VALUES (1,?,1)", uid).Error; err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"admin-grant", "admin-revoke", "legacy-plugins"} {
		if invoke(command) == nil {
			t.Fatal("retired command accepted", command)
		}
	}
	if err := invoke("member-manager-grant", "-tenant", "alpha", "-subject", subject); err != nil {
		t.Fatal(err)
	}
	var manager members.Manager
	if err := db.Where("tenant_id = ? AND subject = ?", "alpha", subject).First(&manager).Error; err != nil || !manager.Enabled {
		t.Fatal("CLI manager grant failed", err)
	}
	if err := invoke("member-manager-revoke", "-tenant", "alpha", "-subject", subject); err != nil {
		t.Fatal(err)
	}
	if err := db.Where("tenant_id = ? AND subject = ?", "alpha", subject).First(&manager).Error; err != nil || manager.Enabled || manager.Version != 2 {
		t.Fatal("CLI manager revoke failed", err)
	}

	if err := invoke("legacy-plugins"); err == nil {
		t.Fatal("CLI seed accepted without acknowledgement")
	}
}
