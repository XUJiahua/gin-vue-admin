// Package projects is the reference business module. Every data operation requires
// a verified Principal and live tenant membership; authorization precedes pagination.
package projects

import (
	"context"
	"errors"
	authz "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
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
	ErrForbidden  = authz.ErrForbidden
	ErrNotFound   = errors.New("project not found")
	ErrInvalid    = errors.New("invalid request")
	ErrConflict   = errors.New("project changed; reload and retry")
	tenantPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}$`)
)

type Membership struct {
	Enabled    bool   `json:"enabled"`
	Generation int64  `json:"generation"`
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

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

func ValidTenant(s string) bool { return tenantPattern.MatchString(s) }
func ValidScope(s string) bool  { return s == "none" || s == "own" || s == "tenant" }

func access(ctx context.Context, db *gorm.DB, tenant, action string) (identity.Principal, authz.Decision, error) {
	keys := []string{"projects." + action}
	if action == "update" || action == "delete" {
		keys = []string{"projects.read", "projects." + action}
	}
	decision, err := authz.NewGuard(db, authz.CRUDSpec("projects")).AuthorizeAll(ctx, tenant, keys)
	if errors.Is(err, authz.ErrInvalid) {
		err = ErrInvalid
	}
	return decision.Principal(), decision, err
}

func scoped(db *gorm.DB, tenant string, p identity.Principal, decision authz.Decision) *gorm.DB {
	return decision.Constrain(db)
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
	p, scope, err := access(ctx, s.db, tenant, "read")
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
	p, scope, err := access(ctx, s.db, tenant, "read")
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
	return db.Create(&starteraudit.Event{ID: uuid.NewString(), TenantID: tenant, Actor: actor, Action: action, ResourceID: resource, CreatedAt: time.Now().UTC()}).Error
}

func (s *Service) Create(ctx context.Context, tenant, title string) (Project, error) {
	var row Project
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, _, err := access(ctx, tx, tenant, "create")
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
	err := s.mutate(ctx, tenant, id, version, "update", func(tx *gorm.DB, current Project, decision authz.Decision) error {
		clean, err := titleValue(title)
		if err != nil {
			return err
		}
		result := decision.Constrain(tx).Model(&Project{}).Where("id = ? AND tenant_id = ? AND version = ?", id, tenant, version).Updates(map[string]interface{}{"title": clean, "version": version + 1, "updated_at": time.Now().UTC()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		if err := decision.Constrain(tx).Where("id = ? AND tenant_id = ?", id, tenant).Take(&row).Error; err != nil {
			return err
		}
		return audit(tx, tenant, currentActor(ctx), "project.update", id)
	})
	return row, err
}

func currentActor(ctx context.Context) string { p, _ := identity.FromContext(ctx); return p.Subject }

func (s *Service) Delete(ctx context.Context, tenant, id string, version int64) error {
	return s.mutate(ctx, tenant, id, version, "delete", func(tx *gorm.DB, _ Project, decision authz.Decision) error {
		result := decision.Constrain(tx).Where("id = ? AND tenant_id = ? AND version = ?", id, tenant, version).Delete(&Project{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		return audit(tx, tenant, currentActor(ctx), "project.delete", id)
	})
}

func (s *Service) mutate(ctx context.Context, tenant, id string, version int64, action string, run func(*gorm.DB, Project, authz.Decision) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, scope, err := access(ctx, tx, tenant, action)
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
		return run(tx, row, scope)
	})
}

// Grant is an operator-only seed operation, deliberately absent from the HTTP API.
// Use a separate migration/operator credential, never the application database role.
func Grant(ctx context.Context, db *gorm.DB, m Membership) error {
	return authz.New(db, authz.CoreCatalog()).OperatorMember(ctx, m.TenantID, m.Subject, m.ReadScope, m.WriteScope)
}
