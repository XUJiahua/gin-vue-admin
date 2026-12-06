package runtime

import (
	"context"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accesshttp"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/routecontract"

	"github.com/gin-gonic/gin"
)

func (r *Runtime) registerStarter(engine *gin.Engine, businessRoutes []routecontract.Route) {
	auth, err := r.starterOIDC()
	if err != nil {
		panic(fmt.Errorf("starter OIDC initialization failed: %w", err))
	}
	logout := []func(*gin.Context) error{}
	if r.Config.Starter.HeaderOnly {
		logout = append(logout, r.Local.Logout)
	}
	auth.Register(engine.Group(r.Config.System.RouterPrefix+"/starter/auth"), logout...)
	if err := migrate.Check(context.Background(), r.DB); err != nil {
		panic(fmt.Errorf("starter schema is not ready: %w", err))
	}
	// The legacy admin Casbin namespace does not imply tenant membership. Business
	// modules use their own live data scope, without an authority-id administrator bypass.
	group := engine.Group(r.Config.System.RouterPrefix + "/starter")
	group.Use(r.Local.Authentication(auth))
	accessService := access.New(r.DB, modules.Catalog())
	management := engine.Group(r.Config.System.RouterPrefix + "/starter")
	management.Use(r.Local.AuthenticationWithPolicy(auth, localauth.CredentialPolicy{}))
	accesshttp.Register(management, accessService)
	projects.RegisterMe(group, projects.New(r.DB))
	memberEnabled, attachmentEnabled := r.Config.Starter.MemberManagement, r.Config.Starter.Attachments
	customerEnabled := r.Config.Starter.Customers
	group.GET("/capabilities", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		snapshot, err := accessService.Snapshot(c.Request.Context())
		if err != nil {
			status := 503
			if errors.Is(err, identity.ErrUnauthenticated) {
				status = 401
			}
			c.JSON(status, gin.H{"code": status, "msg": "capabilities unavailable"})
			return
		}
		enabled := append([]string{"access"}, r.Config.Starter.Modules...)
		if r.Config.Starter.Projects {
			enabled = append(enabled, "projects")
		}
		if customerEnabled {
			enabled = append(enabled, "customers")
		}
		if attachmentEnabled {
			enabled = append(enabled, "attachments")
		}
		if memberEnabled {
			enabled = append(enabled, "members")
		}
		tenants := []string{}
		for _, scope := range snapshot.Namespaces {
			if memberEnabled && scope.Namespace.Kind == "tenant" && scope.Actions["members"]["read"] != "" {
				tenants = append(tenants, scope.Namespace.TenantID)
			}
		}
		c.JSON(200, gin.H{"code": 0, "data": gin.H{"format": snapshot.Format, "namespaces": snapshot.Namespaces, "fingerprint": snapshot.Fingerprint, "enabledModules": enabled, "memberManagement": memberEnabled, "managedTenants": tenants, "attachments": attachmentEnabled, "customers": customerEnabled}})
	})
	if !r.Config.Starter.Projects {
		return
	}
	projects.RegisterBusiness(group, projects.New(r.DB))
	if customerEnabled {
		customerGroup := group.Group("")

		customers.Register(customerGroup, customers.New(r.DB))
	}
	if r.Config.Starter.Attachments {
		attachmentGroup := group.Group("")

		attachments.Register(attachmentGroup, attachments.New(r.DB))
	}
	memberGroup := management.Group("")

	members.Register(memberGroup, members.New(r.DB, modules.Catalog()), r.Config.Starter.MemberManagement)
	routecontract.Register(group.Group(""), businessRoutes)
}
