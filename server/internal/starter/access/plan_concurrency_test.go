package access

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// Exercise the same public check/apply path as starterctl. The second real PG
// connection holds the namespace row while the plan reads the committed revision.
// pg_locks then confirms that the plan actually waits for that row, without sleeps.
func TestPlanRejectsRevisionChangedWhileWaitingForNamespacePostgres(t *testing.T) {
	if os.Getenv("STARTER_TEST_POSTGRES_DSN") == "" {
		t.Log("two-connection regression runs in the mandatory PostgreSQL job")
		return
	}
	for _, apply := range []bool{false, true} {
		t.Run(fmt.Sprintf("apply=%t", apply), func(t *testing.T) {
			f := setup(t)
			n, err := f.s.space(f.db, "alpha", false)
			must(t, err)
			// Both subjects are qualified Managers before the revocation. The
			// remaining administrator/Manager makes revoking B a legal operation.
			prepare := Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision,
				Bindings: []BindingInput{{Subject: f.other, SetHash: func() string {
					rows, e := f.s.bindingRows(f.db, n.ID, f.other)
					must(t, e)
					return bindingHash(rows)
				}(), Items: []BindingItem{{RoleID: f.businessRole, Enabled: true}, {RoleID: f.adminRole, Enabled: true}}}},
				Managers: []ManagerInput{{Subject: f.other, Enabled: true}}}
			data, err := json.Marshal(prepare)
			must(t, err)
			_, err = f.s.RunPlan(context.Background(), data, fmt.Sprintf("%x", sha256.Sum256(data)), true)
			must(t, err)
			must(t, f.s.memberActor(f.ctx, f.db, n))
			must(t, f.s.memberActor(identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.other}), f.db, n))
			n, err = f.s.space(f.db, "alpha", false)
			must(t, err)
			data, err = json.Marshal(Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision, Managers: []ManagerInput{{Subject: f.other, Enabled: true}}})
			must(t, err)
			sha := fmt.Sprintf("%x", sha256.Sum256(data))
			var auditsBefore int64
			must(t, f.db.Table("starter_audit_events").Count(&auditsBefore).Error)

			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			var schema string
			var readerPID int
			must(t, f.db.Raw("SHOW search_path").Scan(&schema).Error)
			must(t, f.db.Raw("SELECT pg_backend_pid()").Scan(&readerPID).Error)
			writer, err := gorm.Open(postgres.Open(os.Getenv("STARTER_TEST_POSTGRES_DSN")), &gorm.Config{Logger: logger.Discard})
			must(t, err)
			pool, err := writer.DB()
			must(t, err)
			pool.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = pool.Close() })
			must(t, writer.Exec("SET search_path TO "+schema).Error)
			var writerPID int
			must(t, writer.Raw("SELECT pg_backend_pid()").Scan(&writerPID).Error)
			if readerPID == writerPID {
				t.Fatal("regression requires two real PG connections")
			}
			locked, attempting, observedWait := make(chan struct{}), make(chan struct{}), make(chan struct{})
			isNamespaceLock := func(tx *gorm.DB) bool {
				lock, ok := tx.Statement.Clauses["FOR"].Expression.(clause.Locking)
				return ok && lock.Strength == "UPDATE" && tx.Statement.Table == "starter_access_namespaces"
			}
			var readerOnce, writerOnce sync.Once
			must(t, f.db.Callback().Query().Before("gorm:query").Register("test:plan-lock-attempt", func(tx *gorm.DB) {
				if isNamespaceLock(tx) {
					readerOnce.Do(func() { close(attempting) })
				}
			}))
			defer f.db.Callback().Query().Remove("test:plan-lock-attempt")
			must(t, writer.Callback().Query().After("gorm:query").Register("test:operator-holds-namespace", func(tx *gorm.DB) {
				if !isNamespaceLock(tx) || tx.Error != nil {
					return
				}
				writerOnce.Do(func() {
					close(locked)
					select {
					case <-attempting:
					case <-ctx.Done():
						tx.AddError(ctx.Err())
						return
					}
					for ctx.Err() == nil {
						var waiting bool
						if e := tx.Session(&gorm.Session{NewDB: true}).Raw("SELECT EXISTS (SELECT 1 FROM pg_locks WHERE pid=? AND NOT granted)", readerPID).Scan(&waiting).Error; e != nil {
							tx.AddError(e)
							return
						}
						if waiting {
							close(observedWait)
							return // allow the operator revoke and commit to release the reader
						}
					}
					tx.AddError(ctx.Err())
				})
			}))
			defer writer.Callback().Query().Remove("test:operator-holds-namespace")
			revoked := make(chan error, 1)
			go func() { revoked <- New(writer, f.catalog).OperatorManager(ctx, "alpha", f.other, false) }()
			select {
			case <-locked:
			case e := <-revoked:
				t.Fatal("operator failed before taking the namespace lock", e)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			report, planErr := f.s.RunPlan(ctx, data, sha, apply)
			must(t, <-revoked)
			select {
			case <-observedWait:
			default:
				t.Fatal("plan did not actually wait on a PG lock")
			}
			if !errors.Is(planErr, ErrConflict) || report.Applied {
				t.Errorf("stale plan accepted after waiting for namespace revision: applied=%t err=%v", report.Applied, planErr)
			}
			var enabled bool
			must(t, f.db.Table("starter_membership_managers").Select("enabled").Where("tenant_id=? AND subject=?", "alpha", f.other).Scan(&enabled).Error)
			if enabled {
				t.Error("stale plan resurrected revoked Manager B")
			}
			after, e := f.s.space(f.db, "alpha", false)
			must(t, e)
			var audits, planAudits int64
			must(t, f.db.Table("starter_audit_events").Count(&audits).Error)
			must(t, f.db.Model(&Detail{}).Where("namespace=? AND impact_hash=?", n.ID, sha).Count(&planAudits).Error)
			if after.Revision != n.Revision+1 || audits != auditsBefore+1 || planAudits != 0 {
				t.Error("stale plan changed revision or emitted success audit", after.Revision, audits, planAudits)
			}
		})
	}
}

