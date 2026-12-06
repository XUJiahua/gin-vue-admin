// Package attachments stores bounded private files and metadata atomically.
// Business code only accepts a context Principal and live membership scopes.
package attachments

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	authz "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const MaxBytes = 5 * 1024 * 1024

var (
	ErrForbidden = authz.ErrForbidden
	ErrNotFound  = errors.New("attachment not found")
	ErrInvalid   = errors.New("invalid attachment request")
	ErrTooLarge  = errors.New("attachment exceeds 5 MiB")
	ErrConflict  = errors.New("attachment changed; refresh and retry")
	ErrIntegrity = errors.New("attachment content unavailable")
)

type Record struct {
	ID        string     `json:"id" gorm:"primaryKey"`
	TenantID  string     `json:"tenantId"`
	OwnerID   string     `json:"ownerId"`
	Name      string     `json:"name"`
	SizeBytes int64      `json:"sizeBytes"`
	SHA256    string     `json:"sha256"`
	Version   int64      `json:"version"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"-"`
}

func (Record) TableName() string { return "starter_attachments" }

type Blob struct {
	AttachmentID string `gorm:"primaryKey"`
	Data         []byte
}

func (Blob) TableName() string { return "starter_attachment_blobs" }

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service  { return &Service{db: db} }
func Digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func ValidSubject(subject string) bool {
	u, err := uuid.Parse(strings.TrimPrefix(subject, "gva:"))
	return err == nil && u != uuid.Nil && subject == "gva:"+u.String()
}
func ValidName(name string) bool {
	if !utf8.ValidString(name) || name != strings.TrimSpace(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 200 || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func validID(id string) bool {
	u, err := uuid.Parse(id)
	return err == nil && u != uuid.Nil && u.String() == id
}
func access(ctx context.Context, db *gorm.DB, tenant, action string) (identity.Principal, authz.Decision, error) {
	keys := []string{"attachments." + action}
	if action == "update" || action == "delete" {
		keys = []string{"attachments.read", "attachments." + action}
	}
	decision, err := authz.NewGuard(db, authz.CRUDSpec("attachments")).AuthorizeAll(ctx, tenant, keys)
	if errors.Is(err, authz.ErrInvalid) {
		err = ErrInvalid
	}
	return decision.Principal(), decision, err
}
func scoped(db *gorm.DB, tenant string, p identity.Principal, decision authz.Decision) *gorm.DB {
	return decision.Constrain(db).Where("deleted_at IS NULL")
}
func Audit(tx *gorm.DB, tenant, actor, action, id string) error {
	return tx.Create(&starteraudit.Event{ID: uuid.NewString(), TenantID: tenant, Actor: actor, Action: action, ResourceID: id, CreatedAt: time.Now().UTC()}).Error
}
func (s *Service) CanUpload(ctx context.Context, tenant string) error {
	_, _, err := access(ctx, s.db, tenant, "create")
	return err
}
func (s *Service) List(ctx context.Context, tenant string, limit, offset int) ([]Record, error) {
	p, scope, err := access(ctx, s.db, tenant, "read")
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return nil, ErrInvalid
	}
	rows := []Record{}
	err = scoped(s.db.WithContext(ctx), tenant, p, scope).Order("id").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}
func (s *Service) Get(ctx context.Context, tenant, id string) (Record, error) {
	p, scope, err := access(ctx, s.db, tenant, "read")
	if err != nil {
		return Record{}, err
	}
	if !validID(id) {
		return Record{}, ErrInvalid
	}
	var row Record
	err = scoped(s.db.WithContext(ctx), tenant, p, scope).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return row, ErrNotFound
	}
	return row, err
}
func (s *Service) Upload(ctx context.Context, tenant, name string, data []byte) (Record, error) {
	var row Record
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, _, err := access(ctx, tx, tenant, "create")
		if err != nil {
			return err
		}
		if !ValidName(name) || len(data) == 0 {
			return ErrInvalid
		}
		if len(data) > MaxBytes {
			return ErrTooLarge
		}
		now := time.Now().UTC()
		row = Record{ID: uuid.NewString(), TenantID: tenant, OwnerID: p.Subject, Name: name, SizeBytes: int64(len(data)), SHA256: Digest(data), Version: 1, CreatedAt: now, UpdatedAt: now}
		if err = tx.Create(&row).Error; err != nil {
			return err
		}
		if err = tx.Create(&Blob{AttachmentID: row.ID, Data: data}).Error; err != nil {
			return err
		}
		return Audit(tx, tenant, p.Subject, "attachment.upload", row.ID)
	})
	return row, err
}
func (s *Service) Download(ctx context.Context, tenant, id string) (Record, []byte, error) {
	var row Record
	var content []byte
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, scope, err := access(ctx, tx, tenant, "read")
		if err != nil {
			return err
		}
		if !validID(id) {
			return ErrInvalid
		}
		err = scoped(tx, tenant, p, scope).Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", id).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var blob Blob
		if err = tx.Where("attachment_id = ?", id).Take(&blob).Error; err != nil {
			return ErrIntegrity
		}
		if len(blob.Data) > MaxBytes || int64(len(blob.Data)) != row.SizeBytes || Digest(blob.Data) != row.SHA256 {
			return ErrIntegrity
		}
		content = blob.Data
		return Audit(tx, tenant, p.Subject, "attachment.download", id)
	})
	if err != nil {
		return Record{}, nil, err
	}
	return row, content, nil
}
func (s *Service) Rename(ctx context.Context, tenant, id, name string, version int64) (Record, error) {
	return s.change(ctx, tenant, id, name, version, false)
}
func (s *Service) Delete(ctx context.Context, tenant, id string, version int64) (Record, error) {
	return s.change(ctx, tenant, id, "", version, true)
}
func (s *Service) change(ctx context.Context, tenant, id, name string, version int64, remove bool) (Record, error) {
	var row Record
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		actionKey := "update"
		if remove {
			actionKey = "delete"
		}
		p, scope, err := access(ctx, tx, tenant, actionKey)
		if err != nil {
			return err
		}
		if !validID(id) || version < 1 || (!remove && !ValidName(name)) {
			return ErrInvalid
		}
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
		now := time.Now().UTC()
		changes := map[string]interface{}{"version": version + 1, "updated_at": now}
		action := "attachment.rename"
		if remove {
			changes["deleted_at"] = now
			row.DeletedAt = &now
			action = "attachment.delete"
		} else {
			changes["name"] = name
			row.Name = name
		}
		result := scope.Constrain(tx).Model(&Record{}).Where("id = ? AND tenant_id = ? AND version = ? AND deleted_at IS NULL", id, tenant, version).Updates(changes)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		if remove {
			if err = tx.Where("attachment_id = ?", id).Delete(&Blob{}).Error; err != nil {
				return err
			}
		}
		row.Version = version + 1
		row.UpdatedAt = now
		return Audit(tx, tenant, p.Subject, action, id)
	})
	return row, err
}
