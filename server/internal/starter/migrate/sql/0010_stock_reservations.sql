CREATE TABLE starter_stocklots (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 sku VARCHAR(200) NOT NULL,
 available BIGINT NOT NULL CHECK (available >= 0),
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE INDEX starter_stocklots_tenant_owner ON starter_stocklots (tenant_id, owner_id, id);
CREATE TABLE starter_reservations (
 id VARCHAR(36) PRIMARY KEY,
 tenant_id VARCHAR(100) NOT NULL,
 owner_id VARCHAR(200) NOT NULL,
 lot_id VARCHAR(36) NOT NULL REFERENCES starter_stocklots(id),
 quantity BIGINT NOT NULL CHECK (quantity BETWEEN 1 AND 1000),
 status VARCHAR(10) NOT NULL CHECK (status IN ('held','released','fulfilled')),
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE INDEX starter_reservations_tenant_owner ON starter_reservations (tenant_id, owner_id, id);
CREATE INDEX starter_reservations_lot ON starter_reservations (lot_id);
