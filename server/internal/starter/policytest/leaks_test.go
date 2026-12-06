package policytest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/localauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func hash(v any) string { b, _ := json.Marshal(v); return fmt.Sprintf("%x", sha256.Sum256(b)) }
func TestPrivateRecordMutationReadDependencies(t *testing.T) {
	for _, module := range []string{"customers", "attachments"} {
		for _, scenario := range []string{"no_read", "read_own_write_tenant", "read_tenant_write_own", "membership_read_own", "membership_write_own", "stale_version", "audit_rollback"} {
			t.Run(module+"/"+scenario, func(t *testing.T) {
				db := testutil.Open(t)
				ctx := context.Background()
				must(t, migrate.Install(ctx, db))
				a, b := "gva:"+uuid.NewString(), "gva:"+uuid.NewString()
				must(t, testfixture.Account(ctx, db, a))
				must(t, testfixture.Account(ctx, db, b))
				cat := access.CoreCatalog()
				mRead, mWrite := "tenant", "tenant"
				if scenario == "membership_read_own" {
					mRead = "own"
				}
				if scenario == "membership_write_own" {
					mWrite = "own"
				}
				seed, err := testfixture.Bootstrap(ctx, db, cat, "alpha", []access.MemberInput{{Subject: a, Enabled: true, ReadScope: mRead, WriteScope: mWrite}, {Subject: b, Enabled: true, ReadScope: "tenant", WriteScope: "tenant"}}, []string{a, b})
				must(t, err)
				grants := map[string]string{module + ".read": "tenant", module + ".update": "tenant", module + ".delete": "tenant"}
				if scenario == "no_read" {
					delete(grants, module+".read")
				}
				if scenario == "read_own_write_tenant" {
					grants[module+".read"] = "own"
				}
				if scenario == "read_tenant_write_own" {
					grants[module+".update"] = "own"
					grants[module+".delete"] = "own"
				}
				var n access.Space
				must(t, db.Where("id=?", access.Namespace("alpha")).Take(&n).Error)
				rows := []access.Binding{}
				must(t, db.Where("namespace=? AND subject=?", n.ID, a).Order("role_id").Find(&rows).Error)
				roleID := uuid.NewString()
				plan := access.Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision, Roles: []access.RoleInput{{ID: roleID, Name: "Independent action scope", Enabled: true, Permissions: grants}}, Bindings: []access.BindingInput{{Subject: a, SetHash: hash(rows), Items: []access.BindingItem{{RoleID: seed.DataRole, Enabled: false}, {RoleID: roleID, Enabled: true}}}}}
				raw, _ := json.Marshal(plan)
				_, err = access.New(db, cat).RunPlan(ctx, raw, fmt.Sprintf("%x", sha256.Sum256(raw)), true)
				must(t, err)
				aCtx := identity.WithPrincipal(ctx, identity.Principal{Subject: a})
				bCtx := identity.WithPrincipal(ctx, identity.Principal{Subject: b})
				var id string
				var directDelete func(int64) error
				var directUpdate func(int64) error
				var expected error
				gin.SetMode(gin.TestMode)
				engine := gin.New()
				local := localauth.New(db, "read-dependency-fixture-key-32-bytes", "read-policy")
				external, e := externalauth.New(ctx, externalauth.Options{DB: db})
				must(t, e)
				group := engine.Group("/starter")
				group.Use(local.Authentication(external))
				if module == "customers" {
					svc := customers.New(db)
					row, e := svc.Create(bCtx, "alpha", "Foreign private customer", "+1 secret-phone")
					must(t, e)
					id = row.ID
					expected = customers.ErrNotFound
					directDelete = func(v int64) error {
						out, e := svc.Delete(aCtx, "alpha", id, v)
						if e != nil && errors.Is(e, customers.ErrNotFound) && out.Phone != "" {
							t.Fatal("direct error leaked phone")
						}
						return e
					}
					directUpdate = func(v int64) error { _, e := svc.Update(aCtx, "alpha", id, "stolen", "stolen phone", v); return e }
					customers.Register(group, svc)
				} else {
					svc := attachments.New(db)
					row, e := svc.Upload(bCtx, "alpha", "Foreign private metadata.txt", []byte("private contents"))
					must(t, e)
					id = row.ID
					expected = attachments.ErrNotFound
					directDelete = func(v int64) error {
						out, e := svc.Delete(aCtx, "alpha", id, v)
						if e != nil && errors.Is(e, attachments.ErrNotFound) && out.Name != "" {
							t.Fatal("direct error leaked metadata")
						}
						return e
					}
					directUpdate = func(v int64) error { _, e := svc.Rename(aCtx, "alpha", id, "stolen.txt", v); return e }
					attachments.Register(group, svc)
				}
				var user struct{ ID uint }
				must(t, db.Table("sys_users").Where("uuid=?", a[4:]).Take(&user).Error)
				token, e := local.Issue(user.ID, uuid.MustParse(a[4:]), "fixture", "Fixture")
				must(t, e)
				status, version := 404, int64(1)
				if scenario == "no_read" {
					status = 403
					expected = access.ErrForbidden
				}
				if scenario == "stale_version" {
					status = 409
					version = 99
					if module == "customers" {
						expected = customers.ErrConflict
					} else {
						expected = attachments.ErrConflict
					}
				}
				var before int64
				must(t, db.Table("starter_audit_events").Where("resource_id=?", id).Count(&before).Error)
				if scenario == "audit_rollback" {
					must(t, testfixture.FailAuditWrites(db))
					status = 500
				}
				for _, fn := range []func(int64) error{directUpdate, directDelete} {
					err = fn(version)
					if scenario == "audit_rollback" {
						if err == nil {
							t.Fatal("audit failure committed")
						}
					} else if !errors.Is(err, expected) {
						t.Fatalf("direct action: got %v want %v", err, expected)
					}
				}
				for _, method := range []string{"PATCH", "DELETE"} {
					body := map[string]any{"version": version}
					if method == "PATCH" {
						body["name"] = "stolen"
						if module == "customers" {
							body["phone"] = "stolen"
						}
					}
					raw, _ = json.Marshal(body)
					req := httptest.NewRequest(method, "/starter/tenants/alpha/"+module+"/"+id, bytes.NewReader(raw))
					req.Header.Set("x-token", token)
					req.Header.Set("Content-Type", "application/json")
					w := httptest.NewRecorder()
					engine.ServeHTTP(w, req)
					if w.Code != status {
						t.Fatalf("%s wanted%d got%d: %s", method, status, w.Code, w.Body.String())
					}
					if strings.Contains(w.Body.String(), "secret-phone") || strings.Contains(w.Body.String(), "Foreign private") {
						t.Fatal("HTTP failure leaked existing data")
					}
				}
				var after int64
				must(t, db.Table("starter_audit_events").Where("resource_id=?", id).Count(&after).Error)
				if after != before {
					t.Fatal("rejection/rollback left successful audit")
				}
				var current struct {
					Version int64
				}
				must(t, db.Table("starter_"+module).Select("version").Where("id=? AND deleted_at IS NULL", id).Take(&current).Error)
				if current.Version != 1 {
					t.Fatal("rejection changed existing record")
				}
				if module == "attachments" {
					var blobs int64
					must(t, db.Table("starter_attachment_blobs").Where("attachment_id=?", id).Count(&blobs).Error)
					if blobs != 1 {
						t.Fatal("blob survived neither denied nor rolled back delete")
					}
				}
			})
		}
	}
}
