package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type stubProbeSyncMonitorRepo struct {
	ChannelMonitorRepository
	items  map[int64]*ChannelMonitor
	nextID int64
}

func newStubProbeSyncMonitorRepo() *stubProbeSyncMonitorRepo {
	return &stubProbeSyncMonitorRepo{
		items:  make(map[int64]*ChannelMonitor),
		nextID: 1,
	}
}

func (r *stubProbeSyncMonitorRepo) Create(_ context.Context, m *ChannelMonitor) error {
	m.ID = r.nextID
	r.nextID++
	cp := *m
	cp.LockedFields = append([]string(nil), m.LockedFields...)
	cp.ExtraModels = append([]string(nil), m.ExtraModels...)
	r.items[m.ID] = &cp
	return nil
}

func (r *stubProbeSyncMonitorRepo) GetByID(_ context.Context, id int64) (*ChannelMonitor, error) {
	m, ok := r.items[id]
	if !ok {
		return nil, ErrChannelMonitorNotFound
	}
	cp := *m
	cp.LockedFields = append([]string(nil), m.LockedFields...)
	cp.ExtraModels = append([]string(nil), m.ExtraModels...)
	return &cp, nil
}

func (r *stubProbeSyncMonitorRepo) Update(_ context.Context, m *ChannelMonitor) error {
	cp := *m
	cp.LockedFields = append([]string(nil), m.LockedFields...)
	cp.ExtraModels = append([]string(nil), m.ExtraModels...)
	r.items[m.ID] = &cp
	return nil
}

func (r *stubProbeSyncMonitorRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}

func (r *stubProbeSyncMonitorRepo) ListAll(_ context.Context) ([]*ChannelMonitor, error) {
	out := make([]*ChannelMonitor, 0, len(r.items))
	for _, m := range r.items {
		cp := *m
		cp.LockedFields = append([]string(nil), m.LockedFields...)
		cp.ExtraModels = append([]string(nil), m.ExtraModels...)
		out = append(out, &cp)
	}
	return out, nil
}

type stubProbeSyncGroupRepo struct {
	GroupRepository
	groups []Group
}

func (r *stubProbeSyncGroupRepo) ListActive(_ context.Context) ([]Group, error) {
	return append([]Group(nil), r.groups...), nil
}

type stubProbeSyncAccountRepo struct {
	AccountRepository
	byGroup map[int64][]Account
}

func (r *stubProbeSyncAccountRepo) ListSchedulableByGroupID(_ context.Context, groupID int64) ([]Account, error) {
	return append([]Account(nil), r.byGroup[groupID]...), nil
}

type stubProbeSyncAPIKeyRepo struct {
	APIKeyRepository
	keys []APIKey
}

func (r *stubProbeSyncAPIKeyRepo) ListByUserID(_ context.Context, _ int64, _ pagination.PaginationParams, _ APIKeyListFilters) ([]APIKey, *pagination.PaginationResult, error) {
	return append([]APIKey(nil), r.keys...), &pagination.PaginationResult{Pages: 1}, nil
}

func (r *stubProbeSyncAPIKeyRepo) Create(_ context.Context, key *APIKey) error {
	key.ID = int64(len(r.keys) + 1)
	r.keys = append(r.keys, *key)
	return nil
}

type stubProbeSyncEncryptor struct{}

func (stubProbeSyncEncryptor) Encrypt(plain string) (string, error) { return "enc:" + plain, nil }
func (stubProbeSyncEncryptor) Decrypt(cipher string) (string, error) {
	if len(cipher) >= 4 && cipher[:4] == "enc:" {
		return cipher[4:], nil
	}
	return cipher, nil
}

type stubProbeSyncGMRepo struct {
	GroupMonitorRepository
	recent map[int64][]GroupMonitorRecord
}

func (r *stubProbeSyncGMRepo) LoadSettingsJSON(_ context.Context) ([]byte, error) { return nil, nil }
func (r *stubProbeSyncGMRepo) SaveSettingsJSON(_ context.Context, _ []byte) error { return nil }
func (r *stubProbeSyncGMRepo) RecoverInterrupted(_ context.Context) error         { return nil }
func (r *stubProbeSyncGMRepo) PruneOld(_ context.Context, _ int64) error          { return nil }
func (r *stubProbeSyncGMRepo) ReadRecentByGroups(_ context.Context, _ []int64, _ int64) (map[int64][]GroupMonitorRecord, error) {
	return r.recent, nil
}

