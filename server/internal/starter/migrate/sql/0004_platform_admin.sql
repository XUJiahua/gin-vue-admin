CREATE TABLE starter_platform_admins (
 subject VARCHAR(200) PRIMARY KEY,
 enabled BOOLEAN NOT NULL,
 version BIGINT NOT NULL CHECK (version > 0),
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL
);
CREATE TABLE starter_legacy_seeds (
 version VARCHAR(100) PRIMARY KEY,
 checksum VARCHAR(64) NOT NULL,
 applied_at TIMESTAMP NOT NULL
);
