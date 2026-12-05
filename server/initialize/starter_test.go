package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	autoInitialize "github.com/flipped-aurora/gin-vue-admin/server/plugin/auto/initialize"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProductionOmitsDevelopmentRoutes(t *testing.T) {
	oldConfig, oldDB, oldLog := global.GVA_CONFIG, global.GVA_DB, global.GVA_LOG
	t.Cleanup(func() { global.GVA_CONFIG = oldConfig; global.GVA_DB = oldDB; global.GVA_LOG = oldLog })
	gin.SetMode(gin.TestMode)
	for _, prefix := range []string{"", "/api"} {
		global.GVA_CONFIG = config.Server{Starter: config.Starter{Environment: "production"}, System: config.System{RouterPrefix: prefix}, Local: config.Local{StorePath: "uploads"}}
		global.GVA_DB = nil
		global.GVA_LOG = zap.NewNop()
		engine := Routers()
		autoInitialize.InitializeRouter(engine)
		for _, route := range engine.Routes() {
			for _, forbidden := range []string{"/autoCode/", "/skills/", "/swagger/", "/init/initdb", "/system/setSystemConfig", "/system/reloadSystem", "/system/getSystemConfig"} {
				if strings.Contains(route.Path, forbidden) {
					t.Fatalf("production registered %s", route.Path)
				}
			}
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("GET", prefix+"/health", nil))
		if w.Code != 200 {
			t.Fatalf("health: %d", w.Code)
		}
	}
}
func TestFormerlyPublicToolsRequireAuthentication(t *testing.T) {
	oldConfig, oldDB, oldLog := global.GVA_CONFIG, global.GVA_DB, global.GVA_LOG
	t.Cleanup(func() { global.GVA_CONFIG = oldConfig; global.GVA_DB = oldDB; global.GVA_LOG = oldLog })
	gin.SetMode(gin.TestMode)
	global.GVA_CONFIG = config.Server{Starter: config.Starter{Environment: "development", DevelopmentTools: true, LegacyAdmin: true}, Local: config.Local{StorePath: "uploads"}}
	global.GVA_DB = nil
	global.GVA_LOG = zap.NewNop()
	engine := Routers()
	autoInitialize.InitializeRouter(engine)
	for _, path := range []string{"/autoCode/llmAuto", "/autoCode/llmAutoSSE", "/autoCode/initMenu", "/autoCode/initAPI", "/autoCode/initDictionary", "/skills/downloadOnlineSkill"} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != 401 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
