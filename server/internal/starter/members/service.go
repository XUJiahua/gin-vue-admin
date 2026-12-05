// Package members implements explicit, tenant-scoped membership administration.
// It does not interpret legacy roles or grant management/platform identities.
package members

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrForbidden = errors.New("member management denied")
	ErrInvalid   = errors.New("invalid membership request or shared policy acknowledgement")
	ErrNotFound  = errors.New("membership not found")
	ErrConflict  = errors.New("membership changed or already exists; refresh and retry")
)

type Record struct {
	TenantID   string `json:"tenantId" gorm:"primaryKey"`
	Subject    string `json:"subject" gorm:"primaryKey"`
	ReadScope  string `json:"readScope"`
	WriteScope string `json:"writeScope"`
	Version    int64  `json:"version"`
}

func (Record) TableName() string { return "starter_memberships" }

type Manager struct {
	TenantID  string `gorm:"primaryKey"`
	Subject   string `gorm:"primaryKey"`
	Enabled   bool
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Manager) TableName() string { return "starter_membership_managers" }

type Values struct {
	ReadScope       string `json:"readScope"`
	WriteScope      string `json:"writeScope"`
	AckSharedPolicy bool   `json:"ackSharedPolicy"`
}
type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }
func validSubject(subject string) bool {
	id, err := uuid.Parse(strings.TrimPrefix(subject, "gva:"))
	return err == nil && id != uuid.Nil && subject == "gva:"+id.String()
}
func validValues(v Values) bool {
	return projects.ValidScope(v.ReadScope) && projects.ValidScope(v.WriteScope) && v.AckSharedPolicy
}
func liveAccount(ctx context.Context, db *gorm.DB, subject string) error {
	if !validSubject(subject) {
		return ErrInvalid
	}
	var count int64
	if err := db.WithContext(ctx).Table("sys_users").Where("uuid = ? AND enable = ? AND deleted_at IS NULL", strings.TrimPrefix(subject, "gva:"), 1).Count(&count).Error; err != nil {
		return err
	}
	if count != 1 {
		return ErrInvalid
	}
	return nil
}
func verified(ctx context.Context, db *gorm.DB) (identity.Principal, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return p, err
	}
	if err = liveAccount(ctx, db, p.Subject); errors.Is(err, ErrInvalid) {
		return p, identity.ErrUnauthenticated
	}
	return p, err
}
func access(ctx context.Context, db *gorm.DB, tenant string) (identity.Principal, error) {
	p, err := verified(ctx, db)
	if err != nil {
		return p, err
	}
	if !projects.ValidTenant(tenant) {
		return p, ErrInvalid
	}
	var m Manager
	if err = db.WithContext(ctx).Where("tenant_id = ? AND subject = ? AND enabled = ?", tenant, p.Subject, true).Take(&m).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return p, ErrForbidden
	}
	return p, err
}

func audit(tx *gorm.DB, tenant, actor, action, subject string) error {
	return tx.Create(&projects.AuditEvent{ID: uuid.NewString(), TenantID: tenant, Actor: actor, Action: action, ResourceID: subject, CreatedAt: time.Now().UTC()}).Error
}
func (s *Service) ManagedTenants(ctx context.Context) ([]string, error) {
	p, err := verified(ctx, s.db)
	if err != nil {
		return nil, err
	}
	rows := []string{}
	err = s.db.WithContext(ctx).Model(&Manager{}).Where("subject = ? AND enabled = ?", p.Subject, true).Order("tenant_id").Pluck("tenant_id", &rows).Error
	return rows, err
}
func (s *Service) List(ctx context.Context, tenant string, limit, offset int) ([]Record, error) {
	if _, err := access(ctx, s.db, tenant); err != nil {
		return nil, err
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, ErrInvalid
	}
	rows := []Record{}
	err := s.db.WithContext(ctx).Where("tenant_id = ?", tenant).Order("subject").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}
func (s *Service) Create(ctx context.Context, tenant, subject string, v Values) (Record, error) {
	var row Record
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := access(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if !validValues(v) {
			return ErrInvalid
		}
		if err = liveAccount(ctx, tx, subject); err != nil {
			return err
		}
		row = Record{TenantID: tenant, Subject: subject, ReadScope: v.ReadScope, WriteScope: v.WriteScope, Version: 1}
		inserted := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
		if inserted.Error != nil {
			return inserted.Error
		}
		if inserted.RowsAffected != 1 {
			return ErrConflict
		}
		return audit(tx, tenant, p.Subject, "membership.create", subject)
	})
	return row, err
}
func (s *Service) Update(ctx context.Context, tenant, subject string, v Values, version int64) (Record, error) {
	return s.change(ctx, tenant, subject, v, version, false)
}
func (s *Service) Revoke(ctx context.Context, tenant, subject string, version int64, ack bool) (Record, error) {
	return s.change(ctx, tenant, subject, Values{ReadScope: "none", WriteScope: "none", AckSharedPolicy: ack}, version, true)
}
func (s *Service) change(ctx context.Context, tenant, subject string, v Values, version int64, revoke bool) (Record, error) {
	var row Record
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := access(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if !validSubject(subject) || !validValues(v) || version < 1 {
			return ErrInvalid
		}
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id = ? AND subject = ?", tenant, subject).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Version != version {
			return ErrConflict
		}
		// Revocation remains possible for disabled/deleted accounts. Any regrant must
		// resolve to exactly one active local account, without a global user directory.
		if v.ReadScope != "none" || v.WriteScope != "none" {
			if err = liveAccount(ctx, tx, subject); err != nil {
				return err
			}
		}
		result := tx.Model(&Record{}).Where("tenant_id = ? AND subject = ? AND version = ?", tenant, subject, version).Updates(map[string]interface{}{"read_scope": v.ReadScope, "write_scope": v.WriteScope, "version": version + 1})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		row.ReadScope = v.ReadScope
		row.WriteScope = v.WriteScope
		row.Version = version + 1
		action := "membership.update"
		if revoke {
			action = "membership.revoke"
		}
		return audit(tx, tenant, p.Subject, action, subject)
	})
	return row, err
}

// SetManager is an offline operator command, absent from HTTP. A manager grant is
// distinct from data scopes, platform identities, and legacy roles.
func SetManager(ctx context.Context, db *gorm.DB, tenant, subject string, enabled bool) error {
	if !projects.ValidTenant(tenant) || !validSubject(subject) {
		return ErrInvalid
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if enabled {
			if err := liveAccount(ctx, tx, subject); err != nil {
				return fmt.Errorf("manager grant requires one enabled local account: %w", err)
			}
		}
		now := time.Now().UTC()
		row := Manager{TenantID: tenant, Subject: subject, Enabled: enabled, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "tenant_id"}, {Name: "subject"}}, DoUpdates: clause.Assignments(map[string]interface{}{"enabled": enabled, "version": gorm.Expr("starter_membership_managers.version + 1"), "updated_at": now})}).Create(&row).Error; err != nil {
			return err
		}
		action := "membership.manager.revoke"
		if enabled {
			action = "membership.manager.grant"
		}
		return audit(tx, tenant, "operator:starterctl", action, subject)
	})
}
