package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type adminWeChatDailySummaryRepository struct {
	db *sql.DB
}

// NewAdminWeChatDailySummaryRepository creates a PostgreSQL-backed repository
// for computing real-time daily system usage and order totals for admin WeChat pushes.
func NewAdminWeChatDailySummaryRepository(db *sql.DB) service.AdminWeChatDailySummaryRepository {
	return &adminWeChatDailySummaryRepository{db: db}
}

func (r *adminWeChatDailySummaryRepository) GetDailySummaryStats(
	ctx context.Context,
	dayStart, dayEnd time.Time,
) (*service.AdminDailySummaryStats, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("database unavailable for daily summary")
	}

	stats := &service.AdminDailySummaryStats{
		Date:         dayStart.Format("2006-01-02"),
		OrderAmounts: make(map[string]float64),
	}

	usageQuery := `
		SELECT
			COUNT(*) AS requests,
			COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens), 0) AS total_tokens,
			COUNT(DISTINCT user_id) AS active_users,
			COALESCE(SUM(total_cost), 0) AS standard_cost,
			COALESCE(SUM(actual_cost), 0) AS actual_cost,
			COALESCE(SUM(COALESCE(account_stats_cost, total_cost) * COALESCE(account_rate_multiplier, 1)), 0) AS account_cost
		FROM usage_logs
		WHERE created_at >= $1 AND created_at < $2
	`
	if err := r.db.QueryRowContext(ctx, usageQuery, dayStart.UTC(), dayEnd.UTC()).Scan(
		&stats.Requests,
		&stats.TotalTokens,
		&stats.ActiveUsers,
		&stats.StandardCost,
		&stats.ActualCost,
		&stats.AccountCost,
	); err != nil {
		return nil, fmt.Errorf("query daily usage summary: %w", err)
	}
	stats.NetProfit = stats.ActualCost - stats.AccountCost

	orderQuery := `
		SELECT
			UPPER(COALESCE(NULLIF(BTRIM(provider_snapshot->>'currency'), ''), 'CNY')) AS currency,
			COUNT(*) AS order_count,
			COALESCE(SUM(pay_amount), 0) AS pay_amount,
			COALESCE(SUM(amount), 0) AS credited_amount
		FROM payment_orders
		WHERE status IN ($1, $2, $3)
		  AND COALESCE(paid_at, completed_at, created_at) >= $4
		  AND COALESCE(paid_at, completed_at, created_at) < $5
		GROUP BY 1
	`
	rows, err := r.db.QueryContext(
		ctx,
		orderQuery,
		service.OrderStatusCompleted,
		service.OrderStatusPaid,
		service.OrderStatusRecharging,
		dayStart.UTC(),
		dayEnd.UTC(),
	)
	if err != nil {
		return nil, fmt.Errorf("query daily order summary: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			currency string
			count    int64
			payAmt   float64
			credAmt  float64
		)
		if err := rows.Scan(&currency, &count, &payAmt, &credAmt); err != nil {
			return nil, fmt.Errorf("scan daily order summary: %w", err)
		}
		cur := strings.ToUpper(strings.TrimSpace(currency))
		if cur == "" {
			cur = "CNY"
		}
		stats.OrderCount += count
		stats.OrderAmounts[cur] = math.Round((stats.OrderAmounts[cur]+payAmt)*100) / 100
		stats.OrderCreditedUSD = math.Round((stats.OrderCreditedUSD+credAmt)*100) / 100
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily order summary: %w", err)
	}

	return stats, nil
}
