ALTER TABLE starter_audit_events ADD COLUMN request_id VARCHAR(36) NOT NULL DEFAULT '';
ALTER TABLE starter_audit_events ADD COLUMN trace_id VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE starter_audit_events ADD COLUMN span_id VARCHAR(16) NOT NULL DEFAULT '';
