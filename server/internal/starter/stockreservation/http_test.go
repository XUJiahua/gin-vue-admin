package stockreservation

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStrictDTO(t *testing.T) {
	for _, body := range []string{
		`{"version":1,"version":2}`, `{"Version":1}`, `{"version":null}`, `{"version":true}`, `{"version":1.1}`, `{"version":"1"}`, `{"version":9223372036854775808}`, `{"version":1} {}`, `{"version":1,"ownerId":"forged"}`, `{}`, `null`,
		`{"version":1}` + strings.Repeat(" ", 4096),
	} {
		t.Run(body[:min(len(body), 50)], func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
			values, err := decode(c, "version")
			if err == nil {
				_, err = integer(values["version"])
			}
			if err == nil {
				t.Fatalf("accepted %q", body)
			}
		})
	}
}
