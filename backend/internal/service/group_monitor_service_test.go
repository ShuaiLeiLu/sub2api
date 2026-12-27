package service

import (
	"testing"
)

func TestGroupMonitorScheduleAndPushClock(t *testing.T) {
	o := defaultGroupMonitorOptions()
	start := gmHourSeconds // 09:00 Beijing on 1970-01-01
	last := start + 9*gmHourSeconds
	if got := o.NextAfter(start - 1); got != start {
		t.Fatalf("NextAfter(start-1) = %d, want %d", got, start)
	}
	if got := o.NextAfter(start); got != start+gmHourSeconds {
		t.Fatalf("NextAfter(start) = %d, want %d", got, start+gmHourSeconds)
	}
	if got := o.NextAfter(last - 1); got != last {
		t.Fatalf("NextAfter(last-1) = %d, want %d", got, last)
	}
	if got := o.NextAfter(last); got != start+gmDaySeconds {
		t.Fatalf("NextAfter(last) = %d, want %d", got, start+gmDaySeconds)
	}
	o.Enabled = true
	o.Next = start + 123
	o.Realign(start - 100)
	if o.Next != start {
		t.Fatalf("Realign before start = %d, want %d", o.Next, start)
	}
	o.Realign(start + 1)
	if !o.Advance(start + 2) {
		t.Fatal("expected Advance(start+2) to trigger")
	}
	if o.Advance(start + 3) {
		t.Fatal("expected Advance(start+3) not to re-trigger")
	}

	times := gmDefaultPushTimes()
	if got := gmNextPush(times, gmHourSeconds); got != gmHourSeconds+300 {
		t.Fatalf("gmNextPush = %d, want %d", got, gmHourSeconds+300)
	}
	if gmValidPushTimes([]string{"24:00"}) {
		t.Fatal("24:00 must be invalid")
	}
	if gmValidPushTimes([]string{"1:00"}) {
		t.Fatal("1:00 must be invalid")
	}
	if got := gmNextPush([]string{"00:00"}, 0); got != 16*gmHourSeconds {
		t.Fatalf("gmNextPush(00:00, 0) = %d, want %d", got, 16*gmHourSeconds)
	}
}

func TestExtractGroupMonitorAnswer(t *testing.T) {
	okPayloads := []string{
		`{"output":[{"type":"reasoning"},{"type":"message","content":[{"type":"output_text","text":"**21**"}]}]}`,
		`{"content":[{"type":"thinking","text":"22"},{"type":"text","text":"21。"}]}`,
		`{"candidates":[{"content":{"parts":[{"thought":true,"text":"29"},{"text":"21"}]}}]}`,
		`{"output_text":"21"}`,
	}
	for _, raw := range okPayloads {
		ans, err := extractGroupMonitorAnswer([]byte(raw))
		if err != nil || ans != "21" {
			t.Fatalf("extract(%s) = (%q, %v), want 21", raw, ans, err)
		}
	}
	if _, err := extractGroupMonitorAnswer([]byte(`{"output_text":"21","status":"incomplete"}`)); err == nil {
		t.Fatal("incomplete output must fail")
	}
	if _, err := extractGroupMonitorAnswer([]byte(`{"choices":[]}`)); err == nil {
		t.Fatal("empty choices must fail")
	}
}

func TestWeChatMatchingRules(t *testing.T) {
	if !wxEditorMatches(&wxNode{Name: "智算"}, "智算") {
		t.Fatal("exact editor name must match")
	}
	if !wxEditorMatches(&wxNode{Name: "智算按住鼠标 语音输入文字"}, "智算") {
		t.Fatal("Linux WeChat voice-input hint must match")
	}
	if wxEditorMatches(&wxNode{Name: "智算群"}, "智算") {
		t.Fatal("different group with same prefix must not match")
	}
	if !wxRowMatches(&wxNode{Name: "智算\n消息预览"}, "智算") {
		t.Fatal("row title first line must match")
	}
	if wxRowMatches(&wxNode{Name: "其他\n智算"}, "智算") {
		t.Fatal("preview line must not match row title")
	}
}

