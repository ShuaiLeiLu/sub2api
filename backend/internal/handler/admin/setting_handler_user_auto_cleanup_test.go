//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type triggerSpyAutoCleanupRepo struct {
	runs  atomic.Int32
	ranCh chan struct{}
}

func (r *triggerSpyAutoCleanupRepo) ListCleanupCandidates(
	_ context.Context,
	_, _, _ time.Time,
	_ int64,
	_ int,
) ([]service.UserAutoCleanupCandidate, error) {
	if r.runs.Add(1) == 1 {
		select {
		case r.ranCh <- struct{}{}:
		default:
		}
	}
	return nil, nil
}

func (r *triggerSpyAutoCleanupRepo) HardDeleteIfEligible(
	_ context.Context,
	_ int64,
	_, _, _ time.Time,
) (bool, []string, error) {
	return false, nil, nil
}

func TestUpdateSettingsUserAutoCleanupTriggersWhenEnabled(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyUserAutoCleanupEnabled: "false",
	})

	spyRepo := &triggerSpyAutoCleanupRepo{ranCh: make(chan struct{}, 1)}
	cleanupSvc := service.NewUserAutoCleanupService(spyRepo, h.settingService, nil, nil, nil, nil)
	cleanupSvc.Start()
	defer cleanupSvc.Stop()
	h.SetUserAutoCleanupService(cleanupSvc)

	rec := doUpdateSettings(t, h, map[string]any{"user_auto_cleanup_enabled": true}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "true", repo.values[service.SettingKeyUserAutoCleanupEnabled])

	var envelope struct {
		Data struct {
			UserAutoCleanupEnabled bool `json:"user_auto_cleanup_enabled"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	require.True(t, envelope.Data.UserAutoCleanupEnabled)

	select {
	case <-spyRepo.ranCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected enabling user_auto_cleanup_enabled to immediately trigger a cleanup pass")
	}

	// Partial update omitting user_auto_cleanup_enabled must keep it enabled.
	rec2 := doUpdateSettings(t, h, map[string]any{"site_name": "Kept Site"}, nil)
	require.Equal(t, http.StatusOK, rec2.Code)
	require.Equal(t, "true", repo.values[service.SettingKeyUserAutoCleanupEnabled])

	// Disabling user_auto_cleanup_enabled persists false and does not re-trigger.
	beforeRuns := spyRepo.runs.Load()
	rec3 := doUpdateSettings(t, h, map[string]any{"user_auto_cleanup_enabled": false}, nil)
	require.Equal(t, http.StatusOK, rec3.Code)
	require.Equal(t, "false", repo.values[service.SettingKeyUserAutoCleanupEnabled])
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, beforeRuns, spyRepo.runs.Load())
}
