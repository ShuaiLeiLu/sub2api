package service

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"
)

const channelMonitorCacheStatsTTL = 30 * time.Second

// 渠道监控聚合层：把 latest + availability 拼成 admin/user 视图所需的 summary / detail。
// 所有方法都遵守"失败仅日志，返回零值"的原则，避免 N+1 查询失败拖垮列表渲染。

// BatchMonitorStatusSummary 批量聚合多个监控的 latest + 7d 可用率（admin/user list 用，消除 N+1）。
// 失败时返回空 map，错误仅日志，不影响列表渲染。
//
// 参数：
//   - ids: 要聚合的 monitor ID 列表
//   - primaryByID: monitor ID -> primary model（用于读 7d 可用率与 latest 状态）
//   - extrasByID: monitor ID -> extra models 列表（用于读 latest 状态填充 ExtraModels）
func (s *ChannelMonitorService) BatchMonitorStatusSummary(
	ctx context.Context,
	ids []int64,
	primaryByID map[int64]string,
	extrasByID map[int64][]string,
) map[int64]MonitorStatusSummary {
	out := make(map[int64]MonitorStatusSummary, len(ids))
	if len(ids) == 0 {
		return out
	}
	latestMap, err := s.repo.ListLatestForMonitorIDs(ctx, ids)
	if err != nil {
		slog.Warn("channel_monitor: batch load latest failed", "error", err)
		latestMap = map[int64][]*ChannelMonitorLatest{}
	}
	availMap, err := s.repo.ComputeAvailabilityForMonitors(ctx, ids, monitorAvailability7Days)
	if err != nil {
		slog.Warn("channel_monitor: batch compute availability failed", "error", err)
		availMap = map[int64][]*ChannelMonitorAvailability{}
	}

	for _, id := range ids {
		out[id] = buildStatusSummary(
			indexLatestByModel(latestMap[id]),
			indexAvailabilityByModel(availMap[id]),
			primaryByID[id],
			extrasByID[id],
		)
	}
	return out
}

// ListUserView 用户只读视图：列出所有 enabled 监控的概览。
// 使用批量聚合接口避免 N+1：
//
//	1 次查 monitors；
//	1 次批量 latest（含 ping_latency_ms）；
//	1 次批量 7d availability；
//	1 次批量 timeline（主模型最近 N 条）。
func (s *ChannelMonitorService) ListUserView(ctx context.Context) ([]*UserMonitorView, error) {
	monitors, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return nil, fmt.Errorf("list enabled monitors: %w", err)
	}
	if len(monitors) == 0 {
		return []*UserMonitorView{}, nil
	}

	ids, primaryByID, extrasByID := collectMonitorIndexes(monitors)
	summaries := s.BatchMonitorStatusSummary(ctx, ids, primaryByID, extrasByID)
	latestMap := s.batchLatest(ctx, ids)
	timelineMap := s.batchTimeline(ctx, ids, primaryByID)
	avail15Map := s.batchAvailability(ctx, ids, monitorAvailability15Days)
	avail30Map := s.batchAvailability(ctx, ids, monitorAvailability30Days)

	groupByID, groupByName := s.loadActiveGroupLookup(ctx)
	resolvedGroupIDs := make([]int64, 0, len(monitors))
	resolvedGroupByMonitor := make(map[int64]*Group, len(monitors))
	seenGID := make(map[int64]struct{}, len(monitors))
	for _, m := range monitors {
		g := resolveMonitorGroup(m, groupByID, groupByName)
		if g != nil {
			resolvedGroupByMonitor[m.ID] = g
			if _, ok := seenGID[g.ID]; !ok {
				seenGID[g.ID] = struct{}{}
				resolvedGroupIDs = append(resolvedGroupIDs, g.ID)
			}
		}
	}

	cacheStats := s.loadGroupCacheStatsCached(ctx, resolvedGroupIDs)
	iqMap := s.loadUserMonitorIQMap(ctx, resolvedGroupIDs)

	views := make([]*UserMonitorView, 0, len(monitors))
	for _, m := range monitors {
		primaryLatest := pickLatest(latestMap[m.ID], m.PrimaryModel)
		view := buildUserViewFromSummary(m, summaries[m.ID], primaryLatest, timelineMap[m.ID])
		if a15, ok := indexAvailabilityByModel(avail15Map[m.ID])[m.PrimaryModel]; ok {
			v := a15.AvailabilityPct
			view.Availability15d = &v
		}
		if a30, ok := indexAvailabilityByModel(avail30Map[m.ID])[m.PrimaryModel]; ok {
			v := a30.AvailabilityPct
			view.Availability30d = &v
		}
		if g := resolvedGroupByMonitor[m.ID]; g != nil {
			gid := g.ID
			view.GroupID = &gid
			sortOrder := g.SortOrder
			view.GroupSortOrder = &sortOrder
			rate := g.RateMultiplier
			view.RateMultiplier = &rate
			if cs, ok := cacheStats[g.ID]; ok {
				view.CacheRate7d = cs.CacheRate7d
				view.CacheRate15d = cs.CacheRate15d
				view.CacheRate30d = cs.CacheRate30d
				view.CacheRateUpdatedAt = cs.UpdatedAt
			}
			if iq, ok := iqMap[g.ID]; ok {
				view.IQTest = iq
			}
		}
		views = append(views, view)
	}
	sortUserMonitorViewsByGroupOrder(views)
	return views, nil
}

