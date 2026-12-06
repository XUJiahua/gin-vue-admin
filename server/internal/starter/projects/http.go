package projects

import (
	"errors"
	authz "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/httpinput"
	"io"
	"net/http"
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Register expects an authenticated group. The service still requires a Principal,
// so forgetting the authentication adapter denies requests instead of widening access.
func Register(group *gin.RouterGroup, service *Service) {
	RegisterMe(group, service)
	RegisterBusiness(group, service)
}
func RegisterMe(group *gin.RouterGroup, service *Service) {
	group.GET("/me", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		rows, err := service.Memberships(c.Request.Context())
		if err != nil {
			send(c, nil, err)
			return
		}
		p, err := identity.FromContext(c.Request.Context())
		send(c, gin.H{"principal": p, "memberships": rows}, err)
	})
}
func RegisterBusiness(group *gin.RouterGroup, service *Service) {
	projects := group.Group("/tenants/:tenantID/projects")
	projects.GET("", func(c *gin.Context) {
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
		rows, err := service.List(c.Request.Context(), c.Param("tenantID"), limit, offset)
		if err != nil {
			send(c, nil, err)
			return
		}
		send(c, rows, err)
	})
	projects.GET("/:id", func(c *gin.Context) {
		if !validID(c.Param("id")) {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := service.Get(c.Request.Context(), c.Param("tenantID"), c.Param("id"))
		send(c, row, err)
	})
	projects.POST("", func(c *gin.Context) {
		var body struct {
			Title string `json:"title"`
		}
		if err := decode(c, &body); err != nil {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := service.Create(c.Request.Context(), c.Param("tenantID"), body.Title)
		send(c, row, err)
	})
	projects.PATCH("/:id", func(c *gin.Context) {
		var body struct {
			Title   string `json:"title"`
			Version int64  `json:"version"`
		}
		if !validID(c.Param("id")) || decode(c, &body) != nil {
			send(c, nil, ErrInvalid)
			return
		}
		row, err := service.Update(c.Request.Context(), c.Param("tenantID"), c.Param("id"), body.Title, body.Version)
		send(c, row, err)
	})
	projects.DELETE("/:id", func(c *gin.Context) {
		var body struct {
			Version int64 `json:"version"`
		}
		if !validID(c.Param("id")) || decode(c, &body) != nil {
			send(c, nil, ErrInvalid)
			return
		}
		err := service.Delete(c.Request.Context(), c.Param("tenantID"), c.Param("id"), body.Version)
		send(c, nil, err)
	})
}

func validID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed != uuid.Nil && parsed.String() == id
}
func decode(c *gin.Context, body interface{}) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	return httpinput.Decode(raw, body)
}
func send(c *gin.Context, data interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": data, "msg": "success"})
		return
	}
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, authz.ErrUnavailable):
		status = http.StatusServiceUnavailable
		message = "authorization unavailable"
	case errors.Is(err, identity.ErrUnauthenticated):
		status = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, ErrForbidden):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, ErrInvalid):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
		message = err.Error()
	default:
		_ = c.Error(err)
	}
	c.JSON(status, gin.H{"code": status, "data": nil, "msg": message})
}
