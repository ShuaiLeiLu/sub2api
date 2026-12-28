//go:build unit

package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type userAutoCleanupSettingRepoStub struct {
	mu     sync.RWMutex
	values map[string]string
}

func (s *userAutoCleanupSettingRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: v}, nil
}

func (s *userAutoCleanupSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (s *userAutoCleanupSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		s.values = make(map[string]string)
	}
	s.values[key] = value
	return nil
}

func (s *userAutoCleanupSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (s *userAutoCleanupSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		s.values = make(map[string]string)
	}
	for k, v := range settings {
		s.values[k] = v
	}
	return nil
}

func (s *userAutoCleanupSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out, nil
}

func (s *userAutoCleanupSettingRepoStub) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, key)
	return nil
}

type userAutoCleanupRepoStub struct {
	mu           sync.Mutex
	listFn       func(ctx context.Context, now, unactivatedCutoff, inactiveCutoff time.Time, afterUserID int64, limit int) ([]UserAutoCleanupCandidate, error)
	hardDeleteFn func(ctx context.Context, userID int64, now, unactivatedCutoff, inactiveCutoff time.Time) (bool, []string, error)
	listCalls    int
	deleteCalls  []int64
}

func (r *userAutoCleanupRepoStub) ListCleanupCandidates(
	ctx context.Context,
	now, unactivatedCutoff, inactiveCutoff time.Time,
	afterUserID int64,
	limit int,
) ([]UserAutoCleanupCandidate, error) {
	r.mu.Lock()
	r.listCalls++
	fn := r.listFn
	r.mu.Unlock()
	if fn != nil {
		return fn(ctx, now, unactivatedCutoff, inactiveCutoff, afterUserID, limit)
	}
	return nil, nil
}

func (r *userAutoCleanupRepoStub) HardDeleteIfEligible(
	ctx context.Context,
	userID int64,
	now, unactivatedCutoff, inactiveCutoff time.Time,
) (bool, []string, error) {
	r.mu.Lock()
	r.deleteCalls = append(r.deleteCalls, userID)
	fn := r.hardDeleteFn
	r.mu.Unlock()
	if fn != nil {
		return fn(ctx, userID, now, unactivatedCutoff, inactiveCutoff)
	}
	return true, nil, nil
}

type cleanupAuthInvalidatorStub struct {
	mu      sync.Mutex
	keys    []string
	userIDs []int64
}

func (s *cleanupAuthInvalidatorStub) InvalidateAuthCacheByKey(_ context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = append(s.keys, key)
}

func (s *cleanupAuthInvalidatorStub) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userIDs = append(s.userIDs, userID)
}

func (s *cleanupAuthInvalidatorStub) InvalidateAuthCacheByGroupID(_ context.Context, _ int64) {}

type cleanupRefreshTokenCacheStub struct {
	RefreshTokenCache
	mu             sync.Mutex
	deletedUserIDs []int64
}

func (s *cleanupRefreshTokenCacheStub) DeleteUserRefreshTokens(_ context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deletedUserIDs = append(s.deletedUserIDs, userID)
	return nil
}

func TestUserAutoCleanupService_DisabledSkipsCleanup(t *testing.T) {
	settingRepo := &userAutoCleanupSettingRepoStub{values: map[string]string{
		SettingKeyUserAutoCleanupEnabled: "false",
	}}
	settingSvc := NewSettingService(settingRepo, &config.Config{})
	repo := &userAutoCleanupRepoStub{}

	svc := NewUserAutoCleanupService(repo, settingSvc, nil, nil, nil, nil)
	res, err := svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, res.DeletedCount)
	require.Zero(t, repo.listCalls)
	require.Empty(t, repo.deleteCalls)
}

