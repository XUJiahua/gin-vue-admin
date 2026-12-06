package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type memberFixture struct {
	*adminFixture
	engine              *gin.Engine
	subjects, tokens    []string
	alphaSeed, betaSeed testfixture.Access
}

func memberSetup(t *testing.T) *memberFixture {
	t.Helper()
	base := newAdminFixture(t, false)
	suiteConfig.Starter.Projects = true
	suiteConfig.Starter.MemberManagement = true
	suiteConfig.Starter.Modules = []string{"workorders"}
	f := &memberFixture{adminFixture: base, subjects: []string{base.subject}, tokens: []string{base.token}}
	for i := 2; i <= 5; i++ {
		uid := uuid.New()
		mustAdmin(t, insertFixtureUser(f.db, uint(i), uid.String(), 1))
		token, err := issueToken(f.db, uint(i), uid)
		mustAdmin(t, err)
		f.subjects = append(f.subjects, "gva:"+uid.String())
		f.tokens = append(f.tokens, token)
	}
	var err error
	f.alphaSeed, err = testfixture.Bootstrap(context.Background(), f.db, modules.Catalog(), "alpha", []access.MemberInput{{Subject: f.subjects[0], Enabled: true, ReadScope: "none", WriteScope: "none"}, {Subject: f.subjects[1], Enabled: true, ReadScope: "tenant", WriteScope: "tenant"}}, []string{f.subjects[1]})
	mustAdmin(t, err)
	f.betaSeed, err = testfixture.Bootstrap(context.Background(), f.db, modules.Catalog(), "beta", []access.MemberInput{{Subject: f.subjects[1], Enabled: true, ReadScope: "none", WriteScope: "none"}, {Subject: f.subjects[2], Enabled: true, ReadScope: "own", WriteScope: "own"}}, []string{f.subjects[2]})
	mustAdmin(t, err)
	mustAdmin(t, testfixture.BindRole(context.Background(), f.db, modules.Catalog(), "alpha", f.subjects[0], f.alphaSeed.AdminRole, true))
	mustAdmin(t, testfixture.BindRole(context.Background(), f.db, modules.Catalog(), "beta", f.subjects[1], f.betaSeed.AdminRole, true))
	mustAdmin(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[0], true))
	mustAdmin(t, members.SetManager(context.Background(), f.db, "beta", f.subjects[1], true))
	f.engine = Routers()
	return f
}
func memberPath(tenant, subject string) string {
	path := "/starter/tenants/" + tenant + "/members"
	if subject != "" {
		path += "/" + subject
	}
	return path
}
func memberBody(v interface{}) string { data, _ := json.Marshal(v); return string(data) }
func (f *memberFixture) call(t *testing.T, user int, method, path, body string, status int) json.RawMessage {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if user >= 0 {
		req.Header.Set("x-token", f.tokens[user])
	}
	req.Header.Set("x-role", "admin")
	req.Header.Set("x-manager", "true")
	req.Header.Set("x-tenant-id", "beta")
	w := httptest.NewRecorder()
	f.engine.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s want %d got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	var envelope struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if status != 404 || len(w.Body.Bytes()) > 0 {
		mustAdmin(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	}
	if status == 200 && envelope.Code != 0 {
		t.Fatalf("non-success envelope: %s", w.Body.String())
	}
	return envelope.Data
}

const ownMemberValues = `"enabled":true,"readScope":"own","writeScope":"own","ackSharedPolicy":true`

func (f *memberFixture) create(t *testing.T) members.Record {
	t.Helper()
	var row members.Record
	mustAdmin(t, json.Unmarshal(f.call(t, 0, "POST", memberPath("alpha", ""), `{"subject":"`+f.subjects[2]+`",`+ownMemberValues+`}`, 200), &row))
	mustAdmin(t, testfixture.BindRole(context.Background(), f.db, modules.Catalog(), "alpha", f.subjects[2], f.alphaSeed.DataRole, true))
	return row
}
func (f *memberFixture) read(t *testing.T) members.Record {
	t.Helper()
	var row members.Record
	mustAdmin(t, f.db.Where("tenant_id = ? AND subject = ?", "alpha", f.subjects[2]).Take(&row).Error)
	return row
}
func TestMembersPolicyMatrix(t *testing.T) {
	names := []string{"anonymous", "missing_adapter", "data_role_not_manager", "platform_not_manager", "foreign_tenant", "capabilities", "scope_before_pagination", "create", "live_target", "invalid_subject", "duplicate", "strict_DTO", "shared_ack", "scope_enum", "version_update", "stale_UI_and_CLI", "business_revocation", "tombstone_ABA", "manager_revocation", "disabled_actor", "deleted_actor", "ambiguous_actor", "actor_audit", "audit_rollback", "pagination_bounds", "no_online_delegation", "invalid_input", "disabled_target_revoke"}
	for i, name := range names {
		t.Run(fmt.Sprintf("%02d_%s", i+1, name), func(t *testing.T) {
			f := memberSetup(t)
			path := memberPath("alpha", f.subjects[2])
			create := `{"subject":"` + f.subjects[2] + `",` + ownMemberValues + `}`
			patch := func(version int64) string {
				return fmt.Sprintf(`{"version":%d,"readScope":"tenant","writeScope":"none","enabled":true,"ackSharedPolicy":true}`, version)
			}
			revoke := func(version int64) string { return fmt.Sprintf(`{"version":%d,"ackSharedPolicy":true}`, version) }
			switch i + 1 {
			case 1:
				for _, tc := range []struct{ method, path, body string }{{"GET", "/starter/capabilities", ""}, {"GET", memberPath("alpha", ""), ""}, {"POST", memberPath("alpha", ""), create}, {"PATCH", path, patch(1)}, {"DELETE", path, revoke(1)}} {
					f.call(t, -1, tc.method, tc.path, tc.body, 401)
				}
			case 2:
				naked := gin.New()
				members.Register(naked.Group("/starter"), members.New(f.db, modules.Catalog()), true)
				f.engine = naked
				f.call(t, -1, "GET", memberPath("alpha", ""), "", 401)
			case 3:
				for _, method := range []string{"GET", "POST"} {
					body := ""
					if method == "POST" {
						body = create
					}
					f.call(t, 1, method, memberPath("alpha", ""), body, 403)
				}
			case 4:
				mustAdmin(t, platformFixtureGrant(context.Background(), f.db, f.subjects[3], true))
				f.call(t, 3, "GET", memberPath("alpha", ""), "", 403)
			case 5:
				f.call(t, 0, "GET", memberPath("beta", ""), "", 403)
				f.call(t, 0, "PATCH", memberPath("beta", f.subjects[2]), patch(1), 403)
			case 6:
				var caps struct {
					Enabled bool     `json:"memberManagement"`
					Tenants []string `json:"managedTenants"`
				}
				mustAdmin(t, json.Unmarshal(f.call(t, 0, "GET", "/starter/capabilities", "", 200), &caps))
				if !caps.Enabled || len(caps.Tenants) != 1 || caps.Tenants[0] != "alpha" {
					t.Fatalf("capabilities leaked: %+v", caps)
				}
				f.call(t, 0, "GET", "/starter/tenants/alpha/projects", "", 403)
			case 7:
				f.create(t)
				seen := map[string]bool{}
				for j := 0; j < 2; j++ {
					var rows []members.Record
					mustAdmin(t, json.Unmarshal(f.call(t, 0, "GET", memberPath("alpha", "")+fmt.Sprintf("?limit=1&offset=%d", j), "", 200), &rows))
					if len(rows) != 1 || rows[0].TenantID != "alpha" || seen[rows[0].Subject] {
						t.Fatal("unscoped/duplicate page")
					}
					seen[rows[0].Subject] = true
				}
			case 8:
				row := f.create(t)
				if row.TenantID != "alpha" || row.Subject != f.subjects[2] || row.Version != 1 || row.WriteScope != "own" {
					t.Fatalf("create contract: %+v", row)
				}
			case 9:
				missing := `{"subject":"gva:` + uuid.NewString() + `",` + ownMemberValues + `}`
				f.call(t, 0, "POST", memberPath("alpha", ""), missing, 400)
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=2 WHERE id=3").Error)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 400)
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=1,deleted_at=? WHERE id=3", time.Now()).Error)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 400)
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET deleted_at=NULL WHERE id=3").Error)
				allowDuplicateFixtureAccounts(t, f.db)
				mustAdmin(t, f.db.Exec("INSERT INTO sys_users (id,uuid,enable,authority_id) VALUES (10,?,1,888)", strings.TrimPrefix(f.subjects[2], "gva:")).Error)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 400)
			case 10:
				for _, subject := range []string{"gva:bad", "gva:" + uuid.Nil.String(), "oidc:" + uuid.NewString()} {
					f.call(t, 0, "POST", memberPath("alpha", ""), `{"subject":"`+subject+`",`+ownMemberValues+`}`, 400)
				}
			case 11:
				f.create(t)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 409)
			case 12:
				for _, extra := range []string{`,"tenantId":"beta"`, `,"ownerId":"other"`, `,"manager":true`, `,"platformAdmin":true`, `,"version":1`} {
					f.call(t, 0, "POST", memberPath("alpha", ""), create[:len(create)-1]+extra+"}", 400)
				}
				f.call(t, 0, "POST", memberPath("alpha", ""), create+" {}", 400)
				f.call(t, 0, "POST", memberPath("alpha", ""), create[:len(create)-1]+`,"subject":"other"}`, 400)
			case 13:
				f.call(t, 0, "POST", memberPath("alpha", ""), strings.Replace(create, `"ackSharedPolicy":true`, `"ackSharedPolicy":false`, 1), 400)
				f.create(t)
				f.call(t, 0, "PATCH", path, `{"version":1,"readScope":"own","writeScope":"none"}`, 400)
				f.call(t, 0, "DELETE", path, `{"version":1}`, 400)
			case 14:
				for _, scope := range []string{"admin", "*", "", "ALL"} {
					f.call(t, 0, "POST", memberPath("alpha", ""), strings.Replace(create, `"readScope":"own"`, `"readScope":"`+scope+`"`, 1), 400)
				}
			case 15:
				f.create(t)
				f.call(t, 0, "PATCH", path, patch(1), 200)
				row := f.read(t)
				if row.Version != 2 || row.ReadScope != "tenant" || row.WriteScope != "none" {
					t.Fatalf("update contract: %+v", row)
				}
			case 16:
				f.create(t)
				f.call(t, 0, "PATCH", path, patch(1), 200)
				f.call(t, 0, "PATCH", path, patch(1), 409)
				f.call(t, 0, "DELETE", path, revoke(1), 409)
				mustAdmin(t, projects.Grant(context.Background(), f.db, projects.Membership{TenantID: "alpha", Subject: f.subjects[2], ReadScope: "own", WriteScope: "own"}))
				if f.read(t).Version != 3 {
					t.Fatal("operator grant failed to advance version")
				}
				f.call(t, 0, "PATCH", path, patch(2), 409)
			case 17:
				f.create(t)
				for _, module := range []string{"projects", "workorders"} {
					f.call(t, 2, "GET", "/starter/tenants/alpha/"+module, "", 200)
				}
				f.call(t, 0, "DELETE", path, revoke(1), 200)
				for _, module := range []string{"projects", "workorders"} {
					f.call(t, 2, "GET", "/starter/tenants/alpha/"+module, "", 403)
				}
			case 18:
				f.create(t)
				f.call(t, 0, "DELETE", path, revoke(1), 200)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 409)
				f.call(t, 0, "PATCH", path, patch(1), 409)
				f.call(t, 0, "PATCH", path, patch(2), 200)
				if f.read(t).Version != 3 {
					t.Fatal("ABA version reset")
				}
			case 19:
				mustAdmin(t, members.SetManager(context.Background(), f.db, "alpha", f.subjects[0], false))
				f.call(t, 0, "GET", memberPath("alpha", ""), "", 403)
				f.call(t, 0, "POST", memberPath("alpha", ""), create, 403)
				var caps struct {
					Tenants []string `json:"managedTenants"`
				}
				mustAdmin(t, json.Unmarshal(f.call(t, 0, "GET", "/starter/capabilities", "", 200), &caps))
				if len(caps.Tenants) != 0 {
					t.Fatal("revoked capability cached")
				}
			case 20:
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=2 WHERE id=1").Error)
				f.call(t, 0, "GET", memberPath("alpha", ""), "", 401)
			case 21:
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET deleted_at=? WHERE id=1", time.Now()).Error)
				f.call(t, 0, "GET", memberPath("alpha", ""), "", 401)
			case 22:
				allowDuplicateFixtureAccounts(t, f.db)
				mustAdmin(t, f.db.Exec("INSERT INTO sys_users (id,uuid,enable,authority_id) VALUES (10,?,1,888)", strings.TrimPrefix(f.subjects[0], "gva:")).Error)
				f.call(t, 0, "GET", memberPath("alpha", ""), "", 401)
				f.call(t, 0, "GET", "/starter/capabilities", "", 401)
			case 23:
				f.create(t)
				f.call(t, 0, "PATCH", path, patch(1), 200)
				f.call(t, 0, "DELETE", path, revoke(2), 200)
				var events []starteraudit.Event
				mustAdmin(t, f.db.Where("tenant_id = ? AND resource_id = ? AND actor = ? AND action IN ?", "alpha", f.subjects[2], f.subjects[0], []string{"membership.create", "membership.update", "membership.revoke"}).Find(&events).Error)
				if len(events) != 3 {
					t.Fatalf("missing actor audit: %d", len(events))
				}
			case 24:
				f.create(t)
				mustAdmin(t, testfixture.FailAuditWrites(f.db))
				f.call(t, 0, "POST", memberPath("alpha", ""), `{"subject":"`+f.subjects[4]+`",`+ownMemberValues+`}`, 500)
				f.call(t, 0, "PATCH", path, patch(1), 500)
				f.call(t, 0, "DELETE", path, revoke(1), 500)
				row := f.read(t)
				if row.Version != 1 || row.ReadScope != "own" || row.WriteScope != "own" {
					t.Fatal("audit failure committed changes")
				}
				var count int64
				mustAdmin(t, f.db.Model(&members.Record{}).Where("tenant_id = ? AND subject = ?", "alpha", f.subjects[4]).Count(&count).Error)
				if count != 0 {
					t.Fatal("failed creation persisted")
				}
			case 25:
				for _, query := range []string{"?limit=0", "?limit=101", "?limit=x", "?offset=-1", "?offset=100001"} {
					f.call(t, 0, "GET", memberPath("alpha", "")+query, "", 400)
				}
			case 26:
				f.create(t)
				f.call(t, 0, "PATCH", path, patch(1)[:len(patch(1))-1]+`,"manager":true}`, 400)
				var count int64
				mustAdmin(t, f.db.Model(&members.Manager{}).Where("subject = ?", f.subjects[2]).Count(&count).Error)
				if count != 0 {
					t.Fatal("online manager delegation")
				}
				f.call(t, 2, "GET", memberPath("alpha", ""), "", 403)
			case 27:
				f.call(t, 0, "PATCH", memberPath("alpha", "bad"), patch(1), 400)
				f.call(t, 0, "PATCH", path, patch(1), 404)
				f.call(t, 0, "GET", memberPath("bad!", ""), "", 400)
				f.call(t, 0, "POST", memberPath("alpha", ""), `{"subject":"`+strings.Repeat("x", 3000)+`",`+ownMemberValues+`}`, 400)
			case 28:
				f.create(t)
				mustAdmin(t, f.db.Exec("UPDATE sys_users SET enable=2 WHERE id=3").Error)
				f.call(t, 0, "DELETE", path, revoke(1), 200)
				f.call(t, 0, "PATCH", path, patch(2), 400)
			}
		})
	}
}
func TestMembersDisabledSurfaceAndCookieGuard(t *testing.T) {
	f := memberSetup(t)
	suiteConfig.Starter.MemberManagement = false
	f.engine = Routers()
	f.call(t, 0, "GET", memberPath("alpha", ""), "", 404)
	var caps struct {
		Enabled bool     `json:"memberManagement"`
		Tenants []string `json:"managedTenants"`
	}
	mustAdmin(t, json.Unmarshal(f.call(t, 0, "GET", "/starter/capabilities", "", 200), &caps))
	if caps.Enabled || len(caps.Tenants) != 0 {
		t.Fatal("disabled feature disclosed management capability")
	}
	// A forged external session cannot fall back to a valid GVA header on this API.
	suiteConfig.Starter.MemberManagement = true
	f.engine = Routers()
	r := httptest.NewRequest("GET", memberPath("alpha", ""), nil)
	r.Header.Set("x-token", f.tokens[0])
	r.Header.Set("Cookie", "__Host-starter_session=forged")
	w := httptest.NewRecorder()
	f.engine.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("external cookie fallback: %d", w.Code)
	}
}

