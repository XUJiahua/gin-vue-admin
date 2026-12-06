package access

import (
	"context"
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"gorm.io/gorm"
	"time"
)

func (s *Service) memberActor(ctx context.Context, tx *gorm.DB, n Space) error {
	if n.Kind != "tenant" {
		return ErrInvalid
	}
	var spec ModuleSpec
	for _, m := range s.catalog.Modules {
		if m.ID == "members" {
			spec = m
		}
	}
	if _, err := NewGuard(tx, spec).AuthorizeAll(ctx, n.TenantID, []string{"members.read", "members.manage"}); err != nil {
		return err
	}
	p, _ := identity.FromContext(ctx)
	var count int64
	if err := tx.Table("starter_membership_managers").Where("tenant_id=? AND subject=? AND enabled=TRUE", n.TenantID, p.Subject).Count(&count).Error; err != nil {
		return err
	}
	if count != 1 {
		return ErrForbidden
	}
	return nil
}

// effectiveAt evaluates an explicit membership post-image under the already locked
// namespace. It never enables or rewrites an old-generation binding.
func (s *Service) effectiveAt(tx *gorm.DB, n Space, subject string, m Membership) (map[string]int, error) {
	out := map[string]int{}
	if !m.Enabled {
		return out, nil
	}
	grants := []Grant{}
	err := tx.Table("starter_access_role_permissions p").Select("p.*").Joins("JOIN starter_access_roles r ON r.id=p.role_id AND r.enabled=TRUE AND r.deleted=FALSE").Joins("JOIN starter_access_bindings b ON b.role_id=r.id AND b.namespace=r.namespace AND b.enabled=TRUE").Where("b.namespace=? AND b.subject=? AND b.membership_generation=? AND p.enabled=TRUE", n.ID, subject, m.Generation).Find(&grants).Error
	if err != nil {
		return nil, err
	}
	for _, g := range grants {
		p, ok := s.catalog.Permission(g.PermissionKey)
		if !ok || !contains(p.Ranges, g.DataRange) {
			continue
		}
		v := Rank(g.DataRange)
		if p.Mode == "read" && v > Rank(m.ReadScope) {
			v = Rank(m.ReadScope)
		}
		if p.Mode == "write" && v > Rank(m.WriteScope) {
			v = Rank(m.WriteScope)
		}
		if v > out[p.Key] {
			out[p.Key] = v
		}
	}
	return out, nil
}
func (s *Service) writeMember(ctx context.Context, tx *gorm.DB, n Space, in MemberInput, actor string, operator bool) (Membership, Membership, error) {
	old := Membership{}
	if n.Kind != "tenant" || !validScope(in.ReadScope) || !validScope(in.WriteScope) || (!in.Enabled && (in.ReadScope != "none" || in.WriteScope != "none")) {
		return old, old, ErrInvalid
	}
	if _, err := SubjectUUID(in.Subject); err != nil {
		return old, old, err
	}
	if !operator {
		if err := s.memberActor(ctx, tx, n); err != nil {
			return old, old, err
		}
	}
	old, err := s.member(tx, n.TenantID, in.Subject)
	create := errors.Is(err, gorm.ErrRecordNotFound)
	if err != nil && !create {
		return old, old, err
	}
	if create && in.Version > 0 {
		return old, old, ErrNotFound
	}
	if create && in.Version != 0 || !create && old.Version != in.Version {
		return old, old, ErrConflict
	}
	if in.Enabled {
		if err = s.live(tx, in.Subject); err != nil {
			return old, old, err
		}
	}
	next := Membership{TenantID: n.TenantID, Subject: in.Subject, Enabled: in.Enabled, ReadScope: in.ReadScope, WriteScope: in.WriteScope, Version: in.Version + 1, Generation: old.Generation}
	if create {
		next.Generation = 1
	}
	if !in.Enabled {
		next.Generation++
	}
	before, err := s.effectiveAt(tx, n, in.Subject, old)
	if err != nil {
		return old, next, err
	}
	after, err := s.effectiveAt(tx, n, in.Subject, next)
	if err != nil {
		return old, next, err
	}
	if create {
		var orphan int64
		if err = tx.Model(&Binding{}).Where("namespace=? AND subject=?", n.ID, in.Subject).Count(&orphan).Error; err != nil {
			return old, next, err
		}
		if orphan != 0 {
			return old, next, ErrConflict
		}
	}
	if !operator {
		if actor == in.Subject && (!old.Enabled && next.Enabled || Rank(next.ReadScope) > Rank(old.ReadScope) || Rank(next.WriteScope) > Rank(old.WriteScope)) {
			return old, next, ErrForbidden
		}
		ps, e := s.profiles(tx, n, actor)
		if e != nil {
			return old, next, e
		}
		covered := false
		for _, p := range ps {
			if !next.Enabled && (Rank(old.ReadScope) > Rank(p.MembershipRead) || Rank(old.WriteScope) > Rank(p.MembershipWrite)) {
				continue
			}
			if Rank(next.ReadScope) > Rank(p.MembershipRead) || Rank(next.WriteScope) > Rank(p.MembershipWrite) {
				continue
			}
			ok := true
			for key, rank := range after {
				if rank > before[key] && rank > Rank(p.Grants[key]) {
					ok = false
				}
			}
			if ok {
				covered = true
				break
			}
		}
		if !covered {
			return old, next, ErrForbidden
		}
	}
	if create {
		err = tx.Create(&next).Error
	} else {
		res := tx.Model(&Membership{}).Where("tenant_id=? AND subject=? AND version=?", n.TenantID, in.Subject, in.Version).Updates(map[string]any{"enabled": next.Enabled, "read_scope": next.ReadScope, "write_scope": next.WriteScope, "generation": next.Generation, "version": next.Version})
		err = res.Error
		if err == nil && res.RowsAffected != 1 {
			err = ErrConflict
		}
	}
	return old, next, err
}
func (s *Service) lastAdmins(tx *gorm.DB, n Space) error {
	if !n.Bootstrapped {
		return nil
	}
	candidates := []string{}
	if err := tx.Table("starter_access_bindings b").Distinct("b.subject").Joins("JOIN starter_access_roles r ON r.id=b.role_id AND r.namespace=b.namespace AND r.administrative=TRUE AND r.enabled=TRUE AND r.deleted=FALSE").Where("b.namespace=? AND b.enabled=TRUE", n.ID).Pluck("b.subject", &candidates).Error; err != nil {
		return err
	}
	admin := false
	manager := n.Kind == "platform"
	for _, subject := range candidates {
		ctx := identity.WithPrincipal(tx.Statement.Context, identity.Principal{Subject: subject})
		if err := s.management(ctx, tx, n, "roles", "write"); err != nil {
			if errors.Is(err, ErrForbidden) || errors.Is(err, identity.ErrUnauthenticated) {
				continue
			}
			return err
		}
		if err := s.management(ctx, tx, n, "bindings", "write"); err != nil {
			if errors.Is(err, ErrForbidden) {
				continue
			}
			return err
		}
		ps, err := s.profiles(tx, n, subject)
		if err != nil {
			return err
		}
		for _, p := range ps {
			if p.CanEditRoles && p.CanBindRoles && contains(p.AdministrativeRoles, p.RoleID) {
				admin = true
			}
		}
	}
	if n.Kind == "tenant" {
		managers := []string{}
		if err := tx.Table("starter_membership_managers").Where("tenant_id=? AND enabled=TRUE", n.TenantID).Pluck("subject", &managers).Error; err != nil {
			return err
		}
		for _, subject := range managers {
			ctx := identity.WithPrincipal(tx.Statement.Context, identity.Principal{Subject: subject})
			if err := s.memberActor(ctx, tx, n); err != nil {
				if errors.Is(err, ErrForbidden) || errors.Is(err, identity.ErrUnauthenticated) {
					continue
				}
				return err
			}
			ps, err := s.profiles(tx, n, subject)
			if err != nil {
				return err
			}
			for _, p := range ps {
				if validScope(p.MembershipRead) && validScope(p.MembershipWrite) && Rank(p.MembershipRead) > 0 && Rank(p.MembershipWrite) > 0 {
					manager = true
				}
			}
		}
	}
	if !admin || !manager {
		return ErrConflict
	}
	return nil
}
func (s *Service) writeManager(tx *gorm.DB, n Space, subject string, enabled bool) error {
	if n.Kind != "tenant" {
		return ErrInvalid
	}
	if _, err := SubjectUUID(subject); err != nil {
		return err
	}
	if enabled {
		if err := s.live(tx, subject); err != nil {
			return err
		}
		m, err := s.member(tx, n.TenantID, subject)
		if err != nil {
			return err
		}
		if !m.Enabled {
			return ErrForbidden
		}
	}
	var old struct {
		Version int64
		Enabled bool
	}
	res := tx.Table("starter_membership_managers").Where("tenant_id=? AND subject=?", n.TenantID, subject).Take(&old)
	if res.Error != nil && !errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return res.Error
	}
	now := time.Now().UTC()
	row := map[string]any{"tenant_id": n.TenantID, "subject": subject, "enabled": enabled, "version": old.Version + 1, "created_at": now, "updated_at": now}
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return tx.Table("starter_membership_managers").Create(row).Error
	}
	r := tx.Table("starter_membership_managers").Where("tenant_id=? AND subject=? AND version=?", n.TenantID, subject, old.Version).Updates(map[string]any{"enabled": enabled, "version": old.Version + 1, "updated_at": now})
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return ErrConflict
	}
	return nil
}

// OperatorMember and OperatorManager share the same namespace locking, last-admin,
// conditional writes and audit as HTTP. They never bootstrap a namespace or add roles.
func (s *Service) OperatorMember(ctx context.Context, tenant, subject, read, write string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		n, err := s.space(tx, tenant, true)
		if err != nil {
			return err
		}
		m, err := s.member(tx, tenant, subject)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		in := MemberInput{subject, read, write, read != "none" || write != "none", m.Version}
		before, after, err := s.writeMember(ctx, tx, n, in, "operator:starterctl", true)
		if err != nil {
			return err
		}
		if err = s.lastAdmins(tx, n); err != nil {
			return err
		}
		return s.record(tx, n, "operator:starterctl", "member", before, after, digest(in))
	})
}
func (s *Service) OperatorManager(ctx context.Context, tenant, subject string, enabled bool) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		n, err := s.space(tx, tenant, true)
		if err != nil {
			return err
		}
		if err = s.writeManager(tx, n, subject, enabled); err != nil {
			return err
		}
		if err = s.lastAdmins(tx, n); err != nil {
			return err
		}
		return s.record(tx, n, "operator:starterctl", "manager", nil, map[string]any{"subject": subject, "enabled": enabled}, digest([]any{subject, enabled}))
	})
}