func TestUserAutoCleanupService_EnabledDeletesAcrossBatchesAndInvalidatesCaches(t *testing.T) {
	fixedNow := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	expectedUnactivatedCutoff := fixedNow.AddDate(0, 0, -7)
	expectedInactiveCutoff := fixedNow.AddDate(0, 0, -30)

	settingRepo := &userAutoCleanupSettingRepoStub{values: map[string]string{
		SettingKeyUserAutoCleanupEnabled: "true",
	}}
	settingSvc := NewSettingService(settingRepo, &config.Config{})
	authInvalidator := &cleanupAuthInvalidatorStub{}
	refreshCache := &cleanupRefreshTokenCacheStub{}

	var seenAfterIDs []int64
	repo := &userAutoCleanupRepoStub{
		listFn: func(_ context.Context, now, unactivatedCutoff, inactiveCutoff time.Time, afterUserID int64, limit int) ([]UserAutoCleanupCandidate, error) {
			require.True(t, now.Equal(fixedNow))
			require.True(t, unactivatedCutoff.Equal(expectedUnactivatedCutoff))
			require.True(t, inactiveCutoff.Equal(expectedInactiveCutoff))
			require.Equal(t, 2, limit)
			seenAfterIDs = append(seenAfterIDs, afterUserID)

			switch afterUserID {
			case 0:
				return []UserAutoCleanupCandidate{
					{UserID: 10, Email: "u10@example.com", Reason: UserAutoCleanupReasonUnactivated},
					{UserID: 20, Email: "u20@example.com", Reason: UserAutoCleanupReasonInactiveZeroBalance},
				}, nil
			case 20:
				return []UserAutoCleanupCandidate{
					{UserID: 30, Email: "u30@example.com", Reason: UserAutoCleanupReasonUnactivated},
				}, nil
			default:
				return nil, nil
			}
		},
		hardDeleteFn: func(_ context.Context, userID int64, _, _, _ time.Time) (bool, []string, error) {
			switch userID {
			case 10:
				return true, []string{"sk-u10-a"}, nil
			case 20:
				return true, []string{"sk-u20-a", "sk-u20-b"}, nil
			case 30:
				return true, nil, nil
			default:
				return false, nil, nil
			}
		},
	}

	svc := NewUserAutoCleanupService(repo, settingSvc, nil, authInvalidator, nil, refreshCache)
	svc.nowFunc = func() time.Time { return fixedNow }
	svc.batchSize = 2

	res, err := svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 3, res.DeletedCount)
	require.Equal(t, 2, res.UnactivatedDeleted)
	require.Equal(t, 1, res.InactiveDeleted)
	require.Zero(t, res.SkippedCount)
	require.Zero(t, res.FailedCount)
	require.Equal(t, []int64{0, 20}, seenAfterIDs)
	require.Equal(t, []int64{10, 20, 30}, repo.deleteCalls)
	require.Equal(t, []string{"sk-u10-a", "sk-u20-a", "sk-u20-b"}, authInvalidator.keys)
	require.Equal(t, []int64{10, 20, 30}, authInvalidator.userIDs)
	require.Equal(t, []int64{10, 20, 30}, refreshCache.deletedUserIDs)
}

func TestUserAutoCleanupService_ContinuesOnFailureAndSkipped(t *testing.T) {
	settingRepo := &userAutoCleanupSettingRepoStub{values: map[string]string{
		SettingKeyUserAutoCleanupEnabled: "true",
	}}
	settingSvc := NewSettingService(settingRepo, &config.Config{})
	authInvalidator := &cleanupAuthInvalidatorStub{}

	repo := &userAutoCleanupRepoStub{
		listFn: func(_ context.Context, _, _, _ time.Time, afterUserID int64, _ int) ([]UserAutoCleanupCandidate, error) {
			if afterUserID > 0 {
				return nil, nil
			}
			return []UserAutoCleanupCandidate{
				{UserID: 1, Email: "fail@example.com", Reason: UserAutoCleanupReasonUnactivated},
				{UserID: 2, Email: "skip@example.com", Reason: UserAutoCleanupReasonInactiveZeroBalance},
				{UserID: 3, Email: "ok@example.com", Reason: UserAutoCleanupReasonInactiveZeroBalance},
			}, nil
		},
		hardDeleteFn: func(_ context.Context, userID int64, _, _, _ time.Time) (bool, []string, error) {
			switch userID {
			case 1:
				return false, nil, errors.New("transient lock timeout")
			case 2:
				return false, nil, nil
			case 3:
				return true, []string{"sk-ok"}, nil
			default:
				return false, nil, nil
			}
		},
	}

	svc := NewUserAutoCleanupService(repo, settingSvc, nil, authInvalidator, nil, nil)
	res, err := svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, res.DeletedCount)
	require.Equal(t, 1, res.InactiveDeleted)
	require.Equal(t, 1, res.SkippedCount)
	require.Equal(t, 1, res.FailedCount)
	require.Equal(t, []int64{3}, authInvalidator.userIDs)
}

