package access

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProfileInput struct {
	RoleID              string            `json:"roleId"`
	Version             int64             `json:"version"`
	Grants              map[string]string `json:"grants"`
	AdministrativeRoles []string          `json:"administrativeRoles"`
	CanEditRoles        bool              `json:"canEditRoles"`
	CanBindRoles        bool              `json:"canBindRoles"`
	MembershipRead      string            `json:"membershipRead"`
	MembershipWrite     string            `json:"membershipWrite"`
}
type ManagerInput struct {
	Subject string `json:"subject"`
	Enabled bool   `json:"enabled"`
}
type Plan struct {
	Format           string         `json:"format"`
	Tenant           string         `json:"tenant"`
	ExpectedRevision int64          `json:"expectedRevision"`
	Bootstrap        bool           `json:"bootstrap"`
	Members          []MemberInput  `json:"members"`
	Roles            []RoleInput    `json:"roles"`
	Profiles         []ProfileInput `json:"profiles"`
	Bindings         []BindingInput `json:"bindings"`
	Managers         []ManagerInput `json:"managers"`
}
type PlanReport struct {
	Format      string   `json:"format"`
	PlanSHA256  string   `json:"planSha256"`
	CatalogHash string   `json:"catalogHash"`
	Namespace   Space    `json:"namespace"`
	Changes     []Report `json:"changes"`
	Applied     bool     `json:"applied"`
}

func (s *Service) RunPlan(ctx context.Context, data []byte, sha string, apply bool) (PlanReport, error) {
	report := PlanReport{Format: "starter-access-review/v1", PlanSHA256: fmt.Sprintf("%x", sha256.Sum256(data)), CatalogHash: s.catalog.Hash(), Changes: []Report{}}
	var in Plan
	if err := httpinput.Decode(data, &in); err != nil {
		return report, ErrInvalid
	}
	if in.Format != "starter-access-plan/v1" || in.Tenant != "" && !ValidTenant(in.Tenant) || len(data) > 1024*1024 {
		return report, ErrInvalid
	}
	if apply && (sha == "" || sha != report.PlanSHA256) {
		return report, ErrConflict
	}
	if err := s.catalog.Validate(); err != nil {
		return report, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(71463022002)").Error; err != nil {
				return err
			}
		}
		n, err := s.space(tx, in.Tenant, false)
		expectedLockedRevision := in.ExpectedRevision
		if errors.Is(err, ErrNotFound) {
			if !in.Bootstrap || in.ExpectedRevision != 0 {
				return ErrConflict
			}
			kind := "tenant"
			if in.Tenant == "" {
				kind = "platform"
			}
			n = Space{ID: Namespace(in.Tenant), Kind: kind, TenantID: in.Tenant, Version: 1, Revision: 1}
			if err = tx.Create(&n).Error; err != nil {
				return err
			}
			// ExpectedRevision=0 names absence. This transaction exclusively
			// inserted the initial row; its first locked revision must be 1.
			expectedLockedRevision = 1
		} else if err != nil {
			return err
		} else if in.ExpectedRevision != n.Revision || in.Bootstrap && n.Bootstrapped {
			return ErrConflict
		}
		n, err = s.space(tx, in.Tenant, true)
		if err != nil {
			return err
		}
		// A preflight read can become stale while waiting for the row lock.
		// Check/apply must both reject that state before any plan mutation.
		if n.Revision != expectedLockedRevision || in.Bootstrap && n.Bootstrapped {
			return ErrConflict
		}
		for _, v := range in.Members {
			before, after, e := s.writeMember(ctx, tx, n, v, "operator:starterctl", true)
			if e != nil {
				return e
			}
			report.Changes = append(report.Changes, Report{Before: before, After: after})
		}
		for _, v := range in.Roles {
			before, after, holders, e := s.writeRole(tx, n, v, "operator:starterctl", true)
			if e != nil {
				return e
			}
			report.Changes = append(report.Changes, Report{Before: before, After: after, Holders: holders})
		}
		for _, v := range in.Profiles {
			r, e := s.role(tx, n.ID, v.RoleID)
			if e != nil {
				return e
			}
			if !r.Administrative || !validScope(v.MembershipRead) || !validScope(v.MembershipWrite) {
				return ErrInvalid
			}
			for k, rng := range v.Grants {
				p, ok := s.catalog.Permission(k)
				if !ok || !contains(p.Ranges, rng) || strings.HasPrefix(k, "access.") {
					return ErrInvalid
				}
				if n.Kind == "platform" {
					return ErrInvalid
				}
			}
			for _, id := range v.AdministrativeRoles {
				other, e := s.role(tx, n.ID, id)
				if e != nil || !other.Administrative || other.Deleted {
					return ErrInvalid
				}
			}
			var old Profile
			res := tx.Where("role_id=?", v.RoleID).Take(&old)
			if res.Error != nil && !errors.Is(res.Error, gorm.ErrRecordNotFound) {
				return res.Error
			}
			if res.Error == nil {
				if e = old.decode(); e != nil {
					return e
				}
			}
			if old.Version != v.Version {
				return ErrConflict
			}
			p := Profile{RoleID: v.RoleID, Namespace: n.ID, CanEditRoles: v.CanEditRoles, CanBindRoles: v.CanBindRoles, MembershipRead: v.MembershipRead, MembershipWrite: v.MembershipWrite, Version: v.Version + 1, Grants: v.Grants, AdministrativeRoles: v.AdministrativeRoles}
			p.encode()
			if e = tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "role_id"}}, DoUpdates: clause.AssignmentColumns([]string{"grants_json", "administrative_roles_json", "can_edit_roles", "can_bind_roles", "membership_read", "membership_write", "version"})}).Omit("Grants", "AdministrativeRoles").Create(&p).Error; e != nil {
				return e
			}
			holders := []Binding{}
			if e = tx.Where("namespace=? AND role_id=?", n.ID, v.RoleID).Order("subject,id").Find(&holders).Error; e != nil {
				return e
			}
			report.Changes = append(report.Changes, Report{Before: old, After: p, Holders: holders})
		}
		for _, v := range in.Bindings {
			before, after, e := s.writeBindings(tx, n, v, "operator:starterctl", true)
			if e != nil {
				return e
			}
			report.Changes = append(report.Changes, Report{Before: before, After: after})
		}
		for _, v := range in.Managers {
			if err = s.writeManager(tx, n, v.Subject, v.Enabled); err != nil {
				return err
			}
			report.Changes = append(report.Changes, Report{After: v})
		}
		if in.Bootstrap {
			n.Bootstrapped = true
			n.Version++
			if err = tx.Model(&Space{}).Where("id=?", n.ID).Updates(map[string]any{"bootstrapped": true, "version": n.Version}).Error; err != nil {
				return err
			}
		}
		if err = s.lastAdmins(tx, n); err != nil {
			return err
		}
		if err = s.record(tx, n, "operator:starterctl", "plan", nil, report.Changes, report.PlanSHA256); err != nil {
			return err
		}
		n.Revision++
		report.Namespace = n
		if !apply {
			return previewRollback
		}
		report.Applied = true
		return nil
	})
	if errors.Is(err, previewRollback) {
		err = nil
	}
	return report, err
}
