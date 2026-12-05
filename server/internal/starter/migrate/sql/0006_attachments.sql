CREATE TABLE starter_attachments (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 name VARCHAR(200) NOT NULL,
 size_bytes BIGINT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5242880),
 sha256 VARCHAR(64) NOT NULL,
 version BIGINT NOT NULL CHECK (version > 0),
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL,
 deleted_at TIMESTAMP
);
CREATE INDEX starter_attachments_scope ON starter_attachments (tenant_id, owner_id, id);
CREATE TABLE starter_attachment_blobs (
 attachment_id VARCHAR(36) PRIMARY KEY REFERENCES starter_attachments(id),
 data BYTEA NOT NULL CHECK (length(data) > 0 AND length(data) <= 5242880)
);
CREATE TABLE starter_attachment_imports (
 source_id VARCHAR(100) NOT NULL,
 legacy_id BIGINT NOT NULL CHECK (legacy_id > 0),
 entry_sha256 VARCHAR(64) NOT NULL,
 plan_sha256 VARCHAR(64) NOT NULL,
 attachment_id VARCHAR(36) NOT NULL UNIQUE REFERENCES starter_attachments(id),
 applied_at TIMESTAMP NOT NULL,
 PRIMARY KEY (source_id, legacy_id),
 UNIQUE (legacy_id)
);
