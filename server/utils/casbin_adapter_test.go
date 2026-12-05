package utils

import (
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/testutil"
	"testing"
)

func TestCasbinAdapterNeverCreatesSchema(t *testing.T) {
	db := testutil.Open(t)
	adapter, err := newCasbinAdapter(db)
	if err != nil {
		t.Fatal(err)
	}
	if adapter == nil {
		t.Fatal("missing adapter")
	}
	if db.Migrator().HasTable("casbin_rule") {
		t.Fatal("policy adapter created schema")
	}
	if _, err = newCasbinAdapter(nil); err == nil {
		t.Fatal("nil database accepted")
	}
}
