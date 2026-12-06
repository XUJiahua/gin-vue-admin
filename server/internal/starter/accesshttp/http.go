// Package accesshttp is the authenticated HTTP adapter for the access module.
package accesshttp

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
)

func send(c *gin.Context, data any, err error) {
	if err == nil {
		c.JSON(200, gin.H{"code": 0, "data": data, "msg": "success"})
		return
	}
	status, msg := 503, "authorization unavailable"
	switch {
	case errors.Is(err, identity.ErrUnauthenticated):
		status, msg = 401, "authentication required"
	case errors.Is(err, access.ErrForbidden):
		status, msg = 403, "permission or delegation denied"
	case errors.Is(err, access.ErrInvalid):
		status, msg = 400, "invalid authorization request"
	case errors.Is(err, access.ErrNotFound):
		status, msg = 404, "authorization resource not found"
	case errors.Is(err, access.ErrConflict):
		status, msg = 409, "authorization changed or last administrator would be lost; refresh and review"
	default:
		_ = c.Error(err)
	}
	c.JSON(status, gin.H{"code": status, "data": nil, "msg": msg})
}
func decode(c *gin.Context) (access.Mutation, error) {
	var in access.Mutation
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return in, access.ErrInvalid
	}
	if err = httpinput.Decode(raw, &in); err != nil {
		return in, access.ErrInvalid
	}
	return in, nil
}

// Register requires the dedicated immutable header-only-local/external-cookie
// authenticated group. Domain services independently check principal/live grants.
func Register(group *gin.RouterGroup, s *access.Service) {
	register(group.Group("/access/platform"), s, false)
	register(group.Group("/tenants/:tenantID/access"), s, true)
}
func register(g *gin.RouterGroup, s *access.Service, tenantScope bool) {
	tenant := func(c *gin.Context) string {
		if tenantScope {
			return c.Param("tenantID")
		}
		return ""
	}
	g.GET("/roles", func(c *gin.Context) { out, e := s.ReadRoles(c.Request.Context(), tenant(c)); send(c, out, e) })
	g.GET("/permissions", func(c *gin.Context) {
		out, e := s.ReadRoles(c.Request.Context(), tenant(c))
		send(c, out.Permissions, e)
	})
	g.GET("/bindings", func(c *gin.Context) {
		out, e := s.ReadBindings(c.Request.Context(), tenant(c), c.Query("subject"))
		send(c, out, e)
	})
	g.GET("/assignable-subjects", func(c *gin.Context) {
		limit, e := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if e != nil {
			send(c, nil, access.ErrInvalid)
			return
		}
		offset, e := strconv.Atoi(c.DefaultQuery("offset", "0"))
		if e != nil {
			send(c, nil, access.ErrInvalid)
			return
		}
		out, e := s.AssignableSubjects(c.Request.Context(), tenant(c), c.Query("roleId"), limit, offset)
		send(c, out, e)
	})
	mutate := func(kind string, preview bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			in, e := decode(c)
			if e != nil {
				send(c, nil, e)
				return
			}
			if in.Kind != "" && in.Kind != kind {
				send(c, nil, access.ErrInvalid)
				return
			}
			in.Kind = kind
			if kind == "role" {
				if in.Role == nil {
					send(c, nil, access.ErrInvalid)
					return
				}
				id := c.Param("roleID")
				if id != "" {
					if in.Role.ID != "" && in.Role.ID != id {
						send(c, nil, access.ErrInvalid)
						return
					}
					in.Role.ID = id
				} else if !preview && in.Role.ID != "" {
					send(c, nil, access.ErrInvalid)
					return
				}
				if c.Request.Method == "DELETE" {
					in.Role.Deleted = true
					in.Role.Enabled = false
				}
			}
			out, e := s.Mutate(c.Request.Context(), tenant(c), in, preview)
			send(c, out, e)
		}
	}
	g.POST("/roles/preview", mutate("role", true))
	g.POST("/roles", mutate("role", false))
	g.PATCH("/roles/:roleID", mutate("role", false))
	g.DELETE("/roles/:roleID", mutate("role", false))
	g.POST("/bindings/preview", mutate("bindings", true))
	g.PUT("/bindings", mutate("bindings", false))
}
