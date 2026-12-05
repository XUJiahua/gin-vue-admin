package adminaccess

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestOfflineAdminGrantAndRollback(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE sys_users (id BIGINT PRIMARY KEY, uuid VARCHAR(36), enable INTEGER, deleted_at TIMESTAMP)").Error; err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	subject := "gva:" + id
	if err := Set(ctx, db, subject, true); err == nil {
		t.Fatal("missing local account accepted")
	}
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable) VALUES (1,?,2)", id).Error; err != nil {
		t.Fatal(err)
	}
	if err := Set(ctx, db, subject, true); err == nil {
		t.Fatal("disabled local account accepted")
	}
	if err := db.Exec("UPDATE sys_users SET enable=1 WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	if err := Set(ctx, db, subject, true); err != nil {
		t.Fatal(err)
	}
	var row Admin
	if err := db.First(&row).Error; err != nil || !row.Enabled || row.Version != 1 {
		t.Fatalf("grant: %+v %v", row, err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=? WHERE id=1", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	if err := Set(ctx, db, subject, false); err != nil {
		t.Fatal("revoke must survive account deletion", err)
	}
	if err := db.First(&row).Error; err != nil || row.Enabled || row.Version != 2 {
		t.Fatalf("revoke: %+v %v", row, err)
	}
	if err := db.Exec("DROP TABLE starter_audit_events").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE sys_users SET deleted_at=NULL WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	if err := Set(ctx, db, subject, true); err == nil {
		t.Fatal("audit failure accepted")
	}
	if err := db.First(&row).Error; err != nil || row.Enabled || row.Version != 2 {
		t.Fatal("audit failure committed grant")
	}
	for _, bad := range []string{"", "gva:bad", "oidc:" + id, "gva:" + uuid.Nil.String()} {
		if err := Set(ctx, db, bad, true); err == nil {
			t.Fatalf("bad subject accepted: %q", bad)
		}
	}
}
