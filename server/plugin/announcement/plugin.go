package announcement

import (
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/initialize"
	pluginUtils "github.com/flipped-aurora/gin-vue-admin/server/plugin/plugin-tool/utils"
	interfaces "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

// Register mounts routes and remembers a pure in-memory tooling catalog.
// Schema and database metadata are provisioned offline.
func (p *plugin) Register(group *gin.Engine) {
	pluginUtils.RememberPluginData("announcement", initialize.APIs(), initialize.Menus(), nil)
	initialize.Router(group)
}
