package acceptance

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modulecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleChecks is independent of generator templates and the fixed 28 data-boundary
// checks. New permissions cannot be certified merely by valid receipt hashes.
var RoleChecks = []string{"01_member_without_role_read", "02_member_without_role_create", "03_member_without_role_update", "04_member_without_role_delete", "05_mutation_without_read", "06_read_own_write_tenant", "07_read_tenant_write_own", "08_readonly_role", "09_binding_revocation", "10_role_disable", "11_service_direct_scope", "12_service_direct_missing_read", "13_role_store_failure", "14_other_module_range"}

func (f *fixture) catalog() access.Catalog {
	c := access.CoreCatalog()
	c.Modules = append(c.Modules, access.CRUDSpec(f.spec.Name))
	return c
}
func (f *fixture) role(grants map[string]string) access.RoleInput {
	f.t.Helper()
	ctx := context.Background()
	var n access.Space
	must(f.t, f.db.Where("id=?", access.Namespace("alpha")).Take(&n).Error)
	rows := []access.Binding{}
	must(f.t, f.db.Where("namespace=? AND subject=?", n.ID, f.subjects[0]).Order("role_id").Find(&rows).Error)
	raw, _ := json.Marshal(rows)
	setHash := fmt.Sprintf("%x", sha256.Sum256(raw))
	id := uuid.NewString()
	items := []access.BindingItem{}
	for _, b := range rows {
		items = append(items, access.BindingItem{RoleID: b.RoleID, Enabled: false})
	}
	items = append(items, access.BindingItem{RoleID: id, Enabled: true})
	role := access.RoleInput{ID: id, Name: "Independent role " + id, Enabled: true, Permissions: grants}
	plan := access.Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision, Roles: []access.RoleInput{role}, Bindings: []access.BindingInput{{Subject: f.subjects[0], SetHash: setHash, Items: items}}}
	raw, _ = json.Marshal(plan)
	_, err := access.New(f.db, f.catalog()).RunPlan(ctx, raw, fmt.Sprintf("%x", sha256.Sum256(raw)), true)
	must(f.t, err)
	role.Version = 1
	return role
}
func (f *fixture) auditCount() int64 {
	var n int64
	must(f.t, f.db.Table("starter_audit_events").Where("resource_id IN ?", []string{f.alice, f.bob}).Count(&n).Error)
	return n
}
func directError(t *testing.T, service any, method string, args ...any) error {
	t.Helper()
	values := []reflect.Value{}
	for _, a := range args {
		values = append(values, reflect.ValueOf(a))
	}
	out := reflect.ValueOf(service).MethodByName(method).Call(values)
	last := out[len(out)-1]
	if last.IsNil() {
		return nil
	}
	return last.Interface().(error)
}
func RunRolePolicy(t *testing.T, spec modulecontract.Manifest, register Register, newService func(*gorm.DB) any) {
	for i, name := range RoleChecks {
		t.Run(name, func(t *testing.T) {
			f := setup(t, spec, register)
			f.grant(0, "tenant", "tenant") // Make role ranges independently observable above the membership hard floor.
			prefix := spec.Name + "."
			full := map[string]string{prefix + "read": "tenant", prefix + "create": "own", prefix + "update": "tenant", prefix + "delete": "tenant"}
			switch i + 1 {
			case 1, 2, 3, 4:
				f.role(map[string]string{})
				switch i + 1 {
				case 1:
					f.call(0, "GET", f.path("alpha", f.alice), "", 403)
				case 2:
					f.call(0, "POST", f.path("alpha", ""), string(spec.Acceptance.Create), 403)
				case 3:
					f.call(0, "PATCH", f.path("alpha", f.alice), f.update(1), 403)
				case 4:
					f.call(0, "DELETE", f.path("alpha", f.alice), `{"version":1}`, 403)
				}
			case 5:
				delete(full, prefix+"read")
				f.role(full)
				before := f.auditCount()
				f.call(0, "PATCH", f.path("alpha", f.bob), f.update(1), 403)
				f.call(0, "DELETE", f.path("alpha", f.bob), `{"version":1}`, 403)
				if f.auditCount() != before {
					t.Fatal("denied mutation wrote successful audit")
				}
			case 6, 7:
				if i+1 == 6 {
					full[prefix+"read"] = "own"
				} else {
					full[prefix+"update"] = "own"
					full[prefix+"delete"] = "own"
				}
				f.role(full)
				before := f.auditCount()
				f.call(0, "PATCH", f.path("alpha", f.bob), f.update(1), 404)
				f.call(0, "DELETE", f.path("alpha", f.bob), `{"version":1}`, 404)
				if f.auditCount() != before {
					t.Fatal("scope rejection wrote audit")
				}
				f.fields(f.call(1, "GET", f.path("alpha", f.bob), "", 200), spec.Acceptance.Create)
			case 8:
				f.role(map[string]string{prefix + "read": "tenant"})
				f.call(0, "POST", f.path("alpha", ""), string(spec.Acceptance.Create), 403)
				f.call(0, "PATCH", f.path("alpha", f.alice), f.update(1), 403)
			case 9:
				role := f.role(full)
				must(t, testfixture.BindRole(context.Background(), f.db, f.catalog(), "alpha", f.subjects[0], role.ID, false))
				f.call(0, "GET", f.path("alpha", f.alice), "", 403)
			case 10:
				role := f.role(full)
				role.Enabled = false
				var n access.Space
				must(t, f.db.Where("id=?", access.Namespace("alpha")).Take(&n).Error)
				plan := access.Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision, Roles: []access.RoleInput{role}}
				raw, _ := json.Marshal(plan)
				_, err := access.New(f.db, f.catalog()).RunPlan(context.Background(), raw, fmt.Sprintf("%x", sha256.Sum256(raw)), true)
				must(t, err)
				f.call(0, "GET", f.path("alpha", f.alice), "", 403)
			case 11:
				full[prefix+"read"] = "own"
				f.role(full)
				ctx := identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.subjects[0]})
				service := newService(f.db)
				before := f.auditCount()
				if err := directError(t, service, "Get", ctx, "alpha", f.bob); err == nil {
					t.Fatal("service foreign read bypassed scope")
				}
				if err := directError(t, service, "Delete", ctx, "alpha", f.bob, int64(1)); err == nil {
					t.Fatal("service foreign mutation bypassed read intersection")
				}
				if f.auditCount() != before {
					t.Fatal("service rejection wrote audit")
				}
			case 12:
				delete(full, prefix+"read")
				f.role(full)
				ctx := identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.subjects[0]})
				if err := directError(t, newService(f.db), "Delete", ctx, "alpha", f.bob, int64(1)); !errors.Is(err, access.ErrForbidden) {
					t.Fatal("service delete leaked existing record without read dependency")
				}
			case 13:
				must(t, f.db.Callback().Row().Before("gorm:row").Register("role-store-failure", func(tx *gorm.DB) {
					if strings.Contains(tx.Statement.SQL.String(), "starter_access_role_permissions") {
						tx.AddError(fmt.Errorf("authorization storage unavailable"))
					}
				}))
				f.call(0, "GET", f.path("alpha", f.alice), "", 503)
				must(t, f.db.Callback().Row().Remove("role-store-failure"))
			case 14:
				f.role(map[string]string{prefix + "read": "own", "customers.read": "tenant"})
				f.call(0, "GET", f.path("alpha", f.bob), "", 404)

			}
		})
	}
}
