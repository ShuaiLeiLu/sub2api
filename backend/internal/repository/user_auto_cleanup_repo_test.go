//go:build unit

package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserAutoCleanupRepository_ListCleanupCandidates(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := NewUserAutoCleanupRepository(db)

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	unactivatedCutoff := now.AddDate(0, 0, -7)
	inactiveCutoff := now.AddDate(0, 0, -30)

	// Verify the SQL enforces every required rule and protection.
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "u.deleted_at IS NULL")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "u.role <> 'admin'")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "u.created_at <= $2")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "COALESCE(u.total_recharged, 0) <= 0")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "NOT EXISTS (\n\t\t\t\tSELECT 1 FROM usage_logs ul WHERE ul.user_id = u.id")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "FROM redeem_codes rc")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "FROM payment_orders po")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "u.balance <= 0")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "ul.created_at > $3")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "FROM user_subscriptions us")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "FROM usage_cleanup_tasks uct")
	require.Contains(t, listUserAutoCleanupCandidatesSQL, "FROM scoped_admin_api_keys sak")

	mock.ExpectQuery(`(?s)SELECT\s+u\.id,\s+u\.email,.*FROM users u.*WHERE u\.id > \$4.*ORDER BY u\.id ASC\s+LIMIT \$5`).
		WithArgs(now, unactivatedCutoff, inactiveCutoff, int64(5), 50).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "reason"}).
			AddRow(int64(11), "unused@example.com", service.UserAutoCleanupReasonUnactivated).
			AddRow(int64(22), "inactive@example.com", service.UserAutoCleanupReasonInactiveZeroBalance))

	got, err := repo.ListCleanupCandidates(context.Background(), now, unactivatedCutoff, inactiveCutoff, 5, 50)
	require.NoError(t, err)
	require.Equal(t, []service.UserAutoCleanupCandidate{
		{UserID: 11, Email: "unused@example.com", Reason: service.UserAutoCleanupReasonUnactivated},
		{UserID: 22, Email: "inactive@example.com", Reason: service.UserAutoCleanupReasonInactiveZeroBalance},
	}, got)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserAutoCleanupRepository_HardDeleteIfEligible_PhysicalDelete(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := NewUserAutoCleanupRepository(db)

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	unactivatedCutoff := now.AddDate(0, 0, -7)
	inactiveCutoff := now.AddDate(0, 0, -30)

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT u\.id\s+FROM users u\s+WHERE u\.id = \$4.*FOR UPDATE`).
		WithArgs(now, unactivatedCutoff, inactiveCutoff, int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))
	mock.ExpectQuery(`SELECT key FROM api_keys WHERE user_id = \$1 AND key <> ''`).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("sk-key-1").AddRow("sk-key-2"))
	mock.ExpectExec(`DELETE FROM usage_logs WHERE user_id = \$1`).
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`DELETE FROM users WHERE id = \$1`).
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	deleted, keys, err := repo.HardDeleteIfEligible(context.Background(), 42, now, unactivatedCutoff, inactiveCutoff)
	require.NoError(t, err)
	require.True(t, deleted)
	require.Equal(t, []string{"sk-key-1", "sk-key-2"}, keys)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserAutoCleanupRepository_HardDeleteIfEligible_SkipsWhenNoLongerEligible(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := NewUserAutoCleanupRepository(db)

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	unactivatedCutoff := now.AddDate(0, 0, -7)
	inactiveCutoff := now.AddDate(0, 0, -30)

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT u\.id\s+FROM users u\s+WHERE u\.id = \$4.*FOR UPDATE`).
		WithArgs(now, unactivatedCutoff, inactiveCutoff, int64(42)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	deleted, keys, err := repo.HardDeleteIfEligible(context.Background(), 42, now, unactivatedCutoff, inactiveCutoff)
	require.NoError(t, err)
	require.False(t, deleted)
	require.Nil(t, keys)
	require.NoError(t, mock.ExpectationsWereMet())
}
