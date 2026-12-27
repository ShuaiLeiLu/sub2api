package service

import (
	"reflect"
	"slices"
	"sort"
	"strings"
)

func normalizeLockedFields(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		f := strings.TrimSpace(raw)
		if f == "" {
			continue
		}
		if _, dup := seen[f]; dup {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

func mergeLockedFields(existing, added []string) []string {
	if len(added) == 0 {
		return normalizeLockedFields(existing)
	}
	merged := make([]string, 0, len(existing)+len(added))
	merged = append(merged, existing...)
	merged = append(merged, added...)
	return normalizeLockedFields(merged)
}

func isMonitorFieldLocked(m *ChannelMonitor, field string) bool {
	if m == nil {
		return false
	}
	return slices.Contains(m.LockedFields, field)
}

// detectAdminModifiedFields 对比管理员 Update 入参与既有配置，返回实际发生变化的字段锁键。
// 仅在 auto_synced=true 且由管理员调用 Update 时使用（方案 A：按字段保护）。
func detectAdminModifiedFields(existing *ChannelMonitor, p ChannelMonitorUpdateParams) []string {
	if existing == nil {
		return nil
	}
	var locked []string
	if p.Name != nil && strings.TrimSpace(*p.Name) != strings.TrimSpace(existing.Name) {
		locked = append(locked, MonitorLockFieldName)
	}
	if p.Provider != nil && strings.TrimSpace(*p.Provider) != strings.TrimSpace(existing.Provider) {
		locked = append(locked, MonitorLockFieldProvider)
	}
	if p.APIMode != nil && defaultAPIMode(*p.APIMode) != defaultAPIMode(existing.APIMode) {
		locked = append(locked, MonitorLockFieldAPIMode)
	}
	if p.Endpoint != nil && normalizeEndpoint(*p.Endpoint) != normalizeEndpoint(existing.Endpoint) {
		locked = append(locked, MonitorLockFieldEndpoint)
	}
	if p.PrimaryModel != nil && strings.TrimSpace(*p.PrimaryModel) != strings.TrimSpace(existing.PrimaryModel) {
		locked = append(locked, MonitorLockFieldPrimaryModel)
	}
	if p.ExtraModels != nil && !slices.Equal(normalizeModels(*p.ExtraModels), normalizeModels(existing.ExtraModels)) {
		locked = append(locked, MonitorLockFieldExtraModels)
	}
	if p.GroupName != nil && strings.TrimSpace(*p.GroupName) != strings.TrimSpace(existing.GroupName) {
		locked = append(locked, MonitorLockFieldGroupName)
	}
	if p.Enabled != nil && *p.Enabled != existing.Enabled {
		locked = append(locked, MonitorLockFieldEnabled)
	}
	if p.IntervalSeconds != nil && *p.IntervalSeconds != existing.IntervalSeconds {
		locked = append(locked, MonitorLockFieldInterval)
	}
	if p.JitterSeconds != nil && *p.JitterSeconds != existing.JitterSeconds {
		locked = append(locked, MonitorLockFieldJitter)
	}
	if p.CheckMode != nil && defaultCheckMode(*p.CheckMode) != defaultCheckMode(existing.CheckMode) {
		locked = append(locked, MonitorLockFieldCheckMode)
	}
	if p.AccountID != nil {
		var oldID int64
		if existing.AccountID != nil {
			oldID = *existing.AccountID
		}
		if *p.AccountID != oldID {
			locked = append(locked, MonitorLockFieldCheckMode)
		}
	}
	advancedChanged := false
	if p.ClearTemplate && existing.TemplateID != nil {
		advancedChanged = true
	}
	if p.TemplateID != nil && (existing.TemplateID == nil || *p.TemplateID != *existing.TemplateID) {
		advancedChanged = true
	}
	if p.ExtraHeaders != nil && !reflect.DeepEqual(emptyHeadersIfNil(*p.ExtraHeaders), emptyHeadersIfNil(existing.ExtraHeaders)) {
		advancedChanged = true
	}
	if p.BodyOverrideMode != nil && defaultBodyMode(*p.BodyOverrideMode) != defaultBodyMode(existing.BodyOverrideMode) {
		advancedChanged = true
	}
	if p.BodyOverride != nil {
		sameBody := (len(*p.BodyOverride) == 0 && len(existing.BodyOverride) == 0) ||
			reflect.DeepEqual(*p.BodyOverride, existing.BodyOverride)
		if !sameBody {
			advancedChanged = true
		}
	}
	if advancedChanged {
		locked = append(locked, MonitorLockFieldAdvanced)
	}
	return normalizeLockedFields(locked)
}
