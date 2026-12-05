package middleware

import (
	"errors"
	"net/http"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
)

const starterExternalSession = "starter.verified-external-session"

// StarterAuthentication is used only on the Starter business route group. A
// present external cookie is authoritative and never falls back to another credential.
func StarterAuthentication(service *externalauth.Service) []gin.HandlerFunc {
	session := func(c *gin.Context) {
		if !service.HasSession(c.Request) {
			c.Next()
			return
		}
		principal, err := service.Authenticate(c.Request.Context(), c.Request)
		if err != nil {
			status := http.StatusServiceUnavailable
			if errors.Is(err, identity.ErrUnauthenticated) {
				status = http.StatusUnauthorized
			}
			c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": "external session unavailable; sign in again"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions && !service.RequireOrigin(c.Request) {
			c.AbortWithStatusJSON(403, gin.H{"code": 403, "msg": "request origin denied"})
			return
		}
		c.Set(starterExternalSession, true)
		c.Request = c.Request.WithContext(identity.WithPrincipal(c.Request.Context(), principal))
		c.Next()
	}
	localOnly := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			if c.GetBool(starterExternalSession) {
				c.Next()
				return
			}
			handler(c)
		}
	}
	return []gin.HandlerFunc{session, localOnly(JWTAuth()), localOnly(StarterIdentity())}
}
