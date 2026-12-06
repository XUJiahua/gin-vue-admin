package main

import (
	"context"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
	"gorm.io/gorm"
)

// Production entry rejects owner/operator credentials, even if mistakenly injected.
func runtimeRole(ctx context.Context, db *gorm.DB) error {
	var unsafe bool
	err := db.WithContext(ctx).Raw(`SELECT
  (SELECT rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls OR rolinherit FROM pg_roles WHERE rolname=current_user)
  OR has_schema_privilege(current_user,'public','CREATE')
  OR has_database_privilege(current_user,current_database(),'TEMP')
  OR EXISTS(SELECT 1 FROM pg_database WHERE datname=current_database() AND pg_has_role(current_user,datdba,'MEMBER'))
  OR EXISTS(SELECT 1 FROM pg_namespace WHERE nspname='public' AND pg_has_role(current_user,nspowner,'MEMBER'))
  OR EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND pg_has_role(current_user,c.relowner,'MEMBER'))`).Scan(&unsafe).Error
	if err != nil || unsafe {
		return fmt.Errorf("runtime database role is unsafe")
	}
	tables := []string{"sys_users", "starter_schema_migrations", "starter_legacy_schema_migrations", "starter_account_provisions", "starter_membership_managers", "starter_platform_admins", "starter_identity_bindings", "starter_legacy_seeds", "starter_attachment_imports", "starter_customer_imports"}
	if migrate.IsV2(db) {
		tables = append(tables, "starter_v2_schema_migrations")
	}
	for _, table := range tables {
		if migrate.IsV2(db) && (table == "starter_schema_migrations" || table == "starter_legacy_schema_migrations" || table == "starter_platform_admins" || table == "starter_legacy_seeds") {
			continue
		}
		var write bool
		if err := db.WithContext(ctx).Raw("SELECT has_table_privilege(current_user, ?, 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')", table).Scan(&write).Error; err != nil || write {
			return fmt.Errorf("runtime operator privilege is unsafe")
		}
	}
	return nil
}