func TestUserAutoCleanupService_StopsMidRunWhenDisabledBetweenBatches(t *testing.T) {
	settingRepo := &userAutoCleanupSettingRepoStub{values: map[string]string{
		SettingKeyUserAutoCleanupEnabled: "true",
	}}
	settingSvc := NewSettingService(settingRepo, &config.Config{})

	repo := &userAutoCleanupRepoStub{
		listFn: func(_ context.Context, _, _, _ time.Time, afterUserID int64, _ int) ([]UserAutoCleanupCandidate, error) {
			if afterUserID == 0 {
				// Simulate admin disabling the toggle before the second batch begins.
				_ = settingRepo.Set(context.Background(), SettingKeyUserAutoCleanupEnabled, "false")
				return []UserAutoCleanupCandidate{
					{UserID: 100, Email: "u100@example.com", Reason: UserAutoCleanupReasonUnactivated},
				}, nil
			}
			t.Fatalf("second batch should not be queried after setting is disabled")
			return nil, nil
		},
	}

	svc := NewUserAutoCleanupService(repo, settingSvc, nil, nil, nil, nil)
	svc.batchSize = 1

	res, err := svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, res.DeletedCount)
	require.Equal(t, 1, repo.listCalls)
}

func TestUserAutoCleanupService_TriggerExecutesImmediatelyDuringStartupDelay(t *testing.T) {
	settingRepo := &userAutoCleanupSettingRepoStub{values: map[string]string{
		SettingKeyUserAutoCleanupEnabled: "true",
	}}
	settingSvc := NewSettingService(settingRepo, &config.Config{})

	ranCh := make(chan struct{}, 1)
	var runs atomic.Int32
	repo := &userAutoCleanupRepoStub{
		listFn: func(_ context.Context, _, _, _ time.Time, _ int64, _ int) ([]UserAutoCleanupCandidate, error) {
			if runs.Add(1) == 1 {
				ranCh <- struct{}{}
			}
			return nil, nil
		},
	}

	svc := NewUserAutoCleanupService(repo, settingSvc, nil, nil, nil, nil)

	svc.Start()
	defer svc.Stop()

	svc.Trigger()

	select {
	case <-ranCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected Trigger() to run cleanup pass immediately without waiting for next weekly slot")
	}
}

func TestNextUserAutoCleanupRun_WeeklyMonday0300Shanghai(t *testing.T) {
	loc := time.FixedZone("Asia/Shanghai", 8*3600)

	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "sunday_night_runs_next_morning_monday_0300",
			now:  time.Date(2026, 12, 27, 23, 30, 0, 0, loc), // Sunday
			want: time.Date(2026, 12, 28, 3, 0, 0, 0, loc),   // Monday 03:00
		},
		{
			name: "monday_before_0300_runs_same_morning",
			now:  time.Date(2026, 12, 28, 2, 59, 59, 0, loc), // Monday
			want: time.Date(2026, 12, 28, 3, 0, 0, 0, loc),
		},
		{
			name: "monday_exact_0300_advances_to_next_monday",
			now:  time.Date(2026, 12, 28, 3, 0, 0, 0, loc),
			want: time.Date(2027, 1, 4, 3, 0, 0, 0, loc),
		},
		{
			name: "monday_noon_advances_to_next_monday",
			now:  time.Date(2026, 12, 28, 12, 0, 0, 0, loc),
			want: time.Date(2027, 1, 4, 3, 0, 0, 0, loc),
		},
		{
			name: "wednesday_advances_to_following_monday",
			now:  time.Date(2026, 12, 30, 10, 0, 0, 0, loc), // Wednesday
			want: time.Date(2027, 1, 4, 3, 0, 0, 0, loc),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nextUserAutoCleanupRun(tc.now, loc)
			require.True(t, got.Equal(tc.want), "got %s, want %s", got.Format(time.RFC3339), tc.want.Format(time.RFC3339))
		})
	}
}
