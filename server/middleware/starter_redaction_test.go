package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecoveryRequestRedactsCredentials(t *testing.T) {
	r := httptest.NewRequest("GET", "https://app.example/starter/auth/oidc/main/callback?code=secret-code&state=secret-state", nil)
	r.Header.Set("Authorization", "Bearer secret-access")
	r.Header.Set("Cookie", "starter_session=secret-session")
	r.Header.Set("X-Token", "secret-jwt")
	data, err := redactedRequestDump(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"secret-code", "secret-state", "secret-access", "secret-session", "secret-jwt"} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("credential leaked: %s", secret)
		}
	}
	if !strings.Contains(string(data), "/starter/auth/oidc/main/callback") {
		t.Fatal("path removed")
	}
	if r.URL.Query().Get("code") != "secret-code" || r.Header.Get("X-Token") != "secret-jwt" {
		t.Fatal("logging changed the live request")
	}
}
