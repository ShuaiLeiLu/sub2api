package service

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/typesafe"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

const (
	gmMaxModelsPerEntry = 100
	gmMaxChannelName    = 100
)

type gmModelKey struct {
	platform string
	norm     string
}

func gmEntryPlatform(p ChannelModelPricing) string {
	plat := strings.ToLower(strings.TrimSpace(p.Platform))
	if plat == "" {
		return PlatformAnthropic
	}
	return plat
}

func gmTruncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func gmAllocChannelName(used map[string]struct{}, base string, groupID int64) string {
	clean := gmTruncateRunes(strings.TrimSpace(base), gmMaxChannelName)
	if clean == "" {
		clean = fmt.Sprintf("group-%d", groupID)
	}
	lower := strings.ToLower(clean)
	if _, ok := used[lower]; !ok {
		used[lower] = struct{}{}
		return clean
	}
	suffix := fmt.Sprintf(" #%d", groupID)
	withID := gmTruncateRunes(clean, gmMaxChannelName-len([]rune(suffix))) + suffix
	lower = strings.ToLower(withID)
	if _, ok := used[lower]; !ok {
		used[lower] = struct{}{}
		return withID
	}
	for n := 2; n <= 999; n++ {
		suffix = fmt.Sprintf(" #%d-%d", groupID, n)
		next := gmTruncateRunes(clean, gmMaxChannelName-len([]rune(suffix))) + suffix
		lower = strings.ToLower(next)
		if _, ok := used[lower]; !ok {
			used[lower] = struct{}{}
			return next
		}
	}
	return fmt.Sprintf("channel-%d", groupID)
}

func gmMixedGeminiAllowed(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	bare := strings.TrimPrefix(lower, "models/")
	return strings.HasPrefix(bare, "gemini") || strings.HasPrefix(bare, "imagen") || strings.HasPrefix(bare, "veo")
}

func gmNormalizeDiscovered(pairs [][2]string) map[gmModelKey]string {
	out := make(map[gmModelKey]string)
	for _, pair := range pairs {
		plat := strings.ToLower(strings.TrimSpace(pair[0]))
		model := strings.TrimSpace(pair[1])
		if plat == "" || plat == PlatformComposite || model == "" || len(model) > 160 || strings.Contains(model, "*") {
			continue
		}
		key := gmModelKey{platform: plat, norm: normalizeChannelPricingModelName(model)}
		if existing, ok := out[key]; !ok || (strings.Contains(existing, ".") && !strings.Contains(model, ".")) {
			out[key] = model
		}
	}
	return out
}

func gmSanitizePricingEntry(p ChannelModelPricing) ChannelModelPricing {
	cp := p.Clone()
	cp.ID = 0
	cp.ChannelID = 0
	cp.Platform = gmEntryPlatform(cp)
	if cp.BillingMode == "" {
		cp.BillingMode = BillingModeToken
	}
	for i := range cp.Intervals {
		cp.Intervals[i].ID = 0
		cp.Intervals[i].PricingID = 0
	}
	if len(cp.Intervals) == 0 {
		cp.Intervals = nil
	}
	if len(cp.ReasoningEffortMultipliers) == 0 {
		cp.ReasoningEffortMultipliers = nil
	}
	return cp
}

func gmSanitizeMapping(m map[string]map[string]string) map[string]map[string]string {
	out := make(map[string]map[string]string)
	for plat, rules := range m {
		if len(rules) == 0 {
			continue
		}
		p := strings.ToLower(strings.TrimSpace(plat))
		if p == "" {
			continue
		}
		inner := make(map[string]string, len(rules))
		for k, v := range rules {
			k = strings.TrimSpace(k)
			if k != "" {
				inner[k] = strings.TrimSpace(v)
			}
		}
		if len(inner) > 0 {
			out[p] = inner
		}
	}
	return out
}

