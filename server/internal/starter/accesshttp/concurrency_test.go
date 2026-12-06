package accesshttp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtime"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func TestLastAdministratorPostgresConcurrentHTTP(t *testing.T) {
	if os.Getenv("STARTER_TEST_POSTGRES_DSN") == "" {
		t.Log("two-connection test runs in mandatory PostgreSQL job")
		return
	}
	f := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	must(t, testfixture.BindRole(context.Background(), f.db, f.catalog, "alpha", f.subjects[1], f.seed.AdminRole, true))
	must(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[1], true))
	a := f.bindingChange(t, 0, 0, f.seed.AdminRole, false)
	a, _ = f.preview(t, 0, a, 200)
	b := f.bindingChange(t, 1, 1, f.seed.AdminRole, false)
	b, _ = f.preview(t, 1, b, 200)
	var schema string
	must(t, f.db.Raw("SHOW search_path").Scan(&schema).Error)
	second, err := gorm.Open(postgres.Open(os.Getenv("STARTER_TEST_POSTGRES_DSN")), &gorm.Config{Logger: logger.Discard})
	must(t, err)
	pool, err := second.DB()
	must(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	must(t, second.Exec("SET search_path TO "+schema).Error)
	other, err := runtime.New(second, f.cfg, zap.NewNop())
	must(t, err)
	gate := make(chan struct{})
	arrivals := sync.WaitGroup{}
	arrivals.Add(2)
	for _, db := range []*gorm.DB{f.db, second} {
		var once sync.Once
		must(t, db.Callback().Query().Before("gorm:query").Register("test:last-admin-barrier", func(tx *gorm.DB) {
			locking, ok := tx.Statement.Clauses["FOR"].Expression.(clause.Locking)
			if !ok || locking.Strength != "UPDATE" || tx.Statement.Table != "starter_access_namespaces" {
				return
			}
			once.Do(func() {
				arrivals.Done()
				select {
				case <-gate:
				case <-ctx.Done():
					tx.AddError(ctx.Err())
				}
			})
		}))
		defer db.Callback().Query().Remove("test:last-admin-barrier")
	}
	go func() { arrivals.Wait(); close(gate) }()
	type result struct {
		user, status int
		body         string
	}
	results := make(chan result, 2)
	for i, engine := range []http.Handler{f.engine, other} {
		in := a
		if i == 1 {
			in = b
		}
		go func(user int, handler http.Handler, input access.Mutation) {
			raw, _ := json.Marshal(input)
			req := httptest.NewRequest("PUT", base+"/bindings", bytes.NewReader(raw)).WithContext(ctx)
			req.Header.Set("x-token", f.tokens[user])
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			results <- result{user, w.Code, w.Body.String()}
		}(i, engine, in)
	}
	all := []result{}
	for len(all) < 2 {
		select {
		case r := <-results:
			all = append(all, r)
		case <-ctx.Done():
			t.Fatal("real namespace-lock barrier timed out", ctx.Err())
		}
	}
	good, conflict, remaining := 0, 0, -1
	for _, r := range all {
		switch r.status {
		case 200:
			good++
		case 409:
			conflict++
			remaining = r.user
		default:
			t.Fatalf("unexpected concurrent result: %+v", r)
		}
	}
	if good != 1 || conflict != 1 {
		t.Fatal("concurrent requests removed both admins", all)
	}
	// Not merely stale-version protection: with a fresh state/preview request the
	// remaining qualified admin still cannot remove the last usable administrator.
	last := f.bindingChange(t, remaining, remaining, f.seed.AdminRole, false)
	f.preview(t, remaining, last, 409)
	f.call(t, remaining, "GET", base+"/roles", nil, 200)
}
