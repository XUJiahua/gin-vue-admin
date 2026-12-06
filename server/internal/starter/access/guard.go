package access

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"strings"
)

type Guard struct {
	db   *gorm.DB
	spec ModuleSpec
}

func NewGuard(db *gorm.DB, spec ModuleSpec) *Guard { return &Guard{db: db, spec: spec} }
func (g *Guard) On(tx *gorm.DB) *Guard             { return NewGuard(tx, g.spec) }

type Decision struct {
	subject, tenant, dataRange string
	keys                       []string
}

func (d Decision) Range() string                 { return d.dataRange }
func (d Decision) Principal() identity.Principal { return identity.Principal{Subject: d.subject} }
func (d Decision) Constrain(q *gorm.DB) *gorm.DB {
	if d.subject == "" || d.tenant == "" || len(d.keys) == 0 {
		return q.Where("1=0")
	}
	q = q.Where("tenant_id = ?", d.tenant)
	if d.dataRange == "own" {
		q = q.Where("owner_id = ?", d.subject)
	} else if d.dataRange != "tenant" {
		q = q.Where("1=0")
	}
	return q
}
func SubjectUUID(subject string) (string, error) {
	id, err := uuid.Parse(strings.TrimPrefix(subject, "gva:"))
	if err != nil || id == uuid.Nil || subject != "gva:"+id.String() {
		return "", ErrInvalid
	}
	return id.String(), nil
}

type permissionRow struct {
	Live                                                             int64
	ReadScope, WriteScope, PermissionKey, DataRange                  string
	MemberEnabled                                                    bool
	Generation, MemberVersion, NamespaceRevision                     int64
	ManagerEnabled                                                   bool
	ProfileRoleID, ProfileGrantsJSON, ProfileAdministrativeRolesJSON string
	ProfileCanEditRoles, ProfileCanBindRoles                         bool
	ProfileMembershipRead, ProfileMembershipWrite                    string
	ProfileVersion                                                   int64
}

// AuthorizeAll reads EVERY required key and all identity/membership/binding gates
// in ONE SQL statement. READ COMMITTED transactions alone cannot provide this property.
func (g *Guard) AuthorizeAll(ctx context.Context, tenant string, required []string) (Decision, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return Decision{}, err
	}
	_, err = SubjectUUID(p.Subject)
	if err != nil {
		return Decision{}, identity.ErrUnauthenticated
	}
	if tenant != "" && !ValidTenant(tenant) || len(required) == 0 {
		return Decision{}, ErrInvalid
	}
	modes := map[string]string{}
	for _, k := range required {
		found := false
		for _, v := range g.spec.Permissions {
			if v.Key == k {
				modes[k] = v.Mode
				found = true
				break
			}
		}
		if !found {
			return Decision{}, ErrInvalid
		}
	}
	rows, err := g.snapshotRows(ctx, tenant, p, required)
	if err != nil {
		return Decision{}, err
	}
	if len(rows) == 0 || rows[0].Live != 1 {
		return Decision{}, identity.ErrUnauthenticated
	}
	allowed := map[string]int{}
	for _, row := range rows {
		mode, ok := modes[row.PermissionKey]
		if !ok {
			continue
		}
		r := Rank(row.DataRange)
		// Persisted unknown or invalid ranges never become grants.
		valid := false
		for _, v := range g.spec.Permissions {
			if v.Key == row.PermissionKey {
				for _, rr := range v.Ranges {
					valid = valid || rr == row.DataRange
				}
			}
		}
		if !valid {
			continue
		}
		if mode == "read" && r > Rank(row.ReadScope) {
			r = Rank(row.ReadScope)
		}
		if mode == "write" && r > Rank(row.WriteScope) {
			r = Rank(row.WriteScope)
		}
		if r > allowed[row.PermissionKey] {
			allowed[row.PermissionKey] = r
		}
	}
	bound := 2
	for _, key := range required {
		if allowed[key] == 0 {
			return Decision{}, ErrForbidden
		}
		if allowed[key] < bound {
			bound = allowed[key]
		}
	}
	dataRange := "tenant"
	if bound == 1 {
		dataRange = "own"
	}
	if tenant == "" {
		dataRange = "platform"
	}
	return Decision{p.Subject, tenant, dataRange, append([]string(nil), required...)}, nil
}

const snapshotSQL = `SELECT a.live, m.read_scope, m.write_scope, p.permission_key, p.data_range,
 COALESCE(m.enabled,FALSE) AS member_enabled, COALESCE(m.generation,0) AS generation,
 COALESCE(m.version,0) AS member_version, COALESCE(n.revision,0) AS namespace_revision,
 COALESCE(mgr.enabled,FALSE) AS manager_enabled,
 COALESCE(pr.role_id,'') AS profile_role_id, COALESCE(pr.grants_json,'') AS profile_grants_json,
 COALESCE(pr.administrative_roles_json,'') AS profile_administrative_roles_json,
 COALESCE(pr.can_edit_roles,FALSE) AS profile_can_edit_roles, COALESCE(pr.can_bind_roles,FALSE) AS profile_can_bind_roles,
 COALESCE(pr.membership_read,'none') AS profile_membership_read, COALESCE(pr.membership_write,'none') AS profile_membership_write,
 COALESCE(pr.version,0) AS profile_version
 FROM (SELECT COUNT(*) AS live FROM sys_users WHERE uuid=? AND enable=1 AND deleted_at IS NULL) a
 LEFT JOIN starter_access_namespaces n ON n.id=? AND n.bootstrapped=TRUE AND ((n.kind='platform' AND n.tenant_id='') OR (n.kind='tenant' AND n.id='tenant:' || n.tenant_id))
 LEFT JOIN starter_memberships m ON n.kind='tenant' AND m.tenant_id=n.tenant_id AND m.subject=? AND m.enabled=TRUE
 LEFT JOIN starter_access_bindings b ON b.namespace=n.id AND b.subject=? AND b.enabled=TRUE AND ((n.kind='platform' AND b.membership_generation=0) OR (n.kind='tenant' AND m.generation=b.membership_generation))
 LEFT JOIN starter_access_roles r ON r.id=b.role_id AND r.namespace=n.id AND r.enabled=TRUE AND r.deleted=FALSE
 LEFT JOIN starter_access_profiles pr ON pr.role_id=r.id AND pr.namespace=n.id AND r.administrative=TRUE
 LEFT JOIN starter_membership_managers mgr ON mgr.tenant_id=m.tenant_id AND mgr.subject=m.subject AND mgr.enabled=TRUE
 LEFT JOIN starter_access_role_permissions p ON p.role_id=r.id AND p.enabled=TRUE AND p.permission_key IN ?`

func (g *Guard) snapshotRows(ctx context.Context, tenant string, p identity.Principal, required []string) ([]permissionRow, error) {
	uid, err := SubjectUUID(p.Subject)
	if err != nil {
		return nil, identity.ErrUnauthenticated
	}
	rows := []permissionRow{}
	query := snapshotSQL
	if err = g.db.WithContext(ctx).Raw(query, uid, Namespace(tenant), p.Subject, p.Subject, required).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return rows, nil
}
