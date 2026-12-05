CREATE TABLE starter_account_provisions (
 user_uuid VARCHAR(36) PRIMARY KEY,
 username VARCHAR(64) NOT NULL UNIQUE,
 user_id BIGINT NOT NULL UNIQUE CHECK (user_id > 0),
 entry_sha256 VARCHAR(64) NOT NULL,
 plan_sha256 VARCHAR(64) NOT NULL,
 mode VARCHAR(20) NOT NULL CHECK (mode IN ('local-password', 'external-only')),
 created_at TIMESTAMP NOT NULL
);
