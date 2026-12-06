ALTER TABLE starter_memberships ADD COLUMN enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE starter_memberships ADD COLUMN generation BIGINT NOT NULL DEFAULT 1 CHECK (generation > 0);
CREATE TABLE starter_access_namespaces (
 id VARCHAR(110) PRIMARY KEY,
 kind VARCHAR(10) NOT NULL CHECK (kind IN ('platform','tenant')),
 tenant_id VARCHAR(100) NOT NULL,
 bootstrapped BOOLEAN NOT NULL DEFAULT FALSE,
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0),
 UNIQUE(kind,tenant_id),
 CHECK ((kind='platform' AND tenant_id='' AND id='platform') OR (kind='tenant' AND tenant_id<>''))
);
CREATE TABLE starter_access_roles (
 id VARCHAR(36) PRIMARY KEY,
 namespace VARCHAR(110) NOT NULL REFERENCES starter_access_namespaces(id),
 name VARCHAR(100) NOT NULL,
 canonical_name VARCHAR(100) NOT NULL,
 description VARCHAR(500) NOT NULL DEFAULT '',
 administrative BOOLEAN NOT NULL DEFAULT FALSE,
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 deleted BOOLEAN NOT NULL DEFAULT FALSE,
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 UNIQUE(namespace,id)
);
CREATE UNIQUE INDEX starter_access_role_names ON starter_access_roles(namespace,canonical_name) WHERE deleted=FALSE;
CREATE TABLE starter_access_role_permissions (
 role_id VARCHAR(36) NOT NULL REFERENCES starter_access_roles(id),
 permission_key VARCHAR(160) NOT NULL,
 data_range VARCHAR(10) NOT NULL CHECK (data_range IN ('own','tenant','platform')),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 PRIMARY KEY(role_id,permission_key)
);
CREATE TABLE starter_access_bindings (
 id VARCHAR(36) PRIMARY KEY,
 namespace VARCHAR(110) NOT NULL,
 subject VARCHAR(200) NOT NULL,
 role_id VARCHAR(36) NOT NULL,
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 membership_generation BIGINT NOT NULL CHECK (membership_generation >= 0),
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 FOREIGN KEY(namespace,role_id) REFERENCES starter_access_roles(namespace,id),
 UNIQUE(namespace,subject,role_id)
);
CREATE INDEX starter_access_subject ON starter_access_bindings(namespace,subject,enabled);
CREATE TABLE starter_access_profiles (
 role_id VARCHAR(36) PRIMARY KEY,
 namespace VARCHAR(110) NOT NULL,
 grants_json TEXT NOT NULL,
 administrative_roles_json TEXT NOT NULL,
 can_edit_roles BOOLEAN NOT NULL,
 can_bind_roles BOOLEAN NOT NULL,
 membership_read VARCHAR(10) NOT NULL CHECK (membership_read IN ('none','own','tenant')),
 membership_write VARCHAR(10) NOT NULL CHECK (membership_write IN ('none','own','tenant')),
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 FOREIGN KEY(namespace,role_id) REFERENCES starter_access_roles(namespace,id)
);
CREATE TABLE starter_access_change_details (
 audit_event_id VARCHAR(36) PRIMARY KEY REFERENCES starter_audit_events(id),
 namespace VARCHAR(110) NOT NULL,
 before_json TEXT NOT NULL,
 after_json TEXT NOT NULL,
 impact_hash VARCHAR(64) NOT NULL,
 catalog_hash VARCHAR(64) NOT NULL
);
