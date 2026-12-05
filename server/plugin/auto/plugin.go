package auto

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"

	"github.com/flipped-aurora/gin-vue-admin/server/plugin/auto/initialize"
	pluginUtils "github.com/flipped-aurora/gin-vue-admin/server/plugin/plugin-tool/utils"
	interfaces "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

// Register mounts routes and remembers a pure in-memory tooling catalog.
// Schema and database metadata are provisioned offline.
func (p *plugin) Register(engine *gin.Engine) {
	if !global.GVA_CONFIG.Starter.ToolsEnabled() {
		return
	}
	pluginUtils.RememberPluginData("auto", initialize.APIs(), initialize.Menus(), nil)
	initialize.Router(engine)
}
