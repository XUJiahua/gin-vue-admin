package localauth

import (
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
	"net/http"
)

// Authentication gives a present external cookie precedence, including on failure.
type CredentialPolicy struct{ ReadLocalCookie bool }

func (s *Service) Authentication(external *externalauth.Service) gin.HandlerFunc {
	return s.AuthenticationWithPolicy(external, CredentialPolicy{ReadLocalCookie: s.ReadCookies})
}

// AuthenticationWithPolicy captures a group-specific immutable credential policy.
// Management and business groups share this Service, not a mutable auth singleton.
func (s *Service) AuthenticationWithPolicy(external *externalauth.Service, policy CredentialPolicy) gin.HandlerFunc {
	return func(c *gin.Context) {
		var p identity.Principal
		var err error
		if external.HasSession(c.Request) {
			p, err = external.Authenticate(c.Request.Context(), c.Request)
			if err == nil && c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions && !external.RequireOrigin(c.Request) {
				c.AbortWithStatusJSON(403, gin.H{"code": 403, "msg": "request origin denied"})
				return
			}
		} else {
			raw := c.GetHeader("x-token")
			ambient := false
			if raw == "" && policy.ReadLocalCookie {
				raw, _ = c.Cookie("x-token")
				ambient = raw != ""
			}
			p, err = s.Authenticate(c.Request.Context(), raw)
			if err == nil && ambient && c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions {
				c.AbortWithStatusJSON(403, gin.H{"code": 403, "msg": "business writes require explicit credentials"})
				return
			}
		}
		if err != nil {
			status := 503
			if errors.Is(err, identity.ErrUnauthenticated) {
				status = 401
			}
			c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": "authentication unavailable; sign in again"})
			return
		}
		c.Request = c.Request.WithContext(identity.WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}
