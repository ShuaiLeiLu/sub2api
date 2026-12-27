-- 257_channel_monitor_group_sync_and_iq_reasoning.sql
-- Adds group auto-sync binding + per-field admin override protection on channel_monitors,
-- and reasoning / full_reply persistence on group_monitor_checks for 24h IQ trajectory detail modals.

ALTER TABLE channel_monitors
    ADD COLUMN IF NOT EXISTS group_id BIGINT REFERENCES groups(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS auto_synced BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS locked_fields JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_channel_monitors_group_id
    ON channel_monitors (group_id)
    WHERE group_id IS NOT NULL;

ALTER TABLE group_monitor_checks
    ADD COLUMN IF NOT EXISTS reasoning TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS full_reply TEXT NOT NULL DEFAULT '';
