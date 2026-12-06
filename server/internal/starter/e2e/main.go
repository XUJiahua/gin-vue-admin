//go:build starter_e2e

// A disposable loopback-only browser test fixture. Excluded from production builds.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/initialize"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accountprovision"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/adminaccess"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachmentimport"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customerimport"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/legacyschema"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	root, err := os.MkdirTemp("", "starter-browser-")
	must(err)
	defer os.RemoveAll(root)
	db, err := gorm.Open(sqlite.Open(filepath.Join(root, "fixture.sqlite")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	must(err)
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	global.GVA_CONFIG.JWT = config.JWT{SigningKey: "browser-fixture-test-only-key-32-bytes", Issuer: "fixture", ExpiresTime: "1h", BufferTime: "0s"}
	global.GVA_CONFIG.Captcha = config.Captcha{OpenCaptcha: 99999, OpenCaptchaTimeOut: 60, KeyLong: 6, ImgWidth: 240, ImgHeight: 80}
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Hour))
	_, err = legacyschema.Apply(context.Background(), db)
	must(err)
	if statePath := os.Getenv("STARTER_E2E_PROVISIONING_STATE"); statePath != "" {
		// Start an empty business DB in the real production profile. Browser tests
		// invoke the operator CLI as a separate process; no test-only HTTP seed exists.
		global.GVA_CONFIG.Starter = config.Starter{Environment: "production", LegacySchemaCheck: true, Projects: true, Attachments: true, Customers: true, MemberManagement: true, Modules: []string{"workorders"}}
		global.GVA_CONFIG.System.DbType = "sqlite"
		global.GVA_CONFIG.System.DisableAutoMigrate = true
		must(migrate.Apply(context.Background(), db))
		must(global.GVA_CONFIG.ValidateStarter())
		state, err := json.Marshal(map[string]string{"dsn": filepath.Join(root, "fixture.sqlite"), "root": root})
		must(err)
		must(os.WriteFile(statePath, state, 0600))
		gin.SetMode(gin.TestMode)
		log.Fatal(http.ListenAndServe("127.0.0.1:18888", initialize.Routers()))
		return
	}
	must(db.Exec("INSERT INTO casbin_rule (id,ptype,v0,v1,v2) VALUES (1,'p','888','/*','GET')").Error)
	must(db.Create(&system.SysParams{Name: "Boundary probe", Key: "probe", Value: "operator-only"}).Error)
	global.GVA_CONFIG.Starter = config.Starter{Environment: "development", LegacySchemaCheck: true, Projects: true, Attachments: true, Customers: true, MemberManagement: true, Modules: []string{"workorders"}, LegacyAdmin: os.Getenv("STARTER_E2E_ADMIN_BOUNDARY") == "1"}
	global.GVA_CONFIG.System.DbType = "sqlite"
	global.GVA_CONFIG.System.DisableAutoMigrate = true
	global.GVA_CONFIG.Local.StorePath = filepath.Join(root, "files")
	must(os.Mkdir(global.GVA_CONFIG.Local.StorePath, 0700))
	must(os.WriteFile(filepath.Join(global.GVA_CONFIG.Local.StorePath, "private.html"), []byte("fixture-private"), 0600))
	must(migrate.Apply(context.Background(), db))
	service := projects.New(db)
	orders := workorders.New(db)
	var aliceUUID string
	for _, name := range []string{"alice", "bob", "reader", "operator", "newmember"} {
		user := system.SysUser{UUID: uuid.New(), Username: name, Password: utils.BcryptHash("starter-e2e-password"), Enable: 1, AuthorityId: 888}
		if name == "newmember" {
			user.UUID = uuid.MustParse("00000000-0000-0000-0000-000000000010")
		}
		if name == "alice" && os.Getenv("STARTER_E2E_KEYCLOAK_ISSUER") != "" {
			plan := accountprovision.Plan{Format: accountprovision.Format, UUID: user.UUID.String(), Username: name, Nickname: "External Alice", Mode: accountprovision.ExternalOnly}
			raw, err := json.Marshal(plan)
			must(err)
			path := filepath.Join(root, "external-account.json")
			must(os.WriteFile(path, raw, 0600))
			checked, err := accountprovision.Run(context.Background(), db, path, "", nil, false)
			must(err)
			_, err = accountprovision.Run(context.Background(), db, path, checked.PlanSHA256, nil, true)
			must(err)
			must(db.Where("uuid=?", plan.UUID).First(&user).Error)
		} else {
			must(db.Create(&user).Error)
		}
		p := identity.GVA(user.UUID.String())
		if name == "newmember" {
			continue
		}
		if name == "operator" {
			must(adminaccess.Set(context.Background(), db, p.Subject, true))
			continue
		}
		read, write := "own", "own"
		if name == "reader" {
			read = "tenant"
			write = "none"
		}
		must(projects.Grant(context.Background(), db, projects.Membership{TenantID: "alpha", Subject: p.Subject, ReadScope: read, WriteScope: write}))
		ctx := identity.WithPrincipal(context.Background(), p)
		if name == "bob" {
			_, err = customers.New(db).Create(ctx, "alpha", "Bob customer", "peer-contact")
			must(err)
			_, err = attachments.New(db).Upload(ctx, "alpha", "Bob attachment.txt", []byte("Bob private bytes"))
			must(err)
			_, err = service.Create(ctx, "alpha", "Bob private")
			must(err)
			title, status, priority, urgent := "Bob private order", "open", int64(2), false
			_, err = orders.Create(ctx, "alpha", workorders.Input{Title: &title, Status: &status, Priority: &priority, Urgent: &urgent})
			must(err)
		}
		if name == "alice" {
			aliceUUID = user.UUID.String()
			must(members.SetManager(context.Background(), db, "alpha", p.Subject, true))
			must(db.Model(&user).Update("email", "alice@example.com").Error)
			must(projects.Grant(ctx, db, projects.Membership{TenantID: "beta", Subject: p.Subject, ReadScope: "own", WriteScope: "own"}))
			_, err = attachments.New(db).Upload(ctx, "beta", "Beta attachment.txt", []byte("Beta private bytes"))
			must(err)
			_, err = customers.New(db).Create(ctx, "beta", "Beta customer", "beta-contact")
			must(err)
			title, status, priority, urgent := "Beta private order", "open", int64(2), false
			_, err = orders.Create(ctx, "beta", workorders.Input{Title: &title, Status: &status, Priority: &priority, Urgent: &urgent})
			must(err)
			_, err = service.Create(ctx, "beta", "Beta confidential")
			must(err)
		}
	}

	// Exercise the real offline backfill with an explicit plan before HTTP starts.
	must(db.Exec("INSERT INTO exa_file_upload_and_downloads(id,name,key,url) VALUES(1,'untrusted','legacy.txt','https://unreachable.invalid/never-fetch')").Error)
	legacyRoot := filepath.Join(root, "legacy-snapshot")
	must(os.Mkdir(legacyRoot, 0700))
	legacyBytes := []byte("Reviewed legacy attachment bytes\n")
	must(os.WriteFile(filepath.Join(legacyRoot, "legacy.txt"), legacyBytes, 0600))
	plan := attachmentimport.Plan{Format: attachmentimport.Format, SourceID: "browser-legacy-v1", Entries: []attachmentimport.Entry{{LegacyID: 1, Key: "legacy.txt", TenantID: "alpha", OwnerID: "gva:" + aliceUUID, Name: "Imported private.txt", SizeBytes: int64(len(legacyBytes)), SHA256: attachments.Digest(legacyBytes)}}}
	raw, err := json.Marshal(plan)
	must(err)
	planPath := filepath.Join(root, "import-plan.json")
	must(os.WriteFile(planPath, raw, 0600))
	_, err = attachmentimport.Run(context.Background(), db, planPath, legacyRoot, attachments.Digest(raw), true)
	must(err)

	must(db.Exec("INSERT INTO exa_customers(id,customer_name,customer_phone_data,sys_user_id,sys_user_authority_id) VALUES(1,'Imported customer','+1 legacy',999,888)").Error)
	scan, err := customerimport.Scan(context.Background(), db, 0, 100)
	must(err)
	customerPlan := customerimport.Plan{Format: customerimport.Format, SourceID: "browser-legacy-customers-v1", Entries: []customerimport.Entry{{LegacyID: 1, SourceSHA256: scan.Items[0].SourceSHA256, TenantID: "alpha", OwnerID: "gva:" + aliceUUID}}}
	customerRaw, err := json.Marshal(customerPlan)
	must(err)
	customerPath := filepath.Join(root, "customer-plan.json")
	must(os.WriteFile(customerPath, customerRaw, 0600))
	checkedCustomers, err := customerimport.Run(context.Background(), db, customerPath, "", false)
	must(err)
	_, err = customerimport.Run(context.Background(), db, customerPath, checkedCustomers.PlanSHA256, true)
	must(err)
	if issuer := os.Getenv("STARTER_E2E_KEYCLOAK_ISSUER"); issuer != "" {
		must(os.Setenv("STARTER_E2E_OIDC_KEY", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))))
		must(os.Setenv("STARTER_E2E_OIDC_SECRET", "starter-e2e-client-secret"))
		global.GVA_CONFIG.Starter.OIDC = config.StarterOIDC{PublicBaseURL: "http://127.0.0.1:" + webPort() + "/api", SessionKeyEnv: "STARTER_E2E_OIDC_KEY", Providers: []config.StarterOIDCProvider{{ID: "keycloak", Label: "Keycloak", Issuer: issuer, ClientID: "starter-web", ClientSecretEnv: "STARTER_E2E_OIDC_SECRET"}}}
		must(externalauth.Bind(context.Background(), db, issuer, "00000000-0000-0000-0000-000000000001", "gva:"+aliceUUID, false))
	}
	must(global.GVA_CONFIG.ValidateStarter())
	gin.SetMode(gin.TestMode)
	engine := initialize.Routers()
	log.Fatal(http.ListenAndServe("127.0.0.1:18888", engine))
}

func webPort() string {
	if p := os.Getenv("STARTER_E2E_WEB_PORT"); p != "" {
		return p
	}
	return "18080"
}
