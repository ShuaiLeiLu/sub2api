package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	// Common safety guard: only non-deleted regular users without RESTRICT admin references.
	userAutoCleanupBaseGuardSQL = `
		u.deleted_at IS NULL
		AND u.role <> 'admin'
		AND NOT EXISTS (
			SELECT 1 FROM usage_cleanup_tasks uct WHERE uct.created_by = u.id
		)
		AND NOT EXISTS (
			SELECT 1 FROM scoped_admin_api_keys sak WHERE sak.created_by = u.id
		)
	`

	// Rule 1: registered >= 7 days ago, no usage records, no recharge records, no frozen balance.
	// Uses $2 = unactivatedCutoff.
	userAutoCleanupUnactivatedPredicateSQL = `
		(
			u.created_at <= $2
			AND COALESCE(u.total_recharged, 0) <= 0
			AND COALESCE(u.frozen_balance, 0) <= 0
			AND NOT EXISTS (
				SELECT 1 FROM usage_logs ul WHERE ul.user_id = u.id
			)
			AND NOT EXISTS (
				SELECT 1 FROM redeem_codes rc
				WHERE rc.used_by = u.id
				  AND rc.status = 'used'
				  AND (
					  (rc.type IN ('balance', 'admin_balance', 'affiliate_balance') AND rc.value > 0)
					  OR rc.type = 'subscription'
				  )
			)
			AND NOT EXISTS (
				SELECT 1 FROM payment_orders po
				WHERE po.user_id = u.id
				  AND (
					  po.paid_at IS NOT NULL
					  OR po.status IN (
						  'PAID', 'RECHARGING', 'COMPLETED',
						  'REFUND_REQUESTED', 'REFUNDING', 'REFUND_PENDING',
						  'PARTIALLY_REFUNDED', 'REFUNDED', 'REFUND_FAILED'
					  )
				  )
			)
		)
	`

	// Rule 2: has usage records whose latest entry is > 30 days ago, balance <= 0,
	// no frozen balance, and no active non-expired subscription.
	// Uses $1 = now, $3 = inactiveCutoff.
	userAutoCleanupInactiveZeroBalancePredicateSQL = `
		(
			u.balance <= 0
			AND COALESCE(u.frozen_balance, 0) <= 0
			AND EXISTS (
				SELECT 1 FROM usage_logs ul WHERE ul.user_id = u.id
			)
			AND NOT EXISTS (
				SELECT 1 FROM usage_logs ul
				WHERE ul.user_id = u.id
				  AND ul.created_at > $3
			)
			AND NOT EXISTS (
				SELECT 1 FROM user_subscriptions us
				WHERE us.user_id = u.id
				  AND us.status = 'active'
				  AND us.expires_at > $1
			)
		)
	`
)

var (
	listUserAutoCleanupCandidatesSQL = fmt.Sprintf(`
		SELECT
			u.id,
			u.email,
			CASE
				WHEN %s THEN '%s'
				ELSE '%s'
			END AS reason
		FROM users u
		WHERE u.id > $4
		  AND %s
		  AND (%s OR %s)
		ORDER BY u.id ASC
		LIMIT $5
	`,
		userAutoCleanupUnactivatedPredicateSQL,
		service.UserAutoCleanupReasonUnactivated,
		service.UserAutoCleanupReasonInactiveZeroBalance,
		userAutoCleanupBaseGuardSQL,
		userAutoCleanupUnactivatedPredicateSQL,
		userAutoCleanupInactiveZeroBalancePredicateSQL,
	)

	lockEligibleUserForHardDeleteSQL = fmt.Sprintf(`
		SELECT u.id
		FROM users u
		WHERE u.id = $4
		  AND %s
		  AND (%s OR %s)
		FOR UPDATE
	`,
		userAutoCleanupBaseGuardSQL,
		userAutoCleanupUnactivatedPredicateSQL,
		userAutoCleanupInactiveZeroBalancePredicateSQL,
	)
)

type userAutoCleanupRepository struct {
	db *sql.DB
}

