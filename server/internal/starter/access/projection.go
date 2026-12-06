package access

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
)

type NamespaceCapability struct {
	Namespace   Space                        `json:"namespace"`
	Membership  *Membership                  `json:"membership,omitempty"`
	Permissions map[string]string            `json:"permissions"`
	Actions     map[string]map[string]string `json:"actions"`
	Profiles    []Profile                    `json:"profiles"`
	Manager     bool                         `json:"manager"`
}
type Capabilities struct {
	Format      string                `json:"format"`
	Namespaces  []NamespaceCapability `json:"namespaces"`
	Fingerprint string                `json:"fingerprint"`
}

func scopeName(rank int, kind string) string {
	if rank == 0 {
		return "none"
	}
	if kind == "platform" {
		return "platform"
	}
	if rank == 1 {
		return "own"
	}
	return "tenant"
}

// Snapshot uses one statement PER namespace for keys, all dependencies, membership,
// manager and delegation. It never assembles a composite action from separate lookups.
func (s *Service) Snapshot(ctx context.Context) (Capabilities, error) {
	out := Capabilities{Format: "starter-capabilities/v3", Namespaces: []NamespaceCapability{}}
	p, err := identity.FromContext(ctx)
	if err != nil {
		return out, err
	}
	db := s.db.WithContext(ctx)
	if err = s.live(db, p.Subject); err != nil {
		if errors.Is(err, ErrInvalid) {
			err = identity.ErrUnauthenticated
		}
		return out, err
	}
	spaces := []Space{}
	err = db.Raw(`SELECT n.* FROM starter_access_namespaces n WHERE n.bootstrapped=TRUE AND
 ((n.kind='platform' AND EXISTS(SELECT 1 FROM starter_access_bindings b WHERE b.namespace=n.id AND b.subject=? AND b.enabled=TRUE)) OR
 (n.kind='tenant' AND EXISTS(SELECT 1 FROM starter_memberships m WHERE m.tenant_id=n.tenant_id AND m.subject=? AND m.enabled=TRUE))) ORDER BY n.id`, p.Subject, p.Subject).Scan(&spaces).Error
	if err != nil {
		return out, err
	}
	fingerprints := []any{}
	for _, n := range spaces {
		permissions := []Permission{}
		keys := []string{}
		for _, module := range s.catalog.Modules {
			for _, v := range module.Permissions {
				if n.Kind == "platform" && !strings.HasPrefix(v.Key, "access.platform.") || n.Kind == "tenant" && strings.HasPrefix(v.Key, "access.platform.") {
					continue
				}
				permissions = append(permissions, v)
				keys = append(keys, v.Key)
			}
		}
		g := NewGuard(db, ModuleSpec{Permissions: permissions})
		rows, e := g.snapshotRows(ctx, n.TenantID, p, keys)
		if e != nil {
			return out, e
		}
		if len(rows) == 0 || rows[0].Live != 1 {
			return out, identity.ErrUnauthenticated
		}
		cap := NamespaceCapability{Namespace: n, Permissions: map[string]string{}, Actions: map[string]map[string]string{}, Profiles: []Profile{}, Manager: rows[0].ManagerEnabled}
		cap.Namespace.Revision = rows[0].NamespaceRevision
		if n.Kind == "tenant" {
			cap.Membership = &Membership{TenantID: n.TenantID, Subject: p.Subject, ReadScope: rows[0].ReadScope, WriteScope: rows[0].WriteScope, Enabled: rows[0].MemberEnabled, Generation: rows[0].Generation, Version: rows[0].MemberVersion}
		}
		seen := map[string]bool{}
		for _, row := range rows {
			meta, ok := s.catalog.Permission(row.PermissionKey)
			if ok && contains(meta.Ranges, row.DataRange) {
				rank := Rank(row.DataRange)
				if meta.Mode == "read" && rank > Rank(row.ReadScope) {
					rank = Rank(row.ReadScope)
				}
				if meta.Mode == "write" && rank > Rank(row.WriteScope) {
					rank = Rank(row.WriteScope)
				}
				if rank > Rank(cap.Permissions[meta.Key]) {
					cap.Permissions[meta.Key] = scopeName(rank, n.Kind)
				}
			}
			if row.ProfileRoleID != "" && !seen[row.ProfileRoleID] {
				profile := Profile{RoleID: row.ProfileRoleID, Namespace: n.ID, GrantsJSON: row.ProfileGrantsJSON, AdministrativeRolesJSON: row.ProfileAdministrativeRolesJSON, CanEditRoles: row.ProfileCanEditRoles, CanBindRoles: row.ProfileCanBindRoles, MembershipRead: row.ProfileMembershipRead, MembershipWrite: row.ProfileMembershipWrite, Version: row.ProfileVersion}
				if e = profile.decode(); e != nil {
					return out, e
				}
				sort.Strings(profile.AdministrativeRoles)
				cap.Profiles = append(cap.Profiles, profile)
				seen[profile.RoleID] = true
			}
		}
		sort.Slice(cap.Profiles, func(i, j int) bool { return cap.Profiles[i].RoleID < cap.Profiles[j].RoleID })
		// A key alone is not management eligibility. Profiles and independent manager
		// grants remain separate constraints, represented in the current projection.
		edit, bind, memberWrite := false, false, false
		for _, profile := range cap.Profiles {
			edit = edit || profile.CanEditRoles
			bind = bind || profile.CanBindRoles
			memberWrite = memberWrite || validScope(profile.MembershipRead) && validScope(profile.MembershipWrite)
		}
		if !edit {
			delete(cap.Permissions, "access."+n.Kind+".roles.write")
		}
		if !bind {
			delete(cap.Permissions, "access."+n.Kind+".bindings.write")
		}
		if !cap.Manager {
			delete(cap.Permissions, "members.read")
			delete(cap.Permissions, "members.manage")
		} else if !memberWrite {
			delete(cap.Permissions, "members.manage")
		}
		for _, module := range s.catalog.Modules {
			actions := map[string]string{}
			for _, action := range module.Actions {
				rank := 2
				for _, key := range action.Required {
					if r := Rank(cap.Permissions[key]); r < rank {
						rank = r
					}
				}
				if rank > 0 {
					actions[action.Name] = scopeName(rank, n.Kind)
				}
			}
			if len(actions) > 0 {
				cap.Actions[module.ID] = actions
			}
		}
		// Names, versions and unrelated namespace changes are intentionally absent.
		// Only effective actions/ranges and actual delegation bounds invalidate views.
		profileRights := []any{}
		for _, v := range cap.Profiles {
			profileRights = append(profileRights, []any{v.Grants, v.AdministrativeRoles, v.CanEditRoles, v.CanBindRoles, v.MembershipRead, v.MembershipWrite})
		}
		if len(cap.Actions) > 0 {
			fingerprints = append(fingerprints, []any{n.ID, cap.Actions, profileRights})
		}
		out.Namespaces = append(out.Namespaces, cap)
	}
	out.Fingerprint = digest(fingerprints)
	return out, nil
}

