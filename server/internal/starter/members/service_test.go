package members

import (
 "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestManagerProvisioningIsExplicitAndAtomic(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE sys_users (id BIGINT PRIMARY KEY,uuid VARCHAR(36),enable INTEGER,deleted_at TIMESTAMP)").Error; err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	subject := "gva:" + id
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("missing account accepted")
	}
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable) VALUES (1,?,2)", id).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("disabled account accepted")
	}
	if err := db.Exec("UPDATE sys_users SET enable=1 WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err != nil {
		t.Fatal(err)
	}
	var row Manager
	if err := db.First(&row).Error; err != nil || !row.Enabled || row.Version != 1 {
		t.Fatal("manager grant not persisted", err)
	}
	var count int64
	if err := db.Table("starter_memberships").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("manager grant created data access", err)
	}
	if err := db.Table("starter_platform_admins").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("manager grant created platform access", err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=? WHERE id=1", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, false); err != nil {
		t.Fatal("revocation blocked by deleted account", err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=NULL WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	if err := testfixture.FailAuditWrites(db); err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("manager grant ignored audit failure")
	}
	if err := db.First(&row).Error; err != nil || row.Enabled || row.Version != 2 {
		t.Fatal("failed manager grant committed", err)
	}
}
