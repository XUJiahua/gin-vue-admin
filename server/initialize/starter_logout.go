package initialize

import (
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

// Only explicitly supplied, signed local credentials are revoked. External cookie
// precedence and Origin checks remain with the external session handler.
func starterLocalLogout(c *gin.Context) error {
	token := c.GetHeader("x-token")
	if token == "" {
		return nil
	}
	claims, err := utils.NewJWT().ParseToken(token)
	if err != nil {
		return nil
	} // expired/stale browser state can always be cleared
	err = global.GVA_DB.WithContext(c.Request.Context()).Session(&gorm.Session{Logger: logger.Discard}).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&system.JwtBlacklist{}).Where("jwt = ?", token).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		if err := tx.Create(&system.JwtBlacklist{Jwt: token}).Error; err != nil {
			return err
		}
		return tx.Create(&projects.AuditEvent{ID: uuid.NewString(), Actor: "gva:" + claims.UUID.String(), Action: "session.logout", ResourceID: "local-session", CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return fmt.Errorf("local session revocation unavailable")
	}
	global.BlackCache.SetDefault(token, struct{}{})
	utils.ClearToken(c)
	return nil
}