type AssignableSubject struct {
	Subject     string `json:"subject"`
	DisplayName string `json:"displayName"`
}

// AssignableSubjects is for NEW bindings, never a prerequisite for creating or
// re-enabling a member or for revoking an old/dormant binding.
func (s *Service) AssignableSubjects(ctx context.Context, tenant, roleID string, limit, offset int) ([]AssignableSubject, error) {
	out := []AssignableSubject{}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return out, ErrInvalid
	}
	db := s.db.WithContext(ctx)
	n, err := s.space(db, tenant, false)
	if err != nil {
		return out, err
	}
	if err = s.management(ctx, db, n, "bindings", "write"); err != nil {
		return out, err
	}
	p, _ := identity.FromContext(ctx)
	role, err := s.role(db, n.ID, roleID)
	if err != nil {
		return out, err
	}
	if role.Deleted || !role.Enabled {
		return out, ErrInvalid
	}
	if err = s.delegation(db, n, p.Subject, "binding", []Role{role}); err != nil {
		return out, err
	}
	q := db.Table("sys_users u").Select("'gva:' || u.uuid AS subject, u.nick_name AS display_name").Where("u.enable=1 AND u.deleted_at IS NULL AND u.uuid<>?", strings.TrimPrefix(p.Subject, "gva:"))
	q = q.Where("(SELECT COUNT(*) FROM sys_users other WHERE other.uuid=u.uuid AND other.enable=1 AND other.deleted_at IS NULL)=1")
	if n.Kind == "tenant" {
		q = q.Joins("JOIN starter_memberships m ON m.subject='gva:' || u.uuid AND m.tenant_id=? AND m.enabled=TRUE", tenant)
	}
	err = q.Order("u.uuid").Limit(limit).Offset(offset).Scan(&out).Error
	return out, err
}
