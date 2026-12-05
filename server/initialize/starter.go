package initialize

import (
	"context"
	"fmt"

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
	auth.Register(engine.Group(global.GVA_CONFIG.System.RouterPrefix + "/starter/auth"))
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
	memberGroup := group.Group("")
	memberGroup.Use(middleware.StarterMemberWrites())
	members.Register(memberGroup, members.New(global.GVA_DB), global.GVA_CONFIG.Starter.MemberManagement)
	if err := modules.Register(group, global.GVA_DB, global.GVA_CONFIG.Starter.Modules); err != nil {
		panic(err)
	}
}
