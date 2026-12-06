package runtime

import (
	"context"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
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
	if !r.Config.Starter.Projects {
		return
	}
	if err := migrate.Check(context.Background(), r.DB); err != nil {
		panic(fmt.Errorf("starter schema is not ready: %w", err))
	}
	// The legacy admin Casbin namespace does not imply tenant membership. Business
	// modules use their own live data scope, without an authority-id administrator bypass.
	group := engine.Group(r.Config.System.RouterPrefix + "/starter")
	group.Use(r.Local.Authentication(auth))
	projects.Register(group, projects.New(r.DB))
	memberEnabled, attachmentEnabled := r.Config.Starter.MemberManagement, r.Config.Starter.Attachments
	customerEnabled := r.Config.Starter.Customers
	memberService := members.New(r.DB, modules.Catalog())
	group.GET("/capabilities", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if _, err := identity.FromContext(c.Request.Context()); err != nil {
			c.AbortWithStatus(401)
			return
		}
		tenants := []string{}
		var err error
		if memberEnabled {
			tenants, err = memberService.ManagedTenants(c.Request.Context())
		}
		if err != nil {
			status := 500
			if errors.Is(err, identity.ErrUnauthenticated) {
				status = 401
			}
			c.JSON(status, gin.H{"code": status, "msg": "capabilities unavailable"})
			return
		}
		enabled := append([]string{"projects"}, r.Config.Starter.Modules...)
		if customerEnabled {
			enabled = append(enabled, "customers")
		}
		if attachmentEnabled {
			enabled = append(enabled, "attachments")
		}
		if memberEnabled {
			enabled = append(enabled, "members")
		}
		c.JSON(200, gin.H{"code": 0, "data": gin.H{"enabledModules": enabled, "memberManagement": memberEnabled, "managedTenants": tenants, "attachments": attachmentEnabled, "customers": customerEnabled}})
	})
	if customerEnabled {
		customerGroup := group.Group("")

		customers.Register(customerGroup, customers.New(r.DB))
	}
	if r.Config.Starter.Attachments {
		attachmentGroup := group.Group("")

		attachments.Register(attachmentGroup, attachments.New(r.DB))
	}
	memberGroup := group.Group("")

	members.Register(memberGroup, members.New(r.DB, modules.Catalog()), r.Config.Starter.MemberManagement)
	routecontract.Register(group.Group(""), businessRoutes)
}
