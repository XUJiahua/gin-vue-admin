package main

import (
	"context"
	"fmt"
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
	tables := []string{"sys_users", "starter_v2_schema_migrations", "starter_account_provisions", "starter_membership_managers", "starter_identity_bindings", "starter_attachment_imports", "starter_customer_imports", "starter_access_profiles"}
	for _, table := range tables {
		var write bool
		if err := db.WithContext(ctx).Raw("SELECT has_table_privilege(current_user, ?, 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')", table).Scan(&write).Error; err != nil || write {
			return fmt.Errorf("runtime operator privilege is unsafe")
		}
	}
	for _, column := range []string{"id", "kind", "tenant_id", "bootstrapped", "version"} {
		var write bool
		if err := db.WithContext(ctx).Raw("SELECT has_column_privilege(current_user, 'starter_access_namespaces', ?, 'INSERT,UPDATE,REFERENCES')", column).Scan(&write).Error; err != nil || write {
			return fmt.Errorf("runtime bootstrap privilege is unsafe")
		}
	}
	var forbidden bool
	if err := db.WithContext(ctx).Raw("SELECT has_table_privilege(current_user, 'starter_access_namespaces', 'INSERT,DELETE,TRUNCATE,TRIGGER')").Scan(&forbidden).Error; err != nil || forbidden {
		return fmt.Errorf("runtime namespace privilege is unsafe")
	}
	return nil
}
