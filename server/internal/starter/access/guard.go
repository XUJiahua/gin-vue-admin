package access

import (
	"context"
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
	Live                                            int64
	ReadScope, WriteScope, PermissionKey, DataRange string
}

// AuthorizeAll reads EVERY required key and all identity/membership/binding gates
// in ONE SQL statement. READ COMMITTED transactions alone cannot provide this property.
func (g *Guard) AuthorizeAll(ctx context.Context, tenant string, required []string) (Decision, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return Decision{}, err
	}
	uid, err := SubjectUUID(p.Subject)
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
	rows := []permissionRow{}
	query := `SELECT a.live, m.read_scope, m.write_scope, p.permission_key, p.data_range
 FROM (SELECT COUNT(*) AS live FROM sys_users WHERE uuid=? AND enable=1 AND deleted_at IS NULL) a
 LEFT JOIN starter_access_namespaces n ON n.id=? AND n.bootstrapped=TRUE
 LEFT JOIN starter_memberships m ON n.kind='tenant' AND m.tenant_id=n.tenant_id AND m.subject=? AND m.enabled=TRUE
 LEFT JOIN starter_access_bindings b ON b.namespace=n.id AND b.subject=? AND b.enabled=TRUE AND ((n.kind='platform' AND b.membership_generation=0) OR (n.kind='tenant' AND m.generation=b.membership_generation))
 LEFT JOIN starter_access_roles r ON r.id=b.role_id AND r.namespace=n.id AND r.enabled=TRUE AND r.deleted=FALSE
 LEFT JOIN starter_access_role_permissions p ON p.role_id=r.id AND p.enabled=TRUE AND p.permission_key IN ?`
	if err = g.db.WithContext(ctx).Raw(query, uid, Namespace(tenant), p.Subject, p.Subject, required).Scan(&rows).Error; err != nil {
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