func platformBootstrap(f *fixture) Plan {
	id := "b705042a-e9a3-4b90-b176-06ce324fb232"
	return Plan{Format: "starter-access-plan/v1", Bootstrap: true,
		Roles: []RoleInput{{ID: id, Name: "Explicit platform administrator", Administrative: true, Enabled: true,
			Permissions: map[string]string{"access.platform.roles.read": "platform", "access.platform.roles.write": "platform", "access.platform.bindings.read": "platform", "access.platform.bindings.write": "platform"}}},
		Profiles: []ProfileInput{{RoleID: id, Grants: map[string]string{}, AdministrativeRoles: []string{id}, CanEditRoles: true, CanBindRoles: true, MembershipRead: "none", MembershipWrite: "none"}},
		Bindings: []BindingInput{{Subject: f.admin, SetHash: bindingHash([]Binding{}), Items: []BindingItem{{RoleID: id, Enabled: true}}}}}
}

func TestConcurrentFirstBootstrapPostgres(t *testing.T) {
	if os.Getenv("STARTER_TEST_POSTGRES_DSN") == "" {
		t.Log("concurrent bootstrap runs in the mandatory PostgreSQL job")
		return
	}
	f := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var schema string
	var readerPID int
	must(t, f.db.Raw("SHOW search_path").Scan(&schema).Error)
	must(t, f.db.Raw("SELECT pg_backend_pid()").Scan(&readerPID).Error)
	writer, err := gorm.Open(postgres.Open(os.Getenv("STARTER_TEST_POSTGRES_DSN")), &gorm.Config{Logger: logger.Discard})
	must(t, err)
	pool, err := writer.DB()
	must(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	must(t, writer.Exec("SET search_path TO "+schema).Error)
	var writerPID int
	must(t, writer.Raw("SELECT pg_backend_pid()").Scan(&writerPID).Error)
	if readerPID == writerPID {
		t.Fatal("bootstrap requires two real PG connections")
	}
	created, attempting, observed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var readerOnce, writerOnce sync.Once
	must(t, f.db.Callback().Raw().Before("gorm:raw").Register("test:bootstrap-attempt", func(tx *gorm.DB) {
		if tx.Statement.SQL.String() == "SELECT pg_advisory_xact_lock(71463022002)" {
			readerOnce.Do(func() { close(attempting) })
		}
	}))
	defer f.db.Callback().Raw().Remove("test:bootstrap-attempt")
	must(t, writer.Callback().Create().After("gorm:create").Register("test:bootstrap-created", func(tx *gorm.DB) {
		if tx.Statement.Table != "starter_access_namespaces" || tx.Error != nil {
			return
		}
		writerOnce.Do(func() {
			close(created)
			select {
			case <-attempting:
			case <-ctx.Done():
				tx.AddError(ctx.Err())
				return
			}
			for ctx.Err() == nil {
				var waiting bool
				if e := tx.Session(&gorm.Session{NewDB: true}).Raw("SELECT EXISTS (SELECT 1 FROM pg_locks WHERE pid=? AND NOT granted)", readerPID).Scan(&waiting).Error; e != nil {
					tx.AddError(e)
					return
				}
				if waiting {
					close(observed)
					return
				}
			}
			tx.AddError(ctx.Err())
		})
	}))
	defer writer.Callback().Create().Remove("test:bootstrap-created")
	data, err := json.Marshal(platformBootstrap(f))
	must(t, err)
	sha := fmt.Sprintf("%x", sha256.Sum256(data))
	first := make(chan error, 1)
	go func() {
		_, e := New(writer, f.catalog).RunPlan(ctx, data, sha, true)
		first <- e
	}()
	select {
	case <-created:
	case e := <-first:
		t.Fatal("first bootstrap failed before insertion", e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	report, err := f.s.RunPlan(ctx, data, sha, true)
	must(t, <-first)
	select {
	case <-observed:
	default:
		t.Fatal("second bootstrap did not wait on the actual PG creation lock")
	}
	if !errors.Is(err, ErrConflict) || report.Applied {
		t.Fatal("second bootstrap accepted", report, err)
	}
	var count int64
	must(t, f.db.Model(&Detail{}).Where("namespace=? AND impact_hash=?", Namespace(""), sha).Count(&count).Error)
	list, err := f.s.ReadRoles(f.ctx, "")
	must(t, err)
	if count != 1 || len(list.Roles) != 1 || !list.Namespace.Bootstrapped || list.Namespace.Revision != 2 {
		t.Fatal("concurrent bootstrap duplicated or partially applied", count, list)
	}
}

func TestPlanSQLiteBootstrapAndStaleRollback(t *testing.T) {
	t.Setenv("STARTER_TEST_POSTGRES_DSN", "")
	f := setup(t)
	data, err := json.Marshal(platformBootstrap(f))
	must(t, err)
	sha := fmt.Sprintf("%x", sha256.Sum256(data))
	var before int64
	must(t, f.db.Table("starter_audit_events").Count(&before).Error)
	checkAbsent := func() {
		t.Helper()
		var namespaces, roles, audits int64
		must(t, f.db.Model(&Space{}).Where("id=?", Namespace("")).Count(&namespaces).Error)
		must(t, f.db.Model(&Role{}).Where("namespace=?", Namespace("")).Count(&roles).Error)
		must(t, f.db.Table("starter_audit_events").Count(&audits).Error)
		if namespaces != 0 || roles != 0 || audits != before {
			t.Fatal("preview/failure left a partial first bootstrap", namespaces, roles, audits)
		}
	}
	_, err = f.s.RunPlan(context.Background(), data, "", false)
	must(t, err)
	checkAbsent()
	must(t, f.db.Callback().Create().Before("gorm:create").Register("test:plan-audit-fault", func(tx *gorm.DB) {
		if tx.Statement.Table == "starter_access_change_details" {
			tx.AddError(errors.New("forced audit failure"))
		}
	}))
	_, err = f.s.RunPlan(context.Background(), data, sha, true)
	f.db.Callback().Create().Remove("test:plan-audit-fault")
	if err == nil {
		t.Fatal("first bootstrap committed despite failed audit")
	}
	checkAbsent()
	_, err = f.s.RunPlan(context.Background(), data, sha, true)
	must(t, err)
	for _, apply := range []bool{false, true} {
		if _, err = f.s.RunPlan(context.Background(), data, sha, apply); !errors.Is(err, ErrConflict) {
			t.Fatal("bootstrap replay accepted", apply, err)
		}
	}
	platform, err := f.s.space(f.db, "", false)
	must(t, err)
	data, err = json.Marshal(Plan{Format: "starter-access-plan/v1", Bootstrap: true, ExpectedRevision: platform.Revision})
	must(t, err)
	sha = fmt.Sprintf("%x", sha256.Sum256(data))
	for _, apply := range []bool{false, true} {
		if _, err = f.s.RunPlan(context.Background(), data, sha, apply); !errors.Is(err, ErrConflict) {
			t.Fatal("already-bootstrapped state accepted even with a current revision", apply, err)
		}
	}
	unchanged, err := f.s.space(f.db, "", false)
	must(t, err)
	if unchanged != platform {
		t.Fatal("rejected bootstrap changed namespace state", unchanged, platform)
	}
	// SQLite's single writer serializes this sequence; a revoked Manager cannot
	// be resurrected by either check or apply with an earlier expected revision.
	n, err := f.s.space(f.db, "alpha", false)
	must(t, err)
	rows, err := f.s.bindingRows(f.db, n.ID, f.other)
	must(t, err)
	prepare := Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision,
		Bindings: []BindingInput{{Subject: f.other, SetHash: bindingHash(rows), Items: []BindingItem{{RoleID: f.businessRole, Enabled: true}, {RoleID: f.adminRole, Enabled: true}}}},
		Managers: []ManagerInput{{Subject: f.other, Enabled: true}}}
	data, err = json.Marshal(prepare)
	must(t, err)
	_, err = f.s.RunPlan(context.Background(), data, fmt.Sprintf("%x", sha256.Sum256(data)), true)
	must(t, err)
	must(t, f.s.memberActor(identity.WithPrincipal(context.Background(), identity.Principal{Subject: f.other}), f.db, n))
	n, err = f.s.space(f.db, "alpha", false)
	must(t, err)
	data, err = json.Marshal(Plan{Format: "starter-access-plan/v1", Tenant: "alpha", ExpectedRevision: n.Revision, Managers: []ManagerInput{{Subject: f.other, Enabled: true}}})
	must(t, err)
	sha = fmt.Sprintf("%x", sha256.Sum256(data))
	must(t, f.s.OperatorManager(context.Background(), "alpha", f.other, false))
	for _, apply := range []bool{false, true} {
		if _, err = f.s.RunPlan(context.Background(), data, sha, apply); !errors.Is(err, ErrConflict) {
			t.Fatal("stale SQLite plan accepted", apply, err)
		}
	}
	var enabled bool
	must(t, f.db.Table("starter_membership_managers").Select("enabled").Where("tenant_id=? AND subject=?", "alpha", f.other).Scan(&enabled).Error)
	var staleAudits int64
	must(t, f.db.Model(&Detail{}).Where("impact_hash=?", sha).Count(&staleAudits).Error)
	after, err := f.s.space(f.db, "alpha", false)
	must(t, err)
	if enabled || staleAudits != 0 || after.Revision != n.Revision+1 {
		t.Fatal("stale SQLite plan changed revoked state, revision or audit", enabled, staleAudits, after)
	}
}
