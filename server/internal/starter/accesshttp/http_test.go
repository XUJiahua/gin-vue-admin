package accesshttp_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtime"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type fixture struct {
	db               *gorm.DB
	engine           http.Handler
	catalog          access.Catalog
	cfg              config.Server
	subjects, tokens []string
	seed             testfixture.Access
}

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func setup(t *testing.T) *fixture {
	t.Helper()
	db := testutil.Open(t)
	must(t, migrate.Install(context.Background(), db))
	f := &fixture{db: db, catalog: modules.Catalog()}
	f.cfg = config.Server{JWT: config.JWT{SigningKey: "access-management-fixture-key-32-bytes", Issuer: "access-http"}, Starter: config.Starter{Environment: "development", Projects: true, Customers: true, Attachments: true, MemberManagement: true, Modules: []string{"workorders"}}}
	local := localauth.New(db, f.cfg.JWT.SigningKey, f.cfg.JWT.Issuer)
	for i := 0; i < 5; i++ {
		subject := "gva:" + uuid.NewString()
		must(t, testfixture.Account(context.Background(), db, subject))
		var u struct{ ID uint }
		must(t, db.Table("sys_users").Where("uuid=?", subject[4:]).Take(&u).Error)
		token, e := local.Issue(u.ID, uuid.MustParse(subject[4:]), "fixture", "Fixture")
		must(t, e)
		f.subjects = append(f.subjects, subject)
		f.tokens = append(f.tokens, token)
	}
	ms := []access.MemberInput{}
	for _, subject := range f.subjects[:4] {
		ms = append(ms, access.MemberInput{Subject: subject, Enabled: true, ReadScope: "own", WriteScope: "own"})
	}
	var err error
	f.seed, err = testfixture.Bootstrap(context.Background(), db, f.catalog, "alpha", ms, nil)
	must(t, err)
	must(t, testfixture.BindRole(context.Background(), db, f.catalog, "alpha", f.subjects[0], f.seed.AdminRole, true))
	must(t, members.SetManager(context.Background(), db, "alpha", f.subjects[0], true))
	// The tested sole administrator, rather than a hidden fixture account, is now
	// responsible for both last-admin and last-manager invariants.
	must(t, members.SetManager(context.Background(), db, "alpha", f.seed.AdminSubject, false))
	must(t, testfixture.BindRole(context.Background(), db, f.catalog, "alpha", f.seed.AdminSubject, f.seed.AdminRole, false))
	engine, err := runtime.New(db, f.cfg, zap.NewNop())
	must(t, err)
	f.engine = engine
	return f
}
func (f *fixture) call(t *testing.T, user int, method, path string, body any, want int) []byte {
	t.Helper()
	data := []byte{}
	if body != nil {
		data, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if user >= 0 {
		req.Header.Set("x-token", f.tokens[user])
	}
	req.Header.Set("x-role", "admin")
	req.Header.Set("x-tenant-id", "forged")
	w := httptest.NewRecorder()
	f.engine.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s want%d got%d: %s", method, path, want, w.Code, w.Body.String())
	}
	var envelope struct{ Data json.RawMessage }
	must(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	return envelope.Data
}

const base = "/starter/tenants/alpha/access"

func (f *fixture) roles(t *testing.T, user int) access.RoleList {
	var r access.RoleList
	must(t, json.Unmarshal(f.call(t, user, "GET", base+"/roles", nil, 200), &r))
	return r
}
func (f *fixture) bindings(t *testing.T, user, target int) access.BindingList {
	var r access.BindingList
	must(t, json.Unmarshal(f.call(t, user, "GET", base+"/bindings?subject="+f.subjects[target], nil, 200), &r))
	return r
}
func (f *fixture) preview(t *testing.T, user int, in access.Mutation, want int) (access.Mutation, access.Report) {
	kind := in.Kind
	if kind == "role" {
		kind = "roles"
	}
	var r access.Report
	data := f.call(t, user, "POST", base+"/"+kind+"/preview", in, want)
	if want == 200 {
		must(t, json.Unmarshal(data, &r))
		in.PreviewHash = r.PreviewHash
	}
	return in, r
}
func (f *fixture) role(t *testing.T, user int, name string, perms map[string]string) access.Role {
	list := f.roles(t, user)
	in := access.Mutation{Kind: "role", ExpectedRevision: list.Namespace.Revision, Role: &access.RoleInput{Name: name, Enabled: true, Permissions: perms}}
	in, _ = f.preview(t, user, in, 200)
	var report struct{ After access.Role }
	must(t, json.Unmarshal(f.call(t, user, "POST", base+"/roles", in, 200), &report))
	return report.After
}
func (f *fixture) bindingChange(t *testing.T, user, target int, role string, on bool) access.Mutation {
	list := f.bindings(t, user, target)
	items := []access.BindingItem{}
	found := false
	for _, b := range list.Bindings {
		enabled := b.Enabled
		if b.RoleID == role {
			enabled = on
			found = true
		}
		items = append(items, access.BindingItem{RoleID: b.RoleID, Enabled: enabled, Reauthorize: b.RoleID == role && on})
	}
	if !found {
		items = append(items, access.BindingItem{RoleID: role, Enabled: on})
	}
	return access.Mutation{Kind: "bindings", ExpectedRevision: list.Namespace.Revision, Bindings: &access.BindingInput{Subject: f.subjects[target], SetHash: list.SetHash, Items: items}}
}
func (f *fixture) applyBinding(t *testing.T, user, target int, role string, on bool) {
	in := f.bindingChange(t, user, target, role, on)
	in, _ = f.preview(t, user, in, 200)
	f.call(t, user, "PUT", base+"/bindings", in, 200)
}
func (f *fixture) operator(t *testing.T, plan access.Plan) {
	t.Helper()
	var n access.Space
	must(t, f.db.Where("id=?", access.Namespace("alpha")).Take(&n).Error)
	plan.Format = "starter-access-plan/v1"
	plan.Tenant = "alpha"
	plan.ExpectedRevision = n.Revision
	raw, _ := json.Marshal(plan)
	_, err := access.New(f.db, f.catalog).RunPlan(context.Background(), raw, fmt.Sprintf("%x", sha256.Sum256(raw)), true)
	must(t, err)
}
func (f *fixture) delegate(t *testing.T, user int, name string, grants map[string]string) string {
	id := uuid.NewString()
	keys := map[string]string{}
	for _, k := range []string{"roles.read", "roles.write", "bindings.read", "bindings.write"} {
		keys["access.tenant."+k] = "tenant"
	}
	keys["members.read"] = "tenant"
	keys["members.manage"] = "tenant"
	f.operator(t, access.Plan{Roles: []access.RoleInput{{ID: id, Name: name, Enabled: true, Administrative: true, Permissions: keys}}, Profiles: []access.ProfileInput{{RoleID: id, Grants: grants, CanEditRoles: true, CanBindRoles: true, MembershipRead: "own", MembershipWrite: "own"}}})
	must(t, testfixture.BindRole(context.Background(), f.db, f.catalog, "alpha", f.subjects[user], id, true))
	return id
}
func TestRoleCRUDAndSecondAdministratorApproval(t *testing.T) {
	f := setup(t)
	f.call(t, -1, "GET", base+"/roles", nil, 401)
	f.call(t, 1, "GET", base+"/roles", nil, 403)
	role := f.role(t, 0, "Project readers", map[string]string{"projects.read": "own"})
	in := f.bindingChange(t, 0, 0, role.ID, true)
	f.preview(t, 0, in, 403) // sole admin cannot self-grant
	must(t, testfixture.BindRole(context.Background(), f.db, f.catalog, "alpha", f.subjects[1], f.seed.AdminRole, true))
	must(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[1], true))
	f.applyBinding(t, 1, 0, role.ID, true)
	list := f.roles(t, 0)
	change := access.Mutation{Kind: "role", ExpectedRevision: list.Namespace.Revision, Role: &access.RoleInput{ID: role.ID, Name: role.Name, Enabled: true, Version: role.Version, Permissions: map[string]string{"projects.read": "tenant"}}}
	f.preview(t, 0, change, 403) // indirect raw/self escalation, even under own membership
	change.ExpectedRevision = f.roles(t, 1).Namespace.Revision
	change, _ = f.preview(t, 1, change, 200)
	f.call(t, 1, "PATCH", base+"/roles/"+role.ID, change, 200)
	// Administrative definitions/profile cannot be manufactured through role CRUD.
	bad := access.Mutation{Kind: "role", ExpectedRevision: f.roles(t, 0).Namespace.Revision, Role: &access.RoleInput{Name: "Forbidden administrative shell", Enabled: true, Administrative: true, Permissions: map[string]string{"access.tenant.roles.write": "tenant"}}}
	f.preview(t, 0, bad, 403)
	// Strict management group rejects the development local ambient cookie on GET.
	req := httptest.NewRequest("GET", base+"/roles", nil)
	req.AddCookie(&http.Cookie{Name: "x-token", Value: f.tokens[0]})
	w := httptest.NewRecorder()
	f.engine.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("local cookie entered management group", w.Code)
	}
}
func TestMixedBindingSourcesAndSingleProfileBatch(t *testing.T) {
	f := setup(t)
	project := f.role(t, 0, "Project owners", map[string]string{"projects.read": "own"})
	customer := f.role(t, 0, "Customer readers", map[string]string{"customers.read": "tenant"})
	f.applyBinding(t, 0, 2, customer.ID, true)
	f.delegate(t, 1, "Project delegator", map[string]string{"projects.read": "own"})
	// A dormant binding from another delegator must remain byte-for-byte untouched.
	must(t, f.db.Exec("UPDATE starter_memberships SET generation=generation+1 WHERE tenant_id=? AND subject=?", "alpha", f.subjects[2]).Error)
	old := f.bindings(t, 1, 2)
	f.applyBinding(t, 1, 2, project.ID, true)
	after := f.bindings(t, 1, 2)
	for _, b := range old.Bindings {
		for _, a := range after.Bindings {
			if b.RoleID == customer.ID && a.RoleID == customer.ID && a != b {
				t.Fatal("unchanged customer binding was modified")
			}
		}
	}
	// Replacing the whole set does not grant ownership of its unrelated rows.
	bad := f.bindingChange(t, 1, 2, customer.ID, false)
	f.preview(t, 1, bad, 403)
	f.applyBinding(t, 1, 2, project.ID, false)
	// Fresh namespace revision with a stale binding hash still conflicts.
	stale := f.bindingChange(t, 1, 2, project.ID, true)
	stale.Bindings.SetHash = old.SetHash
	f.preview(t, 1, stale, 409)
	f.delegate(t, 1, "Customer delegator", map[string]string{"customers.read": "tenant"})
	target := f.bindings(t, 1, 3)
	batch := access.Mutation{Kind: "bindings", ExpectedRevision: target.Namespace.Revision, Bindings: &access.BindingInput{Subject: f.subjects[3], SetHash: target.SetHash, Items: []access.BindingItem{{RoleID: project.ID, Enabled: true}, {RoleID: customer.ID, Enabled: true}}}}
	f.preview(t, 1, batch, 403)
	if len(f.bindings(t, 1, 3).Bindings) != 0 {
		t.Fatal("denied batch partially assigned roles")
	}
}
func TestMemberLifecycleDormantHoldersAndAuditRollbackHTTP(t *testing.T) {
	f := setup(t)
	role := f.role(t, 0, "Dormant holder role", map[string]string{"projects.read": "own"})
	target := f.subjects[4]
	f.call(t, 0, "POST", "/starter/tenants/alpha/members", map[string]any{"subject": target, "enabled": true, "readScope": "own", "writeScope": "own", "ackSharedPolicy": true}, 200)
	f.applyBinding(t, 0, 4, role.ID, true)
	var m access.Membership
	must(t, f.db.Where("tenant_id=? AND subject=?", "alpha", target).Take(&m).Error)
	f.call(t, 0, "DELETE", "/starter/tenants/alpha/members/"+target, map[string]any{"version": m.Version, "ackSharedPolicy": true}, 200)
	must(t, f.db.Where("tenant_id=? AND subject=?", "alpha", target).Take(&m).Error)
	blocked := f.bindingChange(t, 0, 4, role.ID, true)
	f.preview(t, 0, blocked, 403)
	edit := access.Mutation{Kind: "role", ExpectedRevision: f.roles(t, 0).Namespace.Revision, Role: &access.RoleInput{ID: role.ID, Name: "Renamed with dormant holder", Enabled: true, Version: role.Version, Permissions: role.Permissions}}
	edit, _ = f.preview(t, 0, edit, 200)
	f.call(t, 0, "PATCH", base+"/roles/"+role.ID, edit, 200)
	f.call(t, 0, "PATCH", "/starter/tenants/alpha/members/"+target, map[string]any{"version": m.Version, "enabled": true, "readScope": "own", "writeScope": "own", "ackSharedPolicy": true}, 200)
	f.call(t, 4, "GET", "/starter/tenants/alpha/projects", nil, 403) // old generation remains dormant
	f.applyBinding(t, 0, 4, role.ID, true)
	f.call(t, 4, "GET", "/starter/tenants/alpha/projects", nil, 200)
	// Manager handover remains independent from roles and must verify the new actor.
	must(t, testfixture.BindRole(context.Background(), f.db, f.catalog, "alpha", f.subjects[1], f.seed.AdminRole, true))
	f.call(t, 1, "GET", "/starter/tenants/alpha/members", nil, 403)
	must(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[1], true))
	f.call(t, 1, "GET", "/starter/tenants/alpha/members", nil, 200)
	must(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[0], false))
	f.call(t, 0, "GET", "/starter/tenants/alpha/members", nil, 403)
	if e := members.SetManager(context.Background(), f.db, "alpha", f.subjects[1], false); e == nil {
		t.Fatal("last verified manager was removed")
	}
	before := f.roles(t, 1)
	must(t, f.db.Callback().Create().Before("gorm:create").Register("detail-failure", func(tx *gorm.DB) {
		if tx.Statement.Table == "starter_access_change_details" {
			tx.AddError(fmt.Errorf("audit unavailable"))
		}
	}))
	defer f.db.Callback().Create().Remove("detail-failure")
	mutation := access.Mutation{Kind: "role", ExpectedRevision: before.Namespace.Revision, Role: &access.RoleInput{Name: "Must roll back", Enabled: true, Permissions: map[string]string{"projects.read": "own"}}}
	f.preview(t, 1, mutation, 503)
	after := f.roles(t, 1)
	if len(before.Roles) != len(after.Roles) || after.Namespace.Revision != before.Namespace.Revision {
		t.Fatal("audit failure changed role state or revision")
	}
}
func TestAssignableTargetsAndProjection(t *testing.T) {
	f := setup(t)
	role := f.role(t, 0, "Assignable project readers", map[string]string{"projects.read": "own"})
	var people []access.AssignableSubject
	must(t, json.Unmarshal(f.call(t, 0, "GET", base+"/assignable-subjects?roleId="+role.ID, nil, 200), &people))
	for _, p := range people {
		if p.Subject == f.subjects[4] || p.Subject == f.subjects[0] {
			t.Fatal("new binding target includes no-member or self")
		}
	}
	var caps struct {
		Namespaces  []access.NamespaceCapability
		Fingerprint string
	}
	must(t, json.Unmarshal(f.call(t, 0, "GET", "/starter/capabilities", nil, 200), &caps))
	if len(caps.Namespaces) != 1 || caps.Namespaces[0].Actions["accesstenant"]["roles.write"] != "tenant" {
		t.Fatal("management eligibility missing", caps)
	}
	// A name-only edit does not invalidate the current user's effective actions.
	in := access.Mutation{Kind: "role", ExpectedRevision: f.roles(t, 0).Namespace.Revision, Role: &access.RoleInput{ID: role.ID, Name: "Only the label changed", Version: role.Version, Enabled: true, Permissions: role.Permissions}}
	in, _ = f.preview(t, 0, in, 200)
	f.call(t, 0, "PATCH", base+"/roles/"+role.ID, in, 200)
	var next struct{ Fingerprint string }
	must(t, json.Unmarshal(f.call(t, 0, "GET", "/starter/capabilities", nil, 200), &next))
	if caps.Fingerprint != next.Fingerprint {
		t.Fatal("irrelevant role label discarded current view")
	}
	req := httptest.NewRequest("GET", base+"/roles", strings.NewReader(""))
	req.Header.Set("x-token", f.tokens[0])
	req.AddCookie(&http.Cookie{Name: "starter_session", Value: "invalid"})
	w := httptest.NewRecorder()
	f.engine.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("invalid external cookie fell back to JWT", w.Code)
	}
}

