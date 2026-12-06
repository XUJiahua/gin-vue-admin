package members

import (
	"context"
	authz "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestManagerProvisioningIsExplicitAndAtomic(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Install(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := testfixture.Bootstrap(ctx, db, authz.CoreCatalog(), "alpha", nil, nil); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	subject := "gva:" + id
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("missing account accepted")
	}
	if err := db.Exec("INSERT INTO sys_users (uuid,username,password,nick_name,enable,created_at,updated_at) VALUES (?,'tested-user','fixture','Fixture',2,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", id).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("disabled account accepted")
	}
	if err := db.Exec("UPDATE sys_users SET enable=1 WHERE username='tested-user'").Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("manager accepted non-member")
	}
	if err := authz.New(db, authz.CoreCatalog()).OperatorMember(ctx, "alpha", subject, "own", "none"); err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err != nil {
		t.Fatal(err)
	}
	var row Manager
	if err := db.Where("subject=?", subject).Take(&row).Error; err != nil || !row.Enabled || row.Version != 1 {
		t.Fatal("manager grant not persisted", err)
	}
	var count int64
	if err := db.Table("starter_access_bindings").Where("subject=?", subject).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("manager grant assigned business role", err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=? WHERE username='tested-user'", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, false); err != nil {
		t.Fatal("revocation blocked by deleted account", err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=NULL WHERE username='tested-user'").Error; err != nil {
		t.Fatal(err)
	}
	if err := testfixture.FailAuditWrites(db); err != nil {
		t.Fatal(err)
	}
	if err := SetManager(ctx, db, "alpha", subject, true); err == nil {
		t.Fatal("manager grant ignored audit failure")
	}
	if err := db.Where("subject=?", subject).Take(&row).Error; err != nil || row.Enabled || row.Version != 2 {
		t.Fatal("failed manager grant committed", err)
	}
}