func gmEffectiveModels(pricing []ChannelModelPricing, mapping map[string]map[string]string) map[gmModelKey]string {
	out := make(map[gmModelKey]string)
	for plat, rules := range mapping {
		p := strings.ToLower(strings.TrimSpace(plat))
		for src := range rules {
			src = strings.TrimSpace(src)
			if src != "" && !strings.HasSuffix(src, "*") {
				key := gmModelKey{platform: p, norm: normalizeChannelPricingModelName(src)}
				if _, ok := out[key]; !ok {
					out[key] = src
				}
			}
		}
	}
	for _, entry := range pricing {
		p := gmEntryPlatform(entry)
		for _, m := range entry.Models {
			m = strings.TrimSpace(m)
			if m != "" && !strings.HasSuffix(m, "*") {
				key := gmModelKey{platform: p, norm: normalizeChannelPricingModelName(m)}
				if _, ok := out[key]; !ok {
					out[key] = m
				}
			}
		}
	}
	return out
}

func gmReconcileMapping(existing map[string]map[string]string, desired map[gmModelKey]string) map[string]map[string]string {
	out := make(map[string]map[string]string)
	for rawPlat, rules := range existing {
		plat := strings.ToLower(strings.TrimSpace(rawPlat))
		if plat == "" || len(rules) == 0 {
			continue
		}
		inner := make(map[string]string)
		for src, dst := range rules {
			srcTrim := strings.TrimSpace(src)
			dstTrim := strings.TrimSpace(dst)
			if srcTrim == "" {
				continue
			}
			srcPrefix, srcWild := splitWildcardSuffix(srcTrim)
			_, dstWild := splitWildcardSuffix(dstTrim)
			keep := false
			if srcWild {
				pfx := normalizeChannelPricingModelName(srcPrefix)
				for k := range desired {
					if k.platform == plat && strings.HasPrefix(k.norm, pfx) {
						keep = true
						break
					}
				}
			} else {
				srcNorm := normalizeChannelPricingModelName(srcTrim)
				dstNorm := normalizeChannelPricingModelName(dstTrim)
				if dstTrim != "" && !dstWild && srcNorm != dstNorm {
					// Preserve valid rewrite aliases (e.g. deepseek-flash -> deepseek-v4.1-flash) when target exists.
					_, keep = desired[gmModelKey{platform: plat, norm: dstNorm}]
				} else {
					_, keep = desired[gmModelKey{platform: plat, norm: srcNorm}]
				}
			}
			if keep {
				inner[srcTrim] = dstTrim
			}
		}
		if len(inner) > 0 {
			out[plat] = inner
		}
	}
	return out
}

