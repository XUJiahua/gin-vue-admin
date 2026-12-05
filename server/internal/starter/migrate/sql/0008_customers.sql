CREATE TABLE starter_customers (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 name VARCHAR(200) NOT NULL,
 phone VARCHAR(64) NOT NULL,
 version BIGINT NOT NULL CHECK (version > 0),
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL,
 deleted_at TIMESTAMP
);
CREATE INDEX starter_customers_scope ON starter_customers (tenant_id, owner_id, id);
CREATE TABLE starter_customer_imports (
 legacy_id BIGINT PRIMARY KEY CHECK (legacy_id > 0),
 source_id VARCHAR(100) NOT NULL,
 entry_sha256 VARCHAR(64) NOT NULL,
 plan_sha256 VARCHAR(64) NOT NULL,
 customer_id VARCHAR(36) NOT NULL UNIQUE REFERENCES starter_customers(id),
 applied_at TIMESTAMP NOT NULL
);
