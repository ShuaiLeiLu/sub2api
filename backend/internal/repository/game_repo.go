package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type gameRepository struct {
	db *sql.DB
}

// NewGameRepository creates a PostgreSQL-backed GameRepository.
func NewGameRepository(db *sql.DB) service.GameRepository {
	return &gameRepository{db: db}
}

func (r *gameRepository) queryJSON(ctx context.Context, query string, args ...any) (json.RawMessage, error) {
	if r.db == nil {
		return nil, errors.New("game database unavailable")
	}
	var raw []byte
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return json.RawMessage("null"), nil
	}
	return json.RawMessage(raw), nil
}

func (r *gameRepository) DailyLeaderboard(ctx context.Context, viewerID *int64) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.daily_leaderboard($1)`, viewerID)
}

func (r *gameRepository) PreviousDayChampion(ctx context.Context) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.previous_day_champion()`)
}

func (r *gameRepository) ListHistory(ctx context.Context, instance string, game, room, day, before *string) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.list_game_history($1, $2, $3, $4, $5)`, instance, game, room, day, before)
}

func (r *gameRepository) HistoryDetail(ctx context.Context, id, instance string) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.game_history_detail($1, $2)`, id, instance)
}

func (r *gameRepository) SaveScoredEvents(ctx context.Context, events json.RawMessage) error {
	if r.db == nil {
		return errors.New("game database unavailable")
	}
	_, err := r.db.ExecContext(ctx, `SELECT wzq_api.save_scored_events($1::jsonb)`, string(events))
	return err
}

func (r *gameRepository) GamePointRules(ctx context.Context) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.game_point_rules()`)
}

func (r *gameRepository) SaveGamePointRule(ctx context.Context, game string, points int) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.save_game_point_rule($1, $2)`, game, points)
}

func (r *gameRepository) PointUsers(ctx context.Context, search string, after *int64) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.point_users($1, $2)`, search, after)
}

func (r *gameRepository) PointAdjustments(ctx context.Context, userID int64) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.point_adjustments($1)`, userID)
}

func (r *gameRepository) AdjustPoints(ctx context.Context, userID, adminID int64, requestID string, delta int, reason string) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.adjust_points($1, $2, $3::uuid, $4, $5)`, userID, adminID, requestID, delta, reason)
}

func (r *gameRepository) PrizeCatalog(ctx context.Context, userID *int64, isAdmin bool) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.prize_catalog($1, $2)`, userID, isAdmin)
}

func (r *gameRepository) RewardOrders(ctx context.Context, userID *int64, before *int64) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.reward_orders($1, $2)`, userID, before)
}

func (r *gameRepository) SavePrizeWithCodes(ctx context.Context, input service.GamePrizeSaveInput) (json.RawMessage, error) {
	var codesParam any
	if len(input.Codes) > 0 {
		codesParam = pq.Array(input.Codes)
	}
	return r.queryJSON(ctx,
		`SELECT wzq_api.save_prize_with_codes($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		input.ID, input.Version, input.Name, input.Category, input.Description,
		input.Cost, input.Stock, input.Active, codesParam,
	)
}

func (r *gameRepository) RedeemPrize(ctx context.Context, userID int64, requestID string, prizeID int, cost int) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.redeem_prize($1, $2::uuid, $3, $4)`, userID, requestID, prizeID, cost)
}

func (r *gameRepository) FulfillReward(ctx context.Context, id int64) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.fulfill_reward($1)`, id)
}

func (r *gameRepository) ScoreReviews(ctx context.Context) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.score_reviews()`)
}

func (r *gameRepository) ReviewScore(ctx context.Context, matchID string, adminID int64, approve bool) (json.RawMessage, error) {
	return r.queryJSON(ctx, `SELECT wzq_api.review_score($1, $2, $3)`, matchID, adminID, approve)
}

func (r *gameRepository) UpsertWalletProfile(ctx context.Context, userID int64, name string, atMS int64) error {
	if r.db == nil || userID <= 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO wzq_private.wallets AS w (user_id, balance, name, profile_at)
		VALUES ($1, 0, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET name = EXCLUDED.name, profile_at = EXCLUDED.profile_at
		WHERE w.profile_at IS NULL OR w.profile_at < EXCLUDED.profile_at
	`, userID, name, atMS)
	return err
}