func TestPlazaReconcilePreservesAliasesCustomPricesAndSplits(t *testing.T) {
	p2e6 := 2e-6
	p8e6 := 8e-6
	p9e6 := 9e-6
	existingPricing := []ChannelModelPricing{
		{
			ID:          10,
			Platform:    "deepseek",
			Models:      []string{"deepseek-flash", "deepseek-v4-flash", "deepseek-v4.1-flash", "deepseek-v4.1-flash-1017-cyber", "deepseek-v41"},
			BillingMode: BillingModeToken,
			InputPrice:  &p2e6,
			OutputPrice: &p8e6,
		},
		{
			ID:          11,
			Platform:    "deepseek",
			Models:      []string{"deepseek-v4-pro"},
			BillingMode: BillingModeToken,
			InputPrice:  &p9e6,
		},
	}
	existingMapping := map[string]map[string]string{
		"deepseek": {
			"deepseek-flash": "deepseek-v4.1-flash",
			"stale-id":       "stale-id",
		},
	}

	cyberDesired := gmNormalizeDiscovered([][2]string{{"deepseek", "deepseek-v4.1-flash-1017-cyber"}})
	cyberMap := gmReconcileMapping(existingMapping, cyberDesired)
	cyberPricing := gmReconcilePricing(existingPricing, cyberMap, cyberDesired)
	if len(cyberMap) != 0 {
		t.Fatalf("cyberMap = %v, want empty", cyberMap)
	}
	if len(cyberPricing) != 1 || len(cyberPricing[0].Models) != 1 || cyberPricing[0].Models[0] != "deepseek-v4.1-flash-1017-cyber" {
		t.Fatalf("unexpected cyberPricing: %+v", cyberPricing)
	}
	if cyberPricing[0].InputPrice == nil || *cyberPricing[0].InputPrice != p2e6 || cyberPricing[0].ID != 0 {
		t.Fatalf("custom price not preserved cleanly: %+v", cyberPricing[0])
	}

	proxyDesired := gmNormalizeDiscovered([][2]string{
		{"deepseek", "deepseek-v4-pro"},
		{"deepseek", "deepseek-v4.1-flash"},
	})
	proxyMap := gmReconcileMapping(existingMapping, proxyDesired)
	proxyPricing := gmReconcilePricing(existingPricing, proxyMap, proxyDesired)
	if proxyMap["deepseek"]["deepseek-flash"] != "deepseek-v4.1-flash" {
		t.Fatalf("valid rewrite alias should be preserved: %v", proxyMap)
	}
	if _, ok := proxyMap["deepseek"]["stale-id"]; ok {
		t.Fatalf("stale identity mapping should be pruned: %v", proxyMap)
	}
	if len(proxyPricing) != 2 || len(proxyPricing[0].Models) != 1 || proxyPricing[0].Models[0] != "deepseek-v4.1-flash" {
		t.Fatalf("unexpected proxyPricing: %+v", proxyPricing)
	}

	// Test >100 chunking & Claude dot/hyphen canonicalization
	var many [][2]string
	for i := 0; i < 105; i++ {
		many = append(many, [2]string{"openai", "m-" + string(rune('a'+i/26)) + string(rune('a'+i%26))})
	}
	many = append(many, [2]string{"anthropic", "claude-fable-5.1"}, [2]string{"anthropic", "claude-fable-5-1"})
	normMany := gmNormalizeDiscovered(many)
	if got := normMany[gmModelKey{platform: "anthropic", norm: "claude-fable-5-1"}]; got != "claude-fable-5-1" {
		t.Fatalf("claude canonical spelling = %q, want claude-fable-5-1", got)
	}
	chunked := gmReconcilePricing(nil, map[string]map[string]string{}, normMany)
	openaiChunks := 0
	for _, p := range chunked {
		if p.Platform == "openai" {
			openaiChunks++
			if len(p.Models) > 100 {
				t.Fatalf("chunk exceeded 100: %d", len(p.Models))
			}
		}
	}
	if openaiChunks != 2 {
		t.Fatalf("openaiChunks = %d, want 2", openaiChunks)
	}

	// Bucket splitting keeps largest bucket first
	mA := gmNormalizeDiscovered([][2]string{{"openai", "gpt-6"}})
	mB := gmNormalizeDiscovered([][2]string{{"openai", "gpt-6"}, {"openai", "gpt-5"}})
	buckets := gmBucketChannelGroups([]gmDiscoveredGroup{
		{groupID: 1, desired: mA, source: GroupMonitorPlazaGroupSource{ID: 1}},
		{groupID: 2, desired: mB, source: GroupMonitorPlazaGroupSource{ID: 2}},
		{groupID: 3, desired: mB, source: GroupMonitorPlazaGroupSource{ID: 3}},
	})
	if len(buckets) != 2 || len(buckets[0].groupIDs) != 2 || buckets[1].groupIDs[0] != 1 {
		t.Fatalf("unexpected buckets: %+v", buckets)
	}
}
