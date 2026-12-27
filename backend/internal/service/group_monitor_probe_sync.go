package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

func gmMapGroupPlatformToMonitorProvider(platform string) (string, bool) {
	plat := strings.ToLower(strings.TrimSpace(platform))
	if providerSupportsProbe(plat) {
		return plat, true
	}
	return "", false
}

func gmDefaultProbeAPIMode(provider string) string {
	if provider == MonitorProviderOpenAI {
		return MonitorAPIModeResponses
	}
	return MonitorAPIModeChatCompletions
}

func gmNormalizeOrderedModels(raw []string, allows func(string) bool) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, m := range raw {
		model := strings.TrimSpace(m)
		if model == "" || len(model) > 160 || strings.Contains(model, "*") {
			continue
		}
		if allows != nil && !allows(model) {
			continue
		}
		norm := normalizeChannelPricingModelName(model)
		if _, dup := seen[norm]; dup {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, model)
	}
	return out
}

func (s *GroupMonitorService) discoverGroupOrderedModels(
	ctx context.Context,
	g *Group,
	dedicatedKey string,
	accountCache map[int64][]string,
) (models []string, source string, errMsg string) {
	plat := strings.ToLower(strings.TrimSpace(g.Platform))
	if plat != PlatformComposite && dedicatedKey != "" {
		fetched, err := s.fetchModelsByKey(ctx, dedicatedKey)
		if err == nil {
			ordered := gmNormalizeOrderedModels(fetched, g.ModelAllowlist.Allows)
			if len(ordered) > 0 {
				return ordered, "key", ""
			}
		}
		fallback, fbErr := s.discoverGroupOrderedModelsFromAccounts(ctx, g, accountCache)
		if len(fallback) > 0 {
			return fallback, "accounts", ""
		}
		if err != nil {
			if fbErr != "" {
				return nil, "error", fmt.Sprintf("专属 Key 失败(%v)；%s", err, fbErr)
			}
			return nil, "error", err.Error()
		}
		return nil, "key", fbErr
	}
	fallback, fbErr := s.discoverGroupOrderedModelsFromAccounts(ctx, g, accountCache)
	if fbErr != "" {
		return nil, "error", fbErr
	}
	return fallback, "accounts", ""
}

func (s *GroupMonitorService) discoverGroupOrderedModelsFromAccounts(
	ctx context.Context,
	g *Group,
	accountCache map[int64][]string,
) ([]string, string) {
	plat := strings.ToLower(strings.TrimSpace(g.Platform))
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, g.ID)
	if err != nil {
		return nil, err.Error()
	}
	var raw []string
	for i := range accounts {
		acc := &accounts[i]
		if acc.Status != StatusActive || !acc.Schedulable {
			continue
		}
		accPlat := strings.ToLower(strings.TrimSpace(acc.Platform))
		if accPlat != plat && !(plat == PlatformGemini && accPlat == PlatformAntigravity) {
			continue
		}
		cachedModels, ok := accountCache[acc.ID]
		if !ok {
			cachedModels = s.discoverAccountModelIDs(ctx, acc)
			accountCache[acc.ID] = cachedModels
		}
		for _, m := range cachedModels {
			if plat == PlatformGemini && accPlat == PlatformAntigravity && !gmMixedGeminiAllowed(m) {
				continue
			}
			raw = append(raw, m)
		}
	}
	return gmNormalizeOrderedModels(raw, g.ModelAllowlist.Allows), ""
}

func (s *GroupMonitorService) ensureDedicatedKeyForGroup(
	ctx context.Context,
	ownerID int64,
	groupID int64,
	existing map[int64]*APIKey,
) (*APIKey, error) {
	if k, ok := existing[groupID]; ok && k != nil {
		return k, nil
	}
	if s.apiKeyService == nil || s.apiKeyRepo == nil {
		return nil, fmt.Errorf("未配置 API Key 服务")
	}
	keyStr, err := s.apiKeyService.GenerateKey()
	if err != nil {
		return nil, err
	}
	gid := groupID
	k := &APIKey{
		UserID:  ownerID,
		GroupID: &gid,
		Name:    fmt.Sprintf("%s%d", gmKeyNamePrefix, groupID),
		Key:     keyStr,
		Status:  StatusActive,
	}
	if err := s.apiKeyRepo.Create(ctx, k); err != nil {
		return nil, fmt.Errorf("为分组 #%d 创建专属 Key 失败: %w", groupID, err)
	}
	existing[groupID] = k
	return k, nil
}