// sortUserMonitorViewsByGroupOrder 按分组管理顺序（sort_order ASC, group_id ASC）排列监控视图；
// 未匹配到分组管理记录的监控项排在后面，按自身 ID 升序稳定兜底。
func sortUserMonitorViewsByGroupOrder(views []*UserMonitorView) {
	sort.SliceStable(views, func(i, j int) bool {
		a, b := views[i], views[j]
		aHas := a.GroupSortOrder != nil
		bHas := b.GroupSortOrder != nil
		if aHas != bHas {
			return aHas
		}
		if aHas && bHas {
			if *a.GroupSortOrder != *b.GroupSortOrder {
				return *a.GroupSortOrder < *b.GroupSortOrder
			}
			if a.GroupID != nil && b.GroupID != nil && *a.GroupID != *b.GroupID {
				return *a.GroupID < *b.GroupID
			}
		}
		return a.ID < b.ID
	})
}

func (s *ChannelMonitorService) batchAvailability(
	ctx context.Context,
	ids []int64,
	windowDays int,
) map[int64][]*ChannelMonitorAvailability {
	out, err := s.repo.ComputeAvailabilityForMonitors(ctx, ids, windowDays)
	if err != nil {
		slog.Warn("channel_monitor: user view batch availability failed", "window_days", windowDays, "error", err)
		return map[int64][]*ChannelMonitorAvailability{}
	}
	return out
}

func (s *ChannelMonitorService) loadActiveGroupLookup(ctx context.Context) (map[int64]*Group, map[string]*Group) {
	byID := make(map[int64]*Group)
	byName := make(map[string]*Group)
	if s.groupRepo == nil {
		return byID, byName
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		slog.Warn("channel_monitor: load active groups for user view failed", "error", err)
		return byID, byName
	}
	for i := range groups {
		g := &groups[i]
		byID[g.ID] = g
		if full := strings.ToLower(strings.TrimSpace(g.Name)); full != "" {
			byName[full] = g
		}
		if short := strings.ToLower(strings.TrimSpace(gmShortGroupName(g.Name))); short != "" {
			if _, exists := byName[short]; !exists {
				byName[short] = g
			}
		}
	}
	return byID, byName
}

func resolveMonitorGroup(m *ChannelMonitor, byID map[int64]*Group, byName map[string]*Group) *Group {
	if m == nil {
		return nil
	}
	if m.GroupID != nil && *m.GroupID > 0 {
		if g, ok := byID[*m.GroupID]; ok {
			return g
		}
	}
	for _, candidate := range []string{m.Name, m.GroupName, gmShortGroupName(m.Name)} {
		key := strings.ToLower(strings.TrimSpace(candidate))
		if key == "" {
			continue
		}
		if g, ok := byName[key]; ok {
			return g
		}
	}
	return nil
}