func TestRunProbeSyncLifecycleAndAdminFieldProtection(t *testing.T) {
	ctx := context.Background()
	monRepo := newStubProbeSyncMonitorRepo()
	monSvc := NewChannelMonitorService(monRepo, stubProbeSyncEncryptor{})

	g1 := Group{ID: 10, Name: "OpenAI - 特惠分组 ⭐原生⭐", Platform: PlatformOpenAI, Status: StatusActive}
	g2 := Group{ID: 20, Name: "Exclusive Group", Platform: PlatformOpenAI, Status: StatusActive, IsExclusive: true}
	g3 := Group{ID: 30, Name: "Antigravity Group", Platform: PlatformAntigravity, Status: StatusActive}

	groupRepo := &stubProbeSyncGroupRepo{groups: []Group{g1, g2, g3}}
	accountRepo := &stubProbeSyncAccountRepo{
		byGroup: map[int64][]Account{
			10: {{
				ID:          100,
				Platform:    PlatformOpenAI,
				Status:      StatusActive,
				Schedulable: true,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-5.6-sol": "gpt-5.6-sol"},
				},
			}},
		},
	}
	keyGID := int64(10)
	apiKeyRepo := &stubProbeSyncAPIKeyRepo{
		keys: []APIKey{{
			ID:      1,
			UserID:  1,
			GroupID: &keyGID,
			Name:    "sub2api-monitor-g10",
			Key:     "sk-test-group10-key",
			Status:  StatusActive,
		}},
	}

	gmSvc := NewGroupMonitorService(
		&stubProbeSyncGMRepo{},
		nil,
		groupRepo,
		apiKeyRepo,
		nil,
		nil,
		nil,
		nil,
		accountRepo,
		nil,
		nil,
	)
	gmSvc.SetChannelMonitorService(monSvc)

	// 1. Dry-run previews creation for g1 and skips exclusive g2 + unsupported g3.
	preview, err := gmSvc.RunProbeSync(ctx, true, false)
	require.NoError(t, err)
	require.Equal(t, 1, preview.CreatedCount)
	require.Equal(t, 2, preview.SkippedCount)
	require.Empty(t, monRepo.items)

	// 2. Real sync creates monitor for g1 with first model "gpt-5.6-sol".
	rep, err := gmSvc.RunProbeSync(ctx, false, false)
	require.NoError(t, err)
	require.Equal(t, 1, rep.CreatedCount)
	require.Len(t, monRepo.items, 1)

	created, err := monSvc.Get(ctx, 1)
	require.NoError(t, err)
	require.True(t, created.AutoSynced)
	require.NotNil(t, created.GroupID)
	require.Equal(t, int64(10), *created.GroupID)
	require.Equal(t, "gpt-5.6-sol", created.PrimaryModel)
	require.Equal(t, MonitorLocalGatewayEndpoint, created.Endpoint)
	require.Equal(t, MonitorAPIModeResponses, created.APIMode)
	require.Equal(t, monitorDefaultAutoSyncIntervalSeconds, created.IntervalSeconds)
	require.Empty(t, created.LockedFields)

	// 3. Admin edits ONLY PrimaryModel -> Option A locks only "primary_model".
	customModel := "gpt-6.3-custom"
	updated, err := monSvc.Update(ctx, created.ID, ChannelMonitorUpdateParams{
		PrimaryModel: &customModel,
	})
	require.NoError(t, err)
	require.Equal(t, []string{MonitorLockFieldPrimaryModel}, updated.LockedFields)

	// 4. Group renames and upstream model changes -> sync updates unlocked "name"/"group_name"
	//    but preserves admin's locked "primary_model".
	groupRepo.groups[0].Name = "OpenAI - 改名后分组 ⭐高并发⭐"
	accountRepo.byGroup[10][0].Credentials["model_mapping"] = map[string]any{"gpt-9.9-new": "gpt-9.9-new"}

	rep2, err := gmSvc.RunProbeSync(ctx, false, false)
	require.NoError(t, err)
	require.Equal(t, 1, rep2.UpdatedCount)
	afterUpdate, err := monSvc.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "OpenAI - 改名后分组 ⭐高并发⭐", afterUpdate.Name)
	require.Equal(t, "OpenAI - 改名后分组", afterUpdate.GroupName)
	require.Equal(t, "gpt-6.3-custom", afterUpdate.PrimaryModel)

	// 5. Add a manual (non-auto-synced) monitor + deactivate g1 -> sync deletes g1's auto-synced monitor directly,
	//    never touches manual monitor.
	manual, err := monSvc.Create(ctx, ChannelMonitorCreateParams{
		Name:            "Manual External",
		Provider:        MonitorProviderOpenAI,
		Endpoint:        MonitorLocalGatewayEndpoint,
		APIKey:          "sk-manual-key",
		PrimaryModel:    "gpt-4o",
		Enabled:         true,
		IntervalSeconds: 60,
		CreatedBy:       1,
	})
	require.NoError(t, err)

	groupRepo.groups = []Group{g2, g3} // g1 deactivated/removed
	rep3, err := gmSvc.RunProbeSync(ctx, false, false)
	require.NoError(t, err)
	require.Equal(t, 1, rep3.DeletedCount)
	_, err = monSvc.Get(ctx, created.ID)
	require.ErrorIs(t, err, ErrChannelMonitorNotFound)
	keptManual, err := monSvc.Get(ctx, manual.ID)
	require.NoError(t, err)
	require.Equal(t, "Manual External", keptManual.Name)
}

