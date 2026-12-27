package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	gameMatchIDRe  = regexp.MustCompile(`^[a-f0-9]{32}$`)
	gameRoomRe     = regexp.MustCompile(`^[0-9]{4}$`)
	gameDayRe      = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	gameRequestRe  = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)
	gameUUIDRe     = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)
	validGameNames = map[string]bool{
		"gomoku":  true,
		"go":      true,
		"xiangqi": true,
		"junqi":   true,
		"ddz":     true,
	}
)

// GameService implements business logic for the integrated Games Hub.
type GameService struct {
	repo     GameRepository
	userRepo UserRepository
	runner   *GameEngineRunner
}

// NewGameService creates a new GameService.
func NewGameService(repo GameRepository, userRepo UserRepository, runner *GameEngineRunner) *GameService {
	return &GameService{
		repo:     repo,
		userRepo: userRepo,
		runner:   runner,
	}
}

// EngineURL returns the internal loopback URL of the real-time game engine.
func (s *GameService) EngineURL() *url.URL {
	if s.runner == nil {
		return nil
	}
	return s.runner.EngineURL()
}

// InternalSecret returns the shared secret for Go <-> Rust internal requests.
func (s *GameService) InternalSecret() string {
	if s.runner == nil {
		return ""
	}
	return s.runner.InternalSecret()
}

// InstanceID returns the current runtime instance ID.
func (s *GameService) InstanceID() string {
	if s.runner == nil {
		return ""
	}
	return s.runner.InstanceID()
}

// EngineStatus returns health status of the real-time game engine.
func (s *GameService) EngineStatus(ctx context.Context) GameEngineStatus {
	if s.runner == nil {
		return GameEngineStatus{}
	}
	endpoint := ""
	if u := s.runner.EngineURL(); u != nil {
		endpoint = u.String()
	}
	return GameEngineStatus{
		Running:    s.runner.IsHealthy(ctx),
		Managed:    s.runner.Managed(),
		InstanceID: s.runner.InstanceID(),
		Endpoint:   endpoint,
	}
}

// ResolveUserProfile loads a Sub2API user and maps it to a GameUserProfile,
// also updating the player's wallet display name asynchronously-safe.
func (s *GameService) ResolveUserProfile(ctx context.Context, userID int64) (*GameUserProfile, error) {
	if userID <= 0 || s.userRepo == nil {
		return nil, nil
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive() {
		return nil, nil
	}
	name := strings.TrimSpace(user.Username)
	if name == "" && user.Email != "" {
		if idx := strings.IndexByte(user.Email, '@'); idx > 0 {
			name = strings.TrimSpace(user.Email[:idx])
		}
	}
	if name == "" {
		name = fmt.Sprintf("棋友 %d", user.ID)
	}
	if utf8.RuneCountInString(name) > 64 {
		runes := []rune(name)
		name = string(runes[:64])
	}
	avatar := sanitizeGameHeaderAvatarURL(user.AvatarURL)
	profile := &GameUserProfile{
		ID:       user.ID,
		Username: name,
		Avatar:   avatar,
		Admin:    user.IsAdmin(),
	}
	_ = s.repo.UpsertWalletProfile(ctx, profile.ID, profile.Username, time.Now().UnixMilli())
	return profile, nil
}

const maxGameHeaderAvatarBytes = 1024

// sanitizeGameHeaderAvatarURL keeps X-Game-User-Profile well within HTTP header limits.
// Uploaded inline data: URLs can be tens of kilobytes and would trigger 431/connection reset
// when forwarded in the X-Game-User-Profile header to the internal Rust game engine.
func sanitizeGameHeaderAvatarURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > maxGameHeaderAvatarBytes {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "data:") {
		return ""
	}
	if strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "//") {
		return trimmed
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return trimmed
	}
	return ""
}

// DailyLeaderboard returns today's combined leaderboard and the viewer's own standing.
func (s *GameService) DailyLeaderboard(ctx context.Context, viewerID *int64) (json.RawMessage, error) {
	return s.repo.DailyLeaderboard(ctx, viewerID)
}

