package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	starterdb "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/dbopen"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"path/filepath"
	"testing"
)

func TestAccessCommandsExplicitBootstrapAndAllOfflineWriters(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "operator.sqlite")
	t.Setenv("STARTER_DATABASE_DSN", path)
	oldArgs, oldOut := os.Args, os.Stdout
	t.Cleanup(func() { os.Args = oldArgs; os.Stdout = oldOut })
	out, err := os.Create(filepath.Join(root, "reports.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	os.Stdout = out
	invoke := func(cmd string, args ...string) error {
		os.Args = append([]string{"starterctl", cmd, "-driver", "sqlite"}, args...)
		return run()
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(invoke("install"))
	db, err := gorm.Open(starterdb.SQLite(path), &gorm.Config{Logger: logger.Discard})
	must(err)
	pool, err := db.DB()
	must(err)
	defer pool.Close()
	admin, target := "gva:"+uuid.NewString(), "gva:"+uuid.NewString()
	must(testfixture.Account(ctx, db, admin))
	must(testfixture.Account(ctx, db, target))
	roleID := uuid.NewString()
	keys := map[string]string{}
	delegation := map[string]string{}
	for _, m := range modules.Catalog().Modules {
		for _, p := range m.Permissions {
			if p.Mode == "manage" {
				if p.Key != "access.platform.roles.read" && p.Key != "access.platform.roles.write" && p.Key != "access.platform.bindings.read" && p.Key != "access.platform.bindings.write" {
					keys[p.Key] = "tenant"
				}
			} else {
				delegation[p.Key] = p.Ranges[len(p.Ranges)-1]
			}
		}
	}
	plan := access.Plan{Format: "starter-access-plan/v1", Tenant: "alpha", Bootstrap: true, Members: []access.MemberInput{{Subject: admin, Enabled: true, ReadScope: "none", WriteScope: "none"}}, Roles: []access.RoleInput{{ID: roleID, Name: "Explicit administrator", Administrative: true, Enabled: true, Permissions: keys}}, Profiles: []access.ProfileInput{{RoleID: roleID, Grants: delegation, AdministrativeRoles: []string{roleID}, CanEditRoles: true, CanBindRoles: true, MembershipRead: "tenant", MembershipWrite: "tenant"}}, Bindings: []access.BindingInput{{Subject: admin, SetHash: fmt.Sprintf("%x", sha256.Sum256([]byte("[]"))), Items: []access.BindingItem{{RoleID: roleID, Enabled: true}}}}, Managers: []access.ManagerInput{{Subject: admin, Enabled: true}}}
	raw, err := json.Marshal(plan)
	must(err)
	planPath := filepath.Join(root, "access.json")
	must(os.WriteFile(planPath, raw, 0600))
	must(invoke("access-check", "-plan", planPath))
	var count int64
	must(db.Table("starter_access_namespaces").Count(&count).Error)
	if count != 0 {
		t.Fatal("check committed bootstrap")
	}
	if invoke("access-apply", "-plan", planPath) == nil {
		t.Fatal("unreviewed bootstrap accepted")
	}
	if invoke("access-apply", "-plan", planPath, "-plan-sha256", fmt.Sprintf("%064d", 0)) == nil {
		t.Fatal("wrong plan hash accepted")
	}
	must(invoke("access-apply", "-plan", planPath, "-plan-sha256", fmt.Sprintf("%x", sha256.Sum256(raw))))
	if invoke("access-apply", "-plan", planPath, "-plan-sha256", fmt.Sprintf("%x", sha256.Sum256(raw))) == nil {
		t.Fatal("stale/bootstrap replay accepted")
	}
	must(invoke("grant", "-tenant", "alpha", "-subject", target, "-read", "own", "-write", "none"))
	must(db.Table("starter_access_bindings").Where("subject=?", target).Count(&count).Error)
	if count != 0 {
		t.Fatal("membership command assigned role")
	}
	must(invoke("member-manager-grant", "-tenant", "alpha", "-subject", target))
	must(invoke("member-manager-revoke", "-tenant", "alpha", "-subject", target))
	// A stored Manager flag alone is not a qualified replacement administrator.
	var before int64
	must(db.Table("starter_audit_events").Count(&before).Error)
	for _, cmd := range []string{"member-manager-revoke", "grant"} {
		args := []string{"-tenant", "alpha", "-subject", admin}
		if cmd == "grant" {
			args = append(args, "-read", "none", "-write", "none")
		}
		if invoke(cmd, args...) == nil {
			t.Fatal("offline writer removed last qualified administrator", cmd)
		}
	}
	must(db.Table("starter_audit_events").Count(&count).Error)
	if count != before {
		t.Fatal("refused CLI write committed audit")
	}
	must(testfixture.FailAuditWrites(db))
	var ns access.Space
	must(db.Where("id=?", "tenant:alpha").Take(&ns).Error)
	if err := access.New(db, modules.Catalog()).OperatorMember(ctx, "alpha", target, "tenant", "tenant"); err == nil {
		t.Fatal("CLI write core ignored audit storage error")
	}
	var after access.Space
	must(db.Where("id=?", "tenant:alpha").Take(&after).Error)
	if after.Revision != ns.Revision {
		t.Fatal("failed offline mutation committed revision")
	}
}
