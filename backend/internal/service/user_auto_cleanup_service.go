package service

import (
	"context"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// UserAutoCleanupReasonUnactivated marks users registered >= 7 days with no usage and no recharge.
	UserAutoCleanupReasonUnactivated = "unactivated_7d"
	// UserAutoCleanupReasonInactiveZeroBalance marks users with > 30 days since last usage and balance <= 0.
	UserAutoCleanupReasonInactiveZeroBalance = "inactive_30d_zero_balance"

	// UserAutoCleanupUnactivatedDays is the registration age threshold for unused/unrecharged users.
	UserAutoCleanupUnactivatedDays = 7
	// UserAutoCleanupInactiveDays is the inactivity threshold since last usage for zero-balance users.
	UserAutoCleanupInactiveDays = 30

	userAutoCleanupScheduleWeekday = time.Monday
	userAutoCleanupScheduleHour    = 3
	userAutoCleanupScheduleMinute  = 0
	userAutoCleanupBatchSize       = 100
	userAutoCleanupRunTimeout      = 15 * time.Minute
	userAutoCleanupLeaderLockKey   = "user:auto_cleanup:leader"
	userAutoCleanupLeaderLockTTL   = 15 * time.Minute
	userAutoCleanupCacheTimeout    = 5 * time.Second
)

func userAutoCleanupLocation() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil && loc != nil {
		return loc
	}
	return time.FixedZone("Asia/Shanghai", 8*3600)
}

// nextUserAutoCleanupRun returns the next weekly cleanup time (Monday 03:00 in loc) strictly after now.
func nextUserAutoCleanupRun(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = userAutoCleanupLocation()
	}
	localNow := now.In(loc)
	daysSinceTarget := (int(localNow.Weekday()) - int(userAutoCleanupScheduleWeekday) + 7) % 7
	candidate := time.Date(
		localNow.Year(),
		localNow.Month(),
		localNow.Day()-daysSinceTarget,
		userAutoCleanupScheduleHour,
		userAutoCleanupScheduleMinute,
		0,
		0,
		loc,
	)
	if !candidate.After(localNow) {
		candidate = candidate.AddDate(0, 0, 7)
	}
	return candidate
}

var userAutoCleanupReleaseLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)

// UserAutoCleanupCandidate represents a user eligible for automatic physical deletion.
type UserAutoCleanupCandidate struct {
	UserID int64
	Email  string
	Reason string
}

// UserAutoCleanupResult summarizes one execution pass of automatic user cleanup.
type UserAutoCleanupResult struct {
	DeletedCount       int
	UnactivatedDeleted int
	InactiveDeleted    int
	SkippedCount       int
	FailedCount        int
}

// UserAutoCleanupRepository locates and physically deletes eligible users.
type UserAutoCleanupRepository interface {
	ListCleanupCandidates(
		ctx context.Context,
		now time.Time,
		unactivatedCutoff time.Time,
		inactiveCutoff time.Time,
		afterUserID int64,
		limit int,
	) ([]UserAutoCleanupCandidate, error)

	HardDeleteIfEligible(
		ctx context.Context,
		userID int64,
		now time.Time,
		unactivatedCutoff time.Time,
		inactiveCutoff time.Time,
	) (deleted bool, apiKeys []string, err error)
}

// UserAutoCleanupService periodically (and on-demand when enabled) physically deletes
// inactive/unactivated non-admin users when user_auto_cleanup_enabled is turned on.
type UserAutoCleanupService struct {
	repo                 UserAutoCleanupRepository
	settingService       *SettingService
	redisClient          *redis.Client
	authCacheInvalidator APIKeyAuthCacheInvalidator
	billingCacheService  *BillingCacheService
	refreshTokenCache    RefreshTokenCache

	instanceID       string
	nowFunc          func() time.Time
	scheduleLocation *time.Location
	batchSize        int

	mu        sync.Mutex
	started   bool
	stopped   bool
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	triggerCh chan struct{}
}

