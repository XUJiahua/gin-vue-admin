CREATE TABLE starter_memberships (
 tenant_id VARCHAR(100) NOT NULL,
 subject VARCHAR(200) NOT NULL,
 read_scope VARCHAR(10) NOT NULL CHECK (read_scope IN ('none', 'own', 'tenant')),
 write_scope VARCHAR(10) NOT NULL CHECK (write_scope IN ('none', 'own', 'tenant')),
 PRIMARY KEY (tenant_id, subject)
);
CREATE TABLE starter_projects (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 title VARCHAR(200) NOT NULL,
 version BIGINT NOT NULL DEFAULT 1,
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL
);
CREATE INDEX starter_projects_tenant_owner ON starter_projects (tenant_id, owner_id, id);
CREATE TABLE starter_audit_events (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 actor VARCHAR(200) NOT NULL,
 action VARCHAR(50) NOT NULL,
 resource_id VARCHAR(200) NOT NULL,
 created_at TIMESTAMP NOT NULL
);
CREATE INDEX starter_audit_tenant_time ON starter_audit_events (tenant_id, created_at);
