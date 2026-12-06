package runtime

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecoveryDoesNotDiscloseCredentials(t *testing.T) {
	f := newAdminFixture(t, false)
	suiteConfig.Starter.Operations = true
	suiteConfig.Starter.ObserveTokenEnv = "STARTER_TEST_OBSERVE"
	t.Setenv("STARTER_TEST_OBSERVE", strings.Repeat("o", 40))
	core, logs := observer.New(zap.InfoLevel)
	engine, err := New(f.db, suiteConfig, zap.New(core))
	mustAdmin(t, err)
	secret := "credential-that-must-never-be-logged"
	engine.GET("/panic", func(c *gin.Context) { panic(secret) })
	req := httptest.NewRequest("GET", "/panic?code="+secret, nil)
	for _, h := range []string{"Authorization", "Cookie", "X-Token"} {
		req.Header.Set(h, secret)
	}
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != 500 {
		t.Fatal(w.Code)
	}
	if strings.Contains(w.Body.String(), secret) {
		t.Fatal("secret in response")
	}
	for _, entry := range logs.All() {
		if strings.Contains(entry.Message, secret) {
			t.Fatal("secret in log")
		}
		for _, field := range entry.Context {
			if strings.Contains(field.String, secret) {
				t.Fatal("secret in field")
			}
		}
	}
}
