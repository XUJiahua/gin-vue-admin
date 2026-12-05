package middleware

import (
	"net/http"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// StarterIdentity runs AFTER JWTAuth. It never reparses caller-supplied identity,
// role or tenant headers. Live account state also rejects disabled/deleted users.
func StarterIdentity() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, ok := c.Get("claims")
		claims, typed := value.(*request.CustomClaims)
		if !ok || !typed || claims == nil || claims.UUID == uuid.Nil || claims.BaseClaims.ID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "authentication required"})
			return
		}
		if global.GVA_DB == nil {
			c.AbortWithStatus(http.StatusServiceUnavailable)
			return
		}
		var user system.SysUser
		if err := global.GVA_DB.WithContext(c.Request.Context()).Where("id = ? AND uuid = ? AND enable = ?", claims.BaseClaims.ID, claims.UUID.String(), 1).Take(&user).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "account unavailable"})
			return
		}
		c.Request = c.Request.WithContext(identity.WithPrincipal(c.Request.Context(), identity.GVA(user.UUID.String())))
		c.Next()
	}
}
