package main

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modulecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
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
		var user system.SysUser
		if err := tx.Where("uuid = ? AND enable = ?", id.String(), 1).Take(&user).Error; err != nil {
			return fmt.Errorf("seed requires an existing enabled local account")
		}
		return projects.Grant(ctx, tx, m)
	})
}