func TestMembersManagementRejectsAmbientGVACookieForEveryMethod(t *testing.T) {
	f := memberSetup(t)
	// Current management credential policy is header-only for local identity,
	// including reads. Business development cookie reads remain a separate policy.
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", memberPath("alpha", ""), "", 401},
		{"POST", memberPath("alpha", ""), `{"subject":"` + f.subjects[2] + `",` + ownMemberValues + `}`, 401},
		{"PATCH", memberPath("alpha", f.subjects[2]), `{"version":1,` + ownMemberValues + `}`, 401},
		{"DELETE", memberPath("alpha", f.subjects[2]), `{"version":1,"ackSharedPolicy":true}`, 401},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "text/plain")
		r.Header.Set("Origin", "https://same-site-attacker.example")
		r.AddCookie(&http.Cookie{Name: "x-token", Value: f.tokens[0]})
		w := httptest.NewRecorder()
		f.engine.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("ambient cookie %s admitted: %d %s", tc.method, w.Code, w.Body.String())
		}
	}
	var count int64
	mustAdmin(t, f.db.Model(&members.Record{}).Where("tenant_id = ? AND subject = ?", "alpha", f.subjects[2]).Count(&count).Error)
	if count != 0 {
		t.Fatal("ambient cookie created membership")
	}
}
