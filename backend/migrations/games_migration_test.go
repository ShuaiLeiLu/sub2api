package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGamesMigrationCreatesIsolatedSchemasAndTables(t *testing.T) {
	content, err := FS.ReadFile("255_games.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE SCHEMA IF NOT EXISTS wzq_private")
	require.Contains(t, sql, "CREATE SCHEMA IF NOT EXISTS wzq_api")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.daily_scores")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.ddz_daily_scores")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.game_history")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.game_events")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.game_point_rules")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.wallets")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.point_adjustments")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.prizes")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.redemptions")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.reward_codes")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS wzq_private.score_checks")
	require.Contains(t, sql, "CREATE OR REPLACE FUNCTION wzq_api.save_scored_events")
	require.NotContains(t, strings.ToUpper(sql), "NOTIFY PGRST")
	require.NotContains(t, strings.ToUpper(sql), "CREATE ROLE")
}
