//go:build starter_e2e

// A disposable loopback-only browser test fixture. Excluded from production builds.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accountprovision"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachmentimport"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/attachments"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customerimport"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/customers"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/externalauth"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/members"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"

	starterdb "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/dbopen"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/runtime"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func openFixtureDatabase(dsn string) (*gorm.DB, error) {
	return gorm.Open(starterdb.SQLite(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
}

func main() {
	root, err := os.MkdirTemp("", "starter-browser-")
	must(err)
	defer os.RemoveAll(root)
	db, err := openFixtureDatabase(filepath.Join(root, "fixture.sqlite"))
	must(err)
	cfg := config.Server{}
	cfg.JWT = config.JWT{SigningKey: "browser-fixture-test-only-key-32-bytes", Issuer: "fixture", ExpiresTime: "1h", BufferTime: "0s"}
	cfg.Captcha = config.Captcha{OpenCaptcha: 99999, OpenCaptchaTimeOut: 60, KeyLong: 6, ImgWidth: 240, ImgHeight: 80}

	must(migrate.Install(context.Background(), db))
	if statePath := os.Getenv("STARTER_E2E_PROVISIONING_STATE"); statePath != "" {
		// Start an empty business DB in the real production profile. Browser tests
		// invoke the operator CLI as a separate process; no test-only HTTP seed exists.
		cfg.Starter = config.Starter{Environment: "production", LegacySchemaCheck: true, Projects: true, Attachments: true, Customers: true, MemberManagement: true, Modules: []string{"workorders"}}
		cfg.System.DbType = "sqlite"
		cfg.System.DisableAutoMigrate = true
		must(migrate.Apply(context.Background(), db))
		must(cfg.ValidateStarter())
		state, err := json.Marshal(map[string]string{"dsn": filepath.Join(root, "fixture.sqlite"), "root": root})
		must(err)
		must(os.WriteFile(statePath, state, 0600))
		gin.SetMode(gin.TestMode)
		engine, err := runtime.New(db, cfg, zap.NewNop())
		must(err)
		log.Fatal(http.ListenAndServe("127.0.0.1:18888", engine))
		return
	}

	cfg.Starter = config.Starter{Environment: "development", LegacySchemaCheck: true, Projects: true, Attachments: true, Customers: true, MemberManagement: true, Modules: []string{"workorders"}, LegacyAdmin: os.Getenv("STARTER_E2E_ADMIN_BOUNDARY") == "1"}
	cfg.System.DbType = "sqlite"
	cfg.System.DisableAutoMigrate = true
	must(migrate.Apply(context.Background(), db))
	if statePath := os.Getenv("STARTER_E2E_ACCESS_STATE"); statePath != "" {
		state, _ := json.Marshal(map[string]string{"dsn": filepath.Join(root, "fixture.sqlite"), "root": root})
		must(os.WriteFile(statePath, state, 0600))
	}
	service := projects.New(db)
	orders := workorders.New(db)
	users := map[string]fixtureAccount{}
	for _, name := range []string{"alice", "bob", "reader", "operator", "newmember", "manager"} {
		user := fixtureAccount{UUID: uuid.New(), Username: name, Password: passwordHash("starter-e2e-password"), NickName: name, Enable: 1}
		if name == "bob" {
			user.Username = "local.bob"
		}
		if name == "newmember" {
			user.UUID = uuid.MustParse("00000000-0000-0000-0000-000000000010")
		}
		if name == "alice" && os.Getenv("STARTER_E2E_KEYCLOAK_ISSUER") != "" {
			plan := accountprovision.Plan{Format: accountprovision.Format, UUID: user.UUID.String(), Username: name, Nickname: "External Alice", Mode: accountprovision.ExternalOnly}
			raw, e := json.Marshal(plan)
			must(e)
			path := filepath.Join(root, "external-account.json")
			must(os.WriteFile(path, raw, 0600))
			checked, e := accountprovision.Run(context.Background(), db, path, "", nil, false)
			must(e)
			_, e = accountprovision.Run(context.Background(), db, path, checked.PlanSHA256, nil, true)
			must(e)
			must(db.Where("uuid=?", plan.UUID).First(&user).Error)
		} else {
			must(db.Create(&user).Error)
		}
		users[name] = user
	}
	aliceUUID := users["alice"].UUID.String()
	subject := func(name string) string { return "gva:" + users[name].UUID.String() }
	catalog := modules.Catalog()
	alpha, e := testfixture.Bootstrap(context.Background(), db, catalog, "alpha", []access.MemberInput{{Subject: subject("alice"), Enabled: true, ReadScope: "own", WriteScope: "own"}, {Subject: subject("bob"), Enabled: true, ReadScope: "own", WriteScope: "own"}, {Subject: subject("reader"), Enabled: true, ReadScope: "tenant", WriteScope: "none"}, {Subject: subject("manager"), Enabled: true, ReadScope: "none", WriteScope: "none"}}, []string{subject("alice"), subject("bob"), subject("reader")})
	must(e)
	_, e = testfixture.Bootstrap(context.Background(), db, catalog, "beta", []access.MemberInput{{Subject: subject("alice"), Enabled: true, ReadScope: "own", WriteScope: "own"}}, []string{subject("alice")})
	must(e)
	must(testfixture.BindRole(context.Background(), db, catalog, "alpha", subject("alice"), alpha.AdminRole, true))
	must(members.SetManager(context.Background(), db, "alpha", subject("alice"), true))
	must(testfixture.BindRole(context.Background(), db, catalog, "alpha", subject("manager"), alpha.AdminRole, true))
	must(members.SetManager(context.Background(), db, "alpha", subject("manager"), true))
	platform, e := testfixture.Bootstrap(context.Background(), db, catalog, "", nil, nil)
	must(e)
	must(testfixture.BindRole(context.Background(), db, catalog, "", subject("operator"), platform.AdminRole, true))
	must(testfixture.BindRole(context.Background(), db, catalog, "", subject("alice"), platform.AdminRole, true))
	for _, name := range []string{"alice", "bob"} {
		ctx := identity.WithPrincipal(context.Background(), identity.GVA(users[name].UUID.String()))
		tenant := "alpha"
		if name == "alice" {
			tenant = "beta"
		}
		_, e = customers.New(db).Create(ctx, tenant, map[string]string{"alice": "Beta customer", "bob": "Bob customer"}[name], map[string]string{"alice": "beta-contact", "bob": "peer-contact"}[name])
		must(e)
		_, e = attachments.New(db).Upload(ctx, tenant, map[string]string{"alice": "Beta attachment.txt", "bob": "Bob attachment.txt"}[name], []byte(name+" private bytes"))
		must(e)
		_, e = service.Create(ctx, tenant, map[string]string{"alice": "Beta confidential", "bob": "Bob private"}[name])
		must(e)
		title, status, priority, urgent := map[string]string{"alice": "Beta private order", "bob": "Bob private order"}[name], "open", int64(2), false
		_, e = orders.Create(ctx, tenant, workorders.Input{Title: &title, Status: &status, Priority: &priority, Urgent: &urgent})
		must(e)
	}
	// Explicit import source fixtures only; no legacy application schema/roles.
	must(db.Exec("CREATE TABLE exa_file_upload_and_downloads(id BIGINT PRIMARY KEY,name TEXT,key TEXT,url TEXT,deleted_at TIMESTAMP)").Error)
	must(db.Exec("CREATE TABLE exa_customers(id BIGINT PRIMARY KEY,customer_name TEXT,customer_phone_data TEXT,sys_user_id BIGINT,sys_user_authority_id BIGINT,created_at TIMESTAMP,updated_at TIMESTAMP,deleted_at TIMESTAMP)").Error)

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
		cfg.Starter.OIDC = config.StarterOIDC{PublicBaseURL: "http://127.0.0.1:" + webPort() + "/api", SessionKeyEnv: "STARTER_E2E_OIDC_KEY", Providers: []config.StarterOIDCProvider{{ID: "keycloak", Label: "Keycloak", Issuer: issuer, ClientID: "starter-web", ClientSecretEnv: "STARTER_E2E_OIDC_SECRET"}}}
		must(externalauth.Bind(context.Background(), db, issuer, "00000000-0000-0000-0000-000000000001", "gva:"+aliceUUID, false))
		must(externalauth.Bind(context.Background(), db, issuer, "00000000-0000-0000-0000-000000000003", subject("bob"), false))
	}
	must(cfg.ValidateStarter())
	gin.SetMode(gin.TestMode)
	engine, err := runtime.New(db, cfg, zap.NewNop())
	must(err)
	log.Fatal(http.ListenAndServe("127.0.0.1:18888", engine))
}

func webPort() string {
	if p := os.Getenv("STARTER_E2E_WEB_PORT"); p != "" {
		return p
	}
	return "18080"
}

type fixtureAccount struct {
	ID          uint `gorm:"primaryKey"`
	UUID        uuid.UUID
	Username    string
	Password    string
	Enable      int
	AuthorityId uint
	NickName    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (fixtureAccount) TableName() string { return "sys_users" }
func passwordHash(raw string) string {
	v, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	must(err)
	return string(v)
}
