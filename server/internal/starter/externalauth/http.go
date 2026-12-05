package externalauth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Register exposes no binding/provisioning API. Provisioning is an offline operation.
func (s *Service) Register(group *gin.RouterGroup, localLogout ...func(*gin.Context) error) {
	group.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Pragma", "no-cache")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	})
	group.GET("/providers", func(c *gin.Context) { c.JSON(200, gin.H{"code": 0, "data": s.ordered}) })
	group.GET("/session", func(c *gin.Context) {
		if !s.HasSession(c.Request) {
			c.JSON(200, gin.H{"code": 0, "data": gin.H{"authenticated": false}})
			return
		}
		_, err := s.Authenticate(c.Request.Context(), c.Request)
		if err != nil && !errors.Is(err, ErrUnauthenticated) {
			authError(c, err)
			return
		}
		c.JSON(200, gin.H{"code": 0, "data": gin.H{"authenticated": err == nil}})
	})
	group.GET("/oidc/:provider/login", func(c *gin.Context) {
		target, cookie, err := s.start(c.Request.Context(), c.Param("provider"))
		if err != nil {
			authError(c, err)
			return
		}
		http.SetCookie(c.Writer, cookie)
		c.Redirect(http.StatusFound, target)
	})
	group.GET("/oidc/:provider/callback", func(c *gin.Context) {
		browserState, _ := c.Cookie(s.flowName())
		http.SetCookie(c.Writer, s.cookie(s.flowName(), "", -1))
		cookie, err := s.callback(c.Request.Context(), c.Param("provider"), c.Query("state"), c.Query("code"), browserState)
		if err != nil {
			authError(c, err)
			return
		}
		http.SetCookie(c.Writer, cookie)
		c.Redirect(http.StatusFound, s.uiURL)
	})
	group.POST("/logout", func(c *gin.Context) {
		if len(s.providers) > 0 && !s.RequireOrigin(c.Request) {
			c.AbortWithStatusJSON(403, gin.H{"code": 403, "msg": "request origin denied"})
			return
		}
		if !s.HasSession(c.Request) {
			for _, logout := range localLogout {
				if err := logout(c); err != nil {
					authError(c, err)
					return
				}
			}
		}
		if err := s.Logout(c.Request.Context(), c.Request); err != nil {
			authError(c, err)
			return
		}
		http.SetCookie(c.Writer, s.cookie(s.sessionName(), "", -1))
		http.SetCookie(c.Writer, s.cookie(s.flowName(), "", -1))
		c.JSON(200, gin.H{"code": 0, "data": nil})
	})
}

func authError(c *gin.Context, err error) {
	status, message := 500, "authentication service error"
	switch {
	case errors.Is(err, ErrUnauthenticated):
		status, message = 401, "身份未绑定、账号已停用或会话无效，请重新登录或联系管理员"
	case errors.Is(err, ErrInvalid):
		status, message = 400, "unknown identity provider"
	case errors.Is(err, ErrUnavailable):
		status, message = 503, "identity provider unavailable"
	default:
		_ = c.Error(err)
	}
	c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": message})
}
