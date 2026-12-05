package legacyseed

import (
	"context"
	"encoding/json"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"gorm.io/gorm"
	"testing"
)

func fixture(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.Open(t)
	if err := migrate.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	// Legacy production config disables association-derived FK migration.
	db.Config.DisableForeignKeyConstraintWhenMigrating = true
	if err := db.AutoMigrate(&system.SysApi{}, &system.SysBaseMenu{}); err != nil {
		t.Fatal(err)
	}
	return db
}
func TestMetadataBackfillPreservesExistingAndReplays(t *testing.T) {
	db := fixture(t)
	ctx := context.Background()
	parent := system.SysBaseMenu{GVA_MODEL: global.GVA_MODEL{ID: 777}, Name: "plugin", Path: "plugin", Meta: system.Meta{Title: "Existing parent"}}
	root := system.SysBaseMenu{GVA_MODEL: global.GVA_MODEL{ID: 778}, Name: "AutoRoot", Path: "custom-root", Sort: 123, Meta: system.Meta{Title: "Customized root"}}
	for _, m := range []system.SysBaseMenu{parent, root} {
		if err := db.Omit("SysAuthoritys", "Parameters", "MenuBtn").Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}
	first := system.SysApi{Path: "/autoCode/getDB", Method: "GET", Description: "Customized", ApiGroup: "Custom"}
	if err := db.Create(&first).Error; err != nil {
		t.Fatal(err)
	}
	result, err := Apply(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if result.APIs != 56 || result.Menus != 14 || result.AlreadyApplied {
		t.Fatalf("backfill counts: %+v", result)
	}
	var child system.SysBaseMenu
	if err := db.Where("name = ?", "anInfo").First(&child).Error; err != nil || child.ParentId != 777 {
		t.Fatalf("resolved parent: %+v %v", child, err)
	}

	child = system.SysBaseMenu{}
	if err := db.Where("name = ?", "AutoCode").First(&child).Error; err != nil || child.ParentId != 778 {
		t.Fatalf("auto parent: %+v %v", child, err)
	}
	var existing system.SysApi
	if err := db.First(&existing, first.ID).Error; err != nil || existing.Description != "Customized" || existing.ApiGroup != "Custom" {
		t.Fatal("existing API overwritten")
	}
	var oldRoot system.SysBaseMenu
	if err := db.First(&oldRoot, 778).Error; err != nil || oldRoot.Path != "custom-root" || oldRoot.Sort != 123 {
		t.Fatal("existing menu overwritten")
	}
	result, err = Apply(ctx, db)
	if err != nil || !result.AlreadyApplied || result.APIs != 0 || result.Menus != 0 {
		t.Fatalf("replay: %+v %v", result, err)
	}
	var count int64
	if err = db.Table("sys_authority_menus").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("seed assigned menu roles", err)
	}
	if err = db.Table("starter_platform_admins").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("seed granted platform access", err)
	}
	if err = db.Model(&ledger{}).Where("version = ?", "installed-plugins/v1").Update("checksum", "tampered").Error; err != nil {
		t.Fatal(err)
	}
	if _, err = Apply(ctx, db); err == nil {
		t.Fatal("tampered seed ledger accepted")
	}
}
func TestMetadataFailureRollsBackAllChanges(t *testing.T) {
	for _, mode := range []string{"missing parent", "audit failure"} {
		t.Run(mode, func(t *testing.T) {
			db := fixture(t)
			if mode == "audit failure" {
				if err := db.Create(&system.SysBaseMenu{Name: "plugin", Path: "plugin"}).Error; err != nil {
					t.Fatal(err)
				}
				if err := db.Exec("DROP TABLE starter_audit_events").Error; err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Apply(context.Background(), db); err == nil {
				t.Fatal("invalid seed succeeded")
			}
			for _, table := range []string{"sys_apis", "starter_legacy_seeds"} {
				var count int64
				if err := db.Table(table).Count(&count).Error; err != nil || count != 0 {
					t.Fatalf("partial seed in %s: %d %v", table, count, err)
				}
			}
			var count int64
			if err := db.Model(&system.SysBaseMenu{}).Where("name = ?", "AutoRoot").Count(&count).Error; err != nil || count != 0 {
				t.Fatal("partial menu seed committed")
			}
		})
	}
}
func TestMetadataStrictContract(t *testing.T) {
	data, err := source.ReadFile("installed-plugins-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := decode(data)
	if err != nil {
		t.Fatal(err)
	}
	p.Menus[0].ParentName = "missing"
	bad, _ := json.Marshal(p)
	if _, err := decode(bad); err == nil {
		t.Fatal("forward/missing menu reference accepted")
	}
	p.Menus[0].ParentName = ""
	p.APIs[0].Path = "/user/admin_register"
	bad, _ = json.Marshal(p)
	if _, err := decode(bad); err == nil {
		t.Fatal("non-plugin API accepted")
	}
}
