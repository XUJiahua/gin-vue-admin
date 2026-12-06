package runtime

import (
	"context"
	"encoding/json"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accountprovision"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func accountRouter(t *testing.T, mode string) (*adminFixture, *gin.Engine, accountprovision.Plan) {
	t.Helper()
	f := newAdminFixture(t, false)
	suiteConfig.Starter.Projects = true
	suiteConfig.Starter.MemberManagement = true
	suiteConfig.Starter.LegacySchemaCheck = true
	suiteConfig.Captcha = config.Captcha{OpenCaptcha: 99999, OpenCaptchaTimeOut: 60}
	p := accountprovision.Plan{Format: accountprovision.Format, UUID: uuid.NewString(), Username: "firstuser", Nickname: "First user", Mode: mode}
	raw, err := json.Marshal(p)
	mustAdmin(t, err)
	path := filepath.Join(t.TempDir(), "plan.json")
	mustAdmin(t, os.WriteFile(path, raw, 0600))
	checked, err := accountprovision.Run(context.Background(), f.db, path, "", nil, false)
	mustAdmin(t, err)
	var secret []byte
	if mode == accountprovision.LocalPassword {
		secret = []byte("first-test-only-password")
	}
	_, err = accountprovision.Run(context.Background(), f.db, path, checked.PlanSHA256, secret, true)
	mustAdmin(t, err)
	return f, Routers(), p
}
func passwordLogin(t *testing.T, engine http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest("POST", "/base/login", strings.NewReader(`{"username":"firstuser","password":"first-test-only-password"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	return response
}
func TestProvisionedAccountLogsInWithoutRolesButNeedsExplicitMembership(t *testing.T) {
	f, engine, p := accountRouter(t, accountprovision.LocalPassword)
	response := passwordLogin(t, engine)
	var logged struct {
		Code int `json:"code"`
		Data struct {
			Token string      `json:"token"`
			User  fixtureUser `json:"user"`
		} `json:"data"`
	}
	mustAdmin(t, json.Unmarshal(response.Body.Bytes(), &logged))
	if logged.Code != 0 || logged.Data.Token == "" || logged.Data.User.AuthorityId != 0 || len(logged.Data.User.Authorities) != 0 {
		t.Fatal("unprivileged login failed", response.Body.String())
	}
	token := logged.Data.Token
	me := adminCall(t, engine, "GET", "/starter/me", token, 200)
	if strings.Contains(me.Body.String(), `"tenantId":"alpha"`) {
		t.Fatal("implicit membership")
	}
	adminCall(t, engine, "GET", "/starter/tenants/alpha/projects", token, 403)
	adminCall(t, engine, "POST", "/user/admin_register", token, 404)
	adminCall(t, engine, "POST", "/init/initdb", token, 404)
	for _, path := range []string{"/starter/accounts", "/starter/account-apply", "/starter/account-provision"} {
		adminCall(t, engine, "POST", path, token, 404)
	}
	_, e := testfixture.Bootstrap(context.Background(), f.db, modules.Catalog(), "alpha", []access.MemberInput{{Subject: "gva:" + p.UUID, Enabled: true, ReadScope: "own", WriteScope: "own"}}, nil)
	mustAdmin(t, e)
	adminCall(t, engine, "GET", "/starter/tenants/alpha/projects", token, 403)
	var dataRole access.Role
	mustAdmin(t, f.db.Where("namespace=? AND name=?", access.Namespace("alpha"), "Fixture explicit data permissions").Take(&dataRole).Error)
	mustAdmin(t, testfixture.BindRole(context.Background(), f.db, modules.Catalog(), "alpha", "gva:"+p.UUID, dataRole.ID, true))
	request := httptest.NewRequest("POST", "/starter/tenants/alpha/projects", strings.NewReader(`{"title":"First project"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("x-token", token)
	created := httptest.NewRecorder()
	engine.ServeHTTP(created, request)
	if created.Code != 200 || !strings.Contains(created.Body.String(), `"ownerId":"gva:`+p.UUID+`"`) {
		t.Fatal("explicit grant did not enable own CRUD", created.Body.String())
	}
	adminCall(t, engine, "GET", "/starter/tenants/beta/projects", token, 403)
	mustAdmin(t, f.db.Table("sys_users").Where("uuid=?", p.UUID).Update("enable", 2).Error)
	adminCall(t, engine, "GET", "/starter/me", token, 401)
}
func TestExternalOnlyAccountCannotPasswordLogin(t *testing.T) {
	f, engine, p := accountRouter(t, accountprovision.ExternalOnly)
	response := passwordLogin(t, engine)
	var body struct {
		Code int
		Data struct{ Token string }
	}
	mustAdmin(t, json.Unmarshal(response.Body.Bytes(), &body))
	if body.Code == 0 || body.Data.Token != "" || response.Header().Get("Set-Cookie") != "" {
		t.Fatal("external-only local login accepted", response.Body.String())
	}
	// A legacy password reset cannot turn the immutable external-only profile
	// into a password fallback. The login path must enforce its recorded mode.
	mustAdmin(t, f.db.Table("sys_users").Where("uuid=?", p.UUID).Update("password", passwordHash("first-test-only-password")).Error)
	response = passwordLogin(t, engine)
	mustAdmin(t, json.Unmarshal(response.Body.Bytes(), &body))
	if body.Code == 0 || body.Data.Token != "" {
		t.Fatal("legacy password reset bypassed external-only policy")
	}
}
func TestAmbiguousPasswordUsernameIsRejected(t *testing.T) {
	f, engine, _ := accountRouter(t, accountprovision.LocalPassword)
	allowDuplicateFixtureAccounts(t, f.db)
	mustAdmin(t, f.db.Create(&fixtureUser{UUID: uuid.New(), Username: "firstuser", Password: "unused-test-hash", Enable: 1, AuthorityId: 0}).Error)
	response := passwordLogin(t, engine)
	var body struct {
		Code int
		Data struct{ Token string }
	}
	mustAdmin(t, json.Unmarshal(response.Body.Bytes(), &body))
	if body.Code == 0 || body.Data.Token != "" || response.Header().Get("Set-Cookie") != "" {
		t.Fatal("ambiguous username signed in", response.Body.String())
	}
}

func TestPasswordPolicyStorageFailureDoesNotFallback(t *testing.T) {
	f, engine, _ := accountRouter(t, accountprovision.LocalPassword)
	mustAdmin(t, f.db.Exec("DROP TABLE starter_account_provisions").Error)
	response := passwordLogin(t, engine)
	var body struct {
		Code int
		Data struct{ Token string }
	}
	mustAdmin(t, json.Unmarshal(response.Body.Bytes(), &body))
	if body.Code == 0 || body.Data.Token != "" {
		t.Fatal("credential policy storage failure bypassed")
	}
}
