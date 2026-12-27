package service

import (
	"context"
	"encoding/json"
)

// GameRepository provides PostgreSQL persistence for the built-in Games Hub
// (leaderboards, match history, point rules, wallets, prizes, voucher codes, and anti-cheat reviews).
type GameRepository interface {
	DailyLeaderboard(ctx context.Context, viewerID *int64) (json.RawMessage, error)
	PreviousDayChampion(ctx context.Context) (json.RawMessage, error)
	ListHistory(ctx context.Context, instance string, game, room, day, before *string) (json.RawMessage, error)
	HistoryDetail(ctx context.Context, id, instance string) (json.RawMessage, error)
	SaveScoredEvents(ctx context.Context, events json.RawMessage) error
	GamePointRules(ctx context.Context) (json.RawMessage, error)
	SaveGamePointRule(ctx context.Context, game string, points int) (json.RawMessage, error)
	PointUsers(ctx context.Context, search string, after *int64) (json.RawMessage, error)
	PointAdjustments(ctx context.Context, userID int64) (json.RawMessage, error)
	AdjustPoints(ctx context.Context, userID, adminID int64, requestID string, delta int, reason string) (json.RawMessage, error)
	PrizeCatalog(ctx context.Context, userID *int64, isAdmin bool) (json.RawMessage, error)
	RewardOrders(ctx context.Context, userID *int64, before *int64) (json.RawMessage, error)
	SavePrizeWithCodes(ctx context.Context, input GamePrizeSaveInput) (json.RawMessage, error)
	RedeemPrize(ctx context.Context, userID int64, requestID string, prizeID int, cost int) (json.RawMessage, error)
	FulfillReward(ctx context.Context, id int64) (json.RawMessage, error)
	ScoreReviews(ctx context.Context) (json.RawMessage, error)
	ReviewScore(ctx context.Context, matchID string, adminID int64, approve bool) (json.RawMessage, error)
	UpsertWalletProfile(ctx context.Context, userID int64, name string, atMS int64) error
}

// GameUserProfile represents the authenticated Sub2API identity passed to the internal game engine.
type GameUserProfile struct {
	ID       int64
	Username string
	Avatar   string
	Admin    bool
}

// GamePrizeSaveInput holds validated fields for creating or updating a prize and optional voucher codes.
type GamePrizeSaveInput struct {
	ID          *int     `json:"id"`
	Version     *int64   `json:"version"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Cost        int      `json:"cost"`
	Stock       *int     `json:"stock"`
	Active      bool     `json:"active"`
	Codes       []string `json:"codes"`
}

// GameRedeemInput represents a player's idempotent prize redemption request.
type GameRedeemInput struct {
	Request string `json:"request"`
	Prize   int    `json:"prize"`
	Cost    int    `json:"cost"`
}

// GamePointRuleInput represents an admin's point rule update.
type GamePointRuleInput struct {
	Game   string `json:"game"`
	Points int    `json:"points"`
}

// GamePointAdjustInput represents an admin's manual wallet adjustment request.
type GamePointAdjustInput struct {
	Request string `json:"request"`
	Delta   int    `json:"delta"`
	Reason  string `json:"reason"`
}

// GameScoreReviewInput represents an admin's anti-cheat approval/rejection decision.
type GameScoreReviewInput struct {
	ID      string `json:"id"`
	Approve bool   `json:"approve"`
}

// GameFulfillInput represents an admin's manual order fulfillment request.
type GameFulfillInput struct {
	ID int64 `json:"id"`
}

// GameEngineStatus reports live health information of the internal Rust game engine.
type GameEngineStatus struct {
	Running    bool   `json:"running"`
	Managed    bool   `json:"managed"`
	InstanceID string `json:"instance_id"`
	Endpoint   string `json:"endpoint"`
}