// SaveProbeSyncSettings persists the channel-probe auto-sync toggle.
func (s *GroupMonitorService) SaveProbeSyncSettings(ctx context.Context, settings GroupMonitorProbeSyncSettings) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	nextCfg := s.cfg
	nextCfg.ProbeSync = settings
	if err := s.saveConfigLocked(ctx, nextCfg); err != nil {
		return err
	}
	s.cfg = nextCfg
	return nil
}

// RunProbeSync previews or executes active-probe ChannelMonitor synchronization across active groups.
// Rules:
//   - New groups get an auto-synced ChannelMonitor using the first discovered model.
//   - Existing auto-synced monitors update only fields NOT in LockedFields (admin override protection).
//   - Stale auto-synced monitors whose group is deactivated/deleted are deleted directly.
func (s *GroupMonitorService) RunProbeSync(ctx context.Context, dryRun, scheduled bool) (*GroupMonitorProbeSyncReport, error) {
	if s.channelMonitorService == nil {
		return nil, gmBadRequest("渠道监控服务未初始化")
	}
	if err := s.ensureLoaded(ctx); err != nil {
		return nil, err
	}
	if !s.probeSyncRunning.CompareAndSwap(false, true) {
		return nil, gmConflict("渠道探测正在同步，请稍后再试")
	}
	defer s.probeSyncRunning.Store(false)

	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("无法读取活跃分组: %w", err)
	}
	monitors, err := s.channelMonitorService.ListAllMonitors(ctx)
	if err != nil {
		return nil, fmt.Errorf("无法读取渠道监控列表: %w", err)
	}
	ownerID, err := s.adminOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	keysByGroup, _ := s.loadDedicatedKeys(ctx)
	if keysByGroup == nil {
		keysByGroup = map[int64]*APIKey{}
	}

	// Index existing monitors by group_id (prefer auto_synced if multiple exist).
	autoByGroup := make(map[int64]*ChannelMonitor)
	manualByGroup := make(map[int64]*ChannelMonitor)
	var allAuto []*ChannelMonitor
	for _, m := range monitors {
		if m.AutoSynced {
			allAuto = append(allAuto, m)
			if m.GroupID != nil && *m.GroupID > 0 {
				if _, exists := autoByGroup[*m.GroupID]; !exists {
					autoByGroup[*m.GroupID] = m
				}
			}
		} else if m.GroupID != nil && *m.GroupID > 0 {
			if _, exists := manualByGroup[*m.GroupID]; !exists {
				manualByGroup[*m.GroupID] = m
			}
		}
	}

	accountCache := make(map[int64][]string)
	activeEligible := make(map[int64]struct{}, len(groups))
	report := &GroupMonitorProbeSyncReport{
		Time:          time.Now().Unix(),
		DryRun:        dryRun,
		Scheduled:     scheduled,
		Items:         []GroupMonitorProbeSyncItem{},
		SkippedGroups: []GroupMonitorProbeSyncSkipped{},
		Errors:        []string{},
	}

	for i := range groups {
		g := &groups[i]
		if g.IsExclusive {
			report.SkippedCount++
			report.SkippedGroups = append(report.SkippedGroups, GroupMonitorProbeSyncSkipped{
				GroupID:   g.ID,
				GroupName: g.Name,
				Platform:  g.Platform,
				Reason:    "专属分组不加入公开渠道探测",
			})
			continue
		}
		provider, ok := gmMapGroupPlatformToMonitorProvider(g.Platform)
		if !ok {
			report.SkippedCount++
			report.SkippedGroups = append(report.SkippedGroups, GroupMonitorProbeSyncSkipped{
				GroupID:   g.ID,
				GroupName: g.Name,
				Platform:  g.Platform,
				Reason:    "该平台暂不支持主动探活",
			})
			continue
		}
		activeEligible[g.ID] = struct{}{}

		// If a non-auto-synced monitor already explicitly binds this group_id, leave it untouched.
		if manual, hasManual := manualByGroup[g.ID]; hasManual && autoByGroup[g.ID] == nil {
			report.UnchangedCount++
			report.Items = append(report.Items, GroupMonitorProbeSyncItem{
				MonitorID:    manual.ID,
				GroupID:      g.ID,
				GroupName:    g.Name,
				MonitorName:  manual.Name,
				Platform:     g.Platform,
				Provider:     manual.Provider,
				Action:       "unchanged",
				Source:       "manual",
				Model:        manual.PrimaryModel,
				LockedFields: normalizeLockedFields(manual.LockedFields),
				Changed:      []string{},
			})
			continue
		}

		var keyStr string
		if k, ok := keysByGroup[g.ID]; ok && k != nil {
			keyStr = k.Key
		} else if !dryRun {
			k, kErr := s.ensureDedicatedKeyForGroup(ctx, ownerID, g.ID, keysByGroup)
			if kErr != nil {
				msg := kErr.Error()
				report.Errors = append(report.Errors, fmt.Sprintf("%s：%s", g.Name, msg))
				report.SkippedCount++
				report.SkippedGroups = append(report.SkippedGroups, GroupMonitorProbeSyncSkipped{
					GroupID:   g.ID,
					GroupName: g.Name,
					Platform:  g.Platform,
					Reason:    msg,
				})
				continue
			}
			keyStr = k.Key
		}

		models, src, discErr := s.discoverGroupOrderedModels(ctx, g, keyStr, accountCache)
		desiredName := gmTruncateRunes(strings.TrimSpace(g.Name), maxChannelMonitorNameRunes)
		desiredGroupName := gmTruncateRunes(gmShortGroupName(g.Name), maxChannelMonitorNameRunes)
		desiredAPIMode := gmDefaultProbeAPIMode(provider)

		existing := autoByGroup[g.ID]
		if existing == nil {
			if len(models) == 0 {
				reason := "未获取到可用模型"
				if discErr != "" {
					reason = "模型读取失败：" + discErr
					report.Errors = append(report.Errors, fmt.Sprintf("%s：%s", g.Name, discErr))
				}
				report.SkippedCount++
				report.SkippedGroups = append(report.SkippedGroups, GroupMonitorProbeSyncSkipped{
					GroupID:   g.ID,
					GroupName: g.Name,
					Platform:  g.Platform,
					Reason:    reason,
				})
				continue
			}
			firstModel := models[0]
			item := GroupMonitorProbeSyncItem{
				GroupID:      g.ID,
				GroupName:    g.Name,
				MonitorName:  desiredName,
				Platform:     g.Platform,
				Provider:     provider,
				Action:       "create",
				Source:       src,
				Model:        firstModel,
				LockedFields: []string{},
				Changed:      []string{"create"},
			}
			if dryRun {
				report.CreatedCount++
			} else {
				gid := g.ID
				created, cErr := s.channelMonitorService.Create(ctx, ChannelMonitorCreateParams{
					Name:            desiredName,
					Provider:        provider,
					APIMode:         desiredAPIMode,
					Endpoint:        MonitorLocalGatewayEndpoint,
					APIKey:          keyStr,
					PrimaryModel:    firstModel,
					GroupName:       desiredGroupName,
					GroupID:         &gid,
					AutoSynced:      true,
					Enabled:         true,
					IntervalSeconds: monitorDefaultAutoSyncIntervalSeconds,
					JitterSeconds:   monitorDefaultAutoSyncJitterSeconds,
					CreatedBy:       ownerID,
					CheckMode:       MonitorCheckModeProbe,
				})
				if cErr != nil {
					msg := cErr.Error()
					item.Error = &msg
					report.Errors = append(report.Errors, fmt.Sprintf("新建探测「%s」失败：%s", desiredName, msg))
				} else {
					item.MonitorID = created.ID
					item.Updated = true
					report.CreatedCount++
				}
			}
			report.Items = append(report.Items, item)
			continue
		}

		// Update existing auto-synced monitor while strictly respecting admin LockedFields.
		upd := ChannelMonitorUpdateParams{}
		var changed []string
		nextModel := existing.PrimaryModel

		if !isMonitorFieldLocked(existing, MonitorLockFieldName) && desiredName != "" && desiredName != existing.Name {
			n := desiredName
			upd.Name = &n
			changed = append(changed, MonitorLockFieldName)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldGroupName) && desiredGroupName != existing.GroupName {
			gn := desiredGroupName
			upd.GroupName = &gn
			changed = append(changed, MonitorLockFieldGroupName)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldProvider) && provider != existing.Provider {
			pr := provider
			upd.Provider = &pr
			changed = append(changed, MonitorLockFieldProvider)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldAPIMode) && desiredAPIMode != defaultAPIMode(existing.APIMode) {
			am := desiredAPIMode
			upd.APIMode = &am
			changed = append(changed, MonitorLockFieldAPIMode)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldEndpoint) && existing.Endpoint != MonitorLocalGatewayEndpoint {
			ep := MonitorLocalGatewayEndpoint
			upd.Endpoint = &ep
			changed = append(changed, MonitorLockFieldEndpoint)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldAPIKey) && keyStr != "" && (existing.APIKey != keyStr || existing.APIKeyDecryptFailed) {
			ak := keyStr
			upd.APIKey = &ak
			changed = append(changed, MonitorLockFieldAPIKey)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldPrimaryModel) && len(models) > 0 && models[0] != existing.PrimaryModel {
			pm := models[0]
			upd.PrimaryModel = &pm
			nextModel = pm
			changed = append(changed, MonitorLockFieldPrimaryModel)
		}
		if !isMonitorFieldLocked(existing, MonitorLockFieldInterval) && existing.IntervalSeconds != monitorDefaultAutoSyncIntervalSeconds {
			iv := monitorDefaultAutoSyncIntervalSeconds
			upd.IntervalSeconds = &iv
			changed = append(changed, MonitorLockFieldInterval)
		}

		item := GroupMonitorProbeSyncItem{
			MonitorID:    existing.ID,
			GroupID:      g.ID,
			GroupName:    g.Name,
			MonitorName:  desiredName,
			Platform:     g.Platform,
			Provider:     provider,
			Action:       "unchanged",
			Source:       src,
			PrevModel:    existing.PrimaryModel,
			Model:        nextModel,
			LockedFields: normalizeLockedFields(existing.LockedFields),
			Changed:      changed,
		}
		if isMonitorFieldLocked(existing, MonitorLockFieldName) {
			item.MonitorName = existing.Name
		}
		if len(changed) > 0 {
			item.Action = "update"
			if dryRun {
				report.UpdatedCount++
			} else {
				if _, uErr := s.channelMonitorService.SyncUpdate(ctx, existing.ID, upd); uErr != nil {
					msg := uErr.Error()
					item.Error = &msg
					report.Errors = append(report.Errors, fmt.Sprintf("更新探测「%s」失败：%s", existing.Name, msg))
				} else {
					item.Updated = true
					report.UpdatedCount++
				}
			}
		} else {
			report.UnchangedCount++
		}
		report.Items = append(report.Items, item)
	}

	// Delete stale auto-synced monitors whose group was deactivated, excluded, or deleted.
	for _, m := range allAuto {
		gid := int64(0)
		if m.GroupID != nil {
			gid = *m.GroupID
		}
		if _, ok := activeEligible[gid]; ok {
			continue
		}
		item := GroupMonitorProbeSyncItem{
			MonitorID:    m.ID,
			GroupID:      gid,
			GroupName:    m.GroupName,
			MonitorName:  m.Name,
			Platform:     m.Provider,
			Provider:     m.Provider,
			Action:       "delete",
			Source:       "stale",
			PrevModel:    m.PrimaryModel,
			Model:        m.PrimaryModel,
			LockedFields: normalizeLockedFields(m.LockedFields),
			Changed:      []string{"delete"},
		}
		if dryRun {
			report.DeletedCount++
		} else {
			if dErr := s.channelMonitorService.Delete(ctx, m.ID); dErr != nil {
				msg := dErr.Error()
				item.Error = &msg
				report.Errors = append(report.Errors, fmt.Sprintf("删除失效探测「%s」失败：%s", m.Name, msg))
			} else {
				item.Updated = true
				report.DeletedCount++
			}
		}
		report.Items = append(report.Items, item)
	}

	// Sort items: delete/create/update first, then unchanged.
	actionRank := func(a string) int {
		switch a {
		case "create":
			return 0
		case "update":
			return 1
		case "delete":
			return 2
		default:
			return 3
		}
	}
	sort.SliceStable(report.Items, func(i, j int) bool {
		ri, rj := actionRank(report.Items[i].Action), actionRank(report.Items[j].Action)
		if ri != rj {
			return ri < rj
		}
		return report.Items[i].GroupID < report.Items[j].GroupID
	})

	s.mu.Lock()
	copied := *report
	s.probeSyncReport = &copied
	s.mu.Unlock()

	if !dryRun {
		s.mu.Lock()
		cfg := s.cfg
		cfg.ProbeSynced = report.Time
		if err := s.saveConfigLocked(ctx, cfg); err != nil {
			s.mu.Unlock()
			return report, err
		}
		s.cfg = cfg
		s.mu.Unlock()
	}
	return report, nil
}

