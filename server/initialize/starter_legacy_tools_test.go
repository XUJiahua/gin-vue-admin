package initialize

import (
	"context"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/adminaccess"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacytools"
	"github.com/gin-gonic/gin"
)

func TestLegacyDataToolsRequireAllDevelopmentSwitches(t *testing.T) {
	namespaces := []string{"/sysExportTemplate", "/fileUploadAndDownload", "/attachmentCategory", "/sysVersion", "/sysApiToken", "/customer"}
	for _, profile := range []string{"zero", "production", "development", "development-tools"} {
		for _, prefix := range []string{"", "/api"} {
			t.Run(profile+prefix, func(t *testing.T) {
				f := newAdminFixture(t, true)
				global.GVA_CONFIG.System.RouterPrefix = prefix
				global.GVA_CONFIG.Starter.Environment = profile
				global.GVA_CONFIG.Starter.DevelopmentTools = false
				if profile == "zero" {
					global.GVA_CONFIG.Starter.Environment = ""
				}
				if profile == "development-tools" {
					global.GVA_CONFIG.Starter.Environment = "development"
					global.GVA_CONFIG.Starter.DevelopmentTools = true
				}
				engine := Routers()
				enabled := profile == "development-tools"
				for _, namespace := range namespaces {
					found := false
					for _, route := range engine.Routes() {
						if strings.HasPrefix(route.Path, prefix+namespace+"/") {
							found = true
							break
						}
					}
					if found != enabled {
						t.Fatalf("%s registered=%t enabled=%t", namespace, found, enabled)
					}
				}
				mustAdmin(t, f.db.Exec("INSERT INTO casbin_rule (id,ptype,v0,v1,v2) VALUES (900,'p','888','/*','OPTIONS')").Error)
				mustAdmin(t, adminaccess.Set(context.Background(), f.db, f.subject, true))
				calls := 0
				for _, namespace := range namespaces {
					path := prefix + namespace + "/late-guard-probe"
					engine.Any(path, func(c *gin.Context) { calls++; c.Status(204) })
					for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"} {
						status := 404
						if enabled {
							status = 204
						}
						adminCall(t, engine, method, path, f.token, status)
						if enabled {
							adminCall(t, engine, method, path, "", 401)
						} else {
							adminCall(t, engine, method, path, "", 404)
						}
					}
				}
				if !enabled && calls != 0 {
					t.Fatal("closed handler executed")
				}
				if enabled && calls != len(namespaces)*7 {
					t.Fatal("explicit development path lost", calls)
				}
			})
		}
	}
}
func TestLegacyToolClassifierDoesNotCatchBusinessOrSimilarNames(t *testing.T) {
	for _, path := range []string{"/starter/tenants/alpha/customers", "/starter/tenants/alpha/attachments", "/customerly/list", "/sysParams/getSysParamsList", "/sysVersioning/list"} {
		if legacytools.Contains(path) {
			t.Fatal("unrelated route caught", path)
		}
	}
}
