package middleware

import (
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/adminaccess"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacytools"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/routecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

const starterAdminVerified = "starter.admin.authorized"

// StarterBoundary must be installed on the Engine BEFORE registering any route.
// The positive allowlist uses Gin's matched route pattern, not caller path hints.
// All other registered paths (including future plugins) inherit the admin gate.
func StarterBoundary(db *gorm.DB, cfg config.Server, staticPaths ...string) []gin.HandlerFunc {
	routes, err := modules.Routes(db, cfg.Starter.Modules)
	if err != nil {
		panic(err)
	}
	return StarterBoundaryRoutes(db, cfg, routes, staticPaths...)
}

// StarterBoundaryRoutes consumes the same immutable assembly subsequently
// registered by startup; modules cannot nominate anonymous/public profiles.
func StarterBoundaryRoutes(db *gorm.DB, cfg config.Server, routes []routecontract.Route, staticPaths ...string) []gin.HandlerFunc {
	if err := routecontract.Validate(routes); err != nil {
		panic(err)
	}
	prefix := cfg.System.RouterPrefix
	public := map[string]bool{}
	add := func(method, path string) { public[method+" "+prefix+path] = true }
	for _, path := range []string{"/base/login", "/base/captcha", "/init/checkdb"} {
		add("POST", path)
	}
	add("GET", "/health")
	if cfg.Starter.Operations {
		public["GET /readyz"] = true
		public["GET /metrics"] = true
	}
	if cfg.Starter.WebUI {
		for _, path := range staticPaths {
			public["GET "+path] = true
			public["HEAD "+path] = true
		}
	}
	for _, path := range []string{"/providers", "/session", "/oidc/:provider/login", "/oidc/:provider/callback"} {
		add("GET", "/starter/auth"+path)
	}
	add("POST", "/starter/auth/logout")
	add("GET", "/starter/me")
	add("GET", "/starter/capabilities")
	if cfg.Starter.Customers {
		path := "/starter/tenants/:tenantID/customers"
		add("GET", path)
		add("POST", path)
		add("GET", path+"/:id")
		add("PATCH", path+"/:id")
		add("DELETE", path+"/:id")
	}
	if cfg.Starter.Attachments {
		path := "/starter/tenants/:tenantID/attachments"
		add("GET", path)
		add("POST", path)
		add("GET", path+"/:id")
		add("GET", path+"/:id/content")
		add("PATCH", path+"/:id")
		add("DELETE", path+"/:id")
	}
	if cfg.Starter.MemberManagement {
		path := "/starter/tenants/:tenantID/members"
		add("GET", path)
		add("POST", path)
		add("PATCH", path+"/:subject")
		add("DELETE", path+"/:subject")
	}
	if cfg.Starter.LegacyAdmin && cfg.Starter.BootstrapEnabled() {
		add("POST", "/init/initdb")
	}
	for _, name := range []string{"projects"} {
		path := "/starter/tenants/:tenantID/" + name
		for _, method := range []string{"GET", "POST"} {
			add(method, path)
		}
		for _, method := range []string{"GET", "PATCH", "DELETE"} {
			add(method, path+"/:id")
		}
	}
	for _, route := range routes {
		add(route.Method, "/starter"+route.Path)
	}
	// No implicit HEAD aliases. CORS OPTIONS is handled by framework middleware;
	// modules may not add anonymous HEAD/OPTIONS handlers.

	result := []gin.HandlerFunc{func(c *gin.Context) {
		if c.FullPath() == "" {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		if !cfg.Starter.LegacyToolsEnabled() && legacytools.Contains(strings.TrimPrefix(c.FullPath(), prefix)) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		if public[c.Request.Method+" "+c.FullPath()] {
			c.Next()
			return
		}
		if !cfg.Starter.LegacyAdmin {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.Set("starter.admin.required", true)
		// Header-only legacy authentication prevents ambient cookies from invoking
		// old GET mutations or writes. OIDC cookies remain confined to Starter APIs.
		if strings.TrimSpace(c.GetHeader("x-token")) == "" {
			c.AbortWithStatusJSON(401, gin.H{"code": 401, "msg": "explicit GVA x-token required for legacy administration"})
			return
		}
		c.Next()
	}}
	conditional := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			if c.GetBool("starter.admin.required") {
				handler(c)
			} else {
				c.Next()
			}
		}
	}
	result = append(result, conditional(JWTAuth()), conditional(StarterIdentity()), conditional(func(c *gin.Context) {
		authority, err := adminaccess.Authorize(c.Request.Context(), db, strings.TrimPrefix(c.Request.URL.Path, prefix), c.Request.Method)
		if err != nil {
			status := 503
			message := "platform authorization unavailable"
			if errors.Is(err, adminaccess.ErrDenied) {
				status = 403
				message = "platform access denied"
			}
			c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": message})
			return
		}
		// Controllers performing hierarchy checks must also receive the live role.
		value, _ := c.Get("claims")
		claims, ok := value.(*request.CustomClaims)
		if !ok || claims == nil {
			c.AbortWithStatus(401)
			return
		}
		current := *claims
		current.AuthorityId = authority
		c.Set("claims", &current)
		c.Set(starterAdminVerified, true)
		c.Next()
	}))
	return result
}
