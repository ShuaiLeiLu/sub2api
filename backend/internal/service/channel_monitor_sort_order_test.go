//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type sortOrderMonitorRepoStub struct {
	ChannelMonitorRepository
	monitors []*ChannelMonitor
}

func (r *sortOrderMonitorRepoStub) ListEnabled(_ context.Context) ([]*ChannelMonitor, error) {
	return r.monitors, nil
}

func (r *sortOrderMonitorRepoStub) ListLatestForMonitorIDs(_ context.Context, _ []int64) (map[int64][]*ChannelMonitorLatest, error) {
	return map[int64][]*ChannelMonitorLatest{}, nil
}

func (r *sortOrderMonitorRepoStub) ComputeAvailabilityForMonitors(_ context.Context, _ []int64, _ int) (map[int64][]*ChannelMonitorAvailability, error) {
	return map[int64][]*ChannelMonitorAvailability{}, nil
}

func (r *sortOrderMonitorRepoStub) ListRecentHistoryForMonitors(_ context.Context, _ []int64, _ map[int64]string, _ int) (map[int64][]*ChannelMonitorHistoryEntry, error) {
	return map[int64][]*ChannelMonitorHistoryEntry{}, nil
}

func (r *sortOrderMonitorRepoStub) ComputeGroupCacheStats(_ context.Context, _ []int64) (map[int64]ChannelMonitorGroupCacheStats, error) {
	return map[int64]ChannelMonitorGroupCacheStats{}, nil
}

type sortOrderGroupRepoStub struct {
	GroupRepository
	groups []Group
}

func (r *sortOrderGroupRepoStub) ListActive(_ context.Context) ([]Group, error) {
	return r.groups, nil
}

func TestListUserView_SortsByGroupSortOrderAndSkipsUnmonitoredGroups(t *testing.T) {
	g10 := int64(10)
	g20 := int64(20)
	g30 := int64(30)

	repo := &sortOrderMonitorRepoStub{
		monitors: []*ChannelMonitor{
			{ID: 1, Name: "OpenAI - 第三", Provider: MonitorProviderOpenAI, PrimaryModel: "gpt-5", GroupID: &g30, Enabled: true},
			{ID: 2, Name: "OpenAI - 无分组监控", Provider: MonitorProviderOpenAI, PrimaryModel: "gpt-5", Enabled: true},
			{ID: 3, Name: "OpenAI - 第一", Provider: MonitorProviderOpenAI, PrimaryModel: "gpt-5", GroupID: &g10, Enabled: true},
			{ID: 4, Name: "OpenAI - 第二", Provider: MonitorProviderOpenAI, PrimaryModel: "gpt-5", GroupID: &g20, Enabled: true},
		},
	}
	groupRepo := &sortOrderGroupRepoStub{
		groups: []Group{
			{ID: 10, Name: "OpenAI - 第一", Platform: PlatformOpenAI, SortOrder: 10},
			{ID: 15, Name: "OpenAI - 未监控分组（自动略过）", Platform: PlatformOpenAI, SortOrder: 20},
			{ID: 20, Name: "OpenAI - 第二", Platform: PlatformOpenAI, SortOrder: 30},
			{ID: 30, Name: "OpenAI - 第三", Platform: PlatformOpenAI, SortOrder: 40},
		},
	}

	svc := NewChannelMonitorService(repo, &duplicateChannelMonitorEncryptor{})
	svc.SetGroupRepo(groupRepo)

	views, err := svc.ListUserView(context.Background())
	require.NoError(t, err)
	require.Len(t, views, 4)

	require.Equal(t, []int64{3, 4, 1, 2}, []int64{views[0].ID, views[1].ID, views[2].ID, views[3].ID})
	require.NotNil(t, views[0].GroupSortOrder)
	require.Equal(t, 10, *views[0].GroupSortOrder)
	require.NotNil(t, views[1].GroupSortOrder)
	require.Equal(t, 30, *views[1].GroupSortOrder)
	require.NotNil(t, views[2].GroupSortOrder)
	require.Equal(t, 40, *views[2].GroupSortOrder)
	require.Nil(t, views[3].GroupSortOrder)
}
