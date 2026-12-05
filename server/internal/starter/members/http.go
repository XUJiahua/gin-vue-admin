package members

import (
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"strconv"
)

// Register requires the standard authenticated Starter group; services still
// require a context Principal and live manager capability independently.
func Register(group *gin.RouterGroup, s *Service, enabled bool) {
	group.GET("/capabilities", func(c *gin.Context) {
		if _, err := identity.FromContext(c.Request.Context()); err != nil {
			send(c, nil, err)
			return
		}
		tenants := []string{}
		var err error
		if enabled {
			tenants, err = s.ManagedTenants(c.Request.Context())
		}
		send(c, gin.H{"memberManagement": enabled, "managedTenants": tenants}, err)
	})
	if !enabled {
		return
	}
	routes := group.Group("/tenants/:tenantID/members")
	routes.GET("", func(c *gin.Context) {
		limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if err != nil {
			send(c, nil, ErrInvalid)
			return
		}
		offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
		if err != nil {
			send(c, nil, ErrInvalid)
			return
		}
		rows, err := s.List(c.Request.Context(), c.Param("tenantID"), limit, offset)
		send(c, rows, err)
	})
	routes.POST("", func(c *gin.Context) {
		var body struct {
			Subject string `json:"subject"`
			Values
		}
		if decode(c, &body) != nil {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := s.Create(c.Request.Context(), c.Param("tenantID"), body.Subject, body.Values)
		send(c, row, err)
	})
	routes.PATCH("/:subject", func(c *gin.Context) {
		var body struct {
			Version int64 `json:"version"`
			Values
		}
		if decode(c, &body) != nil {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := s.Update(c.Request.Context(), c.Param("tenantID"), c.Param("subject"), body.Values, body.Version)
		send(c, row, err)
	})
	routes.DELETE("/:subject", func(c *gin.Context) {
		var body struct {
			Version         int64 `json:"version"`
			AckSharedPolicy bool  `json:"ackSharedPolicy"`
		}
		if decode(c, &body) != nil {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := s.Revoke(c.Request.Context(), c.Param("tenantID"), c.Param("subject"), body.Version, body.AckSharedPolicy)
		send(c, row, err)
	})
}
func decode(c *gin.Context, body interface{}) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	return httpinput.Decode(data, body)
}
func send(c *gin.Context, data interface{}, err error) {
	if err == nil {
		c.JSON(200, gin.H{"code": 0, "data": data, "msg": "success"})
		return
	}
	status, message := 500, "internal server error"
	switch {
	case errors.Is(err, identity.ErrUnauthenticated):
		status = 401
		message = err.Error()
	case errors.Is(err, ErrForbidden):
		status = 403
		message = err.Error()
	case errors.Is(err, ErrInvalid):
		status = 400
		message = err.Error()
	case errors.Is(err, ErrNotFound):
		status = 404
		message = err.Error()
	case errors.Is(err, ErrConflict):
		status = 409
		message = err.Error()
	default:
		_ = c.Error(err)
	}
	c.JSON(status, gin.H{"code": status, "data": nil, "msg": message})
}
