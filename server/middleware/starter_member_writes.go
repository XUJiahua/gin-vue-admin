package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// StarterMemberWrites runs AFTER StarterAuthentication on the membership group.
// External sessions have already passed Origin verification before the trusted
// context marker is set. Local GVA writes require an explicit JWT header, so
// ambient login cookies cannot authorize cross-origin membership changes.
func StarterMemberWrites() gin.HandlerFunc { return StarterBusinessWrites() }

// StarterBusinessWrites protects opted-in business mutation routes.
func StarterBusinessWrites() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		if c.GetBool(starterExternalSession) || strings.TrimSpace(c.GetHeader("x-token")) != "" {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "business writes require an explicit GVA token header or an Origin-verified external session"})
	}
}
