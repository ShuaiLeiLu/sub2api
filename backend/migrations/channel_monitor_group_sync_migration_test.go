package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChannelMonitorGroupSyncAndIQReasoningMigration(t *testing.T) {
	content, err := FS.ReadFile("257_channel_monitor_group_sync_and_iq_reasoning.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "ALTER TABLE channel_monitors")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS group_id BIGINT REFERENCES groups(id) ON DELETE SET NULL")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_synced BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS locked_fields JSONB NOT NULL DEFAULT '[]'::jsonb")
	require.Contains(t, sql, "idx_channel_monitors_group_id")
	require.Contains(t, sql, "ALTER TABLE group_monitor_checks")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS reasoning TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS full_reply TEXT NOT NULL DEFAULT ''")
}