// NewUserAutoCleanupService creates a new UserAutoCleanupService.
func NewUserAutoCleanupService(
	repo UserAutoCleanupRepository,
	settingService *SettingService,
	redisClient *redis.Client,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService *BillingCacheService,
	refreshTokenCache RefreshTokenCache,
) *UserAutoCleanupService {
	return &UserAutoCleanupService{
		repo:                 repo,
		settingService:       settingService,
		redisClient:          redisClient,
		authCacheInvalidator: authCacheInvalidator,
		billingCacheService:  billingCacheService,
		refreshTokenCache:    refreshTokenCache,
		instanceID:           uuid.NewString(),
		nowFunc:              func() time.Time { return time.Now().UTC() },
		scheduleLocation:     userAutoCleanupLocation(),
		batchSize:            userAutoCleanupBatchSize,
		triggerCh:            make(chan struct{}, 1),
	}
}

// Start launches the background cleanup loop. Idempotent.
func (s *UserAutoCleanupService) Start() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return
	}
	s.started = true
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.wg.Add(1)
	go s.runLoop()
}

// Stop stops the background cleanup loop and waits for any in-flight pass to finish. Idempotent.
func (s *UserAutoCleanupService) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	cancel := s.cancel
	started := s.started
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if started {
		s.wg.Wait()
	}
}

// Trigger requests an immediate asynchronous cleanup pass (coalesced if one is already pending).
func (s *UserAutoCleanupService) Trigger() {
	if s == nil || s.triggerCh == nil {
		return
	}
	select {
	case s.triggerCh <- struct{}{}:
	default:
	}
}

func (s *UserAutoCleanupService) runLoop() {
	defer s.wg.Done()

	for {
		now := s.nowFunc()
		nextRun := nextUserAutoCleanupRun(now, s.scheduleLocation)
		delay := nextRun.Sub(now)
		if delay < time.Second {
			delay = time.Second
		}
		timer := time.NewTimer(delay)

		select {
		case <-s.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			s.runScheduledPass()
		case <-s.triggerCh:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			s.runScheduledPass()
		}
	}
}

func (s *UserAutoCleanupService) runScheduledPass() {
	runCtx, cancel := context.WithTimeout(s.ctx, userAutoCleanupRunTimeout)
	defer cancel()

	if _, err := s.RunOnce(runCtx); err != nil && runCtx.Err() == nil {
		logger.LegacyPrintf("service.user_auto_cleanup", "[UserAutoCleanup] cleanup pass failed: %v", err)
	}
}

