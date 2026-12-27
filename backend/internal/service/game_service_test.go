package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type stubGameRepo struct {
	savedEvents json.RawMessage
	champion    json.RawMessage
	rules       json.RawMessage
}

func (s *stubGameRepo) DailyLeaderboard(context.Context, *int64) (json.RawMessage, error) {
	return json.RawMessage(`{"day":"2026-12-27","entries":[],"you":null}`), nil
}
func (s *stubGameRepo) PreviousDayChampion(context.Context) (json.RawMessage, error) {
	if len(s.champion) > 0 {
		return s.champion, nil
	}
	return json.RawMessage(`{"day":"2026-12-26","validUntil":1999999999,"winner":null}`), nil
}
func (s *stubGameRepo) ListHistory(context.Context, string, *string, *string, *string, *string) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (s *stubGameRepo) HistoryDetail(context.Context, string, string) (json.RawMessage, error) {
	return json.RawMessage(`null`), nil
}
func (s *stubGameRepo) SaveScoredEvents(_ context.Context, events json.RawMessage) error {
	s.savedEvents = append([]byte(nil), events...)
	return nil
}
func (s *stubGameRepo) GamePointRules(context.Context) (json.RawMessage, error) {
	if len(s.rules) > 0 {
		return s.rules, nil
	}
	return json.RawMessage(`{"gomoku":1,"go":10,"xiangqi":10,"junqi":1,"ddz":1}`), nil
}
func (s *stubGameRepo) SaveGamePointRule(context.Context, string, int) (json.RawMessage, error) {
	return json.RawMessage(`{"ok":true}`), nil
}
func (s *stubGameRepo) PointUsers(context.Context, string, *int64) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (s *stubGameRepo) PointAdjustments(context.Context, int64) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (s *stubGameRepo) AdjustPoints(context.Context, int64, int64, string, int, string) (json.RawMessage, error) {
	return json.RawMessage(`{"balance":"42"}`), nil
}
func (s *stubGameRepo) PrizeCatalog(context.Context, *int64, bool) (json.RawMessage, error) {
	return json.RawMessage(`{"balance":0,"prizes":[]}`), nil
}
func (s *stubGameRepo) RewardOrders(context.Context, *int64, *int64) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (s *stubGameRepo) SavePrizeWithCodes(context.Context, GamePrizeSaveInput) (json.RawMessage, error) {
	return json.RawMessage(`{"ok":true,"imported":2}`), nil
}
func (s *stubGameRepo) RedeemPrize(context.Context, int64, string, int, int) (json.RawMessage, error) {
	return json.RawMessage(`{"id":1}`), nil
}
func (s *stubGameRepo) FulfillReward(context.Context, int64) (json.RawMessage, error) {
	return json.RawMessage(`{"ok":true}`), nil
}
func (s *stubGameRepo) ScoreReviews(context.Context) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (s *stubGameRepo) ReviewScore(context.Context, string, int64, bool) (json.RawMessage, error) {
	return json.RawMessage(`{"approved":true}`), nil
}
func (s *stubGameRepo) UpsertWalletProfile(context.Context, int64, string, int64) error {
	return nil
}

func TestNormalizeGameRequestUUID(t *testing.T) {
	uuid, ok := normalizeGameRequestUUID("0123456789abcdef0123456789ABCDEF")
	require.True(t, ok)
	require.Equal(t, "01234567-89ab-cdef-0123-456789abcdef", uuid)

	uuid2, ok := normalizeGameRequestUUID("01234567-89AB-CDEF-0123-456789ABCDEF")
	require.True(t, ok)
	require.Equal(t, "01234567-89ab-cdef-0123-456789abcdef", uuid2)

	_, ok = normalizeGameRequestUUID("not-a-uuid")
	require.False(t, ok)
}

func TestGameServiceValidation(t *testing.T) {
	repo := &stubGameRepo{}
	svc := NewGameService(repo, nil, nil)

	_, err := svc.SaveGamePointRule(context.Background(), GamePointRuleInput{Game: "chess", Points: 1})
	require.Error(t, err)

	_, err = svc.SaveGamePointRule(context.Background(), GamePointRuleInput{Game: "gomoku", Points: -1})
	require.Error(t, err)

	raw, err := svc.SaveGamePointRule(context.Background(), GamePointRuleInput{Game: "gomoku", Points: 5})
	require.NoError(t, err)
	require.JSONEq(t, `{"ok":true}`, string(raw))

	_, err = svc.SavePrizeWithCodes(context.Background(), GamePrizeSaveInput{
		Category: "实物",
		Cost:     10,
		Codes:    []string{"CODE-1"},
	})
	require.Error(t, err)

	raw, err = svc.SavePrizeWithCodes(context.Background(), GamePrizeSaveInput{
		Category: "兑换券",
		Cost:     10,
		Active:   true,
		Codes:    []string{"CODE-1", "CODE-2", "CODE-1"},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"ok":true,"imported":2}`, string(raw))
}

func TestGameEngineRunnerInternalCallbacks(t *testing.T) {
	repo := &stubGameRepo{}
	runner := &GameEngineRunner{
		repo:           repo,
		internalSecret: "test-secret-123",
	}

	req := httptest.NewRequest(http.MethodPost, "/internal/events", bytes.NewBufferString(`[{"seq":1}]`))
	rec := httptest.NewRecorder()
	runner.handleInternalEvents(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/internal/events", bytes.NewBufferString(`[{"seq":1}]`))
	req2.Header.Set(gameInternalSecretHeader, "test-secret-123")
	rec2 := httptest.NewRecorder()
	runner.handleInternalEvents(rec2, req2)
	require.Equal(t, http.StatusOK, rec2.Code)
	require.JSONEq(t, `[{"seq":1}]`, string(repo.savedEvents))

	req3 := httptest.NewRequest(http.MethodGet, "/internal/champion", nil)
	req3.Header.Set(gameInternalSecretHeader, "test-secret-123")
	rec3 := httptest.NewRecorder()
	runner.handleInternalChampion(rec3, req3)
	require.Equal(t, http.StatusOK, rec3.Code)
	require.Contains(t, rec3.Body.String(), `"validUntil"`)
}

func TestSanitizeGameHeaderAvatarURL(t *testing.T) {
	require.Equal(t, "", sanitizeGameHeaderAvatarURL("data:image/jpeg;base64,/9j/4AAQSkZJRg=="))
	require.Equal(t, "", sanitizeGameHeaderAvatarURL("DATA:image/png;base64,iVBORw0KGgo="))
	require.Equal(t, "", sanitizeGameHeaderAvatarURL("javascript:alert(1)"))
	require.Equal(t, "", sanitizeGameHeaderAvatarURL("https://cdn.example.com/"+string(bytes.Repeat([]byte("a"), 1100))))
	require.Equal(t, "https://cdn.example.com/avatar.png", sanitizeGameHeaderAvatarURL("  https://cdn.example.com/avatar.png  "))
	require.Equal(t, "/api/v1/avatars/1.png", sanitizeGameHeaderAvatarURL("/api/v1/avatars/1.png"))
}