// ListHistory returns paginated match history with optional filters.
func (s *GameService) ListHistory(ctx context.Context, game, room, day, before string) (map[string]any, error) {
	var gamePtr, roomPtr, dayPtr, beforePtr *string
	if game != "" {
		if !validGameNames[game] {
			return nil, infraerrors.BadRequest("INVALID_GAME", "请选择有效的游戏类型。")
		}
		gamePtr = &game
	}
	if room != "" {
		if !gameRoomRe.MatchString(room) {
			return nil, infraerrors.BadRequest("INVALID_ROOM", "请输入四位数字房号。")
		}
		roomPtr = &room
	}
	if day != "" {
		if !gameDayRe.MatchString(day) {
			return nil, infraerrors.BadRequest("INVALID_DAY", "日期格式应为 YYYY-MM-DD。")
		}
		dayPtr = &day
	}
	if before != "" {
		if !gameMatchIDRe.MatchString(before) {
			return nil, infraerrors.BadRequest("INVALID_CURSOR", "分页参数无效。")
		}
		beforePtr = &before
	}

	raw, err := s.repo.ListHistory(ctx, s.InstanceID(), gamePtr, roomPtr, dayPtr, beforePtr)
	if err != nil {
		return nil, err
	}
	var matches []json.RawMessage
	if err := json.Unmarshal(raw, &matches); err != nil {
		return nil, err
	}
	more := len(matches) > 25
	if more {
		matches = matches[:25]
	}
	return map[string]any{
		"matches": matches,
		"more":    more,
	}, nil
}

// HistoryDetail returns full move/event replay detail for a single match.
func (s *GameService) HistoryDetail(ctx context.Context, id string) (json.RawMessage, error) {
	if !gameMatchIDRe.MatchString(id) {
		return nil, infraerrors.BadRequest("INVALID_MATCH_ID", "对局编号无效。")
	}
	raw, err := s.repo.HistoryDetail(ctx, id, s.InstanceID())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, infraerrors.NotFound("MATCH_NOT_FOUND", "找不到这场对局记录。")
		}
		return nil, err
	}
	if string(raw) == "null" {
		return nil, infraerrors.NotFound("MATCH_NOT_FOUND", "找不到这场对局记录。")
	}
	return raw, nil
}

// GamePointRules returns current win-point configuration per game.
func (s *GameService) GamePointRules(ctx context.Context) (json.RawMessage, error) {
	return s.repo.GamePointRules(ctx)
}

// SaveGamePointRule updates the win-point rule for a game.
func (s *GameService) SaveGamePointRule(ctx context.Context, input GamePointRuleInput) (json.RawMessage, error) {
	if !validGameNames[input.Game] || input.Points < 0 {
		return nil, infraerrors.BadRequest("INVALID_POINT_RULE", "请选择游戏并输入非负整数积分。")
	}
	return unwrapGameRPCResult(s.repo.SaveGamePointRule(ctx, input.Game, input.Points))
}

// PointUsers returns paginated player wallets matching an optional search query.
func (s *GameService) PointUsers(ctx context.Context, search string, after *int64) (map[string]any, error) {
	search = strings.TrimSpace(search)
	if utf8.RuneCountInString(search) > 64 || strings.ContainsRune(search, 0) {
		return nil, infraerrors.BadRequest("INVALID_SEARCH", "请输入有效的用户 ID 或昵称。")
	}
	raw, err := s.repo.PointUsers(ctx, search, after)
	if err != nil {
		return nil, err
	}
	var users []json.RawMessage
	if err := json.Unmarshal(raw, &users); err != nil {
		return nil, err
	}
	more := len(users) > 25
	if more {
		users = users[:25]
	}
	return map[string]any{
		"users": users,
		"more":  more,
	}, nil
}

// PointAdjustments returns recent manual point adjustments for a player.
func (s *GameService) PointAdjustments(ctx context.Context, userID int64) (json.RawMessage, error) {
	if userID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_USER_ID", "用户 ID 无效。")
	}
	return s.repo.PointAdjustments(ctx, userID)
}

// AdjustPoints applies an idempotent manual point adjustment to a player's wallet.
func (s *GameService) AdjustPoints(ctx context.Context, userID, adminID int64, input GamePointAdjustInput) (json.RawMessage, error) {
	reason := strings.TrimSpace(input.Reason)
	reqUUID, ok := normalizeGameRequestUUID(input.Request)
	if userID <= 0 || adminID <= 0 || input.Delta == 0 || !ok ||
		reason == "" || utf8.RuneCountInString(reason) > 200 || strings.ContainsRune(reason, 0) {
		return nil, infraerrors.BadRequest("INVALID_ADJUSTMENT", "请输入有效的积分调整和原因。")
	}
	return unwrapGameRPCResult(s.repo.AdjustPoints(ctx, userID, adminID, reqUUID, input.Delta, reason))
}

// PrizeCatalog returns active prizes (or all prizes for admin) and the user's available balance.
func (s *GameService) PrizeCatalog(ctx context.Context, userID *int64, isAdmin bool) (json.RawMessage, error) {
	return s.repo.PrizeCatalog(ctx, userID, isAdmin)
}

// RewardOrders returns paginated redemption orders (scoped to userID if non-nil, or all orders for admin).
func (s *GameService) RewardOrders(ctx context.Context, userID *int64, before *int64) (map[string]any, error) {
	raw, err := s.repo.RewardOrders(ctx, userID, before)
	if err != nil {
		return nil, err
	}
	var orders []json.RawMessage
	if err := json.Unmarshal(raw, &orders); err != nil {
		return nil, err
	}
	more := len(orders) > 25
	if more {
		orders = orders[:25]
	}
	return map[string]any{
		"orders": orders,
		"more":   more,
	}, nil
}

