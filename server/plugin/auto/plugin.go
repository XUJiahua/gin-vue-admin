package auto

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"

	"github.com/flipped-aurora/gin-vue-admin/server/plugin/auto/initialize"
	interfaces "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

// Register only mounts routes; schema and metadata are provisioned offline.
func (p *plugin) Register(engine *gin.Engine) {
	if !global.GVA_CONFIG.Starter.ToolsEnabled() {
		return
	}
	initialize.Router(engine)
}
