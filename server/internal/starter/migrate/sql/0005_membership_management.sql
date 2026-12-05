ALTER TABLE starter_memberships ADD COLUMN version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0);
CREATE TABLE starter_membership_managers (
 tenant_id VARCHAR(100) NOT NULL,
 subject VARCHAR(200) NOT NULL,
 enabled BOOLEAN NOT NULL,
 version BIGINT NOT NULL CHECK (version > 0),
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL,
 PRIMARY KEY (tenant_id, subject)
);
CREATE INDEX starter_membership_managers_subject ON starter_membership_managers (subject, enabled, tenant_id);
