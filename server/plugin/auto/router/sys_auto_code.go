package router

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/gin-gonic/gin"
)

type AutoCodeRouter struct{}

func (s *AutoCodeRouter) InitAutoCodeRouter(Router *gin.RouterGroup, RouterPublic *gin.RouterGroup) {
	if !global.GVA_CONFIG.Starter.ToolsEnabled() {
		return
	}
	autoCodeRouter := Router.Group("autoCode")
	publicAutoCodeRouter := Router.Group("autoCode")
	{
		autoCodeRouter.GET("getDB", autoCodeApi.GetDB)
		autoCodeRouter.GET("getTables", autoCodeApi.GetTables)
		autoCodeRouter.GET("getColumn", autoCodeApi.GetColumn)
	}
	{
		autoCodeRouter.POST("preview", autoCodeTemplateApi.Preview)
		autoCodeRouter.POST("createTemp", autoCodeTemplateApi.Create)
		autoCodeRouter.POST("addFunc", autoCodeTemplateApi.AddFunc)
	}
	{
		autoCodeRouter.POST("mcp", autoCodeTemplateApi.MCP)
		autoCodeRouter.POST("mcpStatus", autoCodeTemplateApi.MCPStatus)
		autoCodeRouter.POST("mcpStart", autoCodeTemplateApi.MCPStart)
		autoCodeRouter.POST("mcpStop", autoCodeTemplateApi.MCPStop)
		autoCodeRouter.POST("mcpList", autoCodeTemplateApi.MCPList)
		autoCodeRouter.POST("mcpRoutes", autoCodeTemplateApi.MCPRoutes)
		autoCodeRouter.POST("mcpTest", autoCodeTemplateApi.MCPTest)
	}
	{
		autoCodeRouter.POST("getPackage", autoCodePackageApi.All)
		autoCodeRouter.POST("delPackage", autoCodePackageApi.Delete)
		autoCodeRouter.POST("createPackage", autoCodePackageApi.Create)
		autoCodeRouter.POST("saveAIWorkflowSession", aiWorkflowSessionApi.Save)
		autoCodeRouter.POST("getAIWorkflowSessionList", aiWorkflowSessionApi.GetList)
		autoCodeRouter.POST("getAIWorkflowSessionDetail", aiWorkflowSessionApi.GetDetail)
		autoCodeRouter.POST("deleteAIWorkflowSession", aiWorkflowSessionApi.Delete)
		autoCodeRouter.POST("dumpAIWorkflowMarkdown", aiWorkflowSessionApi.DumpMarkdown)
	}
	{
		autoCodeRouter.GET("getTemplates", autoCodePackageApi.Templates)
	}
	{
		autoCodeRouter.POST("pubPlug", autoCodePluginApi.Packaged)
		autoCodeRouter.POST("installPlugin", autoCodePluginApi.Install)
		autoCodeRouter.POST("removePlugin", autoCodePluginApi.Remove)
		autoCodeRouter.GET("getPluginList", autoCodePluginApi.GetPluginList)
	}
	{
		publicAutoCodeRouter.POST("llmAuto", autoCodeApi.LLMAuto)
		publicAutoCodeRouter.POST("llmAutoSSE", autoCodeApi.LLMAutoSSE)
		publicAutoCodeRouter.POST("initMenu", autoCodePluginApi.InitMenu)
		publicAutoCodeRouter.POST("initAPI", autoCodePluginApi.InitAPI)
		publicAutoCodeRouter.POST("initDictionary", autoCodePluginApi.InitDictionary)
	}
}
