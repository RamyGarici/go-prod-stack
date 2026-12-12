-- +goose Up
CREATE TABLE monitors(
    id BIGSERIAL  PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    url VARCHAR(100) NOT NULL,
    freq INTEGER NOT NULL DEFAULT 60,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW());

CREATE TABLE incidents(
    id BIGSERIAL PRIMARY KEY,
    monitor_id BIGINT NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    cause VARCHAR(500) NOT NULL
);
CREATE INDEX idx_incidents_open ON incidents(monitor_id) WHERE resolved_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS incidents;
DROP TABLE IF EXISTS monitors;