package externalauth

import (
	"context"
	"errors"
	"fmt"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUnauthenticated = identity.ErrUnauthenticated
	ErrBindingConflict = errors.New("identity is already bound to another account; explicit replace is required")
	ErrInvalid         = errors.New("invalid identity operation")
	ErrUnavailable     = errors.New("identity provider unavailable")
)

type Binding struct {
	ID              string `gorm:"primaryKey"`
	Issuer          string
	ExternalSubject string
	UserUUID        string `gorm:"column:user_uuid"`
	Generation      int64
	Enabled         bool
}

func (Binding) TableName() string { return "starter_identity_bindings" }

type flow struct {
	StateHash  string `gorm:"primaryKey"`
	ProviderID string
	Nonce      string
	Verifier   string
	ExpiresAt  time.Time
}

func (flow) TableName() string { return "starter_oidc_flows" }

type session struct {
	TokenHash         string `gorm:"primaryKey"`
	ProviderID        string
	BindingID         string
	BindingGeneration int64
	AccessCipher      string
	ExpiresAt         time.Time
}

func (session) TableName() string { return "starter_oidc_sessions" }

func activeAccount(ctx context.Context, db *gorm.DB, userUUID string) error {
	var count int64
	err := db.WithContext(ctx).Table("sys_users").Where("uuid = ? AND enable = ? AND deleted_at IS NULL", userUUID, 1).Count(&count).Error
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrUnauthenticated
	}
	return nil
}
func bindingAudit(db *gorm.DB, b Binding, action string) error {
	return db.Create(&starteraudit.Event{ID: uuid.NewString(), Actor: "operator:starterctl", Action: action, ResourceID: b.ID, CreatedAt: time.Now().UTC()}).Error
}
func bindingArgs(issuer, subject string) bool {
	return SafeURL(issuer, false) && len(issuer) <= 2048 && subject != "" && strings.TrimSpace(subject) == subject && len(subject) <= 255
}

// Bind is offline operator provisioning, never an HTTP endpoint. No email or name
// matching is supported. Replacement invalidates every old application session.
func Bind(ctx context.Context, db *gorm.DB, issuer, externalSubject, localSubject string, replace bool) error {
	parsed, err := uuid.Parse(strings.TrimPrefix(localSubject, "gva:"))
	if err != nil || parsed == uuid.Nil || localSubject != "gva:"+parsed.String() || !bindingArgs(issuer, externalSubject) {
		return ErrInvalid
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := activeAccount(ctx, tx, parsed.String()); err != nil {
			return err
		}
		var b Binding
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("issuer = ? AND external_subject = ?", issuer, externalSubject).Take(&b).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			b = Binding{ID: uuid.NewString(), Issuer: issuer, ExternalSubject: externalSubject, UserUUID: parsed.String(), Generation: 1, Enabled: true}
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
			return bindingAudit(tx, b, "identity.bind")
		}
		if err != nil {
			return err
		}
		if b.UserUUID != parsed.String() && !replace {
			return ErrBindingConflict
		}
		if b.UserUUID == parsed.String() && b.Enabled {
			return nil
		}
		if err := tx.Model(&Binding{}).Where("id = ?", b.ID).Updates(map[string]interface{}{"user_uuid": parsed.String(), "generation": b.Generation + 1, "enabled": true}).Error; err != nil {
			return err
		}
		if err := tx.Where("binding_id = ?", b.ID).Delete(&session{}).Error; err != nil {
			return err
		}
		return bindingAudit(tx, b, "identity.replace")
	})
}

func Unbind(ctx context.Context, db *gorm.DB, issuer, externalSubject string) error {
	if !bindingArgs(issuer, externalSubject) {
		return ErrInvalid
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var b Binding
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("issuer = ? AND external_subject = ?", issuer, externalSubject).Take(&b).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("identity binding not found")
		}
		if err != nil {
			return err
		}
		if err := tx.Model(&Binding{}).Where("id = ?", b.ID).Updates(map[string]interface{}{"enabled": false, "generation": b.Generation + 1}).Error; err != nil {
			return err
		}
		if err := tx.Where("binding_id = ?", b.ID).Delete(&session{}).Error; err != nil {
			return err
		}
		return bindingAudit(tx, b, "identity.unbind")
	})
}

func boundAccount(ctx context.Context, db *gorm.DB, issuer, externalSubject string) (Binding, error) {
	var b Binding
	err := db.WithContext(ctx).Where("issuer = ? AND external_subject = ? AND enabled = ?", issuer, externalSubject, true).Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return b, ErrUnauthenticated
	}
	if err != nil {
		return b, err
	}
	return b, activeAccount(ctx, db, b.UserUUID)
}
