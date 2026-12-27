-- 254_group_monitor.sql
-- Built-in Group Monitor (degradation checks, Model Plaza sync, and WeChat Selkies push).

CREATE TABLE IF NOT EXISTS group_monitor_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS group_monitor_batches (
    id BIGSERIAL PRIMARY KEY,
    started_at BIGINT NOT NULL,
    scheduled BOOLEAN NOT NULL,
    expected INTEGER NOT NULL CHECK (expected > 0),
    requested BOOLEAN NOT NULL DEFAULT FALSE,
    finished_at BIGINT,
    delivery TEXT
);

CREATE INDEX IF NOT EXISTS idx_group_monitor_batches_trigger
    ON group_monitor_batches (scheduled, id DESC);

CREATE TABLE IF NOT EXISTS group_monitor_checks (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL,
    group_name TEXT NOT NULL,
    checked_at BIGINT NOT NULL,
    model TEXT NOT NULL,
    api TEXT NOT NULL,
    effort TEXT,
    scheduled BOOLEAN NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('ok', 'degraded', 'error')),
    answer TEXT NOT NULL,
    ms BIGINT NOT NULL,
    push TEXT NOT NULL,
    batch_id BIGINT REFERENCES group_monitor_batches(id)
);

CREATE INDEX IF NOT EXISTS idx_group_monitor_checks_time
    ON group_monitor_checks (checked_at, group_id, status);

CREATE INDEX IF NOT EXISTS idx_group_monitor_checks_group
    ON group_monitor_checks (group_id, checked_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_group_monitor_checks_batch
    ON group_monitor_checks (batch_id);
