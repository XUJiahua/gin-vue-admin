package initialize

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/routecontract"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtimehttp"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/webui"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/docs"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/router"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// 初始化总路由

func Routers() *gin.Engine {
	if global.GVA_CONFIG.Starter.LegacySchemaCheck {
		if err := legacyschema.Check(context.Background(), global.GVA_DB); err != nil {
			panic(fmt.Errorf("legacy schema is not ready: %w", err))
		}
	}

	Router := gin.New()
	if err := Router.SetTrustedProxies(global.GVA_CONFIG.Starter.TrustedProxies); err != nil {
		panic("invalid trusted proxy configuration")
	}
	var static map[string][]byte
	paths := []string{}
	if global.GVA_CONFIG.Starter.WebUI {
		var err error
		static, err = webui.Routes()
		if err != nil {
			panic(err)
		}
		for p := range static {
			paths = append(paths, p)
		}
	}
	var observer *runtimehttp.Observer
	if global.GVA_CONFIG.Starter.Operations {
		var err error
		observer, err = runtimehttp.New(os.Getenv(global.GVA_CONFIG.Starter.ObserveTokenEnv), global.GVA_LOG)
		if err != nil {
			panic(err)
		}
		Router.Use(observer.Middleware())
	}
	// 使用自定义的 Recovery 中间件，记录 panic 并入库
	if global.GVA_CONFIG.Starter.Operations {
		Router.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) { c.AbortWithStatusJSON(500, gin.H{"code": 500, "msg": "request failed"}) }))
	} else {
		Router.Use(middleware.GinRecovery(true))
	}
	if gin.Mode() == gin.DebugMode && !global.GVA_CONFIG.Starter.Operations {
		Router.Use(gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
			// Authorization codes/state must never appear in access logs.
			return fmt.Sprintf("%s %s %d %s\n", p.Method, strings.SplitN(p.Path, "?", 2)[0], p.StatusCode, p.Latency)
		}))
	}

	businessRoutes, err := modules.Routes(global.GVA_DB, global.GVA_CONFIG.Starter.Modules)
	if err != nil {
		panic(err)
	}
	Router.Use(middleware.StarterBoundaryRoutes(global.GVA_DB, global.GVA_CONFIG, businessRoutes, paths...)...)
	if global.GVA_CONFIG.Starter.LegacyAdmin && global.GVA_DB != nil {
		if err := migrate.Check(context.Background(), global.GVA_DB); err != nil {
			panic(fmt.Errorf("legacy administration requires offline Starter migration: %w", err))
		}
	}
	systemRouter := router.RouterGroupApp.System
	exampleRouter := router.RouterGroupApp.Example
	// 如果想要不使用nginx代理前端网页，可以修改 web/.env.production 下的
	// VUE_APP_BASE_API = /
	// VUE_APP_BASE_PATH = http://localhost
	// 然后执行打包命令 npm run build。在打开下面3行注释
	// Router.StaticFile("/favicon.ico", "./dist/favicon.ico")
	// Router.Static("/assets", "./dist/assets")   // dist里面的静态资源
	// Router.StaticFile("/", "./dist/index.html") // 前端网页入口页面

	if global.GVA_CONFIG.Starter.LegacyAdmin {
		registerStarterFiles(Router, global.GVA_CONFIG.Local.StorePath)
	}
	// Router.Use(middleware.LoadTls())  // 如果需要使用https 请打开此中间件 然后前往 core/server.go 将启动模式 更变为 Router.RunTLS("端口","你的cre/pem文件","你的key文件")
	// 跨域，如需跨域可以打开下面的注释
	// Router.Use(middleware.Cors()) // 直接放行全部跨域请求
	// Router.Use(middleware.CorsByRules()) // 按照配置的规则放行跨域请求
	// global.GVA_LOG.Info("use middleware cors")
	docs.SwaggerInfo.BasePath = global.GVA_CONFIG.System.RouterPrefix
	if global.GVA_CONFIG.Starter.ToolsEnabled() {
		Router.GET(global.GVA_CONFIG.System.RouterPrefix+"/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	global.GVA_LOG.Info("register swagger handler")
	// 方便统一添加路由组前缀 多服务器上线使用

	PublicGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)
	PrivateGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)

	// Engine-wide boundary supplies header JWT, live account, platform grant and fresh Casbin.

	{
		// 健康监测
		PublicGroup.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, "ok")
		})
	}
	{
		systemRouter.InitBaseRouter(PublicGroup) // 注册基础功能路由 不做鉴权
		systemRouter.InitInitRouter(PublicGroup) // checkdb remains available for the login UI
	}

	if global.GVA_CONFIG.Starter.LegacyAdmin {

		{
			systemRouter.InitApiRouter(PrivateGroup, PublicGroup)               // 注册功能api路由
			systemRouter.InitJwtRouter(PrivateGroup)                            // jwt相关路由
			systemRouter.InitUserRouter(PrivateGroup)                           // 注册用户路由
			systemRouter.InitMenuRouter(PrivateGroup)                           // 注册menu路由
			systemRouter.InitSystemRouter(PrivateGroup)                         // system相关路由
			systemRouter.InitSysVersionRouter(PrivateGroup)                     // 发版相关路由
			systemRouter.InitCasbinRouter(PrivateGroup)                         // 权限相关路由
			systemRouter.InitAuthorityRouter(PrivateGroup)                      // 注册角色路由
			systemRouter.InitSysDictionaryRouter(PrivateGroup)                  // 字典管理
			systemRouter.InitSysOperationRecordRouter(PrivateGroup)             // 操作记录
			systemRouter.InitSysDictionaryDetailRouter(PrivateGroup)            // 字典详情管理
			systemRouter.InitAuthorityBtnRouterRouter(PrivateGroup)             // 按钮权限管理
			systemRouter.InitSysExportTemplateRouter(PrivateGroup, PublicGroup) // 导出模板
			systemRouter.InitSysParamsRouter(PrivateGroup, PublicGroup)         // 参数管理
			systemRouter.InitSysErrorRouter(PrivateGroup, PublicGroup)          // 错误日志
			systemRouter.InitLoginLogRouter(PrivateGroup)                       // 登录日志
			systemRouter.InitApiTokenRouter(PrivateGroup)                       // apiToken签发
			exampleRouter.InitCustomerRouter(PrivateGroup)                      // 客户路由
			exampleRouter.InitFileUploadAndDownloadRouter(PrivateGroup)         // 文件上传下载功能路由
			exampleRouter.InitAttachmentCategoryRouterRouter(PrivateGroup)      // 文件上传下载分类
		}

		//插件路由安装
		InstallPlugin(PrivateGroup, PublicGroup, Router)

		// 注册业务路由
		initBizRouter(PrivateGroup, PublicGroup)

	}

	registerStarter(Router, businessRoutes)
	if err := routecontract.CheckRegistered(Router, global.GVA_CONFIG.System.RouterPrefix+"/starter", businessRoutes); err != nil {
		panic(err)
	}
	if observer != nil {
		observer.Register(Router, starterReady)
	}
	if static != nil {
		webui.Register(Router, static)
	}

	global.GVA_ROUTERS = Router.Routes()

	global.GVA_LOG.Info("router register success")
	return Router
}