// RunOnce executes a single cleanup pass if user_auto_cleanup_enabled is currently enabled.
func (s *UserAutoCleanupService) RunOnce(ctx context.Context) (UserAutoCleanupResult, error) {
	var result UserAutoCleanupResult
	if s == nil || s.repo == nil || s.settingService == nil {
		return result, nil
	}
	if !s.settingService.IsUserAutoCleanupEnabled(ctx) {
		return result, nil
	}

	releaseLock, acquired := s.tryAcquireLeaderLock(ctx)
	if !acquired {
		return result, nil
	}
	defer releaseLock()

	now := s.nowFunc().UTC()
	unactivatedCutoff := now.AddDate(0, 0, -UserAutoCleanupUnactivatedDays)
	inactiveCutoff := now.AddDate(0, 0, -UserAutoCleanupInactiveDays)

	batchSize := s.batchSize
	if batchSize <= 0 {
		batchSize = userAutoCleanupBatchSize
	}

	var afterUserID int64
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		// Re-check toggle between batches so disabling in admin UI stops promptly.
		if !s.settingService.IsUserAutoCleanupEnabled(ctx) {
			break
		}

		candidates, err := s.repo.ListCleanupCandidates(ctx, now, unactivatedCutoff, inactiveCutoff, afterUserID, batchSize)
		if err != nil {
			return result, err
		}
		if len(candidates) == 0 {
			break
		}

		for _, cand := range candidates {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			afterUserID = cand.UserID

			deleted, apiKeys, delErr := s.repo.HardDeleteIfEligible(ctx, cand.UserID, now, unactivatedCutoff, inactiveCutoff)
			if delErr != nil {
				result.FailedCount++
				logger.LegacyPrintf("service.user_auto_cleanup",
					"[UserAutoCleanup] failed to hard-delete user id=%d reason=%s: %v",
					cand.UserID, cand.Reason, delErr,
				)
				continue
			}
			if !deleted {
				result.SkippedCount++
				continue
			}

			result.DeletedCount++
			switch cand.Reason {
			case UserAutoCleanupReasonUnactivated:
				result.UnactivatedDeleted++
			case UserAutoCleanupReasonInactiveZeroBalance:
				result.InactiveDeleted++
			}

			s.invalidateDeletedUserCaches(cand.UserID, apiKeys)
			logger.LegacyPrintf("service.user_auto_cleanup",
				"[UserAutoCleanup] hard-deleted user id=%d email=%s reason=%s",
				cand.UserID, cand.Email, cand.Reason,
			)
		}

		if len(candidates) < batchSize {
			break
		}
	}

	if result.DeletedCount > 0 || result.FailedCount > 0 {
		logger.LegacyPrintf("service.user_auto_cleanup",
			"[UserAutoCleanup] pass completed: deleted=%d (unactivated_7d=%d, inactive_30d_zero_balance=%d) skipped=%d failed=%d",
			result.DeletedCount, result.UnactivatedDeleted, result.InactiveDeleted, result.SkippedCount, result.FailedCount,
		)
	}
	return result, nil
}

func (s *UserAutoCleanupService) invalidateDeletedUserCaches(userID int64, apiKeys []string) {
	cacheCtx, cancel := context.WithTimeout(context.Background(), userAutoCleanupCacheTimeout)
	defer cancel()

	if s.authCacheInvalidator != nil {
		for _, key := range apiKeys {
			if key != "" {
				s.authCacheInvalidator.InvalidateAuthCacheByKey(cacheCtx, key)
			}
		}
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, userID)
	}
	if s.billingCacheService != nil {
		if err := s.billingCacheService.InvalidateUserBalance(cacheCtx, userID); err != nil {
			logger.LegacyPrintf("service.user_auto_cleanup",
				"[UserAutoCleanup] invalidate user balance cache failed: user_id=%d err=%v", userID, err)
		}
	}
	if s.refreshTokenCache != nil {
		if err := s.refreshTokenCache.DeleteUserRefreshTokens(cacheCtx, userID); err != nil {
			logger.LegacyPrintf("service.user_auto_cleanup",
				"[UserAutoCleanup] delete user refresh tokens failed: user_id=%d err=%v", userID, err)
		}
	}
}

func (s *UserAutoCleanupService) tryAcquireLeaderLock(ctx context.Context) (func(), bool) {
	if s.redisClient == nil {
		return func() {}, true
	}
	ok, err := s.redisClient.SetNX(ctx, userAutoCleanupLeaderLockKey, s.instanceID, userAutoCleanupLeaderLockTTL).Result()
	if err != nil {
		// Best-effort: fail open on transient Redis error so cleanup still runs on single-node setups.
		logger.LegacyPrintf("service.user_auto_cleanup", "[UserAutoCleanup] leader lock SetNX failed (proceeding): %v", err)
		return func() {}, true
	}
	if !ok {
		return func() {}, false
	}
	return func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := userAutoCleanupReleaseLockScript.Run(releaseCtx, s.redisClient, []string{userAutoCleanupLeaderLockKey}, s.instanceID).Err(); err != nil && err != redis.Nil {
			logger.LegacyPrintf("service.user_auto_cleanup", "[UserAutoCleanup] leader lock release failed: %v", err)
		}
	}, true
}
