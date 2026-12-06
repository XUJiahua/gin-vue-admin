package access

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fixture struct {
	db                      *gorm.DB
	s                       *Service
	admin, other            string
	ctx                     context.Context
	adminRole, businessRole string
	catalog                 Catalog
}

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func account(t *testing.T, db *gorm.DB) string {
	t.Helper()
	id := uuid.NewString()
	now := time.Now().UTC()
	must(t, db.Table("sys_users").Create(map[string]any{"uuid": id, "username": id, "password": "not-a-login-fixture", "nick_name": "fixture", "enable": 1, "created_at": now, "updated_at": now}).Error)
	return "gva:" + id
}
func setup(t *testing.T) *fixture {
	t.Helper()
	db := testutil.Open(t)
	must(t, migrate.Install(context.Background(), db))
	catalog := CoreCatalog()
	catalog.Modules = append(catalog.Modules, CRUDSpec("workorders"))
	must(t, catalog.Validate())
	f := &fixture{db: db, catalog: catalog}
	f.s = New(db, catalog)
	f.admin = account(t, db)
	f.other = account(t, db)
	f.ctx = identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.admin})
	f.adminRole = uuid.NewString()
	f.businessRole = uuid.NewString()
	perms := map[string]string{}
	grants := map[string]string{}
	for _, m := range catalog.Modules {
		for _, p := range m.Permissions {
			if len(p.Key) > 14 && p.Key[:14] == "access.tenant." {
				perms[p.Key] = "tenant"
			} else if p.Key == "members.read" || p.Key == "members.manage" {
				perms[p.Key] = "tenant"
				grants[p.Key] = "tenant"
			} else if p.Mode != "manage" {
				grants[p.Key] = p.Ranges[len(p.Ranges)-1]
			}
		}
	}
	plan := Plan{Format: "starter-access-plan/v1", Tenant: "alpha", Bootstrap: true, Members: []MemberInput{{Subject: f.admin, Enabled: true, ReadScope: "none", WriteScope: "none"}, {Subject: f.other, Enabled: true, ReadScope: "tenant", WriteScope: "tenant"}}, Roles: []RoleInput{{ID: f.adminRole, Name: "Authorization administrators", Administrative: true, Enabled: true, Permissions: perms}, {ID: f.businessRole, Name: "Projects", Enabled: true, Permissions: map[string]string{"projects.read": "tenant", "projects.create": "own", "projects.update": "own", "projects.delete": "own"}}}, Profiles: []ProfileInput{{RoleID: f.adminRole, Grants: grants, AdministrativeRoles: []string{f.adminRole}, CanEditRoles: true, CanBindRoles: true, MembershipRead: "tenant", MembershipWrite: "tenant"}}, Bindings: []BindingInput{{Subject: f.admin, SetHash: bindingHash([]Binding{}), Items: []BindingItem{{RoleID: f.adminRole, Enabled: true}}}, {Subject: f.other, SetHash: bindingHash([]Binding{}), Items: []BindingItem{{RoleID: f.businessRole, Enabled: true}}}}, Managers: []ManagerInput{{f.admin, true}}}
	raw, _ := json.Marshal(plan)
	report, err := f.s.RunPlan(context.Background(), raw, "", false)
	must(t, err)
	if report.Applied {
		t.Fatal("check applied")
	}
	var count int64
	must(t, db.Model(&Space{}).Count(&count).Error)
	if count != 0 {
		t.Fatal("preview changed DB")
	}
	_, err = f.s.RunPlan(context.Background(), raw, fmt.Sprintf("%x", sha256.Sum256(raw)), true)
	must(t, err)
	return f
}
func TestBootstrapAndPerKeyBounds(t *testing.T) {
	f := setup(t)
	ctx := identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.other})
	g := NewGuard(f.db, CRUDSpec("projects"))
	d, err := g.AuthorizeAll(ctx, "alpha", []string{"projects.read", "projects.update"})
	must(t, err)
	if d.Range() != "own" {
		t.Fatal("action cross product", d.Range())
	}
	_, err = g.AuthorizeAll(f.ctx, "alpha", []string{"projects.read"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatal("administrative role granted business access", err)
	}
	_, err = g.AuthorizeAll(ctx, "foreign", []string{"projects.read"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatal("foreign tenant authorized", err)
	}
	must(t, f.db.Table("sys_users").Where("uuid=?", f.other[4:]).Update("enable", 2).Error)
	_, err = g.AuthorizeAll(ctx, "alpha", []string{"projects.read"})
	if !errors.Is(err, identity.ErrUnauthenticated) {
		t.Fatal("live account not enforced", err)
	}
}
func TestMemberCreateReenableAndDormantRole(t *testing.T) {
	f := setup(t)
	newcomer := account(t, f.db)
	n, err := f.s.space(f.db, "alpha", false)
	must(t, err)
	in := Mutation{Kind: "member", ExpectedRevision: n.Revision, Member: &MemberInput{Subject: newcomer, Enabled: true, ReadScope: "own", WriteScope: "own"}}
	_, err = f.s.Mutate(f.ctx, "alpha", in, false)
	must(t, err)
	m, err := f.s.member(f.db, "alpha", newcomer)
	must(t, err)
	if !m.Enabled {
		t.Fatal("first membership blocked")
	}
	// Revoke a real role holder, then re-enable without rewriting its old binding.
	must(t, f.s.OperatorMember(context.Background(), "alpha", f.other, "none", "none"))
	m, err = f.s.member(f.db, "alpha", f.other)
	must(t, err)
	n, err = f.s.space(f.db, "alpha", false)
	must(t, err)
	in = Mutation{Kind: "member", ExpectedRevision: n.Revision, Member: &MemberInput{Subject: f.other, Enabled: true, ReadScope: "tenant", WriteScope: "tenant", Version: m.Version}}
	_, err = f.s.Mutate(f.ctx, "alpha", in, false)
	must(t, err)
	ctx := identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.other})
	_, err = NewGuard(f.db, CRUDSpec("projects")).AuthorizeAll(ctx, "alpha", []string{"projects.read"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatal("old generation revived", err)
	}
	role, err := f.s.role(f.db, Namespace("alpha"), f.businessRole)
	must(t, err)
	n, err = f.s.space(f.db, "alpha", false)
	must(t, err)
	change := Mutation{Kind: "role", ExpectedRevision: n.Revision, Role: &RoleInput{ID: role.ID, Name: "Updated name", Enabled: true, Version: role.Version, Permissions: role.Permissions}}
	preview, err := f.s.Mutate(f.ctx, "alpha", change, true)
	must(t, err)
	if len(preview.Holders) != 1 {
		t.Fatal("dormant holder missing")
	}
	change.PreviewHash = preview.PreviewHash
	_, err = f.s.Mutate(f.ctx, "alpha", change, false)
	must(t, err)
	_, err = NewGuard(f.db, CRUDSpec("projects")).AuthorizeAll(ctx, "alpha", []string{"projects.read"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatal("role edit revived holder", err)
	}
}
func TestLastAdminAndAuditRollback(t *testing.T) {
	f := setup(t)
	if err := f.s.OperatorManager(context.Background(), "alpha", f.admin, false); !errors.Is(err, ErrConflict) {
		t.Fatal("last manager revoked", err)
	}
	must(t, f.db.Callback().Create().Before("gorm:create").Register("access:audit-failure", func(tx *gorm.DB) {
		if tx.Statement.Table == "starter_access_change_details" {
			tx.AddError(errors.New("audit unavailable"))
		}
	}))
	defer f.db.Callback().Create().Remove("access:audit-failure")
	n, err := f.s.space(f.db, "alpha", false)
	must(t, err)
	subject := account(t, f.db)
	_, err = f.s.Mutate(f.ctx, "alpha", Mutation{Kind: "member", ExpectedRevision: n.Revision, Member: &MemberInput{Subject: subject, Enabled: true, ReadScope: "own", WriteScope: "own"}}, false)
	if err == nil {
		t.Fatal("audit failure accepted")
	}
	_, err = f.s.member(f.db, "alpha", subject)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("membership survived rollback", err)
	}
	after, err := f.s.space(f.db, "alpha", false)
	must(t, err)
	if after.Revision != n.Revision {
		t.Fatal("failed write changed revision")
	}
}

func TestCurrentSchemaCatalogConstraints(t *testing.T) {
	f := setup(t)
	for _, table := range []string{"starter_access_namespaces", "starter_access_roles", "starter_access_role_permissions", "starter_access_bindings", "starter_access_profiles", "starter_access_change_details"} {
		if !f.db.Migrator().HasTable(table) {
			t.Fatal("missing current catalog table", table)
		}
	}
	must(t, f.db.Create(&Space{ID: Namespace("beta"), Kind: "tenant", TenantID: "beta", Version: 1, Revision: 1}).Error)
	if err := f.db.Create(&Binding{ID: uuid.NewString(), Namespace: Namespace("beta"), Subject: f.other, RoleID: f.businessRole, Enabled: true, MembershipGeneration: 1, Version: 1}).Error; err == nil {
		t.Fatal("cross namespace FK was not enforced")
	}
	if err := f.db.Model(&Membership{}).Where("tenant_id=? AND subject=?", "alpha", f.other).Update("generation", 0).Error; err == nil {
		t.Fatal("invalid membership generation accepted")
	}
	if err := f.db.Model(&Grant{}).Where("role_id=?", f.businessRole).Update("data_range", "invalid").Error; err == nil {
		t.Fatal("invalid permission range accepted")
	}
}
