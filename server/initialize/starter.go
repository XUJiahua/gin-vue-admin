package initialize

import (
	"context"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

func registerStarter(engine *gin.Engine) {
	auth, err := starterOIDC()
	if err != nil {
		panic(fmt.Errorf("starter OIDC initialization failed: %w", err))
	}
	logout := []func(*gin.Context) error{}
	if global.GVA_CONFIG.Starter.HeaderOnly {
		logout = append(logout, starterLocalLogout)
	}
	auth.Register(engine.Group(global.GVA_CONFIG.System.RouterPrefix+"/starter/auth"), logout...)
	if !global.GVA_CONFIG.Starter.Projects {
		return
	}
	if err := migrate.Check(context.Background(), global.GVA_DB); err != nil {
		panic(fmt.Errorf("starter schema is not ready: %w", err))
	}
	// The legacy admin Casbin namespace does not imply tenant membership. Business
	// modules use their own live data scope, without an authority-id administrator bypass.
	group := engine.Group(global.GVA_CONFIG.System.RouterPrefix + "/starter")
	group.Use(middleware.StarterAuthentication(auth)...)
	projects.Register(group, projects.New(global.GVA_DB))
	memberEnabled, attachmentEnabled := global.GVA_CONFIG.Starter.MemberManagement, global.GVA_CONFIG.Starter.Attachments
	customerEnabled := global.GVA_CONFIG.Starter.Customers
	memberService := members.New(global.GVA_DB)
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
		enabled := append([]string{"projects"}, global.GVA_CONFIG.Starter.Modules...)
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
		customerGroup.Use(middleware.StarterBusinessWrites())
		customers.Register(customerGroup, customers.New(global.GVA_DB))
	}
	if global.GVA_CONFIG.Starter.Attachments {
		attachmentGroup := group.Group("")
		attachmentGroup.Use(middleware.StarterBusinessWrites())
		attachments.Register(attachmentGroup, attachments.New(global.GVA_DB))
	}
	memberGroup := group.Group("")
	memberGroup.Use(middleware.StarterMemberWrites())
	members.Register(memberGroup, members.New(global.GVA_DB), global.GVA_CONFIG.Starter.MemberManagement)
	if err := modules.Register(group.Group("", middleware.StarterBusinessWrites()), global.GVA_DB, global.GVA_CONFIG.Starter.Modules); err != nil {
		panic(err)
	}
}
