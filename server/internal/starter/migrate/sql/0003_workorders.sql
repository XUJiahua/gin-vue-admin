CREATE TABLE starter_workorders (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 "title" VARCHAR(160) NOT NULL,
 "status" VARCHAR(32) NOT NULL CHECK ("status" IN ('open','in_progress','closed')),
 "priority" BIGINT NOT NULL CHECK ("priority" BETWEEN 1 AND 5),
 "urgent" BOOLEAN NOT NULL,
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at TIMESTAMP NOT NULL,
 updated_at TIMESTAMP NOT NULL
);
CREATE INDEX starter_workorders_tenant_owner ON starter_workorders (tenant_id, owner_id, id);
