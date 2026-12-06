// Package testfixture builds explicit disposable authorization plans. Production
// runtime and business services must never import this package.
package testfixture

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Access struct{ AdminSubject, AdminRole, DataRole string }

func Account(ctx context.Context, db *gorm.DB, subject string) error {
	id, err := access.SubjectUUID(subject)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return db.WithContext(ctx).Table("sys_users").Create(map[string]any{"uuid": id, "username": "fixture." + id, "password": "not-a-login-credential", "nick_name": "Disposable fixture", "enable": 1, "created_at": now, "updated_at": now}).Error
}

// Bootstrap deliberately lists every member and every data binding. A separate
// fixture administrator protects last-admin invariants without making tested users admins.
func Bootstrap(ctx context.Context, db *gorm.DB, catalog access.Catalog, tenant string, members []access.MemberInput, dataSubjects []string) (Access, error) {
	f := Access{AdminSubject: "gva:" + uuid.NewString(), AdminRole: uuid.NewString(), DataRole: uuid.NewString()}
	if err := Account(ctx, db, f.AdminSubject); err != nil {
		return f, err
	}
	kind := "tenant"
	if tenant == "" {
		kind = "platform"
	}
	adminKeys := map[string]string{}
	dataKeys := map[string]string{}
	for _, m := range catalog.Modules {
		for _, p := range m.Permissions {
			if strings.HasPrefix(p.Key, "access."+kind+".") {
				adminKeys[p.Key] = kind
			}
			if !strings.HasPrefix(p.Key, "access.") && tenant != "" {
				dataKeys[p.Key] = p.Ranges[len(p.Ranges)-1]
			}
		}
	}
	if tenant != "" {
		adminKeys["members.read"] = "tenant"
		adminKeys["members.manage"] = "tenant"
		members = append(members, access.MemberInput{Subject: f.AdminSubject, Enabled: true, ReadScope: "none", WriteScope: "none"})
	}
	plan := access.Plan{Format: "starter-access-plan/v1", Tenant: tenant, Bootstrap: true, Members: members, Roles: []access.RoleInput{{ID: f.AdminRole, Name: "Fixture authorization administrators", Administrative: true, Enabled: true, Permissions: adminKeys}}, Profiles: []access.ProfileInput{{RoleID: f.AdminRole, Grants: dataKeys, AdministrativeRoles: []string{f.AdminRole}, CanEditRoles: true, CanBindRoles: true, MembershipRead: "tenant", MembershipWrite: "tenant"}}, Bindings: []access.BindingInput{{Subject: f.AdminSubject, SetHash: accessHash([]access.Binding{}), Items: []access.BindingItem{{RoleID: f.AdminRole, Enabled: true}}}}}
	if tenant == "" {
		plan.Profiles[0].MembershipRead = "none"
		plan.Profiles[0].MembershipWrite = "none"
	} else {
		plan.Roles = append(plan.Roles, access.RoleInput{ID: f.DataRole, Name: "Fixture explicit data permissions", Enabled: true, Permissions: dataKeys})
		plan.Managers = []access.ManagerInput{{Subject: f.AdminSubject, Enabled: true}}
		for _, subject := range dataSubjects {
			plan.Bindings = append(plan.Bindings, access.BindingInput{Subject: subject, SetHash: accessHash([]access.Binding{}), Items: []access.BindingItem{{RoleID: f.DataRole, Enabled: true}}})
		}
	}
	data, _ := json.Marshal(plan)
	_, err := access.New(db, catalog).RunPlan(ctx, data, fmt.Sprintf("%x", sha256.Sum256(data)), true)
	return f, err
}
func accessHash(v any) string {
	data, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// BindRole is an explicit operator plan used by fixtures; it preserves all other
// bindings and never supplies membership, manager or permission grants implicitly.
func BindRole(ctx context.Context, db *gorm.DB, catalog access.Catalog, tenant, subject, role string, enabled bool) error {
	var n access.Space
	if err := db.WithContext(ctx).Where("id=?", access.Namespace(tenant)).Take(&n).Error; err != nil {
		return err
	}
	rows := []access.Binding{}
	if err := db.WithContext(ctx).Where("namespace=? AND subject=?", n.ID, subject).Order("role_id").Find(&rows).Error; err != nil {
		return err
	}
	items := []access.BindingItem{}
	found := false
	for _, b := range rows {
		on := b.Enabled
		if b.RoleID == role {
			on = enabled
			found = true
		}
		items = append(items, access.BindingItem{RoleID: b.RoleID, Enabled: on})
	}
	if !found {
		items = append(items, access.BindingItem{RoleID: role, Enabled: enabled})
	}
	plan := access.Plan{Format: "starter-access-plan/v1", Tenant: tenant, ExpectedRevision: n.Revision, Bindings: []access.BindingInput{{Subject: subject, SetHash: accessHash(rows), Items: items}}}
	data, _ := json.Marshal(plan)
	_, err := access.New(db, catalog).RunPlan(ctx, data, accessHashRaw(data), true)
	return err
}
func accessHashRaw(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// FailAuditWrites injects a storage error while preserving the table/catalog and
// existing audit records. It replaces obsolete DROP TABLE fixtures now that audit
// detail has a real foreign key; the actual rollback assertions remain independent.
func FailAuditWrites(db *gorm.DB) error {
	return db.Callback().Create().Before("gorm:create").Register("fixture:audit-failure", func(tx *gorm.DB) {
		if tx.Statement.Table == "starter_audit_events" {
			tx.AddError(fmt.Errorf("fixture audit storage unavailable"))
		}
	})
}