// NewUserAutoCleanupRepository creates a repository for automatic physical user cleanup.
func NewUserAutoCleanupRepository(db *sql.DB) service.UserAutoCleanupRepository {
	return &userAutoCleanupRepository{db: db}
}

func (r *userAutoCleanupRepository) ListCleanupCandidates(
	ctx context.Context,
	now time.Time,
	unactivatedCutoff time.Time,
	inactiveCutoff time.Time,
	afterUserID int64,
	limit int,
) ([]service.UserAutoCleanupCandidate, error) {
	if r == nil || r.db == nil || limit <= 0 {
		return nil, nil
	}

	rows, err := r.db.QueryContext(ctx, listUserAutoCleanupCandidatesSQL, now.UTC(), unactivatedCutoff.UTC(), inactiveCutoff.UTC(), afterUserID, limit)
	if err != nil {
		return nil, fmt.Errorf("list user auto cleanup candidates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	candidates := make([]service.UserAutoCleanupCandidate, 0, limit)
	for rows.Next() {
		var item service.UserAutoCleanupCandidate
		if scanErr := rows.Scan(&item.UserID, &item.Email, &item.Reason); scanErr != nil {
			return nil, fmt.Errorf("scan user auto cleanup candidate: %w", scanErr)
		}
		candidates = append(candidates, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user auto cleanup candidates: %w", err)
	}
	return candidates, nil
}

func (r *userAutoCleanupRepository) HardDeleteIfEligible(
	ctx context.Context,
	userID int64,
	now time.Time,
	unactivatedCutoff time.Time,
	inactiveCutoff time.Time,
) (bool, []string, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return false, nil, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, nil, fmt.Errorf("begin hard delete user tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var lockedID int64
	if err := tx.QueryRowContext(ctx, lockEligibleUserForHardDeleteSQL, now.UTC(), unactivatedCutoff.UTC(), inactiveCutoff.UTC(), userID).Scan(&lockedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil, nil
		}
		return false, nil, fmt.Errorf("lock eligible user %d: %w", userID, err)
	}

	keyRows, err := tx.QueryContext(ctx, `SELECT key FROM api_keys WHERE user_id = $1 AND key <> ''`, userID)
	if err != nil {
		return false, nil, fmt.Errorf("list api keys for hard delete user %d: %w", userID, err)
	}
	apiKeys := make([]string, 0)
	for keyRows.Next() {
		var key string
		if scanErr := keyRows.Scan(&key); scanErr != nil {
			_ = keyRows.Close()
			return false, nil, fmt.Errorf("scan api key for hard delete user %d: %w", userID, scanErr)
		}
		apiKeys = append(apiKeys, key)
	}
	if err := keyRows.Err(); err != nil {
		_ = keyRows.Close()
		return false, nil, fmt.Errorf("iterate api keys for hard delete user %d: %w", userID, err)
	}
	if err := keyRows.Close(); err != nil {
		return false, nil, fmt.Errorf("close api keys rows for hard delete user %d: %w", userID, err)
	}

	// Explicitly delete usage_logs first so manually partitioned tables without FK cascade
	// are also cleaned in the same transaction.
	if _, err := tx.ExecContext(ctx, `DELETE FROM usage_logs WHERE user_id = $1`, userID); err != nil {
		return false, nil, fmt.Errorf("delete usage logs for user %d: %w", userID, err)
	}

	// Physical delete (not soft delete): DB foreign keys cascade user-owned rows
	// (api_keys, auth_identities, user_subscriptions, user_allowed_groups, etc.)
	// and null out historical references where configured.
	res, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return false, nil, fmt.Errorf("hard delete user %d: %w", userID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, nil, fmt.Errorf("hard delete user %d rows affected: %w", userID, err)
	}
	if affected == 0 {
		return false, nil, nil
	}

	if err := tx.Commit(); err != nil {
		return false, nil, fmt.Errorf("commit hard delete user %d: %w", userID, err)
	}
	return true, apiKeys, nil
}
