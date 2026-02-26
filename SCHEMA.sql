-- Outbox table for reliable event publishing (Task 2: Domain Events and Outbox)
-- Can be used as reference; Product Catalog uses similar schema in migrations/001_initial_schema.sql

CREATE TABLE outbox_events (
    event_id STRING(36) NOT NULL,
    aggregate_type STRING(50) NOT NULL,
    aggregate_id STRING(36) NOT NULL,
    event_type STRING(100) NOT NULL,
    payload STRING(MAX) NOT NULL,
    status STRING(20) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    processed_at TIMESTAMP,
) PRIMARY KEY (event_id);

CREATE INDEX idx_outbox_status_created ON outbox_events(status, created_at);
CREATE INDEX idx_outbox_aggregate ON outbox_events(aggregate_id, created_at);