func gmReconcilePricing(
	existing []ChannelModelPricing,
	reconciledMapping map[string]map[string]string,
	desired map[gmModelKey]string,
) []ChannelModelPricing {
	out := make([]ChannelModelPricing, 0, len(existing))
	covered := make(map[string][]modelEntry)

	for _, entry := range existing {
		plat := gmEntryPlatform(entry)
		var kept []string
		for _, raw := range entry.Models {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			prefix, isWild := splitWildcardSuffix(name)
			norm := normalizeChannelPricingModelName(prefix)
			needed := false
			if isWild {
				for k := range desired {
					if k.platform == plat && strings.HasPrefix(k.norm, norm) {
						needed = true
						break
					}
				}
			} else {
				_, needed = desired[gmModelKey{platform: plat, norm: norm}]
			}
			if !needed {
				continue
			}
			cand := modelEntry{pattern: name, prefix: norm, wildcard: isWild}
			conflict := false
			for _, prev := range covered[plat] {
				if conflictsBetween(prev, cand) {
					conflict = true
					break
				}
			}
			if conflict {
				continue
			}
			covered[plat] = append(covered[plat], cand)
			kept = append(kept, name)
		}
		if len(kept) > 0 {
			clean := gmSanitizePricingEntry(entry)
			clean.Models = kept
			out = append(out, clean)
		}
	}

	mappedExact := make(map[string]map[string]struct{})
	for plat, rules := range reconciledMapping {
		set := make(map[string]struct{}, len(rules))
		for src := range rules {
			if !strings.HasSuffix(src, "*") {
				set[normalizeChannelPricingModelName(src)] = struct{}{}
			}
		}
		mappedExact[plat] = set
	}

	missingByPlat := make(map[string][]string)
	for key, display := range desired {
		cand := modelEntry{pattern: display, prefix: key.norm, wildcard: false}
		inPricing := false
		for _, prev := range covered[key.platform] {
			if conflictsBetween(prev, cand) {
				inPricing = true
				break
			}
		}
		if inPricing {
			continue
		}
		if _, inMap := mappedExact[key.platform][key.norm]; inMap {
			continue
		}
		missingByPlat[key.platform] = append(missingByPlat[key.platform], display)
	}

	plats := make([]string, 0, len(missingByPlat))
	for p := range missingByPlat {
		plats = append(plats, p)
	}
	sort.Strings(plats)
	for _, plat := range plats {
		models := missingByPlat[plat]
		sort.Strings(models)
		for i := 0; i < len(models); i += gmMaxModelsPerEntry {
			end := min(i+gmMaxModelsPerEntry, len(models))
			out = append(out, ChannelModelPricing{
				Platform:    plat,
				Models:      models[i:end],
				BillingMode: BillingModeToken,
			})
		}
	}
	return out
}

func gmDiffModels(before, after map[gmModelKey]string) (added, removed []GroupMonitorPlazaModelItem) {
	added = []GroupMonitorPlazaModelItem{}
	removed = []GroupMonitorPlazaModelItem{}
	for k, m := range after {
		if _, ok := before[k]; !ok {
			added = append(added, GroupMonitorPlazaModelItem{Platform: k.platform, Model: m})
		}
	}
	for k, m := range before {
		if _, ok := after[k]; !ok {
			removed = append(removed, GroupMonitorPlazaModelItem{Platform: k.platform, Model: m})
		}
	}
	sortItems := func(items []GroupMonitorPlazaModelItem) {
		sort.Slice(items, func(i, j int) bool {
			if items[i].Platform != items[j].Platform {
				return items[i].Platform < items[j].Platform
			}
			return items[i].Model < items[j].Model
		})
	}
	sortItems(added)
	sortItems(removed)
	return added, removed
}

func gmSameGroupIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	ca := append([]int64(nil), a...)
	cb := append([]int64(nil), b...)
	sort.Slice(ca, func(i, j int) bool { return ca[i] < ca[j] })
	sort.Slice(cb, func(i, j int) bool { return cb[i] < cb[j] })
	for i := range ca {
		if ca[i] != cb[i] {
			return false
		}
	}
	return true
}

func gmSamePricing(a, b []ChannelModelPricing) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !reflect.DeepEqual(gmSanitizePricingEntry(a[i]), gmSanitizePricingEntry(b[i])) {
			return false
		}
	}
	return true
}

type gmGroupBucket struct {
	groups   []GroupMonitorPlazaGroupSource
	groupIDs []int64
	desired  map[gmModelKey]string
}

type gmDiscoveredGroup struct {
	groupID int64
	desired map[gmModelKey]string
	source  GroupMonitorPlazaGroupSource
}

func gmModelSignature(desired map[gmModelKey]string) string {
	keys := make([]string, 0, len(desired))
	for k := range desired {
		keys = append(keys, k.platform+"\x00"+k.norm)
	}
	sort.Strings(keys)
	return strings.Join(keys, "\x01")
}

