package main

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"path/filepath"
	"testing"
)

func TestSeedNeedsAcknowledgementAndLiveAccount(t *testing.T) {
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Install(ctx, db); err != nil {
		t.Fatal(err)
	}
	uid := uuid.NewString()
	m := projects.Membership{TenantID: "alpha", Subject: "gva:" + uid, ReadScope: "own", WriteScope: "own"}
	plan := filepath.FromSlash("../../../contracts/seeds/workorders.json")
	if err := seed(ctx, db, plan, false, m); err == nil {
		t.Fatal("seed missing acknowledgement accepted")
	}
	if err := seed(ctx, db, plan, true, m); err == nil {
		t.Fatal("missing account accepted")
	}
	if err := db.Exec("INSERT INTO sys_users (id,uuid,enable,username,password,nick_name,created_at,updated_at) VALUES (1,?,2,'fixture','fixture','Fixture',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", uid).Error; err != nil {
		t.Fatal(err)
	}
	if err := seed(ctx, db, plan, true, m); err == nil {
		t.Fatal("disabled account accepted")
	}
	if err := db.Exec("UPDATE sys_users SET enable=1 WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := testfixture.Bootstrap(ctx, db, access.CoreCatalog(), "alpha", nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := seed(ctx, db, plan, true, m); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&projects.Membership{}).Where("tenant_id = ? AND subject = ?", "alpha", m.Subject).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("explicit grant missing: %d %v", count, err)
	}
}
