package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	gmTickLockKey   = "group_monitor:tick"
	gmHourlyLockKey = "group_monitor:hourly"
)

// GroupMonitorRunner owns the background scheduling loops for GroupMonitorService:
//   - 2-second scheduler loop driving per-group checks and scheduled WeChat pushes
//   - hourly maintenance loop pruning expired history and running auto Model Plaza sync
//
// LeaderLockCache coordinates multi-instance deployments so only one replica
// triggers each tick or hourly sync window.
type GroupMonitorRunner struct {
	svc        *GroupMonitorService
	lockCache  LeaderLockCache
	instanceID string

	stopOnce sync.Once
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewGroupMonitorRunner creates a runner bound to GroupMonitorService.
func NewGroupMonitorRunner(svc *GroupMonitorService, lockCache LeaderLockCache) *GroupMonitorRunner {
	return &GroupMonitorRunner{
		svc:        svc,
		lockCache:  lockCache,
		instanceID: uuid.NewString(),
		stopCh:     make(chan struct{}),
	}
}

// ProvideGroupMonitorRunner constructs and starts GroupMonitorRunner for Wire DI.
func ProvideGroupMonitorRunner(svc *GroupMonitorService, lockCache LeaderLockCache) *GroupMonitorRunner {
	r := NewGroupMonitorRunner(svc, lockCache)
	r.Start()
	return r
}

// Start launches the scheduler and hourly maintenance goroutines.
func (r *GroupMonitorRunner) Start() {
	if r == nil || r.svc == nil || r.svc.repo == nil {
		return
	}
	r.wg.Add(2)
	go r.schedulerLoop()
	go r.hourlyLoop()
}

// Stop stops background loops and waits for any in-flight check/delivery goroutines.
func (r *GroupMonitorRunner) Stop() {
	if r == nil {
		return
	}
	r.stopOnce.Do(func() {
		close(r.stopCh)
	})
	r.wg.Wait()
	if r.svc != nil {
		r.svc.Wait()
	}
}

func (r *GroupMonitorRunner) schedulerLoop() {
	defer r.wg.Done()
	select {
	case <-time.After(3 * time.Second):
	case <-r.stopCh:
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			release, acquired := tryAcquireSingletonLeaderLock(ctx, r.lockCache, nil, gmTickLockKey, r.instanceID, 15*time.Second)
			if acquired {
				r.svc.Tick(ctx, time.Now().Unix())
				release()
			}
			cancel()
		}
	}
}

func (r *GroupMonitorRunner) hourlyLoop() {
	defer r.wg.Done()
	select {
	case <-time.After(8 * time.Second):
	case <-r.stopCh:
		return
	}
	runOnce := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		release, acquired := tryAcquireSingletonLeaderLock(ctx, r.lockCache, nil, gmHourlyLockKey, r.instanceID, 3*time.Minute)
		if !acquired {
			return
		}
		defer release()
		r.svc.RunHourlyMaintenance(ctx)
	}
	runOnce()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			runOnce()
		}
	}
}
