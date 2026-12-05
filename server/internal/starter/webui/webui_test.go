package webui

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestOnlyReviewedStaticFilesArePublic(t *testing.T) {
	for _, name := range []string{".env", "assets/.secret.js", "assets/a:pattern.js", "api/login.js", "metrics/a.js", "assets/code.js.map", "secret.go"} {
		fs := fstest.MapFS{"index.html": {Data: []byte("frontend")}, name: {Data: []byte("secret")}}
		if _, err := Load(fs); err == nil {
			t.Fatal("accepted", name)
		}
	}
	if _, e := Load(fstest.MapFS{}); e == nil {
		t.Fatal("accepted missing frontend")
	}
	routes, e := Load(fstest.MapFS{"index.html": {Data: []byte("frontend")}, "assets/app.js": {Data: []byte("reviewed")}})
	if e != nil {
		t.Fatal(e)
	}
	r := gin.New()
	Register(r, routes)
	for _, path := range []string{"/", "/assets/app.js", "/unknown", "/api/base/login", "/assets/../index.html"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		want := 404
		if path == "/" || path == "/assets/app.js" {
			want = 200
			if w.Header().Get("Content-Security-Policy") == "" {
				t.Fatal("missing CSP")
			}
		}
		if w.Code != want {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}

func TestEmbeddedReleaseInventory(t *testing.T) {
	if _, err := embedded.ReadFile("assets/index.html"); err != nil {
		t.Skip("release embeds absent in source checkout")
	}
	if _, err := Routes(); err != nil {
		t.Fatal(err)
	}
}
