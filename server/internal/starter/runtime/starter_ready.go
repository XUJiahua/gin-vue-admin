package runtime

import (
	"context"
	"fmt"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/migrate"
)

// Probes select zero rows: validate required columns/permissions without disclosing data.
func (r *Runtime) starterReady(ctx context.Context) error {
	db := r.DB.WithContext(ctx)
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	if err = sqlDB.PingContext(ctx); err != nil {
		return err
	}
	if err = migrate.Check(ctx, db); err != nil {
		return err
	}
	probes := []string{
		"SELECT id,uuid,enable FROM sys_users WHERE 1=0",
		"SELECT jwt FROM jwt_blacklists WHERE 1=0",
		"SELECT user_id,mode FROM starter_account_provisions WHERE 1=0",
		"SELECT tenant_id,subject,read_scope,write_scope,version,enabled,generation FROM starter_memberships WHERE 1=0",
		"SELECT id,kind,tenant_id,bootstrapped,revision FROM starter_access_namespaces WHERE 1=0",
		"SELECT id,namespace,enabled,administrative,version FROM starter_access_roles WHERE 1=0",
		"SELECT role_id,permission_key,data_range,enabled FROM starter_access_role_permissions WHERE 1=0",
		"SELECT id,namespace,subject,role_id,enabled,membership_generation,version FROM starter_access_bindings WHERE 1=0",
		"SELECT role_id,grants_json,administrative_roles_json FROM starter_access_profiles WHERE 1=0",
		"SELECT id,tenant_id,owner_id,title,version,created_at,updated_at FROM starter_projects WHERE 1=0",
		"SELECT request_id,trace_id,span_id FROM starter_audit_events WHERE 1=0",
	}
	ledger := "starter_v2_schema_migrations"
	probes = append(probes, "SELECT version,checksum FROM "+ledger+" WHERE 1=0")
	writes := []string{"starter_projects", "starter_audit_events", "jwt_blacklists", "starter_access_roles", "starter_access_role_permissions", "starter_access_bindings", "starter_access_change_details"}
	if r.Config.Starter.Customers {
		probes = append(probes, "SELECT id,tenant_id,owner_id,name,phone,version,created_at,updated_at,deleted_at FROM starter_customers WHERE 1=0")
		writes = append(writes, "starter_customers")
	}
	if r.Config.Starter.Attachments {
		probes = append(probes, "SELECT id,tenant_id,owner_id,name,size_bytes,sha256,version,deleted_at FROM starter_attachments WHERE 1=0", "SELECT attachment_id,data FROM starter_attachment_blobs WHERE 1=0")
		writes = append(writes, "starter_attachments", "starter_attachment_blobs")
	}
	if r.Config.Starter.MemberManagement {
		probes = append(probes, "SELECT tenant_id,subject,enabled,version FROM starter_membership_managers WHERE 1=0")
		writes = append(writes, "starter_memberships")
	}
	if len(r.Config.Starter.Modules) > 0 {
		probes = append(probes, "SELECT id,tenant_id,owner_id,title,status,priority,urgent,version FROM starter_workorders WHERE 1=0")
		writes = append(writes, "starter_workorders")
	}
	if len(r.Config.Starter.OIDC.Providers) > 0 {
		probes = append(probes, "SELECT id,issuer,external_subject,user_uuid,generation,enabled FROM starter_identity_bindings WHERE 1=0", "SELECT state_hash,nonce,verifier,expires_at FROM starter_oidc_flows WHERE 1=0", "SELECT token_hash,binding_generation,access_cipher,expires_at FROM starter_oidc_sessions WHERE 1=0")
		writes = append(writes, "starter_oidc_flows", "starter_oidc_sessions")
	}
	for _, q := range probes {
		rows, err := db.Raw(q).Rows()
		if err != nil {
			return err
		}
		if err = rows.Close(); err != nil {
			return err
		}
	}
	if db.Dialector.Name() == "postgres" {
		for _, table := range writes {
			var ok bool
			if err := db.Raw("SELECT has_table_privilege(current_user, ?, 'INSERT')", table).Scan(&ok).Error; err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("runtime permission unavailable")
			}
		}
	}
	return nil
}
