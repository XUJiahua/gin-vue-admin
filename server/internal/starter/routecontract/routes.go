// Package routecontract collects exact business routes. Modules cannot declare
// anonymous exceptions or choose authentication / Origin policy.
package routecontract

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type Route struct {
	Method, Path string
	Handler      gin.HandlerFunc
}
type Group struct {
	prefix string
	routes *[]Route
}

func New() *Group                                            { routes := []Route{}; return &Group{routes: &routes} }
func (g *Group) Group(path string) *Group                    { return &Group{prefix: g.prefix + path, routes: g.routes} }
func (g *Group) GET(path string, handler gin.HandlerFunc)    { g.add(http.MethodGet, path, handler) }
func (g *Group) POST(path string, handler gin.HandlerFunc)   { g.add(http.MethodPost, path, handler) }
func (g *Group) PATCH(path string, handler gin.HandlerFunc)  { g.add(http.MethodPatch, path, handler) }
func (g *Group) DELETE(path string, handler gin.HandlerFunc) { g.add(http.MethodDelete, path, handler) }
func (g *Group) add(method, path string, handler gin.HandlerFunc) {
	*g.routes = append(*g.routes, Route{method, g.prefix + path, handler})
}
func (g *Group) Routes() []Route { return append([]Route(nil), (*g.routes)...) }
func Validate(routes []Route) error {
	seen := map[string]bool{}
	for _, route := range routes {
		key := route.Method + " " + route.Path
		if seen[key] || route.Handler == nil || !strings.HasPrefix(route.Path, "/tenants/:tenantID/") || strings.Contains(route.Path, "*") {
			return fmt.Errorf("invalid or duplicate business route: %s", key)
		}
		switch route.Method {
		case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete:
		default:
			return fmt.Errorf("unsupported business method: %s", key)
		}
		seen[key] = true
	}
	return nil
}
func Register(group *gin.RouterGroup, routes []Route) {
	if err := Validate(routes); err != nil {
		panic(err)
	}
	for _, route := range routes {
		group.Handle(route.Method, route.Path, route.Handler)
	}
}

// CheckRegistered rejects an incomplete assembly after handlers are installed.
func CheckRegistered(engine *gin.Engine, prefix string, routes []Route) error {
	registered := map[string]bool{}
	for _, route := range engine.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, route := range routes {
		if !registered[route.Method+" "+prefix+route.Path] {
			return fmt.Errorf("business route not registered: %s %s", route.Method, route.Path)
		}
	}
	return nil
}
