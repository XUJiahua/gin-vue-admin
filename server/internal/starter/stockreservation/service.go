// Package stockreservation implements scoped inventory commands with atomic auditing.
package stockreservation

import (
	"context"
	"errors"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalid   = errors.New("invalid request")
	ErrForbidden = errors.New("tenant access denied")
	ErrNotFound  = errors.New("resource not found")
	ErrConflict  = errors.New("stock or reservation changed")
)

type Lot struct {
	ID        string `json:"id" gorm:"primaryKey"`
	TenantID  string `json:"tenantId"`
	OwnerID   string `json:"ownerId"`
	SKU       string `json:"sku"`
	Available int64  `json:"available"`
	Version   int64  `json:"version"`
}

func (Lot) TableName() string { return "starter_stocklots" }

type Reservation struct {
	ID       string `json:"id" gorm:"primaryKey"`
	TenantID string `json:"tenantId"`
	OwnerID  string `json:"ownerId"`
	LotID    string `json:"lotId"`
	Quantity int64  `json:"quantity"`
	Status   string `json:"status"`
	Version  int64  `json:"version"`
}

func (Reservation) TableName() string { return "starter_reservations" }

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }
func access(ctx context.Context, db *gorm.DB, tenant string, write bool) (identity.Principal, string, error) {
	p, err := identity.FromContext(ctx)
	if err != nil {
		return p, "", err
	}
	if !projects.ValidTenant(tenant) {
		return p, "", ErrInvalid
	}
	var m projects.Membership
	err = db.Where("tenant_id = ? AND subject = ?", tenant, p.Subject).Take(&m).Error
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
func lotScope(db *gorm.DB, tenant string, p identity.Principal, scope string) *gorm.DB {
	q := db.Where("tenant_id = ?", tenant)
	if scope == "own" {
		q = q.Where("owner_id = ?", p.Subject)
	}
	return q
}

// The associated lot is independently constrained, including for reservations created
// while the actor previously held tenant-write permission.
func reservationScope(db *gorm.DB, tenant string, p identity.Principal, scope string) *gorm.DB {
	q := db.Where("starter_reservations.tenant_id = ?", tenant).Where("EXISTS (SELECT 1 FROM starter_stocklots l WHERE l.id = starter_reservations.lot_id AND l.tenant_id = ?)", tenant)
	if scope == "own" {
		q = q.Where("starter_reservations.owner_id = ?", p.Subject).Where("EXISTS (SELECT 1 FROM starter_stocklots l WHERE l.id = starter_reservations.lot_id AND l.tenant_id = ? AND l.owner_id = ?)", tenant, p.Subject)
	}
	return q
}
func pageOK(limit, offset int) bool {
	return limit >= 1 && limit <= 100 && offset >= 0 && offset <= 100000
}
func (s *Service) Lots(ctx context.Context, tenant string, limit, offset int) ([]Lot, error) {
	db := s.db.WithContext(ctx)
	p, scope, err := access(ctx, db, tenant, false)
	if err != nil {
		return nil, err
	}
	if !pageOK(limit, offset) {
		return nil, ErrInvalid
	}
	rows := []Lot{}
	err = lotScope(db, tenant, p, scope).Order("id").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}
func (s *Service) Reservations(ctx context.Context, tenant string, limit, offset int) ([]Reservation, error) {
	db := s.db.WithContext(ctx)
	p, scope, err := access(ctx, db, tenant, false)
	if err != nil {
		return nil, err
	}
	if !pageOK(limit, offset) {
		return nil, ErrInvalid
	}
	rows := []Reservation{}
	err = reservationScope(db, tenant, p, scope).Order("id").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}
func found(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}
func audit(tx *gorm.DB, tenant, actor, action, id string) error {
	return tx.Create(&projects.AuditEvent{ID: uuid.NewString(), TenantID: tenant, Actor: actor, Action: "reservation." + action, ResourceID: id, CreatedAt: time.Now().UTC()}).Error
}
func (s *Service) Reserve(ctx context.Context, tenant, lotID string, quantity int64) (Reservation, error) {
	var row Reservation
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, scope, err := access(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		if !validID(lotID) || quantity < 1 || quantity > 1000 {
			return ErrInvalid
		}
		var lot Lot
		if err = lotScope(tx, tenant, p, scope).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", lotID).Take(&lot).Error; err != nil {
			return found(err)
		}
		if lot.Available < quantity {
			return ErrConflict
		}
		result := lotScope(tx.Model(&Lot{}), tenant, p, scope).Where("id = ? AND available >= ?", lotID, quantity).Updates(map[string]any{"available": gorm.Expr("available - ?", quantity), "version": gorm.Expr("version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		row = Reservation{ID: uuid.NewString(), TenantID: tenant, OwnerID: p.Subject, LotID: lotID, Quantity: quantity, Status: "held", Version: 1}
		if err = tx.Create(&row).Error; err != nil {
			return err
		}
		return audit(tx, tenant, p.Subject, "reserve", row.ID)
	})
	return row, err
}
func (s *Service) Transition(ctx context.Context, tenant, id string, version int64, action string) (Reservation, error) {
	var row Reservation
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, scope, err := access(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		if !validID(id) || version < 1 || (action != "release" && action != "fulfill") {
			return ErrInvalid
		}
		if err = reservationScope(tx, tenant, p, scope).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&row).Error; err != nil {
			return found(err)
		}
		// Lock and scope the second resource too. No owner inference from reservation.
		var lot Lot
		if err = lotScope(tx, tenant, p, scope).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", row.LotID).Take(&lot).Error; err != nil {
			return found(err)
		}
		if row.Status != "held" || row.Version != version {
			return ErrConflict
		}
		status := "fulfilled"
		delta := int64(0)
		if action == "release" {
			status = "released"
			delta = row.Quantity
		}
		result := tx.Model(&Reservation{}).Where("id = ? AND tenant_id = ? AND version = ? AND status = ?", id, tenant, version, "held").Updates(map[string]any{"status": status, "version": gorm.Expr("version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		result = lotScope(tx.Model(&Lot{}), tenant, p, scope).Where("id = ?", row.LotID).Updates(map[string]any{"available": gorm.Expr("available + ?", delta), "version": gorm.Expr("version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrNotFound
		}
		row.Status = status
		row.Version++
		return audit(tx, tenant, p.Subject, action, id)
	})
	return row, err
}
