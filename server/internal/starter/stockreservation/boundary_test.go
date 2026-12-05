package stockreservation_test

import (
	"net/http/httptest"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/stockreservation"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

func TestProductionBoundaryStockRoutes(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		cfg := config.Server{}
		cfg.System.RouterPrefix = "/api"
		if enabled {
			cfg.Starter.Modules = []string{"stockreservation"}
		}
		engine := gin.New()
		engine.Use(middleware.StarterBoundary(nil, cfg)...)
		group := engine.Group("/api/starter")
		// Stop at the business authentication seam: boundary permission must never
		// substitute for business authentication, even when the module is enabled.
		group.Use(func(c *gin.Context) { c.AbortWithStatusJSON(401, gin.H{"msg": "authentication required"}) })
		stockreservation.Register(group, stockreservation.New(nil))
		// Even accidentally registered guessed CRUD and extra methods stay blocked.
		for _, route := range []struct{ method, path string }{
			{"GET", "/tenants/:tenantID/stockreservation"},
			{"POST", "/tenants/:tenantID/stockreservation"},
			{"GET", "/tenants/:tenantID/stockreservation/:id"},
			{"PATCH", "/tenants/:tenantID/stockreservation/:id"},
			{"DELETE", "/tenants/:tenantID/stockreservation/:id"},
			{"PATCH", "/tenants/:tenantID/stocklots/:id"},
			{"DELETE", "/tenants/:tenantID/reservations/:id"},
			{"GET", "/tenants/:tenantID/reservations/:id/release"},
		} {
			group.Handle(route.method, route.path, func(c *gin.Context) { c.Status(200) })
		}
		for _, route := range []struct {
			method, path string
			domain       bool
		}{
			{"GET", "/stocklots", true}, {"GET", "/reservations", true},
			{"POST", "/reservations", true}, {"POST", "/reservations/id/release", true}, {"POST", "/reservations/id/fulfill", true},
			{"GET", "/stockreservation", false}, {"POST", "/stockreservation", false},
			{"GET", "/stockreservation/id", false}, {"PATCH", "/stockreservation/id", false}, {"DELETE", "/stockreservation/id", false},
			{"PATCH", "/stocklots/id", false}, {"DELETE", "/reservations/id", false}, {"GET", "/reservations/id/release", false},
		} {
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(route.method, "/api/starter/tenants/alpha"+route.path, nil))
			want := 404
			if enabled && route.domain {
				want = 401
			}
			if out.Code != want {
				t.Errorf("enabled=%v %s %s: got %d want %d body=%s", enabled, route.method, route.path, out.Code, want, out.Body.String())
			}
		}
	}
}
