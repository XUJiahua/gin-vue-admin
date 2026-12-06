package main

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modulecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"os"
	"strings"
)

func seed(ctx context.Context, db *gorm.DB, path string, ack bool, m projects.Membership) error {
	if !ack {
		return fmt.Errorf("seed changes membership for ALL Starter modules; pass -ack-shared-policy explicitly")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 65536 {
		return fmt.Errorf("seed plan must be a regular file of at most 64 KiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var plan modulecontract.Seed
	if err = httpinput.Decode(data, &plan); err != nil {
		return err
	}
	if plan.Module != "workorders" || plan != modulecontract.SeedFor(modulecontract.Manifest{Name: plan.Module}) {
		return fmt.Errorf("unsupported seed plan")
	}
	id, err := uuid.Parse(strings.TrimPrefix(m.Subject, "gva:"))
	if err != nil || m.Subject != "gva:"+id.String() || id == uuid.Nil {
		return fmt.Errorf("invalid local subject")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Table("sys_users").Where("uuid = ? AND enable = 1 AND deleted_at IS NULL", id.String()).Count(&count).Error; err != nil || count != 1 {
			return fmt.Errorf("seed requires an existing enabled local account")
		}
		return access.New(tx, modules.Catalog()).OperatorMember(ctx, m.TenantID, m.Subject, m.ReadScope, m.WriteScope)
	})
}