func (s *ChannelMonitorService) loadGroupCacheStatsCached(ctx context.Context, groupIDs []int64) map[int64]ChannelMonitorGroupCacheStats {
	if len(groupIDs) == 0 {
		return map[int64]ChannelMonitorGroupCacheStats{}
	}
	now := time.Now()
	s.cacheStatsMu.Lock()
	if s.cacheStatsEntry != nil && now.Before(s.cacheStatsEntry.expiresAt) {
		allHit := true
		for _, gid := range groupIDs {
			if _, ok := s.cacheStatsEntry.stats[gid]; !ok {
				allHit = false
				break
			}
		}
		if allHit {
			snap := make(map[int64]ChannelMonitorGroupCacheStats, len(groupIDs))
			for _, gid := range groupIDs {
				snap[gid] = s.cacheStatsEntry.stats[gid]
			}
			s.cacheStatsMu.Unlock()
			return snap
		}
	}
	s.cacheStatsMu.Unlock()

	stats, err := s.repo.ComputeGroupCacheStats(ctx, groupIDs)
	if err != nil {
		slog.Warn("channel_monitor: compute group cache stats failed", "error", err)
		return map[int64]ChannelMonitorGroupCacheStats{}
	}
	// Ensure queried IDs without traffic are cached as empty structs so cache hits cleanly.
	cached := make(map[int64]ChannelMonitorGroupCacheStats, len(groupIDs))
	for _, gid := range groupIDs {
		if st, ok := stats[gid]; ok {
			cached[gid] = st
		} else {
			cached[gid] = ChannelMonitorGroupCacheStats{GroupID: gid}
		}
	}
	s.cacheStatsMu.Lock()
	s.cacheStatsEntry = &channelMonitorCacheStatsEntry{
		stats:     cached,
		expiresAt: now.Add(channelMonitorCacheStatsTTL),
	}
	s.cacheStatsMu.Unlock()
	return stats
}

func (s *ChannelMonitorService) loadUserMonitorIQMap(ctx context.Context, groupIDs []int64) map[int64]*UserMonitorIQSummary {
	if s.iqProvider == nil || len(groupIDs) == 0 {
		return map[int64]*UserMonitorIQSummary{}
	}
	iqMap, err := s.iqProvider.GetUserMonitorIQMap(ctx, groupIDs)
	if err != nil {
		slog.Warn("channel_monitor: load user monitor IQ map failed", "error", err)
		return map[int64]*UserMonitorIQSummary{}
	}
	return iqMap
}

// collectMonitorIndexes 把 monitors 列表按 ID 展开为聚合查询所需的三个索引结构。
func collectMonitorIndexes(monitors []*ChannelMonitor) ([]int64, map[int64]string, map[int64][]string) {
	ids := make([]int64, 0, len(monitors))
	primaryByID := make(map[int64]string, len(monitors))
	extrasByID := make(map[int64][]string, len(monitors))
	for _, m := range monitors {
		ids = append(ids, m.ID)
		primaryByID[m.ID] = m.PrimaryModel
		extrasByID[m.ID] = m.ExtraModels
	}
	return ids, primaryByID, extrasByID
}

// batchLatest 批量取 latest per model，失败仅日志（与现有 BatchMonitorStatusSummary 一致，不阻断列表渲染）。
func (s *ChannelMonitorService) batchLatest(ctx context.Context, ids []int64) map[int64][]*ChannelMonitorLatest {
	latestMap, err := s.repo.ListLatestForMonitorIDs(ctx, ids)
	if err != nil {
		slog.Warn("channel_monitor: user view batch latest failed", "error", err)
		return map[int64][]*ChannelMonitorLatest{}
	}
	return latestMap
}

// batchTimeline 批量取每个 monitor 主模型最近 monitorTimelineMaxPoints 条历史。
func (s *ChannelMonitorService) batchTimeline(
	ctx context.Context,
	ids []int64,
	primaryByID map[int64]string,
) map[int64][]*ChannelMonitorHistoryEntry {
	timelineMap, err := s.repo.ListRecentHistoryForMonitors(ctx, ids, primaryByID, monitorTimelineMaxPoints)
	if err != nil {
		slog.Warn("channel_monitor: user view batch timeline failed", "error", err)
		return map[int64][]*ChannelMonitorHistoryEntry{}
	}
	return timelineMap
}

