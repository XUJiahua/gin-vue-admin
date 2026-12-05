// Package modules is the reviewed static production wiring. Adding a generated
// directory does not enable it; config validation and this registry are explicit.
package modules

import (
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/stockreservation"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(group *gin.RouterGroup, db *gorm.DB, names []string) error {
	seen := map[string]bool{}
	for _, name := range names {
		if (name != "workorders" && name != "stockreservation") || seen[name] {
			return fmt.Errorf("unknown or duplicate starter module: %s", name)
		}
		seen[name] = true
	}
	for _, name := range names {
		switch name {
		case "stockreservation":
			stockreservation.Register(group, stockreservation.New(db))
		case "workorders":
			workorders.Register(group, workorders.New(db))
		}
	}
	return nil
}
