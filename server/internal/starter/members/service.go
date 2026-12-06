// Package members manages live tenant relationships, independently from role assignment.
package members

import (
	"context"
	"errors"
	authz "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"gorm.io/gorm"
	"time"
)

var (
	ErrForbidden = authz.ErrForbidden
	ErrInvalid   = authz.ErrInvalid
	ErrNotFound  = authz.ErrNotFound
	ErrConflict  = authz.ErrConflict
)

type Record = authz.Membership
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
	Enabled         bool   `json:"enabled"`
	AckSharedPolicy bool   `json:"ackSharedPolicy"`
}
type Service struct {
	db      *gorm.DB
	catalog authz.Catalog
}

func New(db *gorm.DB, catalog authz.Catalog) *Service { return &Service{db: db, catalog: catalog} }
func membersSpec() authz.ModuleSpec {
	for _, m := range authz.CoreCatalog().Modules {
		if m.ID == "members" {
			return m
		}
	}
	panic("members spec missing")
}
func access(ctx context.Context, db *gorm.DB, tenant string) (identity.Principal, error) {
	d, err := authz.NewGuard(db, membersSpec()).AuthorizeAll(ctx, tenant, []string{"members.read"})
	if err != nil {
		return identity.Principal{}, err
	}
	p := d.Principal()
	var count int64
	err = db.WithContext(ctx).Model(&Manager{}).Where("tenant_id=? AND subject=? AND enabled=TRUE", tenant, p.Subject).Count(&count).Error
	if err != nil {
		return p, err
	}
	if count != 1 {
		return p, ErrForbidden
	}
	return p, nil
}
func (s *Service) ManagedTenants(ctx context.Context) ([]string, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	tenants := []string{}
	if err = s.db.WithContext(ctx).Model(&Manager{}).Where("subject=? AND enabled=TRUE", p.Subject).Order("tenant_id").Pluck("tenant_id", &tenants).Error; err != nil {
		return nil, err
	}
	out := []string{}
	for _, tenant := range tenants {
		if _, err = access(ctx, s.db, tenant); err == nil {
			out = append(out, tenant)
		} else if !errors.Is(err, ErrForbidden) {
			return nil, err
		}
	}
	return out, nil
}
func (s *Service) List(ctx context.Context, tenant string, limit, offset int) ([]Record, error) {
	if _, err := access(ctx, s.db, tenant); err != nil {
		return nil, err
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, ErrInvalid
	}
	rows := []Record{}
	err := s.db.WithContext(ctx).Where("tenant_id=?", tenant).Order("subject").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}
func (s *Service) change(ctx context.Context, tenant, subject string, v Values, version int64) (Record, error) {
	if _, err := identity.FromContext(ctx); err != nil {
		return Record{}, err
	}
	if !authz.ValidTenant(tenant) {
		return Record{}, ErrInvalid
	}
	if !v.AckSharedPolicy {
		return Record{}, ErrInvalid
	}
	var n authz.Space
	if err := s.db.WithContext(ctx).Where("id=?", authz.Namespace(tenant)).Take(&n).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Record{}, ErrForbidden
		}
		return Record{}, err
	}
	change := authz.Mutation{Kind: "member", ExpectedRevision: n.Revision, Member: &authz.MemberInput{Subject: subject, ReadScope: v.ReadScope, WriteScope: v.WriteScope, Enabled: v.Enabled, Version: version}}
	report, err := authz.New(s.db, s.catalog).Mutate(ctx, tenant, change, false)
	if err != nil {
		return Record{}, err
	}
	row, ok := report.After.(authz.Membership)
	if !ok {
		return Record{}, ErrInvalid
	}
	return row, nil
}
func (s *Service) Create(ctx context.Context, tenant, subject string, v Values) (Record, error) {
	return s.change(ctx, tenant, subject, v, 0)
}
func (s *Service) Update(ctx context.Context, tenant, subject string, v Values, version int64) (Record, error) {
	if version < 1 {
		return Record{}, ErrInvalid
	}
	return s.change(ctx, tenant, subject, v, version)
}
func (s *Service) Revoke(ctx context.Context, tenant, subject string, version int64, ack bool) (Record, error) {
	if version < 1 {
		return Record{}, ErrInvalid
	}
	return s.change(ctx, tenant, subject, Values{ReadScope: "none", WriteScope: "none", Enabled: false, AckSharedPolicy: ack}, version)
}

// SetManager is explicit offline delegation; the access module serializes it with
// every HTTP/CLI writer and enforces last-manager protection and transactional audit.
func SetManager(ctx context.Context, db *gorm.DB, tenant, subject string, enabled bool) error {
	return authz.New(db, authz.CoreCatalog()).OperatorManager(ctx, tenant, subject, enabled)
}
