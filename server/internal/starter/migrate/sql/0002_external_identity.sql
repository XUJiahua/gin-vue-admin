CREATE TABLE starter_identity_bindings (
 id VARCHAR(36) PRIMARY KEY,
 issuer TEXT NOT NULL,
 external_subject VARCHAR(255) NOT NULL,
 user_uuid VARCHAR(36) NOT NULL,
 generation BIGINT NOT NULL DEFAULT 1,
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE (issuer, external_subject)
);
CREATE TABLE starter_oidc_flows (
 state_hash VARCHAR(64) PRIMARY KEY,
 provider_id VARCHAR(50) NOT NULL,
 nonce VARCHAR(100) NOT NULL,
 verifier VARCHAR(100) NOT NULL,
 expires_at TIMESTAMP NOT NULL
);
CREATE INDEX starter_oidc_flows_expiry ON starter_oidc_flows (expires_at);
CREATE TABLE starter_oidc_sessions (
 token_hash VARCHAR(64) PRIMARY KEY,
 provider_id VARCHAR(50) NOT NULL,
 binding_id VARCHAR(36) NOT NULL,
 binding_generation BIGINT NOT NULL,
 access_cipher TEXT NOT NULL,
 expires_at TIMESTAMP NOT NULL
);
CREATE INDEX starter_oidc_sessions_binding ON starter_oidc_sessions (binding_id);
CREATE INDEX starter_oidc_sessions_expiry ON starter_oidc_sessions (expires_at);