func TestMemberTargetsCeilingsSelfRaiseAndDisabledRevocation(t *testing.T) {
	f := setup(t)
	f.delegate(t, 1, "Bounded member delegator", map[string]string{"projects.read": "own"})
	must(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[1], true))
	endpoint := "/starter/tenants/alpha/members"
	body := map[string]any{"subject": f.subjects[4], "enabled": true, "readScope": "tenant", "writeScope": "own", "ackSharedPolicy": true}
	f.call(t, 1, "POST", endpoint, body, 403)
	var count int64
	must(t, f.db.Table("starter_memberships").Where("tenant_id=? AND subject=?", "alpha", f.subjects[4]).Count(&count).Error)
	if count != 0 {
		t.Fatal("over-ceiling create persisted")
	}
	body["readScope"] = "own"
	f.call(t, 1, "POST", endpoint, body, 200)
	f.call(t, 1, "POST", endpoint, body, 409)
	f.call(t, 1, "POST", "/starter/tenants/foreign/members", body, 403)
	var self access.Membership
	must(t, f.db.Where("tenant_id=? AND subject=?", "alpha", f.subjects[1]).Take(&self).Error)
	f.call(t, 1, "PATCH", endpoint+"/"+f.subjects[1], map[string]any{"version": self.Version, "enabled": true, "readScope": "tenant", "writeScope": "own", "ackSharedPolicy": true}, 403)
	// Root has a wide ceiling too, so this separately exercises self-raise rather
	// than allowing the limited-profile check to mask the actor restriction.
	self = access.Membership{}
	must(t, f.db.Where("tenant_id=? AND subject=?", "alpha", f.subjects[0]).Take(&self).Error)
	f.call(t, 0, "PATCH", endpoint+"/"+f.subjects[0], map[string]any{"version": self.Version, "enabled": true, "readScope": "tenant", "writeScope": "tenant", "ackSharedPolicy": true}, 403)
	must(t, f.db.Table("sys_users").Where("uuid=?", f.subjects[4][4:]).Update("enable", 2).Error)
	f.call(t, 1, "DELETE", endpoint+"/"+f.subjects[4], map[string]any{"version": 1, "ackSharedPolicy": true}, 200)
	f.call(t, 1, "DELETE", endpoint+"/"+f.subjects[4], map[string]any{"version": 1, "ackSharedPolicy": true}, 409)
}