// SavePrizeWithCodes creates or updates a prize and optionally appends voucher codes to the manual pool.
func (s *GameService) SavePrizeWithCodes(ctx context.Context, input GamePrizeSaveInput) (json.RawMessage, error) {
	category := strings.TrimSpace(input.Category)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = category
	}
	desc := strings.TrimSpace(input.Description)
	if category == "" || utf8.RuneCountInString(category) > 40 ||
		name == "" || utf8.RuneCountInString(name) > 80 ||
		utf8.RuneCountInString(desc) > 500 ||
		input.Cost <= 0 ||
		(input.Stock != nil && *input.Stock < 0) ||
		(input.ID != nil && input.Version == nil) {
		return nil, infraerrors.BadRequest("INVALID_PRIZE", "请填写完整的奖品类型、名称和有效积分。")
	}

	codes := make([]string, 0, len(input.Codes))
	seen := make(map[string]struct{}, len(input.Codes))
	for _, rawCode := range input.Codes {
		c := strings.TrimSpace(rawCode)
		if c == "" {
			continue
		}
		if len(c) > 128 || strings.ContainsAny(c, " \t\r\n") {
			return nil, infraerrors.BadRequest("INVALID_CODES", "每次最多录入 200 个兑换码。每行一个，每个最多 128 字符。")
		}
		if _, dup := seen[c]; !dup {
			seen[c] = struct{}{}
			codes = append(codes, c)
		}
	}
	if len(codes) > 200 {
		return nil, infraerrors.BadRequest("INVALID_CODES", "每次最多录入 200 个兑换码。每行一个，每个最多 128 字符。")
	}
	if len(codes) > 0 && category != "兑换券" {
		return nil, infraerrors.BadRequest("INVALID_CODES", "只有兑换券类型可以录入兑换码。")
	}

	input.Name = name
	input.Category = category
	input.Description = desc
	input.Codes = codes
	return unwrapGameRPCResult(s.repo.SavePrizeWithCodes(ctx, input))
}

// RedeemPrize atomically deducts points and creates a redemption order (allocating a voucher code if applicable).
func (s *GameService) RedeemPrize(ctx context.Context, userID int64, input GameRedeemInput) (json.RawMessage, error) {
	reqUUID, ok := normalizeGameRequestUUID(input.Request)
	if userID <= 0 || !ok || input.Prize <= 0 || input.Cost <= 0 {
		return nil, infraerrors.BadRequest("INVALID_REDEEM", "兑换参数无效，请刷新页面后重试。")
	}
	return unwrapGameRPCResult(s.repo.RedeemPrize(ctx, userID, reqUUID, input.Prize, input.Cost))
}

// FulfillReward marks a non-voucher redemption order as fulfilled.
func (s *GameService) FulfillReward(ctx context.Context, id int64) (json.RawMessage, error) {
	if id <= 0 {
		return nil, infraerrors.BadRequest("INVALID_ORDER_ID", "订单编号无效。")
	}
	return unwrapGameRPCResult(s.repo.FulfillReward(ctx, id))
}

// ScoreReviews returns pending and recent anti-cheat score reviews.
func (s *GameService) ScoreReviews(ctx context.Context) (json.RawMessage, error) {
	return s.repo.ScoreReviews(ctx)
}

// ReviewScore approves or rejects a flagged match settlement.
func (s *GameService) ReviewScore(ctx context.Context, adminID int64, input GameScoreReviewInput) (json.RawMessage, error) {
	if adminID <= 0 || !gameMatchIDRe.MatchString(input.ID) {
		return nil, infraerrors.BadRequest("INVALID_REVIEW", "复核参数无效。")
	}
	return unwrapGameRPCResult(s.repo.ReviewScore(ctx, input.ID, adminID, input.Approve))
}

func normalizeGameRequestUUID(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if gameUUIDRe.MatchString(trimmed) {
		return strings.ToLower(trimmed), true
	}
	if gameRequestRe.MatchString(trimmed) {
		s := strings.ToLower(trimmed)
		return fmt.Sprintf("%s-%s-%s-%s-%s", s[0:8], s[8:12], s[12:16], s[16:20], s[20:32]), true
	}
	return "", false
}

func unwrapGameRPCResult(raw json.RawMessage, err error) (json.RawMessage, error) {
	if err != nil {
		return nil, err
	}
	var probe struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &probe) == nil && probe.Error != "" {
		return nil, infraerrors.Conflict("GAME_ACTION_CONFLICT", probe.Error)
	}
	return raw, nil
}
