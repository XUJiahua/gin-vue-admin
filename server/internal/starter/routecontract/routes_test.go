package routecontract

import (
	"github.com/gin-gonic/gin"
	"testing"
)

func TestExactBusinessRoutes(t *testing.T) {
	h := func(c *gin.Context) { c.Status(204) }
	for _, routes := range [][]Route{
		{{"GET", "/starter/auth/providers", h}},
		{{"HEAD", "/tenants/:tenantID/widgets", h}},
		{{"OPTIONS", "/tenants/:tenantID/widgets", h}},
		{{"GET", "/tenants/:tenantID/*rest", h}},
		{{"GET", "/tenants/:tenantID/widgets", h}, {"GET", "/tenants/:tenantID/widgets", h}},
	} {
		if Validate(routes) == nil {
			t.Fatal("accepted invalid module routes")
		}
	}
	g := New()
	g.Group("/tenants/:tenantID/widgets").POST("/:id/complete", h)
	if err := Validate(g.Routes()); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	if CheckRegistered(r, "/starter", g.Routes()) == nil {
		t.Fatal("missing handlers accepted")
	}
	Register(r.Group("/starter"), g.Routes())
	if err := CheckRegistered(r, "/starter", g.Routes()); err != nil {
		t.Fatal(err)
	}
	if routes := r.Routes(); len(routes) != 1 || routes[0].Path != "/starter/tenants/:tenantID/widgets/:id/complete" {
		t.Fatal(routes)
	}
}