func gmBucketChannelGroups(discovered []gmDiscoveredGroup) []gmGroupBucket {
	var order []string
	bySig := make(map[string]*gmGroupBucket)
	for _, d := range discovered {
		sig := gmModelSignature(d.desired)
		b, ok := bySig[sig]
		if !ok {
			order = append(order, sig)
			b = &gmGroupBucket{desired: d.desired}
			bySig[sig] = b
		}
		b.groups = append(b.groups, d.source)
		b.groupIDs = append(b.groupIDs, d.groupID)
	}
	list := make([]gmGroupBucket, 0, len(order))
	for _, sig := range order {
		list = append(list, *bySig[sig])
	}
	bestIdx := 0
	for i := 1; i < len(list); i++ {
		bestEmpty := len(list[bestIdx].desired) == 0
		curEmpty := len(list[i].desired) == 0
		if bestEmpty && !curEmpty {
			bestIdx = i
		} else if bestEmpty == curEmpty && len(list[i].groupIDs) > len(list[bestIdx].groupIDs) {
			bestIdx = i
		}
	}
	if bestIdx != 0 {
		list[0], list[bestIdx] = list[bestIdx], list[0]
	}
	return list
}

func (s *GroupMonitorService) discoverAccountModelIDs(ctx context.Context, acc *Account) []string {
	if acc.IsOpenAI() {
		if s.accountTestService != nil {
			if models, err := s.accountTestService.FetchOpenAIAccountModels(ctx, acc); err == nil {
				out := make([]string, 0, len(models))
				for _, m := range models {
					out = append(out, m.ID)
				}
				return out
			}
		}
		if acc.IsOpenAIPassthroughEnabled() {
			out := make([]string, 0, len(openai.DefaultModels))
			for _, m := range openai.DefaultModels {
				out = append(out, m.ID)
			}
			return out
		}
		mapping := acc.GetModelMapping()
		if len(mapping) == 0 {
			out := make([]string, 0, len(openai.DefaultModels))
			for _, m := range openai.DefaultModels {
				out = append(out, m.ID)
			}
			return out
		}
		out := make([]string, 0, len(mapping))
		for k := range mapping {
			out = append(out, k)
		}
		return out
	}

	if acc.IsGemini() {
		if acc.IsOAuth() {
			src := geminicli.DefaultModels
			if acc.IsGeminiGoogleOne() {
				src = geminicli.GoogleOneModels
			}
			out := make([]string, 0, len(src))
			for _, m := range src {
				out = append(out, m.ID)
			}
			return out
		}
		mapping := acc.GetModelMapping()
		if len(mapping) == 0 {
			out := make([]string, 0, len(geminicli.DefaultModels))
			for _, m := range geminicli.DefaultModels {
				out = append(out, m.ID)
			}
			return out
		}
		out := make([]string, 0, len(mapping))
		for k := range mapping {
			out = append(out, k)
		}
		return out
	}

	if acc.Platform == PlatformAntigravity {
		mapping := acc.GetModelMapping()
		if len(mapping) > 0 {
			out := make([]string, 0, len(mapping))
			for k := range mapping {
				if strings.TrimSpace(k) != "" && !strings.Contains(k, "*") {
					out = append(out, k)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
		defs := antigravity.DefaultModels()
		out := make([]string, 0, len(defs))
		for _, m := range defs {
			out = append(out, m.ID)
		}
		return out
	}

	if acc.Platform == PlatformGrok {
		mapping := acc.GetModelMapping()
		if len(mapping) == 0 {
			defs := xai.DefaultModels()
			out := make([]string, 0, len(defs))
			for _, m := range defs {
				out = append(out, m.ID)
			}
			return out
		}
		out := make([]string, 0, len(mapping))
		for k := range mapping {
			out = append(out, k)
		}
		return out
	}

	if acc.IsTypeSafe() {
		return []string{typesafe.JevLatestModel}
	}

	if acc.IsOllamaCloud() && len(acc.GetModelMapping()) == 0 {
		allowed := acc.GetOllamaCloudOutboundModels()
		if len(allowed) == 0 {
			allowed = DefaultOllamaCloudModelIDs()
		}
		return allowed
	}

	if acc.IsOAuth() {
		out := make([]string, 0, len(claude.DefaultModels))
		for _, m := range claude.DefaultModels {
			out = append(out, m.ID)
		}
		return out
	}
	mapping := acc.GetModelMapping()
	if len(mapping) == 0 {
		out := make([]string, 0, len(claude.DefaultModels))
		for _, m := range claude.DefaultModels {
			out = append(out, m.ID)
		}
		return out
	}
	out := make([]string, 0, len(mapping))
	for k := range mapping {
		out = append(out, k)
	}
	return out
}

func (s *GroupMonitorService) discoverGroupPlazaModels(
	ctx context.Context,
	g *Group,
	dedicatedKey string,
	accountCache map[int64][]string,
) (map[gmModelKey]string, GroupMonitorPlazaGroupSource) {
	plat := strings.ToLower(strings.TrimSpace(g.Platform))
	src := GroupMonitorPlazaGroupSource{
		ID:       g.ID,
		Name:     g.Name,
		Platform: plat,
	}

	if plat != PlatformComposite && dedicatedKey != "" {
		models, err := s.fetchModelsByKey(ctx, dedicatedKey)
		if err == nil {
			pairs := make([][2]string, 0, len(models))
			for _, m := range models {
				if g.ModelAllowlist.Allows(m) {
					pairs = append(pairs, [2]string{plat, m})
				}
			}
			desired := gmNormalizeDiscovered(pairs)
			src.Source = "key"
			src.Count = len(desired)
			return desired, src
		}
		// Fall back to in-process account aggregation when dedicated key lookup fails.
		desired, fallback := s.discoverGroupModelsFromAccounts(ctx, g, accountCache)
		if fallback.Error == nil {
			return desired, fallback
		}
		msg := fmt.Sprintf("专属 Key 失败(%v)；%s", err, *fallback.Error)
		fallback.Error = &msg
		return desired, fallback
	}

	return s.discoverGroupModelsFromAccounts(ctx, g, accountCache)
}

func (s *GroupMonitorService) discoverGroupModelsFromAccounts(
	ctx context.Context,
	g *Group,
	accountCache map[int64][]string,
) (map[gmModelKey]string, GroupMonitorPlazaGroupSource) {
	plat := strings.ToLower(strings.TrimSpace(g.Platform))
	src := GroupMonitorPlazaGroupSource{
		ID:       g.ID,
		Name:     g.Name,
		Platform: plat,
		Source:   "accounts",
	}
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, g.ID)
	if err != nil {
		msg := err.Error()
		src.Source = "error"
		src.Error = &msg
		return map[gmModelKey]string{}, src
	}
	var pairs [][2]string
	for i := range accounts {
		acc := &accounts[i]
		if acc.Status != StatusActive || !acc.Schedulable {
			continue
		}
		accPlat := strings.ToLower(strings.TrimSpace(acc.Platform))
		targetPlat := ""
		if plat == PlatformComposite {
			if accPlat == "" || accPlat == PlatformComposite {
				continue
			}
			targetPlat = accPlat
		} else if accPlat == plat || (plat == PlatformGemini && accPlat == PlatformAntigravity) {
			targetPlat = plat
		} else {
			continue
		}
		models, cached := accountCache[acc.ID]
		if !cached {
			models = s.discoverAccountModelIDs(ctx, acc)
			accountCache[acc.ID] = models
		}
		for _, m := range models {
			if plat == PlatformGemini && accPlat == PlatformAntigravity && !gmMixedGeminiAllowed(m) {
				continue
			}
			if g.ModelAllowlist.Allows(m) {
				pairs = append(pairs, [2]string{targetPlat, m})
			}
		}
	}
	desired := gmNormalizeDiscovered(pairs)
	src.Count = len(desired)
	return desired, src
}

// RunPlazaSync previews or executes per-group exact Model Plaza alignment against Sub2API channels.
func (s *GroupMonitorService) RunPlazaSync(ctx context.Context, dryRun, scheduled bool) (*GroupMonitorPlazaReport, error) {
	if !s.plazaRunning.CompareAndSwap(false, true) {
		return nil, gmConflict("模型广场正在同步，请稍后再试")
	}
	defer s.plazaRunning.Store(false)

	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("无法读取活跃分组: %w", err)
	}
	allChannels, err := s.channelRepo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("无法读取渠道列表: %w", err)
	}
	keysByGroup, _ := s.loadDedicatedKeys(ctx)

	byID := make(map[int64]*Group, len(groups))
	for i := range groups {
		byID[groups[i].ID] = &groups[i]
	}
	usedNames := make(map[string]struct{}, len(allChannels))
	boundAll := make(map[int64]struct{})
	disabledBound := make(map[int64]struct{})
	for i := range allChannels {
		ch := &allChannels[i]
		usedNames[strings.ToLower(strings.TrimSpace(ch.Name))] = struct{}{}
		for _, gid := range ch.GroupIDs {
			boundAll[gid] = struct{}{}
			if ch.Status != StatusActive {
				disabledBound[gid] = struct{}{}
			}
		}
	}

	accountCache := make(map[int64][]string)
	report := &GroupMonitorPlazaReport{
		Time:          time.Now().Unix(),
		DryRun:        dryRun,
		Scheduled:     scheduled,
		Channels:      []GroupMonitorPlazaChannelSync{},
		UnboundGroups: []GroupMonitorPlazaUnboundGroup{},
		Errors:        []string{},
	}

	for i := range allChannels {
		ch := &allChannels[i]
		if ch.Status != StatusActive {
			continue
		}
		before := gmEffectiveModels(ch.ModelPricing, ch.ModelMapping)
		existingCount := len(before)

		activeGIDs := make([]int64, 0, len(ch.GroupIDs))
		for _, gid := range ch.GroupIDs {
			if _, ok := byID[gid]; ok {
				activeGIDs = append(activeGIDs, gid)
			}
		}
		if len(activeGIDs) == 0 {
			report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
				ID:         ch.ID,
				Name:       ch.Name,
				Action:     "unchanged",
				Groups:     []GroupMonitorPlazaGroupSource{},
				Existing:   existingCount,
				FinalCount: existingCount,
				Added:      []GroupMonitorPlazaModelItem{},
				Removed:    []GroupMonitorPlazaModelItem{},
			})
			continue
		}

		discovered := make([]gmDiscoveredGroup, 0, len(activeGIDs))
		hasError := false
		for _, gid := range activeGIDs {
			g := byID[gid]
			var keyStr string
			if k, ok := keysByGroup[gid]; ok {
				keyStr = k.Key
			}
			desired, src := s.discoverGroupPlazaModels(ctx, g, keyStr, accountCache)
			if src.Error != nil {
				hasError = true
				report.Errors = append(report.Errors, fmt.Sprintf("%s：%s", g.Name, *src.Error))
			}
			discovered = append(discovered, gmDiscoveredGroup{groupID: gid, desired: desired, source: src})
		}

		if hasError {
			gs := make([]GroupMonitorPlazaGroupSource, 0, len(discovered))
			for _, d := range discovered {
				gs = append(gs, d.source)
			}
			skipErr := "分组模型读取不完整，已跳过该渠道以免误删"
			report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
				ID:         ch.ID,
				Name:       ch.Name,
				Action:     "skip",
				Groups:     gs,
				Existing:   existingCount,
				FinalCount: existingCount,
				Added:      []GroupMonitorPlazaModelItem{},
				Removed:    []GroupMonitorPlazaModelItem{},
				Error:      &skipErr,
			})
			continue
		}

		buckets := gmBucketChannelGroups(discovered)
		primary := buckets[0]
		splits := buckets[1:]

		newMapping := gmReconcileMapping(ch.ModelMapping, primary.desired)
		newPricing := gmReconcilePricing(ch.ModelPricing, newMapping, primary.desired)
		after := gmEffectiveModels(newPricing, newMapping)
		added, removed := gmDiffModels(before, after)

		changed := !gmSameGroupIDs(ch.GroupIDs, primary.groupIDs) ||
			!gmSamePricing(ch.ModelPricing, newPricing) ||
			!reflect.DeepEqual(gmSanitizeMapping(ch.ModelMapping), newMapping)

		primaryOK := true
		primaryUpdated := false
		var primaryErr *string
		if changed {
			if dryRun {
				report.AddedModels += len(added)
				report.RemovedModels += len(removed)
			} else {
				gidsCopy := append([]int64(nil), primary.groupIDs...)
				pricingCopy := append([]ChannelModelPricing(nil), newPricing...)
				_, err := s.channelService.Update(ctx, ch.ID, &UpdateChannelInput{
					GroupIDs:     &gidsCopy,
					ModelPricing: &pricingCopy,
					ModelMapping: newMapping,
				})
				if err != nil {
					primaryOK = false
					msg := err.Error()
					primaryErr = &msg
					report.Errors = append(report.Errors, fmt.Sprintf("渠道「%s」更新失败：%s", ch.Name, msg))
				} else {
					primaryUpdated = true
					report.SyncedChannels++
					report.AddedModels += len(added)
					report.RemovedModels += len(removed)
				}
			}
		}

		action := "unchanged"
		if changed {
			action = "update"
		}
		finalCount := len(after)
		if !primaryOK {
			finalCount = existingCount
		}
		report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
			ID:         ch.ID,
			Name:       ch.Name,
			Action:     action,
			Groups:     primary.groups,
			Existing:   existingCount,
			FinalCount: finalCount,
			Added:      added,
			Removed:    removed,
			Updated:    primaryUpdated,
			Error:      primaryErr,
		})

		for _, split := range splits {
			if len(split.desired) == 0 {
				for _, g := range split.groups {
					report.UnboundGroups = append(report.UnboundGroups, GroupMonitorPlazaUnboundGroup{
						ID:       g.ID,
						Name:     g.Name,
						Platform: g.Platform,
						Reason:   "无可用模型，未建独立渠道",
					})
				}
				continue
			}
			first := split.groups[0]
			splitName := gmAllocChannelName(usedNames, gmShortGroupName(first.Name), first.ID)
			splitMapping := gmReconcileMapping(ch.ModelMapping, split.desired)
			splitPricing := gmReconcilePricing(ch.ModelPricing, splitMapping, split.desired)
			splitAfter := gmEffectiveModels(splitPricing, splitMapping)
			splitAdded, _ := gmDiffModels(map[gmModelKey]string{}, splitAfter)

			if !primaryOK {
				msg := "原渠道解绑失败，已跳过拆分新建"
				report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
					ID:      0,
					Name:    splitName,
					Action:  "split",
					Groups:  split.groups,
					Added:   splitAdded,
					Removed: []GroupMonitorPlazaModelItem{},
					Error:   &msg,
				})
				continue
			}

			var newID int64
			updated := false
			var errMsg *string
			if dryRun {
				report.CreatedChannels++
				report.AddedModels += len(splitAdded)
			} else {
				created, err := s.channelService.Create(ctx, &CreateChannelInput{
					Name:               splitName,
					Description:        ch.Description,
					GroupIDs:           append([]int64(nil), split.groupIDs...),
					ModelPricing:       splitPricing,
					ModelMapping:       splitMapping,
					BillingModelSource: ch.BillingModelSource,
					RestrictModels:     ch.RestrictModels,
					Features:           ch.Features,
					FeaturesConfig:     maps.Clone(ch.FeaturesConfig),
				})
				if err != nil {
					msg := err.Error()
					errMsg = &msg
					report.Errors = append(report.Errors, fmt.Sprintf("拆分渠道「%s」失败：%s", splitName, msg))
				} else {
					newID = created.ID
					updated = true
					report.SyncedChannels++
					report.CreatedChannels++
					report.AddedModels += len(splitAdded)
				}
			}
			fc := len(splitAfter)
			if errMsg != nil {
				fc = 0
			}
			report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
				ID:         newID,
				Name:       splitName,
				Action:     "split",
				Groups:     split.groups,
				FinalCount: fc,
				Added:      splitAdded,
				Removed:    []GroupMonitorPlazaModelItem{},
				Updated:    updated,
				Error:      errMsg,
			})
		}
	}

	for i := range groups {
		g := &groups[i]
		if _, inDisabled := disabledBound[g.ID]; inDisabled {
			report.UnboundGroups = append(report.UnboundGroups, GroupMonitorPlazaUnboundGroup{
				ID:       g.ID,
				Name:     g.Name,
				Platform: g.Platform,
				Reason:   "已绑定停用渠道，跳过新建",
			})
			continue
		}
		if _, inAny := boundAll[g.ID]; inAny {
			continue
		}
		var keyStr string
		if k, ok := keysByGroup[g.ID]; ok {
			keyStr = k.Key
		}
		desired, src := s.discoverGroupPlazaModels(ctx, g, keyStr, accountCache)
		if src.Error != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("%s：%s", g.Name, *src.Error))
			report.UnboundGroups = append(report.UnboundGroups, GroupMonitorPlazaUnboundGroup{
				ID:       g.ID,
				Name:     g.Name,
				Platform: g.Platform,
				Reason:   "读取失败：" + *src.Error,
			})
			continue
		}
		if len(desired) == 0 {
			report.UnboundGroups = append(report.UnboundGroups, GroupMonitorPlazaUnboundGroup{
				ID:       g.ID,
				Name:     g.Name,
				Platform: g.Platform,
				Reason:   "无可用模型",
			})
			continue
		}
		chName := gmAllocChannelName(usedNames, gmShortGroupName(g.Name), g.ID)
		emptyMapping := map[string]map[string]string{}
		pricing := gmReconcilePricing(nil, emptyMapping, desired)
		after := gmEffectiveModels(pricing, emptyMapping)
		added, _ := gmDiffModels(map[gmModelKey]string{}, after)

		var newID int64
		updated := false
		var errMsg *string
		if dryRun {
			report.CreatedChannels++
			report.AddedModels += len(added)
		} else {
			created, err := s.channelService.Create(ctx, &CreateChannelInput{
				Name:         chName,
				GroupIDs:     []int64{g.ID},
				ModelPricing: pricing,
				ModelMapping: emptyMapping,
			})
			if err != nil {
				msg := err.Error()
				errMsg = &msg
				report.Errors = append(report.Errors, fmt.Sprintf("新建渠道「%s」失败：%s", chName, msg))
			} else {
				newID = created.ID
				updated = true
				report.SyncedChannels++
				report.CreatedChannels++
				report.AddedModels += len(added)
			}
		}
		fc := len(after)
		if errMsg != nil {
			fc = 0
		}
		report.Channels = append(report.Channels, GroupMonitorPlazaChannelSync{
			ID:         newID,
			Name:       chName,
			Action:     "create",
			Groups:     []GroupMonitorPlazaGroupSource{src},
			FinalCount: fc,
			Added:      added,
			Removed:    []GroupMonitorPlazaModelItem{},
			Updated:    updated,
			Error:      errMsg,
		})
	}

	s.mu.Lock()
	copied := *report
	s.plazaReport = &copied
	s.mu.Unlock()

	if !dryRun {
		s.mu.Lock()
		cfg := s.cfg
		cfg.PlazaSynced = report.Time
		if err := s.saveConfigLocked(ctx, cfg); err != nil {
			s.mu.Unlock()
			return report, err
		}
		s.cfg = cfg
		s.mu.Unlock()
	}
	return report, nil
}