// GetUserMonitorIQMap implements UserMonitorIQProvider: returns the 24-hour candy-puzzle IQ trajectory
// for each requested group that either has scheduled IQ checks enabled or has checks within the last 24h.
func (s *GroupMonitorService) GetUserMonitorIQMap(ctx context.Context, groupIDs []int64) (map[int64]*UserMonitorIQSummary, error) {
	out := make(map[int64]*UserMonitorIQSummary)
	if s == nil || len(groupIDs) == 0 {
		return out, nil
	}
	if err := s.ensureLoaded(ctx); err != nil {
		return out, err
	}

	now := time.Now().Unix()
	currentHour := (now / gmHourSeconds) * gmHourSeconds
	startHour := currentHour - 23*gmHourSeconds

	s.mu.Lock()
	optsCopy := make(map[int64]GroupMonitorOptions, len(s.cfg.Options))
	for k, v := range s.cfg.Options {
		optsCopy[k] = v
	}
	s.mu.Unlock()

	var recentMap map[int64][]GroupMonitorRecord
	if s.repo != nil {
		var err error
		recentMap, err = s.repo.ReadRecentByGroups(ctx, groupIDs, startHour)
		if err != nil {
			return out, err
		}
	}

	toIQRecord := func(r GroupMonitorRecord) *UserMonitorIQRecord {
		status := "incomplete"
		switch r.Status {
		case "ok":
			status = "full"
		case "degraded":
			status = "deviated"
		}
		return &UserMonitorIQRecord{
			ID:        r.ID,
			Time:      r.Time,
			Model:     r.Model,
			Expected:  "21",
			Answer:    r.Answer,
			Status:    status,
			RawStatus: r.Status,
			MS:        r.MS,
			Reasoning: r.Reasoning,
			FullReply: r.FullReply,
		}
	}

	for _, gid := range groupIDs {
		opt, hasOpt := optsCopy[gid]
		recs := recentMap[gid]
		if (!hasOpt || !opt.Enabled) && len(recs) == 0 {
			continue
		}
		intervalMinutes := opt.Minutes
		if intervalMinutes <= 0 {
			intervalMinutes = 60
		}

		// Group records by 1-hour slot index [0..23] (recs are ordered newest-first).
		bySlot := make(map[int][]GroupMonitorRecord)
		for _, r := range recs {
			idx := int((r.Time - startHour) / gmHourSeconds)
			if idx < 0 || idx >= 24 {
				continue
			}
			bySlot[idx] = append(bySlot[idx], r)
		}

		slots := make([]UserMonitorIQSlot, 24)
		for i := 0; i < 24; i++ {
			slotHour := startHour + int64(i)*gmHourSeconds
			bucket := bySlot[i]
			if len(bucket) == 0 {
				slots[i] = UserMonitorIQSlot{
					HourStart: slotHour,
					Status:    "pending",
				}
				continue
			}
			var okCnt, degCnt, errCnt int
			for _, r := range bucket {
				switch r.Status {
				case "ok":
					okCnt++
				case "degraded":
					degCnt++
				default:
					errCnt++
				}
			}
			slotStatus := "incomplete"
			switch {
			case okCnt > 0 && degCnt == 0 && errCnt == 0:
				slotStatus = "full"
			case okCnt > 0 && (degCnt > 0 || errCnt > 0):
				slotStatus = "fluctuating"
			case degCnt > 0:
				slotStatus = "deviated"
			default:
				slotStatus = "incomplete"
			}
			slots[i] = UserMonitorIQSlot{
				HourStart: slotHour,
				Status:    slotStatus,
				Record:    toIQRecord(bucket[0]),
			}
		}

		var latest *UserMonitorIQRecord
		if len(recs) > 0 {
			latest = toIQRecord(recs[0])
		}
		out[gid] = &UserMonitorIQSummary{
			IntervalMinutes: intervalMinutes,
			Latest:          latest,
			Slots:           slots,
		}
	}
	return out, nil
}