// pickLatest 从 latest 切片中挑出指定 model 对应项，未命中返回 nil。
func pickLatest(rows []*ChannelMonitorLatest, model string) *ChannelMonitorLatest {
	if model == "" {
		return nil
	}
	for _, r := range rows {
		if r.Model == model {
			return r
		}
	}
	return nil
}

// GetUserDetail 用户只读视图：单个监控详情（每个模型 7d/15d/30d 可用率与平均延迟）。
// 不暴露 api_key。
func (s *ChannelMonitorService) GetUserDetail(ctx context.Context, id int64) (*UserMonitorDetail, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !m.Enabled {
		return nil, ErrChannelMonitorNotFound
	}

	latest, err := s.repo.ListLatestPerModel(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list latest per model: %w", err)
	}
	availMap, err := s.collectAvailabilityWindows(ctx, id)
	if err != nil {
		return nil, err
	}

	models := mergeModelDetails(m, latest, availMap)
	detail := &UserMonitorDetail{
		ID:        m.ID,
		Name:      m.Name,
		Provider:  m.Provider,
		GroupName: m.GroupName,
		Models:    models,
	}
	if a7, ok := availMap[monitorAvailability7Days][m.PrimaryModel]; ok {
		v := a7.AvailabilityPct
		detail.Availability7d = &v
	}
	if a15, ok := availMap[monitorAvailability15Days][m.PrimaryModel]; ok {
		v := a15.AvailabilityPct
		detail.Availability15d = &v
	}
	if a30, ok := availMap[monitorAvailability30Days][m.PrimaryModel]; ok {
		v := a30.AvailabilityPct
		detail.Availability30d = &v
	}
	groupByID, groupByName := s.loadActiveGroupLookup(ctx)
	if g := resolveMonitorGroup(m, groupByID, groupByName); g != nil {
		gid := g.ID
		detail.GroupID = &gid
		rate := g.RateMultiplier
		detail.RateMultiplier = &rate
		if cs, ok := s.loadGroupCacheStatsCached(ctx, []int64{g.ID})[g.ID]; ok {
			detail.CacheRate7d = cs.CacheRate7d
			detail.CacheRate15d = cs.CacheRate15d
			detail.CacheRate30d = cs.CacheRate30d
			detail.CacheRateUpdatedAt = cs.UpdatedAt
		}
	}
	return detail, nil
}

// collectAvailabilityWindows 一次性查询 7/15/30 天三个窗口，按模型组织。
func (s *ChannelMonitorService) collectAvailabilityWindows(ctx context.Context, monitorID int64) (map[int]map[string]*ChannelMonitorAvailability, error) {
	out := make(map[int]map[string]*ChannelMonitorAvailability, 3)
	windows := []int{monitorAvailability7Days, monitorAvailability15Days, monitorAvailability30Days}
	for _, w := range windows {
		rows, err := s.repo.ComputeAvailability(ctx, monitorID, w)
		if err != nil {
			return nil, fmt.Errorf("compute availability %dd: %w", w, err)
		}
		out[w] = indexAvailabilityByModel(rows)
	}
	return out, nil
}

// ---------- 纯函数 helper（无 IO，可在 batch / 单 monitor / detail 路径复用）----------

// indexLatestByModel 把 latest 切片按 model 索引（小工具，避免在 hot path 重复写）。
func indexLatestByModel(rows []*ChannelMonitorLatest) map[string]*ChannelMonitorLatest {
	m := make(map[string]*ChannelMonitorLatest, len(rows))
	for _, r := range rows {
		m[r.Model] = r
	}
	return m
}

// indexAvailabilityByModel 把 availability 切片按 model 索引。
func indexAvailabilityByModel(rows []*ChannelMonitorAvailability) map[string]*ChannelMonitorAvailability {
	m := make(map[string]*ChannelMonitorAvailability, len(rows))
	for _, r := range rows {
		m[r.Model] = r
	}
	return m
}

