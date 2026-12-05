// Package adminaccess implements the independent, offline-provisioned platform
// gate. Tenant memberships and JWT role hints do not confer platform access.
package adminaccess

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrDenied = errors.New("platform access denied")

type Admin struct {
	Subject   string `gorm:"primaryKey"`
	Enabled   bool
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Admin) TableName() string { return "starter_platform_admins" }
func validSubject(subject string) bool {
	id, err := uuid.Parse(strings.TrimPrefix(subject, "gva:"))
	return err == nil && id != uuid.Nil && subject == "gva:"+id.String()
}

// Set is an operator-only operation. Revocation remains possible after an account
// has been disabled or deleted. Every successful call appends an audit event.
func Set(ctx context.Context, db *gorm.DB, subject string, enabled bool) error {
	if !validSubject(subject) {
		return fmt.Errorf("invalid GVA subject")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if enabled {
			var count int64
			if err := tx.Table("sys_users").Where("uuid = ? AND enable = ? AND deleted_at IS NULL", strings.TrimPrefix(subject, "gva:"), 1).Count(&count).Error; err != nil {
				return err
			}
			if count != 1 {
				return fmt.Errorf("grant requires an existing enabled local account")
			}
		}
		now := time.Now().UTC()
		row := Admin{Subject: subject, Enabled: enabled, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "subject"}}, DoUpdates: clause.Assignments(map[string]interface{}{"enabled": enabled, "version": gorm.Expr("starter_platform_admins.version + 1"), "updated_at": now})}).Create(&row).Error; err != nil {
			return err
		}
		action := "platform.admin.revoke"
		if enabled {
			action = "platform.admin.grant"
		}
		return tx.Create(&projects.AuditEvent{ID: uuid.NewString(), TenantID: "", Actor: "operator:starterctl", Action: action, ResourceID: subject, CreatedAt: now}).Error
	})
}

// Authorize preserves the upstream Casbin model's role/path/method semantics,
// while reading the current local role and current policies on every request.
// No gorm-adapter is constructed: authorization cannot create schema or write it.
func Authorize(ctx context.Context, db *gorm.DB, path, method string) (uint, error) {
	if db == nil {
		return 0, fmt.Errorf("platform database unavailable")
	}
	p, err := identity.FromContext(ctx)
	if err != nil {
		return 0, err
	}
	if !validSubject(p.Subject) {
		return 0, ErrDenied
	}
	var admin Admin
	if err = db.WithContext(ctx).Where("subject = ? AND enabled = ?", p.Subject, true).Take(&admin).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrDenied
	} else if err != nil {
		return 0, err
	}
	var accounts []struct{ AuthorityID uint }
	err = db.WithContext(ctx).Table("sys_users").Select("authority_id").Where("uuid = ? AND enable = ? AND deleted_at IS NULL", strings.TrimPrefix(p.Subject, "gva:"), 1).Limit(2).Find(&accounts).Error
	if err != nil {
		return 0, err
	}
	if len(accounts) != 1 {
		return 0, ErrDenied
	}
	account := accounts[0]
	role := strconv.FormatUint(uint64(account.AuthorityID), 10)
	var rules []struct{ V1 string }
	if err = db.WithContext(ctx).Table("casbin_rule").Where("ptype = ? AND v0 = ? AND v2 = ?", "p", role, method).Select("v1").Find(&rules).Error; err != nil {
		return 0, err
	}
	m, err := model.NewModelFromString(`[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act`)
	if err != nil {
		return 0, err
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		return 0, err
	}
	for _, rule := range rules {
		if _, err = e.AddPolicy(role, rule.V1, method); err != nil {
			return 0, err
		}
	}
	allowed, err := e.Enforce(role, path, method)
	if err != nil {
		return 0, err
	}
	if !allowed {
		return 0, ErrDenied
	}
	return account.AuthorityID, nil
}
