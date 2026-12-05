// Package legacyseed applies reviewed, append-only plugin metadata offline.
// It performs no DDL, creates no role assignments and never runs at HTTP startup.
package legacyseed

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"regexp"
	"time"
)

//go:embed installed-plugins-v1.json
var source embed.FS

type API struct {
	Path        string `json:"path"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Method      string `json:"method"`
}
type Menu struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Component  string `json:"component"`
	Title      string `json:"title"`
	Icon       string `json:"icon"`
	Sort       int    `json:"sort"`
	Hidden     bool   `json:"hidden"`
	KeepAlive  bool   `json:"keepAlive"`
	ParentName string `json:"parentName"`
}
type Plan struct {
	Format  string `json:"format"`
	Version string `json:"version"`
	APIs    []API  `json:"apis"`
	Menus   []Menu `json:"menus"`
}
type ledger struct {
	Version   string `gorm:"primaryKey"`
	Checksum  string
	AppliedAt time.Time
}

func (ledger) TableName() string { return "starter_legacy_seeds" }

type Result struct {
	APIs           int
	Menus          int
	AlreadyApplied bool
}

func decode(data []byte) (Plan, error) {
	var p Plan
	if err := httpinput.Decode(data, &p); err != nil {
		return p, err
	}
	if p.Format != "starter-legacy-metadata/v1" || p.Version != "installed-plugins/v1" || len(p.APIs) < 1 || len(p.APIs) > 200 || len(p.Menus) < 1 || len(p.Menus) > 50 {
		return p, fmt.Errorf("unsupported legacy metadata plan")
	}
	seen := map[string]bool{}
	for _, a := range p.APIs {
		key := a.Method + " " + a.Path
		if !regexp.MustCompile(`^/(autoCode|skills|info)/[A-Za-z][A-Za-z0-9]*$`).MatchString(a.Path) || !map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}[a.Method] || seen[key] || a.Description == "" || a.Group == "" {
			return p, fmt.Errorf("invalid or duplicate seed API")
		}
		seen[key] = true
	}
	seen = map[string]bool{"plugin": true}
	for _, m := range p.Menus {
		if m.Name == "" || m.Path == "" || m.Component == "" || m.Title == "" || seen[m.Name] || (m.ParentName != "" && !seen[m.ParentName]) {
			return p, fmt.Errorf("invalid menu order, name or parent")
		}
		seen[m.Name] = true
	}
	return p, nil
}
func Apply(ctx context.Context, db *gorm.DB) (Result, error) {
	data, err := source.ReadFile("installed-plugins-v1.json")
	if err != nil {
		return Result{}, err
	}
	return apply(ctx, db, data)
}
func apply(ctx context.Context, db *gorm.DB, data []byte) (Result, error) {
	var result Result
	p, err := decode(data)
	if err != nil {
		return result, err
	}
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serializes concurrent operators. SQLite uses a single offline operator;
		// PostgreSQL locks the seed namespace for the transaction, including first use.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(8264371304)).Error; err != nil {
				return err
			}
		}
		var row ledger
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("version = ?", p.Version).Take(&row).Error
		if err == nil {
			if row.Checksum != checksum {
				return fmt.Errorf("legacy seed checksum mismatch; append a new version")
			}
			result.AlreadyApplied = true
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		for _, a := range p.APIs {
			var count int64
			if err := tx.Model(&system.SysApi{}).Where("path = ? AND method = ?", a.Path, a.Method).Count(&count).Error; err != nil {
				return err
			}
			// Existing administrator-owned descriptions/placement are preserved.
			if count > 0 {
				continue
			}
			record := system.SysApi{Path: a.Path, Description: a.Description, ApiGroup: a.Group, Method: a.Method}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
			result.APIs++
		}
		for _, m := range p.Menus {
			var current system.SysBaseMenu
			err := tx.Where("name = ?", m.Name).Take(&current).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			parentID := uint(0)
			if m.ParentName != "" {
				var parent system.SysBaseMenu
				if err := tx.Where("name = ?", m.ParentName).Take(&parent).Error; err != nil {
					return fmt.Errorf("required legacy menu parent %q unavailable", m.ParentName)
				}
				parentID = parent.ID
			}
			record := system.SysBaseMenu{ParentId: parentID, Name: m.Name, Path: m.Path, Component: m.Component, Sort: m.Sort, Hidden: m.Hidden, Meta: system.Meta{Title: m.Title, Icon: m.Icon, KeepAlive: m.KeepAlive}}
			if err := tx.Omit(clause.Associations).Create(&record).Error; err != nil {
				return err
			}
			result.Menus++
		}
		now := time.Now().UTC()
		if err := tx.Create(&ledger{Version: p.Version, Checksum: checksum, AppliedAt: now}).Error; err != nil {
			return err
		}
		return tx.Create(&projects.AuditEvent{ID: uuid.NewString(), TenantID: "", Actor: "operator:starterctl", Action: "legacy.metadata.seed", ResourceID: p.Version, CreatedAt: now}).Error
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}
