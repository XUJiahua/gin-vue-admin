// Package projects is the reference business module. Every data operation requires
// a verified Principal and live tenant membership; authorization precedes pagination.
package projects

import (
	"context"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/requestmeta"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrForbidden  = errors.New("tenant access denied")
	ErrNotFound   = errors.New("project not found")
	ErrInvalid    = errors.New("invalid request")
	ErrConflict   = errors.New("project changed; reload and retry")
	tenantPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}$`)
)

type Membership struct {
	Version    int64  `json:"version" gorm:"default:1"`
	TenantID   string `json:"tenantId" gorm:"primaryKey"`
	Subject    string `json:"-" gorm:"primaryKey"`
	ReadScope  string `json:"readScope"`
	WriteScope string `json:"writeScope"`
}

func (Membership) TableName() string { return "starter_memberships" }

type Project struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	TenantID  string    `json:"tenantId"`
	OwnerID   string    `json:"ownerId"`
	Title     string    `json:"title"`
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Project) TableName() string { return "starter_projects" }

type AuditEvent struct {
	RequestID  string    `json:"requestId"`
	TraceID    string    `json:"traceId"`
	SpanID     string    `json:"spanId"`
	ID         string    `json:"id" gorm:"primaryKey"`
	TenantID   string    `json:"tenantId"`
	Actor      string    `json:"actor"`
	Action     string    `json:"action"`
	ResourceID string    `json:"resourceId"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (a *AuditEvent) BeforeCreate(tx *gorm.DB) error {
	ids := requestmeta.From(tx.Statement.Context)
	a.RequestID = ids.RequestID
	a.TraceID = ids.TraceID
	a.SpanID = ids.SpanID
	return nil
}

func (AuditEvent) TableName() string { return "starter_audit_events" }

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

func ValidTenant(s string) bool { return tenantPattern.MatchString(s) }
func ValidScope(s string) bool  { return s == "none" || s == "own" || s == "tenant" }

func access(ctx context.Context, db *gorm.DB, tenant string, write bool) (identity.Principal, string, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return p, "", err
	}
	if !ValidTenant(tenant) {
		return p, "", ErrInvalid
	}
	var m Membership
	err = db.WithContext(ctx).Where("tenant_id = ? AND subject = ?", tenant, p.Subject).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, "", ErrForbidden
	}
	if err != nil {
		return p, "", err
	}
	scope := m.ReadScope
	if write {
		scope = m.WriteScope
	}
	if scope != "own" && scope != "tenant" {
		return p, "", ErrForbidden
	}
	return p, scope, nil
}

func scoped(db *gorm.DB, tenant string, p identity.Principal, scope string) *gorm.DB {
	q := db.Where("tenant_id = ?", tenant)
	if scope == "own" {
		q = q.Where("owner_id = ?", p.Subject)
	}
	return q
}

func (s *Service) Memberships(ctx context.Context) ([]Membership, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	rows := []Membership{}
	err = s.db.WithContext(ctx).Where("subject = ?", p.Subject).Order("tenant_id").Find(&rows).Error
	return rows, err
}

func (s *Service) List(ctx context.Context, tenant string, limit, offset int) ([]Project, error) {
	p, scope, err := access(ctx, s.db, tenant, false)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, ErrInvalid
	}
	rows := []Project{}
	err = scoped(s.db.WithContext(ctx), tenant, p, scope).Order("id").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}

func (s *Service) Get(ctx context.Context, tenant, id string) (Project, error) {
	p, scope, err := access(ctx, s.db, tenant, false)
	if err != nil {
		return Project{}, err
	}
	var row Project
	err = scoped(s.db.WithContext(ctx), tenant, p, scope).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return row, ErrNotFound
	}
	return row, err
}

func titleValue(title string) (string, error) {
	title = strings.TrimSpace(title)
	if !utf8.ValidString(title) || utf8.RuneCountInString(title) < 1 || utf8.RuneCountInString(title) > 200 {
		return "", ErrInvalid
	}
	return title, nil
}

func audit(db *gorm.DB, tenant, actor, action, resource string) error {
	return db.Create(&AuditEvent{ID: uuid.NewString(), TenantID: tenant, Actor: actor, Action: action, ResourceID: resource, CreatedAt: time.Now().UTC()}).Error
}

func (s *Service) Create(ctx context.Context, tenant, title string) (Project, error) {
	var row Project
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, _, err := access(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		title, err = titleValue(title)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		row = Project{ID: uuid.NewString(), TenantID: tenant, OwnerID: p.Subject, Title: title, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return audit(tx, tenant, p.Subject, "project.create", row.ID)
	})
	return row, err
}

func (s *Service) Update(ctx context.Context, tenant, id, title string, version int64) (Project, error) {
	var row Project
	err := s.mutate(ctx, tenant, id, version, func(tx *gorm.DB, current Project) error {
		clean, err := titleValue(title)
		if err != nil {
			return err
		}
		result := tx.Model(&Project{}).Where("id = ? AND tenant_id = ? AND version = ?", id, tenant, version).Updates(map[string]interface{}{"title": clean, "version": version + 1, "updated_at": time.Now().UTC()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		if err := tx.Where("id = ? AND tenant_id = ?", id, tenant).Take(&row).Error; err != nil {
			return err
		}
		return audit(tx, tenant, currentActor(ctx), "project.update", id)
	})
	return row, err
}

func currentActor(ctx context.Context) string { p, _ := identity.FromContext(ctx); return p.Subject }

func (s *Service) Delete(ctx context.Context, tenant, id string, version int64) error {
	return s.mutate(ctx, tenant, id, version, func(tx *gorm.DB, _ Project) error {
		result := tx.Where("id = ? AND tenant_id = ? AND version = ?", id, tenant, version).Delete(&Project{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		return audit(tx, tenant, currentActor(ctx), "project.delete", id)
	})
}

func (s *Service) mutate(ctx context.Context, tenant, id string, version int64, run func(*gorm.DB, Project) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, scope, err := access(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		if version < 1 {
			return ErrInvalid
		}
		var row Project
		err = scoped(tx, tenant, p, scope).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Version != version {
			return ErrConflict
		}
		return run(tx, row)
	})
}

// Grant is an operator-only seed operation, deliberately absent from the HTTP API.
// Use a separate migration/operator credential, never the application database role.
func Grant(ctx context.Context, db *gorm.DB, m Membership) error {
	if !ValidTenant(m.TenantID) || !strings.HasPrefix(m.Subject, "gva:") || !ValidScope(m.ReadScope) || !ValidScope(m.WriteScope) {
		return ErrInvalid
	}
	parsed, err := uuid.Parse(strings.TrimPrefix(m.Subject, "gva:"))
	if err != nil || parsed == uuid.Nil || m.Subject != "gva:"+parsed.String() {
		return fmt.Errorf("invalid GVA subject")
	}
	m.Version = 1
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "tenant_id"}, {Name: "subject"}}, DoUpdates: clause.Assignments(map[string]interface{}{"read_scope": m.ReadScope, "write_scope": m.WriteScope, "version": gorm.Expr("starter_memberships.version + 1")})}).Create(&m).Error; err != nil {
			return err
		}
		return audit(tx, m.TenantID, "operator:starterctl", "membership.grant", m.Subject)
	})
}
