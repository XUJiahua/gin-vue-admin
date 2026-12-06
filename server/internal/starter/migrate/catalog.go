package migrate

import (
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// checkCatalog is an independent, read-only shape check, not a checksum proving
// itself. Constraint semantics are additionally exercised by real catalog tests.
func checkCatalog(db *gorm.DB) error {
	required := map[string][]string{
		"sys_users":                       {"id", "uuid", "username", "password", "nick_name", "enable", "deleted_at"},
		"jwt_blacklists":                  {"jwt", "created_at"},
		"starter_memberships":             {"tenant_id", "subject", "read_scope", "write_scope", "enabled", "generation", "version"},
		"starter_projects":                {"id", "tenant_id", "owner_id", "title", "version"},
		"starter_workorders":              {"id", "tenant_id", "owner_id", "title", "version"},
		"starter_customers":               {"id", "tenant_id", "owner_id", "phone", "version", "deleted_at"},
		"starter_attachments":             {"id", "tenant_id", "owner_id", "name", "sha256", "version", "deleted_at"},
		"starter_attachment_blobs":        {"attachment_id", "data"},
		"starter_audit_events":            {"id", "actor", "tenant_id", "action", "resource_id", "request_id", "trace_id", "span_id"},
		"starter_access_namespaces":       {"id", "kind", "tenant_id", "bootstrapped", "revision", "version"},
		"starter_access_roles":            {"id", "namespace", "enabled", "deleted", "administrative", "version"},
		"starter_access_role_permissions": {"role_id", "permission_key", "data_range", "enabled"},
		"starter_access_bindings":         {"id", "namespace", "subject", "role_id", "membership_generation", "version", "enabled"},
		"starter_access_profiles":         {"role_id", "namespace", "grants_json", "administrative_roles_json", "version"},
		"starter_access_change_details":   {"audit_event_id", "namespace", "before_json", "after_json", "impact_hash", "catalog_hash"},
	}
	for table, columns := range required {
		found := map[string]bool{}
		if db.Dialector.Name() == "postgres" {
			var names []string
			if err := db.Raw("SELECT column_name FROM information_schema.columns WHERE table_schema=current_schema() AND table_name=?", table).Scan(&names).Error; err != nil {
				return err
			}
			for _, name := range names {
				found[name] = true
			}
		} else {
			var rows []struct{ Name string }
			if err := db.Raw("PRAGMA table_info('" + table + "')").Scan(&rows).Error; err != nil {
				return err
			}
			for _, r := range rows {
				found[r.Name] = true
			}
		}
		for _, column := range columns {
			if !found[column] {
				return fmt.Errorf("current schema drift: missing %s.%s", table, column)
			}
		}
	}
	indexes := map[string][]string{"starter_projects_tenant_owner": {"tenant_id", "owner_id", "id"}, "starter_access_subject": {"namespace", "subject", "enabled"}, "starter_access_role_names": {"namespace", "canonical_name"}}
	for name, columns := range indexes {
		var definition string
		if db.Dialector.Name() == "postgres" {
			if err := db.Raw("SELECT indexdef FROM pg_indexes WHERE schemaname=current_schema() AND indexname=?", name).Scan(&definition).Error; err != nil {
				return err
			}
		} else {
			if err := db.Raw("SELECT sql FROM sqlite_master WHERE type='index' AND name=?", name).Scan(&definition).Error; err != nil {
				return err
			}
		}
		normalized := strings.NewReplacer(" ", "", "\n", "", "\t", "", "\"", "").Replace(strings.ToLower(definition))
		if !strings.Contains(normalized, "("+strings.Join(columns, ",")+")") {
			return fmt.Errorf("current schema drift: missing/changed index %s", name)
		}
		if name == "starter_access_role_names" && (!strings.Contains(normalized, "uniqueindex") || !strings.Contains(normalized, "deleted=false")) {
			return fmt.Errorf("current schema drift: changed role name uniqueness")
		}
	}
	return nil
}
