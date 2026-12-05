package stockreservation

import (
	"context"
	"errors"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/projects"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/requestmeta"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func setup(t *testing.T) (*Service, *gorm.DB, context.Context, Lot) {
	t.Helper()
	db := testutil.Open(t)
	if err := migrate.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	p := identity.GVA(uuid.NewString())
	ctx := identity.WithPrincipal(context.Background(), p)
	ctx = requestmeta.With(ctx, requestmeta.IDs{RequestID: uuid.NewString()})
	if err := projects.Grant(ctx, db, projects.Membership{TenantID: "alpha", Subject: p.Subject, ReadScope: "tenant", WriteScope: "tenant"}); err != nil {
		t.Fatal(err)
	}
	lot := Lot{ID: uuid.NewString(), TenantID: "alpha", OwnerID: identity.GVA(uuid.NewString()).Subject, SKU: "PART", Available: 7, Version: 1}
	if err := db.Create(&lot).Error; err != nil {
		t.Fatal(err)
	}
	return New(db), db, ctx, lot
}
func TestConservationAndTerminalCAS(t *testing.T) {
	s, db, ctx, lot := setup(t)
	r, err := s.Reserve(ctx, "alpha", lot.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	r, err = s.Transition(ctx, "alpha", r.ID, 1, "release")
	if err != nil || r.Status != "released" || r.Version != 2 {
		t.Fatalf("release %+v %v", r, err)
	}
	if _, err = s.Transition(ctx, "alpha", r.ID, 1, "fulfill"); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	var current Lot
	db.First(&current, "id = ?", lot.ID)
	if current.Available != 7 || current.Version != 3 {
		t.Fatalf("lot %+v", current)
	}
	r, err = s.Reserve(ctx, "alpha", lot.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Transition(ctx, "alpha", r.ID, 1, "fulfill"); err != nil {
		t.Fatal(err)
	}
	db.First(&current, "id = ?", lot.ID)
	if current.Available != 5 || current.Version != 5 {
		t.Fatalf("fulfilled lot %+v", current)
	}
	var count int64
	db.Model(&projects.AuditEvent{}).Where("action LIKE ?", "reservation.%").Count(&count)
	if count != 4 {
		t.Fatalf("audits %d", count)
	}
}
func TestDowngradeChecksBothOwners(t *testing.T) {
	s, db, ctx, lot := setup(t)
	r, err := s.Reserve(ctx, "alpha", lot.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := identity.FromContext(ctx)
	if err = db.Model(&projects.Membership{}).Where("tenant_id = ? AND subject = ?", "alpha", p.Subject).Updates(map[string]any{"write_scope": "own", "read_scope": "own"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"release", "fulfill"} {
		if _, err = s.Transition(ctx, "alpha", r.ID, 1, action); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: %v", action, err)
		}
	}
	rows, err := s.Reservations(ctx, "alpha", 1, 0)
	if err != nil || len(rows) != 0 {
		t.Fatalf("scoped list %+v %v", rows, err)
	}
	var current Lot
	db.First(&current, "id = ?", lot.ID)
	if current.Available != 5 || current.Version != 2 {
		t.Fatalf("unauthorized changes %+v", current)
	}
}
func TestAuditFailureRollsBackAllCommands(t *testing.T) {
	s, db, ctx, lot := setup(t)
	r, err := s.Reserve(ctx, "alpha", lot.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	// Inject an INSERT failure on the audit model, after real business SQL has run.
	const callback = "test:deny-audit"
	if err = db.Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
		if tx.Statement.Table == "starter_audit_events" {
			tx.AddError(errors.New("audit unavailable"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	defer db.Callback().Create().Remove(callback)
	if _, err = s.Reserve(ctx, "alpha", lot.ID, 1); err == nil {
		t.Fatal("reserve succeeded without audit")
	}
	for _, action := range []string{"release", "fulfill"} {
		if _, err = s.Transition(ctx, "alpha", r.ID, 1, action); err == nil {
			t.Fatal("transition succeeded without audit")
		}
	}
	var current Lot
	db.First(&current, "id = ?", lot.ID)
	if current.Available != 5 || current.Version != 2 {
		t.Fatalf("rollback lot %+v", current)
	}
	var held Reservation
	db.First(&held, "id = ?", r.ID)
	if held.Status != "held" || held.Version != 1 {
		t.Fatalf("rollback reservation %+v", held)
	}
	var n int64
	db.Model(&Reservation{}).Count(&n)
	if n != 1 {
		t.Fatalf("reservations %d", n)
	}
	db.Model(&projects.AuditEvent{}).Where("action LIKE ?", "reservation.%").Count(&n)
	if n != 1 {
		t.Fatalf("audits %d", n)
	}
}
