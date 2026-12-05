-- Dedicated Starter database, PostgreSQL 16+. Run as schema owner using psql:
-- psql "$OWNER_DSN" -v app_role=your_app_role -v ON_ERROR_STOP=1 -f runtime-grants.sql
-- Create LOGIN roles and assign credentials outside this file; app_role must not
-- own the database/schema/objects, inherit owner roles, or be superuser/BYPASSRLS.
\set ON_ERROR_STOP on
BEGIN;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SELECT format('REVOKE TEMPORARY ON DATABASE %I FROM PUBLIC', current_database()) \gexec
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM :"app_role";
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM :"app_role";
GRANT USAGE ON SCHEMA public TO :"app_role";
SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), :'app_role') \gexec
GRANT SELECT ON sys_users,sys_authorities,sys_user_authority,sys_authority_menus,sys_base_menus,jwt_blacklists TO :"app_role";
GRANT INSERT ON jwt_blacklists,sys_login_logs TO :"app_role";
GRANT SELECT (id) ON sys_login_logs TO :"app_role";
GRANT USAGE ON SEQUENCE jwt_blacklists_id_seq,sys_login_logs_id_seq TO :"app_role";
GRANT SELECT ON starter_schema_migrations,starter_legacy_schema_migrations,starter_account_provisions,starter_membership_managers,starter_identity_bindings TO :"app_role";
GRANT SELECT,INSERT,UPDATE,DELETE ON starter_projects,starter_workorders,starter_customers,starter_attachments,starter_attachment_blobs,starter_memberships,starter_oidc_flows,starter_oidc_sessions TO :"app_role";
GRANT SELECT,UPDATE ON starter_stocklots TO :"app_role";
GRANT SELECT,INSERT,UPDATE ON starter_reservations TO :"app_role";
GRANT INSERT ON starter_audit_events TO :"app_role";
GRANT SELECT (request_id,trace_id,span_id) ON starter_audit_events TO :"app_role";
COMMIT;
-- No default privileges: every new module requires a reviewed grant update.
-- Application credentials cannot run migrations, provision accounts, bind identities,
-- delegate managers/platform grants, read global audit payloads or alter import proofs.
