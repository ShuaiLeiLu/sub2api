package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupMonitorMigrationCreatesIsolatedTables(t *testing.T) {
	content, err := FS.ReadFile("254_group_monitor.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS group_monitor_settings")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS group_monitor_batches")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS group_monitor_checks")
	require.Contains(t, sql, "REFERENCES group_monitor_batches(id)")
	require.Contains(t, sql, "idx_group_monitor_batches_trigger")
	require.Contains(t, sql, "idx_group_monitor_checks_time")
	require.Contains(t, sql, "idx_group_monitor_checks_group")
	require.Contains(t, sql, "idx_group_monitor_checks_batch")
	require.NotContains(t, strings.ToUpper(sql), "ALTER TABLE ACCOUNTS")
	require.NotContains(t, strings.ToUpper(sql), "ALTER TABLE GROUPS")
}
