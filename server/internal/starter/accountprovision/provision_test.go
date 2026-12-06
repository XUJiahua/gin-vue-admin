package accountprovision

import (
	"context"
	"encoding/json"
	"errors"
	starteraudit "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/audit"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/access"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testfixture"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var initialPassword = []byte("test-only-first-account-password")

type fixture struct {
	db   *gorm.DB
	path string
	plan Plan
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := testutil.Open(t)
	ctx := context.Background()
	if err := migrate.Install(ctx, db); err != nil {
		t.Fatal(err)
	}
	f := &fixture{db: db, path: filepath.Join(t.TempDir(), "plan.json"), plan: Plan{Format: Format, UUID: "01234567-89ab-4cde-8fab-0123456789ab", Username: "firstuser", Nickname: "First user", Mode: LocalPassword}}
	f.save(t)
	return f
}
func (f *fixture) save(t *testing.T) string {
	t.Helper()
	raw, err := json.Marshal(f.plan)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(f.path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return digest(raw)
}
func (f *fixture) apply(t *testing.T, secret []byte) Report {
	t.Helper()
	r, err := Run(context.Background(), f.db, f.path, f.save(t), secret, true)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func (f *fixture) check(t *testing.T) Report {
	t.Helper()
	r, err := Run(context.Background(), f.db, f.path, "", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func n(t *testing.T, db *gorm.DB, table string) int64 {
	t.Helper()
	var c int64
	if err := db.Table(table).Count(&c).Error; err != nil {
		t.Fatal(err)
	}
	return c
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestFreshAccountHasNoImplicitGrantsAndAtomicAudit(t *testing.T) {
	f := newFixture(t)
	checked := f.check(t)
	if checked.Status != "ready" || n(t, f.db, "sys_users") != 0 {
		t.Fatal(checked)
	}
	r := f.apply(t, initialPassword)
	if r.Status != "provisioned" || r.UserID == 0 || r.Subject != "gva:"+f.plan.UUID {
		t.Fatal(r)
	}
	var user account
	must(t, f.db.First(&user).Error)
	if user.AuthorityID != 0 || user.Enable != 1 || user.HeaderImg != "" || user.NickName != f.plan.Nickname || bcrypt.CompareHashAndPassword([]byte(user.Password), initialPassword) != nil {
		t.Fatal("unexpected account profile")
	}
	for _, table := range []string{"starter_memberships", "starter_membership_managers", "starter_access_bindings", "starter_access_namespaces", "starter_access_roles", "starter_identity_bindings"} {
		if n(t, f.db, table) != 0 {
			t.Fatal("implicit grant", table)
		}
	}
	var audit starteraudit.Event
	must(t, f.db.First(&audit).Error)
	if audit.Action != "account.provision" || audit.Actor != "operator:starterctl" || audit.ResourceID != r.Subject || audit.TenantID != "" {
		t.Fatal(audit)
	}
	if n(t, f.db, "starter_account_provisions") != 1 {
		t.Fatal("missing immutable proof")
	}
	raw, _ := json.Marshal(r)
	for _, secret := range []string{string(initialPassword), user.Password, "password-env"} {
		if strings.Contains(string(raw), secret) {
			t.Fatal("credential in report")
		}
	}
}
func TestCheckWorksReadOnlyWithoutASecret(t *testing.T) {
	f := newFixture(t)
	on, off := "PRAGMA query_only=ON", "PRAGMA query_only=OFF"
	if f.db.Dialector.Name() == "postgres" {
		on = "SET default_transaction_read_only=on"
		off = "SET default_transaction_read_only=off"
	}
	must(t, f.db.Exec(on).Error)
	defer f.db.Exec(off)
	if r := f.check(t); r.Status != "ready" {
		t.Fatal(r)
	}
	if n(t, f.db, "sys_users") != 0 || n(t, f.db, "starter_account_provisions") != 0 || n(t, f.db, "starter_audit_events") != 0 {
		t.Fatal("check wrote data")
	}
}
func TestReplayNeverResetsCredentialsProfileOrGrants(t *testing.T) {
	f := newFixture(t)
	r := f.apply(t, initialPassword)
	changed, err := bcrypt.GenerateFromPassword([]byte("changed-test-only-password"), bcrypt.DefaultCost)
	must(t, err)
	must(t, f.db.Table("sys_users").Where("id=?", r.UserID).Updates(map[string]any{"password": string(changed), "nick_name": "Later nickname"}).Error)
	_, err = testfixture.Bootstrap(context.Background(), f.db, access.CoreCatalog(), "alpha", []access.MemberInput{{Subject: r.Subject, Enabled: true, ReadScope: "own", WriteScope: "own"}}, []string{r.Subject})
	must(t, err)
	before := n(t, f.db, "starter_audit_events")
	replay := f.apply(t, []byte("ignored-replay-password"))
	if replay.Status != "already_provisioned" {
		t.Fatal(replay)
	}
	var user account
	must(t, f.db.First(&user).Error)
	if user.Password != string(changed) || user.NickName != "Later nickname" || n(t, f.db, "starter_audit_events") != before || n(t, f.db, "starter_memberships") != 2 {
		t.Fatal("replay changed credentials/profile/access")
	}
	must(t, f.db.Table("sys_users").Where("id=?", user.ID).Update("password", "").Error)
	f.apply(t, initialPassword)
	must(t, f.db.First(&user).Error)
	if user.Password != "" {
		t.Fatal("replay restored removed local password")
	}
	must(t, f.db.Table("sys_users").Where("id=?", user.ID).Update("enable", 2).Error)
	if r = f.apply(t, initialPassword); r.Status != "already_disabled" {
		t.Fatal("replay revived disabled user", r)
	}
	must(t, f.db.Table("sys_users").Where("id=?", user.ID).Update("deleted_at", time.Now().UTC()).Error)
	if r = f.apply(t, initialPassword); r.Status != "already_deleted" {
		t.Fatal("replay revived deleted user", r)
	}
	must(t, f.db.Table("sys_users").Where("id=?", user.ID).Delete(&account{}).Error)
	if _, err = Run(context.Background(), f.db, f.path, f.save(t), initialPassword, true); err == nil {
		t.Fatal("replay recreated missing identity")
	}
}
func TestExternalOnlyHasNoLocalCredentialAndCannotBeChangedByReplay(t *testing.T) {
	f := newFixture(t)
	f.plan.Mode = ExternalOnly
	sha := f.save(t)
	if _, err := Run(context.Background(), f.db, f.path, sha, initialPassword, true); err == nil {
		t.Fatal("external-only accepted a password")
	}
	r := f.apply(t, nil)
	if r.Status != "provisioned" {
		t.Fatal(r)
	}
	var user account
	must(t, f.db.First(&user).Error)
	if user.Password != "" {
		t.Fatal("external-only got credential")
	}
	if r = f.apply(t, nil); r.Status != "already_provisioned" {
		t.Fatal(r)
	}
	must(t, f.db.Table("sys_users").Where("id=?", user.ID).Update("password", "unexpected-hash").Error)
	if _, err := Run(context.Background(), f.db, f.path, sha, nil, true); err == nil {
		t.Fatal("external-only credential drift ignored")
	}
}
func TestExactReviewedPlanAndStableMapping(t *testing.T) {
	f := newFixture(t)
	sha := f.save(t)
	for _, wrong := range []string{"", strings.Repeat("0", 64)} {
		if _, err := Run(context.Background(), f.db, f.path, wrong, initialPassword, true); err == nil {
			t.Fatal("unreviewed apply accepted")
		}
	}
	f.apply(t, initialPassword)
	raw, err := os.ReadFile(f.path)
	must(t, err)
	must(t, os.WriteFile(f.path, append(raw, '\n'), 0600))
	if _, err = Run(context.Background(), f.db, f.path, sha, initialPassword, true); err == nil {
		t.Fatal("raw plan hash did not bind review")
	}
	if r, err := Run(context.Background(), f.db, f.path, digest(append(raw, '\n')), nil, true); err != nil || r.Status != "already_provisioned" {
		t.Fatal("same semantic mapping not replayable after re-review", err)
	}
	f.plan.Nickname = "Different reviewed mapping"
	if _, err = Run(context.Background(), f.db, f.path, f.save(t), initialPassword, true); err == nil {
		t.Fatal("mapping reassigned")
	}
	if n(t, f.db, "sys_users") != 1 {
		t.Fatal("identity duplicated")
	}
}
func TestIdentityCollisionsAndOrphanPrivilegesRefused(t *testing.T) {
	for _, mode := range []string{"same-identity", "username", "uppercase-name", "uuid", "uppercase-uuid", "compact-uuid", "braced-uuid", "urn-uuid", "deleted", "disabled", "membership", "manager", "access-binding", "binding"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			subject := "gva:" + f.plan.UUID
			switch mode {
			case "same-identity", "username", "uppercase-name", "uuid", "uppercase-uuid", "compact-uuid", "braced-uuid", "urn-uuid", "deleted", "disabled":
				user := account{UUID: uuid.NewString(), Username: "otheruser", Enable: 1}
				switch mode {
				case "same-identity", "deleted", "disabled":
					user.UUID = f.plan.UUID
					user.Username = f.plan.Username
				case "username":
					user.Username = f.plan.Username
				case "uppercase-name":
					user.Username = strings.ToUpper(f.plan.Username)
				case "uuid":
					user.UUID = f.plan.UUID
				case "uppercase-uuid":
					user.UUID = strings.ToUpper(f.plan.UUID)
				case "compact-uuid":
					user.UUID = strings.ReplaceAll(f.plan.UUID, "-", "")
				case "braced-uuid":
					user.UUID = "{" + f.plan.UUID + "}"
				case "urn-uuid":
					user.UUID = "urn:uuid:" + f.plan.UUID
				}
				if mode == "deleted" {
					now := time.Now().UTC()
					user.DeletedAt = &now
				}
				if mode == "disabled" {
					user.Enable = 2
				}
				if mode == "urn-uuid" || mode == "braced-uuid" {
					must(t, testfixture.AllowDuplicateAccounts(f.db))
				}
				must(t, f.db.Create(&user).Error)
			case "membership":
				must(t, f.db.Exec("INSERT INTO starter_memberships(tenant_id,subject,read_scope,write_scope,enabled,generation,version) VALUES(?, ?, ?, ?, TRUE,1,1)", "alpha", subject, "own", "none").Error)
			case "manager":
				must(t, f.db.Exec("INSERT INTO starter_membership_managers(tenant_id,subject,enabled,version,created_at,updated_at) VALUES('alpha',?,true,1,?,?)", subject, time.Now(), time.Now()).Error)
			case "access-binding":
				roleID := uuid.NewString()
				must(t, f.db.Exec("INSERT INTO starter_access_namespaces(id,kind,tenant_id,bootstrapped,version,revision) VALUES('platform','platform','',FALSE,1,1)").Error)
				must(t, f.db.Exec("INSERT INTO starter_access_roles(id,namespace,name,canonical_name,description,administrative,enabled,deleted,version) VALUES(?,'platform','Orphan','orphan','',FALSE,TRUE,FALSE,1)", roleID).Error)
				must(t, f.db.Exec("INSERT INTO starter_access_bindings(id,namespace,subject,role_id,enabled,membership_generation,version) VALUES(?,'platform',?,?,TRUE,0,1)", uuid.NewString(), subject, roleID).Error)
			case "binding":
				must(t, f.db.Exec("INSERT INTO starter_identity_bindings(id,issuer,external_subject,user_uuid,generation,enabled) VALUES(?,?,?, ?,1,true)", uuid.NewString(), "https://example.invalid/issuer", "reviewed-sub", f.plan.UUID).Error)
			}
			before := n(t, f.db, "sys_users")
			auditBefore := n(t, f.db, "starter_audit_events")
			if _, err := Run(context.Background(), f.db, f.path, f.save(t), initialPassword, true); err == nil {
				t.Fatal("identity/privilege collision accepted", mode)
			}
			if n(t, f.db, "sys_users") != before || n(t, f.db, "starter_account_provisions") != 0 || n(t, f.db, "starter_audit_events") != auditBefore {
				t.Fatal("collision partially committed")
			}
		})
	}
}
func TestAuditAndLedgerFailuresRollBackAccount(t *testing.T) {
	for _, table := range []string{"starter_audit_events", "starter_account_provisions"} {
		t.Run(table, func(t *testing.T) {
			f := newFixture(t)
			must(t, f.db.Callback().Create().Before("gorm:create").Register("test:provision-fault", func(tx *gorm.DB) {
				if tx.Statement.Table == table {
					tx.AddError(errors.New("sensitive injected database error"))
				}
			}))
			defer f.db.Callback().Create().Remove("test:provision-fault")
			_, err := Run(context.Background(), f.db, f.path, f.save(t), initialPassword, true)
			if err == nil {
				t.Fatal("injected fault ignored")
			}
			if strings.Contains(err.Error(), string(initialPassword)) || strings.Contains(err.Error(), "sensitive injected") {
				t.Fatal("credential/database details exposed")
			}
			for _, target := range []string{"sys_users", "starter_account_provisions", "starter_audit_events"} {
				if n(t, f.db, target) != 0 {
					t.Fatal("partial account commit", target)
				}
			}
		})
	}
}
func TestBoundedStrictPlans(t *testing.T) {
	base := Plan{Format: Format, UUID: "01234567-89ab-4cde-8fab-0123456789ab", Username: "firstuser", Nickname: "First user", Mode: LocalPassword}
	for _, mode := range []string{"format", "username", "unicode-name", "short-name", "four-name", "path-name", "nil-uuid", "uppercase-uuid", "nickname", "long-nickname", "mode", "unknown", "duplicate", "case-alias", "password", "tenant", "trailing", "oversize"} {
		t.Run(mode, func(t *testing.T) {
			p := base
			switch mode {
			case "format":
				p.Format = "unknown"
			case "username":
				p.Username = "ADMIN"
			case "unicode-name":
				p.Username = "管理员"
			case "four-name":
				p.Username = "abcd"
			case "short-name":
				p.Username = "ab"
			case "path-name":
				p.Username = "../user"
			case "nil-uuid":
				p.UUID = uuid.Nil.String()
			case "uppercase-uuid":
				p.UUID = strings.ToUpper(p.UUID)
			case "nickname":
				p.Nickname = "bad\nname"
			case "long-nickname":
				p.Nickname = strings.Repeat("名", 101)
			case "mode":
				p.Mode = "admin"
			}
			raw, _ := json.Marshal(p)
			switch mode {
			case "unknown", "password", "tenant":
				key := mode
				if mode == "unknown" {
					key = "authorityId"
				}
				raw = append(raw[:len(raw)-1], []byte(`,"`+key+`":"secret-must-not-appear"}`)...)
			case "duplicate":
				raw = append(raw[:len(raw)-1], []byte(`,"username":"otheruser"}`)...)
			case "case-alias":
				raw = append(raw[:len(raw)-1], []byte(`,"USERNAME":"otheruser"}`)...)
			case "trailing":
				raw = append(raw, []byte(`{}`)...)
			case "oversize":
				raw = append(raw, []byte(strings.Repeat(" ", maxPlanBytes))...)
			}
			if _, err := parse(raw); err == nil {
				t.Fatal("unsafe plan accepted", mode)
			} else if strings.Contains(err.Error(), "secret-must-not-appear") {
				t.Fatal("plan value exposed")
			}
		})
	}
}
func TestPasswordBoundsAndPlanFiles(t *testing.T) {
	for _, secret := range [][]byte{nil, []byte(strings.Repeat("x", 11)), []byte(strings.Repeat("x", 73)), []byte("long-password\n"), append([]byte("valid-length-prefix"), 0xff)} {
		if validatePassword(secret) == nil {
			t.Fatal("invalid credential accepted")
		}
	}
	for _, secret := range [][]byte{[]byte(strings.Repeat("x", 12)), []byte(strings.Repeat("x", 72)), []byte("中文密码十二字节以上")} {
		must(t, validatePassword(secret))
	}
	root := t.TempDir()
	real := filepath.Join(root, "plan.json")
	must(t, os.WriteFile(real, []byte(`{}`), 0600))
	linked := filepath.Join(root, "linked.json")
	must(t, os.Symlink(real, linked))
	for _, path := range []string{root, linked, filepath.Join(root, "missing")} {
		if _, _, err := readPlan(path); err == nil {
			t.Fatal("nonregular plan accepted")
		}
	}
}
func TestUnreadySchemaAndCancelledWorkDoNotCreateAccounts(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, f.db, f.path, f.save(t), initialPassword, true); err == nil {
		t.Fatal("cancelled work accepted")
	}
	must(t, f.db.Exec("DELETE FROM starter_v2_schema_migrations WHERE version='sql/0007_account_provisions.sql'").Error)
	if _, err := Run(context.Background(), f.db, f.path, f.save(t), initialPassword, true); err == nil {
		t.Fatal("unready schema accepted")
	}
	if n(t, f.db, "sys_users") != 0 {
		t.Fatal("unready schema wrote identity")
	}
}