func TestGetUserMonitorIQMapAndExtractReasoning(t *testing.T) {
	raw := []byte(`{
		"output": [
			{"type":"reasoning","summary":[{"type":"summary_text","text":"取12个五角星形、9个圆形"}]},
			{"type":"message","content":[{"type":"output_text","text":"由于可以靠手感辨别形状。\n答案：21"}]}
		]
	}`)
	ans, reasoning, fullReply, err := extractGroupMonitorAnswerDetailed(raw)
	require.NoError(t, err)
	require.Equal(t, "21", ans)
	require.Contains(t, reasoning, "取12个五角星形")
	require.Contains(t, fullReply, "答案：21")

	now := time.Now().Unix()
	curHour := (now / gmHourSeconds) * gmHourSeconds
	gmRepo := &stubProbeSyncGMRepo{
		recent: map[int64][]GroupMonitorRecord{
			10: {
				{ID: 3, Group: 10, Time: curHour + 30, Model: "gpt-5.6-sol", Status: "ok", Answer: "21", Reasoning: "r1", FullReply: "f1", MS: 1200},
				{ID: 2, Group: 10, Time: curHour - gmHourSeconds + 10, Model: "gpt-5.6-sol", Status: "ok", Answer: "21", MS: 900},
				{ID: 1, Group: 10, Time: curHour - gmHourSeconds + 5, Model: "gpt-5.6-sol", Status: "degraded", Answer: "29", MS: 800},
				{ID: 0, Group: 10, Time: curHour - 2*gmHourSeconds + 5, Model: "gpt-5.6-sol", Status: "error", Answer: "timeout", MS: 5000},
			},
		},
	}
	gmSvc := NewGroupMonitorService(gmRepo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	iqMap, err := gmSvc.GetUserMonitorIQMap(context.Background(), []int64{10})
	require.NoError(t, err)
	summary := iqMap[10]
	require.NotNil(t, summary)
	require.Len(t, summary.Slots, 24)
	require.NotNil(t, summary.Latest)
	require.Equal(t, "21", summary.Latest.Answer)
	require.Equal(t, "full", summary.Latest.Status)
	require.Equal(t, "full", summary.Slots[23].Status)
	require.Equal(t, "fluctuating", summary.Slots[22].Status)
	require.Equal(t, "incomplete", summary.Slots[21].Status)
	require.Equal(t, "pending", summary.Slots[0].Status)
}
