package access

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Service struct {
	db      *gorm.DB
	catalog Catalog
}

func New(db *gorm.DB, c Catalog) *Service { return &Service{db, c} }
func digest(v any) string                 { return fmt.Sprintf("%x", sha256.Sum256([]byte(stringJSON(v)))) }

var previewRollback = errors.New("preview rollback")

func (s *Service) space(tx *gorm.DB, tenant string, lock bool) (Space, error) {
	var n Space
	if tenant != "" && !ValidTenant(tenant) {
		return n, ErrInvalid
	}
	q := tx
	if lock && tx.Dialector.Name() == "postgres" {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Where("id=?", Namespace(tenant)).Take(&n).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return n, ErrNotFound
	} else if err != nil {
		return n, err
	}
	if lock {
		r := tx.Model(&Space{}).Where("id=? AND revision=?", n.ID, n.Revision).Update("revision", n.Revision+1)
		if r.Error != nil {
			return n, r.Error
		}
		if r.RowsAffected != 1 {
			return n, ErrConflict
		}
	}
	return n, nil
}
func (s *Service) management(ctx context.Context, tx *gorm.DB, n Space, kind, verb string) error {
	spec := ModuleSpec{}
	for _, m := range s.catalog.Modules {
		if m.ID == "access"+n.Kind {
			spec = m
		}
	}
	keys := []string{"access." + n.Kind + "." + kind + ".read"}
	if verb == "write" {
		keys = append(keys, "access."+n.Kind+"."+kind+".write")
		if kind == "bindings" {
			keys = append(keys, "access."+n.Kind+".roles.read")
		}
	}
	_, err := NewGuard(tx, spec).AuthorizeAll(ctx, n.TenantID, keys)
	return err
}
func (s *Service) live(tx *gorm.DB, subject string) error {
	uid, err := SubjectUUID(subject)
	if err != nil {
		return err
	}
	var count int64
	if err = tx.Table("sys_users").Where("uuid=? AND enable=1 AND deleted_at IS NULL", uid).Count(&count).Error; err != nil {
		return err
	}
	if count != 1 {
		return ErrInvalid
	}
	return nil
}
func (s *Service) member(tx *gorm.DB, tenant, subject string) (Membership, error) {
	var m Membership
	err := tx.Where("tenant_id=? AND subject=?", tenant, subject).Take(&m).Error
	return m, err
}
func (s *Service) role(tx *gorm.DB, n, id string) (Role, error) {
	var r Role
	if err := tx.Where("namespace=? AND id=?", n, id).Take(&r).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return r, ErrNotFound
	} else if err != nil {
		return r, err
	}
	grants := []Grant{}
	if err := tx.Where("role_id=? AND enabled=TRUE", r.ID).Find(&grants).Error; err != nil {
		return r, err
	}
	r.Permissions = map[string]string{}
	for _, g := range grants {
		r.Permissions[g.PermissionKey] = g.DataRange
	}
	if r.Administrative {
		var p Profile
		e := tx.Where("role_id=? AND namespace=?", r.ID, n).Take(&p).Error
		if e == nil {
			if e = p.decode(); e != nil {
				return r, e
			}
			r.Profile = &p
		} else if !errors.Is(e, gorm.ErrRecordNotFound) {
			return r, e
		}
	}
	return r, nil
}
func (s *Service) profiles(tx *gorm.DB, n Space, subject string) ([]Profile, error) {
	rows := []Profile{}
	q := tx.Table("starter_access_profiles p").Select("p.*").Joins("JOIN starter_access_roles r ON r.id=p.role_id AND r.namespace=p.namespace AND r.enabled=TRUE AND r.deleted=FALSE AND r.administrative=TRUE").Joins("JOIN starter_access_bindings b ON b.role_id=r.id AND b.namespace=r.namespace AND b.enabled=TRUE").Where("p.namespace=? AND b.subject=?", n.ID, subject)
	if n.Kind == "tenant" {
		q = q.Joins("JOIN starter_memberships m ON m.tenant_id=? AND m.subject=b.subject AND m.enabled=TRUE AND m.generation=b.membership_generation", n.TenantID)
	} else {
		q = q.Where("b.membership_generation=0")
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		if err := rows[i].decode(); err != nil {
			return nil, err
		}
	}
	return rows, nil
}
func covers(p Profile, r Role) bool {
	if r.Administrative {
		return contains(p.AdministrativeRoles, r.ID)
	}
	for key, v := range r.Permissions {
		if Rank(p.Grants[key]) < Rank(v) {
			return false
		}
	}
	return true
}
func (s *Service) delegation(tx *gorm.DB, n Space, actor, op string, roles []Role) error {
	ps, err := s.profiles(tx, n, actor)
	if err != nil {
		return err
	}
	for _, p := range ps {
		if op == "role" && !p.CanEditRoles || op == "binding" && !p.CanBindRoles {
			continue
		}
		ok := true
		for _, r := range roles {
			ok = ok && covers(p, r)
		}
		if ok {
			return nil
		}
	}
	return ErrForbidden
}
func (s *Service) validateRole(n Space, r Role) error {
	if !utf8.ValidString(r.Name) || len(strings.TrimSpace(r.Name)) == 0 || utf8.RuneCountInString(r.Name) > 100 || utf8.RuneCountInString(r.Description) > 500 || len(r.Permissions) > 256 {
		return ErrInvalid
	}
	for key, v := range r.Permissions {
		p, ok := s.catalog.Permission(key)
		if !ok || !contains(p.Ranges, v) {
			return ErrInvalid
		}
		isAccess := strings.HasPrefix(key, "access.")
		if isAccess != r.Administrative && !(r.Administrative && strings.HasPrefix(key, "members.")) {
			return ErrInvalid
		}
		if n.Kind == "platform" {
			if !strings.HasPrefix(key, "access.platform.") || v != "platform" {
				return ErrInvalid
			}
		} else if strings.HasPrefix(key, "access.platform.") || v == "platform" {
			return ErrInvalid
		}
	}
	return nil
}
func (s *Service) writeRole(tx *gorm.DB, n Space, in RoleInput, actor string, operator bool) (any, Role, []Binding, error) {
	var old Role
	var err error
	create := in.ID == "" || operator && in.Version == 0
	if create {
		if in.Version != 0 || in.Deleted {
			return nil, old, nil, ErrInvalid
		}
		if in.ID == "" {
			in.ID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(n.ID+":"+fmt.Sprint(n.Revision)+":"+strings.ToLower(strings.TrimSpace(in.Name)))).String()
		} else {
			id, e := uuid.Parse(in.ID)
			if e != nil || id == uuid.Nil || id.String() != in.ID {
				return nil, old, nil, ErrInvalid
			}
			var count int64
			if e = tx.Model(&Role{}).Where("id=?", in.ID).Count(&count).Error; e != nil {
				return nil, old, nil, e
			}
			if count != 0 {
				return nil, old, nil, ErrConflict
			}
		}
	} else {
		old, err = s.role(tx, n.ID, in.ID)
		if err != nil {
			return nil, old, nil, err
		}
		if old.Version != in.Version || old.Deleted {
			return nil, old, nil, ErrConflict
		}
		if !operator && (old.Administrative || in.Administrative) {
			return nil, old, nil, ErrForbidden
		}
	}
	if create && in.Administrative && !operator {
		return nil, old, nil, ErrForbidden
	}
	r := Role{ID: in.ID, Namespace: n.ID, Name: strings.TrimSpace(in.Name), CanonicalName: strings.ToLower(strings.TrimSpace(in.Name)), Description: in.Description, Administrative: in.Administrative, Enabled: in.Enabled, Deleted: in.Deleted, Version: in.Version + 1, Permissions: in.Permissions}
	var duplicate int64
	if err = tx.Model(&Role{}).Where("namespace=? AND canonical_name=? AND deleted=FALSE AND id<>?", n.ID, r.CanonicalName, r.ID).Count(&duplicate).Error; err != nil {
		return old, r, nil, err
	}
	if duplicate != 0 && !r.Deleted {
		return old, r, nil, ErrConflict
	}
	if err = s.validateRole(n, r); err != nil {
		return nil, r, nil, err
	}
	holders := []Binding{}
	if !create {
		if err = tx.Where("namespace=? AND role_id=?", n.ID, r.ID).Order("subject,id").Find(&holders).Error; err != nil {
			return old, r, nil, err
		}
	}
	if len(holders) > 1000 && !operator {
		return old, r, holders, ErrInvalid
	}
	if !operator {
		roles := []Role{r}
		if !create {
			roles = append(roles, old)
		}
		if err = s.delegation(tx, n, actor, "role", roles); err != nil {
			return old, r, holders, err
		}
		for _, b := range holders {
			if b.Subject == actor {
				if !old.Enabled && r.Enabled && !r.Deleted {
					return old, r, holders, ErrForbidden
				}
				for k, v := range r.Permissions {
					if Rank(v) > Rank(old.Permissions[k]) && !r.Deleted {
						return old, r, holders, ErrForbidden
					}
				}
			}
		}
	}
	if create {
		err = tx.Omit("Permissions", "Profile").Create(&r).Error
	} else {
		result := tx.Model(&Role{}).Where("id=? AND namespace=? AND version=?", r.ID, n.ID, in.Version).Updates(map[string]any{"name": r.Name, "canonical_name": r.CanonicalName, "description": r.Description, "enabled": r.Enabled, "deleted": r.Deleted, "administrative": r.Administrative, "version": r.Version})
		err = result.Error
		if err == nil && result.RowsAffected != 1 {
			err = ErrConflict
		}
	}
	if err != nil {
		return old, r, holders, err
	}
	if err = tx.Model(&Grant{}).Where("role_id=?", r.ID).Update("enabled", false).Error; err != nil {
		return old, r, holders, err
	}
	for _, key := range sortedKeys(r.Permissions) {
		g := Grant{r.ID, key, r.Permissions[key], true}
		if err = tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "role_id"}, {Name: "permission_key"}}, DoUpdates: clause.Assignments(map[string]any{"data_range": g.DataRange, "enabled": true})}).Create(&g).Error; err != nil {
			return old, r, holders, err
		}
	}
	return old, r, holders, nil
}
func bindingHash(rows []Binding) string { return digest(rows) }
func (s *Service) bindingRows(tx *gorm.DB, n, subject string) ([]Binding, error) {
	rows := []Binding{}
	err := tx.Where("namespace=? AND subject=?", n, subject).Order("role_id").Find(&rows).Error
	return rows, err
}
func (s *Service) writeBindings(tx *gorm.DB, n Space, in BindingInput, actor string, operator bool) ([]Binding, []Binding, error) {
	if _, err := SubjectUUID(in.Subject); err != nil {
		return nil, nil, err
	}
	old, err := s.bindingRows(tx, n.ID, in.Subject)
	if err != nil {
		return nil, nil, err
	}
	if bindingHash(old) != in.SetHash {
		return old, nil, ErrConflict
	}
	wanted := map[string]bool{}
	refresh := map[string]bool{}
	for _, b := range in.Items {
		if _, ok := wanted[b.RoleID]; ok {
			return old, nil, ErrInvalid
		}
		wanted[b.RoleID] = b.Enabled
		if b.Reauthorize && !b.Enabled {
			return old, nil, ErrInvalid
		}
		refresh[b.RoleID] = b.Reauthorize
	}
	existing := map[string]Binding{}
	for _, b := range old {
		existing[b.RoleID] = b
		if _, ok := wanted[b.RoleID]; !ok {
			wanted[b.RoleID] = false
		}
	}
	changed := []Binding{}
	roles := []Role{}
	gen := int64(0)
	var m Membership
	if n.Kind == "tenant" {
		m, err = s.member(tx, n.TenantID, in.Subject)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return old, nil, err
		}
		gen = m.Generation
	}
	for _, id := range sortedBoolKeys(wanted) {
		enabled := wanted[id]
		b, exists := existing[id]
		if exists && b.Enabled == enabled && (!refresh[id] || b.MembershipGeneration == gen) {
			continue
		}
		if !exists && !enabled {
			continue
		}
		r, e := s.role(tx, n.ID, id)
		if e != nil {
			return old, nil, e
		}
		roles = append(roles, r)
		if enabled {
			if r.Deleted || !r.Enabled {
				return old, nil, ErrInvalid
			}
			if e = s.live(tx, in.Subject); e != nil {
				return old, nil, e
			}
			if n.Kind == "tenant" && (!m.Enabled || gen < 1) {
				return old, nil, ErrForbidden
			}
			if !operator && in.Subject == actor {
				return old, nil, ErrForbidden
			}
		}
		if !exists {
			b = Binding{ID: uuid.NewString(), Namespace: n.ID, Subject: in.Subject, RoleID: id}
		}
		b.Enabled = enabled
		if enabled {
			b.MembershipGeneration = gen
		}
		b.Version++
		changed = append(changed, b)
	}
	if len(changed) > 1000 && !operator {
		return old, nil, ErrInvalid
	}
	if !operator {
		if err = s.delegation(tx, n, actor, "binding", roles); err != nil {
			return old, nil, err
		}
	}
	for _, b := range changed {
		if _, ok := existing[b.RoleID]; !ok {
			err = tx.Create(&b).Error
		} else {
			res := tx.Model(&Binding{}).Where("id=? AND version=?", b.ID, b.Version-1).Updates(map[string]any{"enabled": b.Enabled, "membership_generation": b.MembershipGeneration, "version": b.Version})
			err = res.Error
			if err == nil && res.RowsAffected != 1 {
				err = ErrConflict
			}
		}
		if err != nil {
			return old, nil, err
		}
	}
	rows, err := s.bindingRows(tx, n.ID, in.Subject)
	return old, rows, err
}
func sortedBoolKeys(m map[string]bool) []string {
	v := map[string]string{}
	for k := range m {
		v[k] = ""
	}
	return sortedKeys(v)
}
func (s *Service) record(tx *gorm.DB, n Space, actor, kind string, before, after any, impact string) error {
	action, resource := "access."+kind, n.ID
	if m, ok := after.(Membership); ok {
		resource = m.Subject
		action = "membership.update"
		if m.Version == 1 {
			action = "membership.create"
		} else if !m.Enabled {
			action = "membership.revoke"
		}
	}
	if r, ok := after.(Role); ok {
		resource = r.ID
		action = "access.role.update"
		if r.Version == 1 {
			action = "access.role.create"
		} else if r.Deleted {
			action = "access.role.delete"
		}
	}
	if bindings, ok := after.([]Binding); ok && len(bindings) > 0 {
		resource = bindings[0].Subject
	}
	event := audit.Event{ID: uuid.NewString(), TenantID: n.TenantID, Actor: actor, Action: action, ResourceID: resource, CreatedAt: time.Now().UTC()}
	if err := tx.Create(&event).Error; err != nil {
		return err
	}
	return tx.Create(&Detail{AuditEventID: event.ID, Namespace: n.ID, BeforeJSON: stringJSON(before), AfterJSON: stringJSON(after), ImpactHash: impact, CatalogHash: s.catalog.Hash()}).Error
}
func (s *Service) Mutate(ctx context.Context, tenant string, in Mutation, preview bool) (Report, error) {
	report := Report{Holders: []Binding{}}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		n, err := s.space(tx, tenant, true)
		if err != nil {
			return err
		}
		if in.ExpectedRevision != n.Revision {
			return ErrConflict
		}
		report.Namespace = n
		p, err := identity.FromContext(ctx)
		if err != nil {
			return err
		}
		input := in
		input.PreviewHash = ""
		hash := digest([]any{n, s.catalog.Hash(), input})
		if !preview && in.Kind != "member" && in.PreviewHash != hash {
			return ErrConflict
		}
		report.PreviewHash = hash
		switch in.Kind {
		case "role":
			if in.Role == nil || in.Bindings != nil || in.Member != nil {
				return ErrInvalid
			}
			if err = s.management(ctx, tx, n, "roles", "write"); err != nil {
				return err
			}
			report.Before, report.After, report.Holders, err = s.writeRole(tx, n, *in.Role, p.Subject, false)
		case "bindings":
			if in.Bindings == nil || in.Role != nil || in.Member != nil {
				return ErrInvalid
			}
			if err = s.management(ctx, tx, n, "bindings", "write"); err != nil {
				return err
			}
			var after []Binding
			report.Before, after, err = s.writeBindings(tx, n, *in.Bindings, p.Subject, false)
			report.After = after
			report.SetHash = bindingHash(after)
		case "member":
			if in.Member == nil || in.Role != nil || in.Bindings != nil {
				return ErrInvalid
			}
			report.Before, report.After, err = s.writeMember(ctx, tx, n, *in.Member, p.Subject, false)
		default:
			return ErrInvalid
		}
		if err != nil {
			return err
		}
		if err = s.lastAdmins(tx, n); err != nil {
			return err
		}
		if err = s.record(tx, n, p.Subject, in.Kind, report.Before, report.After, hash); err != nil {
			return err
		}
		if !preview {
			report.Namespace.Revision++
		}
		if preview {
			return previewRollback
		}
		return nil
	})
	if errors.Is(err, previewRollback) {
		err = nil
	}
	return report, err
}
func (s *Service) ReadRoles(ctx context.Context, tenant string) (RoleList, error) {
	out := RoleList{Roles: []Role{}, Permissions: []Permission{}, CatalogHash: s.catalog.Hash()}
	n, err := s.space(s.db.WithContext(ctx), tenant, false)
	if err != nil {
		return out, err
	}
	out.Namespace = n
	if err = s.management(ctx, s.db.WithContext(ctx), n, "roles", "read"); err != nil {
		return out, err
	}
	rows := []Role{}
	if err = s.db.Where("namespace=? AND deleted=FALSE", n.ID).Order("canonical_name").Find(&rows).Error; err != nil {
		return out, err
	}
	for _, r := range rows {
		r, err = s.role(s.db, n.ID, r.ID)
		if err != nil {
			return out, err
		}
		out.Roles = append(out.Roles, r)
	}
	for _, m := range s.catalog.Modules {
		for _, p := range m.Permissions {
			if tenant == "" && strings.HasPrefix(p.Key, "access.platform.") || tenant != "" && !strings.HasPrefix(p.Key, "access.platform.") {
				out.Permissions = append(out.Permissions, p)
			}
		}
	}
	return out, nil
}
func (s *Service) ReadBindings(ctx context.Context, tenant, subject string) (BindingList, error) {
	out := BindingList{Subject: subject, Bindings: []Binding{}}
	n, err := s.space(s.db.WithContext(ctx), tenant, false)
	if err != nil {
		return out, err
	}
	out.Namespace = n
	if err = s.management(ctx, s.db.WithContext(ctx), n, "bindings", "read"); err != nil {
		return out, err
	}
	if _, err = SubjectUUID(subject); err != nil {
		return out, err
	}
	out.Bindings, err = s.bindingRows(s.db.WithContext(ctx), n.ID, subject)
	out.SetHash = bindingHash(out.Bindings)
	if tenant != "" {
		m, e := s.member(s.db.WithContext(ctx), tenant, subject)
		if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
			return out, e
		}
		if e == nil {
			out.Membership = &m
		}
	}
	return out, err
}

// DecodePlan uses the same strict input boundary as HTTP; no passwords or credentials belong in access plans.
func decodeJSON(data []byte, v any) error {
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
