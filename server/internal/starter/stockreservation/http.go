package stockreservation

import (
	"encoding/json"
	"errors"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"io"
	"net/http"
	"strconv"
)

func validID(id string) bool {
	u, e := uuid.Parse(id)
	return e == nil && u != uuid.Nil && u.String() == id
}

// Decode a flat object token-by-token so duplicate keys and case aliases cannot
// be silently accepted by encoding/json's struct decoder.
func decode(c *gin.Context, fields ...string) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return nil, ErrInvalid
	}
	allowed := map[string]bool{}
	for _, f := range fields {
		allowed[f] = true
	}
	values := map[string]json.RawMessage{}
	for d.More() {
		t, e = d.Token()
		if e != nil {
			return nil, ErrInvalid
		}
		key, ok := t.(string)
		if !ok || !allowed[key] || values[key] != nil {
			return nil, ErrInvalid
		}
		var raw json.RawMessage
		if d.Decode(&raw) != nil {
			return nil, ErrInvalid
		}
		values[key] = raw
	}
	if t, e = d.Token(); e != nil || t != json.Delim('}') {
		return nil, ErrInvalid
	}
	if d.Decode(new(any)) != io.EOF || len(values) != len(fields) {
		return nil, ErrInvalid
	}
	return values, nil
}
func integer(raw json.RawMessage) (int64, error) {
	// Null must not decode as the zero value; strconv also rejects fractions,
	// exponent notation, strings and booleans.
	n, e := strconv.ParseInt(string(raw), 10, 64)
	if e != nil || n < 1 {
		return 0, ErrInvalid
	}
	return n, nil
}
func Register(group *gin.RouterGroup, s *Service) {
	base := group.Group("/tenants/:tenantID")
	for _, kind := range []string{"stocklots", "reservations"} {
		base.GET("/"+kind, func(c *gin.Context) {
			limit, e := strconv.Atoi(c.DefaultQuery("limit", "20"))
			offset, e2 := strconv.Atoi(c.DefaultQuery("offset", "0"))
			if e != nil || e2 != nil {
				send(c, nil, ErrInvalid)
				return
			}
			if kind == "stocklots" {
				rows, e := s.Lots(c.Request.Context(), c.Param("tenantID"), limit, offset)
				send(c, rows, e)
			} else {
				rows, e := s.Reservations(c.Request.Context(), c.Param("tenantID"), limit, offset)
				send(c, rows, e)
			}
		})
	}
	base.POST("/reservations", func(c *gin.Context) {
		b, e := decode(c, "lotId", "quantity")
		if e != nil {
			send(c, nil, ErrInvalid)
			return
		}
		var lot string
		q, e := integer(b["quantity"])
		if e != nil || q > 1000 || json.Unmarshal(b["lotId"], &lot) != nil || !validID(lot) {
			send(c, nil, ErrInvalid)
			return
		}
		row, e := s.Reserve(c.Request.Context(), c.Param("tenantID"), lot, q)
		send(c, row, e)
	})
	for _, action := range []string{"release", "fulfill"} {
		base.POST("/reservations/:id/"+action, func(c *gin.Context) {
			b, e := decode(c, "version")
			if e != nil || !validID(c.Param("id")) {
				send(c, nil, ErrInvalid)
				return
			}
			v, e := integer(b["version"])
			if e != nil {
				send(c, nil, e)
				return
			}
			row, e := s.Transition(c.Request.Context(), c.Param("tenantID"), c.Param("id"), v, action)
			send(c, row, e)
		})
	}
}
func send(c *gin.Context, data interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": data, "msg": "success"})
		return
	}
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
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