// buildStatusSummary 由 latest + availability 字典构造 MonitorStatusSummary。
// 不做任何 IO，纯组装，便于在 batch 与单 monitor 路径复用。
func buildStatusSummary(
	latestByModel map[string]*ChannelMonitorLatest,
	availByModel map[string]*ChannelMonitorAvailability,
	primary string,
	extras []string,
) MonitorStatusSummary {
	summary := MonitorStatusSummary{ExtraModels: make([]ExtraModelStatus, 0, len(extras))}
	if primary != "" {
		if l, ok := latestByModel[primary]; ok {
			summary.PrimaryStatus = l.Status
			summary.PrimaryLatencyMs = l.LatencyMs
			// 配额快照只挂主模型行（quota 模式唯一行 / quota_probe 的主行）。
			summary.LatestQuota = l.Quota
		}
		if a, ok := availByModel[primary]; ok {
			summary.Availability24h = a.Availability24h
			summary.Availability7d = a.AvailabilityPct
		}
	}
	for _, model := range extras {
		entry := ExtraModelStatus{Model: model}
		if l, ok := latestByModel[model]; ok {
			entry.Status = l.Status
			entry.LatencyMs = l.LatencyMs
		}
		summary.ExtraModels = append(summary.ExtraModels, entry)
	}
	return summary
}

// buildUserViewFromSummary 用预聚合好的 MonitorStatusSummary + 主模型 latest + timeline 装填 UserMonitorView（无 IO）。
// primaryLatest 可能为 nil（该监控尚无历史）；timelineEntries 可能为空。
func buildUserViewFromSummary(
	m *ChannelMonitor,
	summary MonitorStatusSummary,
	primaryLatest *ChannelMonitorLatest,
	timelineEntries []*ChannelMonitorHistoryEntry,
) *UserMonitorView {
	view := &UserMonitorView{
		ID:               m.ID,
		Name:             m.Name,
		Provider:         m.Provider,
		GroupName:        m.GroupName,
		PrimaryModel:     m.PrimaryModel,
		PrimaryStatus:    summary.PrimaryStatus,
		PrimaryLatencyMs: summary.PrimaryLatencyMs,
		Availability24h:  summary.Availability24h,
		Availability7d:   summary.Availability7d,
		ExtraModels:      summary.ExtraModels,
		Timeline:         buildTimelinePoints(timelineEntries),
	}
	if primaryLatest != nil {
		view.PrimaryPingLatencyMs = primaryLatest.PingLatencyMs
		view.LatestQuota = primaryLatest.Quota
	}
	return view
}

// buildTimelinePoints 把 history entry 裁剪为 timeline 点（去除 message/ID/Model，减小响应体）。
func buildTimelinePoints(entries []*ChannelMonitorHistoryEntry) []UserMonitorTimelinePoint {
	out := make([]UserMonitorTimelinePoint, 0, len(entries))
	for _, e := range entries {
		out = append(out, UserMonitorTimelinePoint{
			Status:        e.Status,
			LatencyMs:     e.LatencyMs,
			PingLatencyMs: e.PingLatencyMs,
			CheckedAt:     e.CheckedAt,
		})
	}
	return out
}

// mergeModelDetails 合并 latest + availability 三个窗口为 ModelDetail 列表。
// 复用 indexLatestByModel，避免在多处重复写 build map 逻辑。
func mergeModelDetails(
	m *ChannelMonitor,
	latest []*ChannelMonitorLatest,
	availMap map[int]map[string]*ChannelMonitorAvailability,
) []ModelDetail {
	all := append([]string{m.PrimaryModel}, m.ExtraModels...)
	latestByModel := indexLatestByModel(latest)
	out := make([]ModelDetail, 0, len(all))
	for _, model := range all {
		d := ModelDetail{Model: model}
		if l, ok := latestByModel[model]; ok {
			d.LatestStatus = l.Status
			d.LatestLatencyMs = l.LatencyMs
		}
		if a, ok := availMap[monitorAvailability7Days][model]; ok {
			d.Availability7d = a.AvailabilityPct
			d.AvgLatency7dMs = a.AvgLatencyMs
		}
		if a, ok := availMap[monitorAvailability15Days][model]; ok {
			d.Availability15d = a.AvailabilityPct
		}
		if a, ok := availMap[monitorAvailability30Days][model]; ok {
			d.Availability30d = a.AvailabilityPct
		}
		out = append(out, d)
	}
	return out
}
