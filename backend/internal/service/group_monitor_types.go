package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// GroupMonitorRepository persists group-monitor settings, check batches, and
// 90-day check history in PostgreSQL. Implemented in internal/repository so the
// service layer stays free of direct SQL dependencies.
type GroupMonitorRepository interface {
	LoadSettingsJSON(ctx context.Context) ([]byte, error)
	SaveSettingsJSON(ctx context.Context, raw []byte) error
	RecoverInterrupted(ctx context.Context) error
	BeginBatch(ctx context.Context, scheduled bool, started int64, count int, immediate bool) (int64, error)
	AddCheck(ctx context.Context, r GroupMonitorRecord, batchID *int64, retentionCutoff int64) (bool, error)
	RequestLatestBatch(ctx context.Context, slot int64) (*int64, error)
	ClaimBatch(ctx context.Context, id int64) (started int64, records []GroupMonitorRecord, ok bool, err error)
	UpdateBatchPush(ctx context.Context, id int64, push string) error
	LatestScheduledBatch(ctx context.Context) (*GroupMonitorLatestBatch, error)
	ReadHistory(ctx context.Context, f GroupMonitorFilter, allowedIDs []int64, since int64) ([]GroupMonitorRecord, int64, int64, GroupMonitorStats, error)
	ReadRecentByGroups(ctx context.Context, groupIDs []int64, since int64) (map[int64][]GroupMonitorRecord, error)
	PruneOld(ctx context.Context, cutoff int64) error
}

func gmBadRequest(msg string) error {
	return infraerrors.BadRequest("GROUP_MONITOR_INVALID", msg)
}

func gmConflict(msg string) error {
	return infraerrors.Conflict("GROUP_MONITOR_CONFLICT", msg)
}

const GroupMonitorQuestion = `在一个黑色的袋子里放有三种口味的糖果，每种糖果有两种不同的形状（圆形和五角星形，不同的形状靠手感可以分辨）。现已知不同口味的糖和不同形状的数量统计如下表。参赛者需要在活动前决定摸出的糖果数目，那么，最少取出多少个糖果才能保证手中同时拥有不同形状的苹果味和桃子味的糖？（同时手中有圆形苹果味匹配五角星桃子味糖果，或者有圆形桃子味匹配五角星苹果味糖果都满足要求）
          苹果味 桃子味 西瓜味
圆形        7      9      8
五角星形    7      6      4

请简要写出关键推理步骤，最后一行必须严格按以下格式输出最终答案：
答案：<十进制整数>`

const (
	gmHourSeconds     int64 = 3600
	gmBeijingOffset   int64 = 8 * gmHourSeconds
	gmDaySeconds      int64 = 24 * gmHourSeconds
	gmRetentionDays   int64 = 90
	gmRetentionSecs   int64 = gmRetentionDays * gmDaySeconds
	gmPageSize        int64 = 25
	gmDefaultFirstHr        = 9
	gmDefaultLastHr         = 18
	gmDefaultModel          = "gpt-5.6-sol"
	gmDefaultAPI            = "responses"
	gmDefaultEffort         = "medium"
	gmKeyNamePrefix         = "sub2api-monitor-g"
)

var gmBeijingZone = time.FixedZone("Asia/Shanghai", int(gmBeijingOffset))

func gmTimeLabel(ts int64) string {
	return time.Unix(ts, 0).In(gmBeijingZone).Format("2006-01-02 15:04:05 北京时间")
}

func gmDefaultPushTimes() []string {
	out := make([]string, 0, 10)
	for h := 9; h <= 18; h++ {
		out = append(out, fmt.Sprintf("%02d:05", h))
	}
	return out
}

func gmClockSeconds(value string) (int64, bool) {
	t, err := time.Parse("15:04", value)
	if err != nil || t.Format("15:04") != value {
		return 0, false
	}
	return int64(t.Hour()*3600 + t.Minute()*60), true
}

func gmValidPushTimes(times []string) bool {
	for _, v := range times {
		if _, ok := gmClockSeconds(v); !ok {
			return false
		}
	}
	return true
}

func gmNextPush(times []string, after int64) int64 {
	midnight := gmFloorDiv(after+gmBeijingOffset, gmDaySeconds)*gmDaySeconds - gmBeijingOffset
	var best int64
	for _, s := range times {
		offset, ok := gmClockSeconds(s)
		if !ok {
			continue
		}
		t := midnight + offset
		if t <= after {
			t += gmDaySeconds
		}
		if best == 0 || t < best {
			best = t
		}
	}
	return best
}

func gmFloorDiv(a, b int64) int64 {
	q := a / b
	r := a % b
	if r < 0 {
		q--
	}
	return q
}

type GroupMonitorOptions struct {
	Enabled   bool   `json:"enabled"`
	Minutes   int64  `json:"minutes"`
	Model     string `json:"model"`
	API       string `json:"api"`
	Effort    string `json:"effort"`
	StartHour uint8  `json:"start_hour"`
	EndHour   uint8  `json:"end_hour"`
	Next      int64  `json:"next"`
}

func defaultGroupMonitorOptions() GroupMonitorOptions {
	return GroupMonitorOptions{
		Enabled:   false,
		Minutes:   60,
		Model:     gmDefaultModel,
		API:       gmDefaultAPI,
		Effort:    gmDefaultEffort,
		StartHour: gmDefaultFirstHr,
		EndHour:   gmDefaultLastHr,
		Next:      0,
	}
}

func (o *GroupMonitorOptions) RequestedEffort() string {
	if (o.API == "responses" || o.API == "chat") && o.Effort != "" && o.Effort != "auto" {
		return o.Effort
	}
	return ""
}

func (o *GroupMonitorOptions) ValidSchedule() bool {
	return o.StartHour <= o.EndHour &&
		o.EndHour < 24 &&
		o.Minutes >= 60 &&
		o.Minutes <= 1440 &&
		o.Minutes%60 == 0
}

func (o *GroupMonitorOptions) NextAfter(t int64) int64 {
	midnight := gmFloorDiv(t+gmBeijingOffset, gmDaySeconds)*gmDaySeconds - gmBeijingOffset
	start := midnight + int64(o.StartHour)*gmHourSeconds
	end := midnight + int64(o.EndHour)*gmHourSeconds
	if t < start {
		return start
	}
	step := o.Minutes * 60
	next := start + ((t-start)/step+1)*step
	if next <= end {
		return next
	}
	return start + gmDaySeconds
}

func (o *GroupMonitorOptions) Realign(t int64) {
	if o.Effort == "" {
		o.Effort = gmDefaultEffort
	}
	if !o.ValidSchedule() {
		o.Minutes = 60
		o.StartHour = gmDefaultFirstHr
		o.EndHour = gmDefaultLastHr
	}
	if !o.Enabled {
		o.Next = 0
	} else if o.Next < t-59 || o.Next > t+gmDaySeconds || o.NextAfter(o.Next-1) != o.Next {
		o.Next = o.NextAfter(t)
	}
}

func (o *GroupMonitorOptions) Advance(t int64) bool {
	if !o.Enabled || o.Next > t {
		return false
	}
	due := o.Next > t-60 && o.NextAfter(o.Next-1) == o.Next
	o.Next = o.NextAfter(t)
	return due
}

const (
	gmDefaultWeChatPadURL = "http://127.0.0.1:18062"
	gmLegacySelkiesURL    = "https://wechat-selkies:3001"
)

type GroupMonitorWeChatSettings struct {
	URL            string   `json:"url"`
	AccessToken    string   `json:"access_token,omitempty"`
	AccessTokenEnc string   `json:"access_token_enc,omitempty"`
	Recipient      string   `json:"recipient"`
	Enabled        bool     `json:"enabled"`
	Times          []string `json:"times"`
}

type GroupMonitorWeChatPublic struct {
	URL            string   `json:"url"`
	Recipient      string   `json:"recipient"`
	Enabled        bool     `json:"enabled"`
	Times          []string `json:"times"`
	HasAccessToken bool     `json:"has_access_token"`
}

type GroupMonitorWeChatVerifyResult struct {
	Online     bool   `json:"online"`
	WxID       string `json:"wxid,omitempty"`
	NickName   string `json:"nick_name,omitempty"`
	LoginState string `json:"login_state,omitempty"`
}

func (s *GroupMonitorWeChatSettings) Public() GroupMonitorWeChatPublic {
	times := s.Times
	if times == nil {
		times = []string{}
	}
	return GroupMonitorWeChatPublic{
		URL:            s.URL,
		Recipient:      s.Recipient,
		Enabled:        s.Enabled,
		Times:          append([]string(nil), times...),
		HasAccessToken: s.AccessToken != "" || s.AccessTokenEnc != "",
	}
}

func (s *GroupMonitorWeChatSettings) Validate(plainToken string) error {
	if !gmValidPushTimes(s.Times) {
		return errors.New("推送时间需为 24 小时制的 HH:MM")
	}
	for _, r := range s.Recipient {
		if unicode.IsControl(r) {
			return errors.New("接收人不能包含控制字符")
		}
	}
	if len([]rune(s.Recipient)) > 128 || (s.Enabled && s.Recipient == "") {
		return errors.New("请填写微信接收人（wxid、群聊 ID、filehelper 或联系人/群聊全名）")
	}
	for _, r := range plainToken {
		if unicode.IsControl(r) {
			return errors.New("Access Token 不能包含控制字符")
		}
	}
	u, err := url.Parse(s.URL)
	if err != nil {
		return errors.New("WeChatPadPro 地址无效")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return errors.New("请填写有效的 WeChatPadPro HTTP/HTTPS 根地址（如 http://127.0.0.1:18062）")
	}
	return nil
}

type GroupMonitorPlazaSettings struct {
	Enabled bool `json:"enabled"`
}

type GroupMonitorProbeSyncSettings struct {
	Enabled bool `json:"enabled"`
}

type gmStoredConfig struct {
	Options     map[int64]GroupMonitorOptions `json:"options"`
	WeChat      GroupMonitorWeChatSettings    `json:"wechat"`
	NextPush    int64                         `json:"next_push"`
	Plaza       GroupMonitorPlazaSettings     `json:"plaza"`
	PlazaSynced int64                         `json:"plaza_synced"`
	ProbeSync   GroupMonitorProbeSyncSettings `json:"probe_sync"`
	ProbeSynced int64                         `json:"probe_synced"`
}

func defaultGMStoredConfig() gmStoredConfig {
	return gmStoredConfig{
		Options: map[int64]GroupMonitorOptions{},
		WeChat: GroupMonitorWeChatSettings{
			URL:   gmDefaultWeChatPadURL,
			Times: gmDefaultPushTimes(),
		},
	}
}

type GroupMonitorGroupView struct {
	ID       int64               `json:"id"`
	Name     string              `json:"name"`
	Platform string              `json:"platform"`
	KeyID    *int64              `json:"key_id"`
	Options  GroupMonitorOptions `json:"options"`
	Running  bool                `json:"running"`
}

type GroupMonitorRecord struct {
	ID        int64   `json:"id"`
	Group     int64   `json:"group"`
	Name      string  `json:"name"`
	Time      int64   `json:"time"`
	Model     string  `json:"model"`
	API       string  `json:"api"`
	Effort    *string `json:"effort"`
	Scheduled bool    `json:"scheduled"`
	Status    string  `json:"status"`
	Answer    string  `json:"answer"`
	Reasoning string  `json:"reasoning,omitempty"`
	FullReply string  `json:"full_reply,omitempty"`
	MS        int64   `json:"ms"`
	Push      string  `json:"push"`
}

type GroupMonitorCounts struct {
	OK       int64    `json:"ok"`
	Degraded int64    `json:"degraded"`
	Error    int64    `json:"error"`
	Valid    int64    `json:"valid"`
	Rate     *float64 `json:"rate"`
}

func (c *GroupMonitorCounts) Finalize() {
	c.Valid = c.OK + c.Degraded
	if c.Valid > 0 {
		r := float64(c.Degraded) / float64(c.Valid)
		c.Rate = &r
	}
}

func (c GroupMonitorCounts) ForStatus(status string) int64 {
	switch status {
	case "ok":
		return c.OK
	case "degraded":
		return c.Degraded
	case "error":
		return c.Error
	default:
		return c.OK + c.Degraded + c.Error
	}
}

type GroupMonitorGroupStats struct {
	Counts GroupMonitorCounts `json:"counts"`
	Latest GroupMonitorRecord `json:"latest"`
}

type GroupMonitorStats struct {
	Days   int                              `json:"days"`
	Total  GroupMonitorCounts               `json:"total"`
	Groups map[int64]GroupMonitorGroupStats `json:"groups"`
}

type GroupMonitorLatestBatch struct {
	Started int64  `json:"started"`
	Count   int    `json:"count"`
	Status  string `json:"status"`
}

type GroupMonitorPlazaModelItem struct {
	Platform string `json:"platform"`
	Model    string `json:"model"`
}

type GroupMonitorPlazaGroupSource struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Platform string  `json:"platform"`
	Source   string  `json:"source"`
	Count    int     `json:"count"`
	Error    *string `json:"error"`
}

type GroupMonitorPlazaChannelSync struct {
	ID         int64                          `json:"id"`
	Name       string                         `json:"name"`
	Action     string                         `json:"action"`
	Groups     []GroupMonitorPlazaGroupSource `json:"groups"`
	Existing   int                            `json:"existing"`
	FinalCount int                            `json:"final_count"`
	Added      []GroupMonitorPlazaModelItem   `json:"added"`
	Removed    []GroupMonitorPlazaModelItem   `json:"removed"`
	Updated    bool                           `json:"updated"`
	Error      *string                        `json:"error"`
}

type GroupMonitorPlazaUnboundGroup struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Reason   string `json:"reason"`
}

type GroupMonitorPlazaReport struct {
	Time            int64                           `json:"time"`
	DryRun          bool                            `json:"dry_run"`
	Scheduled       bool                            `json:"scheduled"`
	SyncedChannels  int                             `json:"synced_channels"`
	CreatedChannels int                             `json:"created_channels"`
	AddedModels     int                             `json:"added_models"`
	RemovedModels   int                             `json:"removed_models"`
	Channels        []GroupMonitorPlazaChannelSync  `json:"channels"`
	UnboundGroups   []GroupMonitorPlazaUnboundGroup `json:"unbound_groups"`
	Errors          []string                        `json:"errors"`
}

type GroupMonitorPlazaState struct {
	Enabled bool                     `json:"enabled"`
	Synced  int64                    `json:"synced"`
	Running bool                     `json:"running"`
	Report  *GroupMonitorPlazaReport `json:"report"`
}

type GroupMonitorProbeSyncItem struct {
	MonitorID    int64    `json:"monitor_id"`
	GroupID      int64    `json:"group_id"`
	GroupName    string   `json:"group_name"`
	MonitorName  string   `json:"monitor_name"`
	Platform     string   `json:"platform"`
	Provider     string   `json:"provider"`
	Action       string   `json:"action"` // create | update | delete | unchanged | skip
	Source       string   `json:"source"` // key | accounts | stale | error
	PrevModel    string   `json:"prev_model,omitempty"`
	Model        string   `json:"model,omitempty"`
	LockedFields []string `json:"locked_fields"`
	Changed      []string `json:"changed"`
	Updated      bool     `json:"updated"`
	Error        *string  `json:"error,omitempty"`
}

type GroupMonitorProbeSyncSkipped struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	Platform  string `json:"platform"`
	Reason    string `json:"reason"`
}

type GroupMonitorProbeSyncReport struct {
	Time           int64                          `json:"time"`
	DryRun         bool                           `json:"dry_run"`
	Scheduled      bool                           `json:"scheduled"`
	CreatedCount   int                            `json:"created_count"`
	UpdatedCount   int                            `json:"updated_count"`
	DeletedCount   int                            `json:"deleted_count"`
	UnchangedCount int                            `json:"unchanged_count"`
	SkippedCount   int                            `json:"skipped_count"`
	Items          []GroupMonitorProbeSyncItem    `json:"items"`
	SkippedGroups  []GroupMonitorProbeSyncSkipped `json:"skipped_groups"`
	Errors         []string                       `json:"errors"`
}

type GroupMonitorProbeSyncState struct {
	Enabled bool                         `json:"enabled"`
	Synced  int64                        `json:"synced"`
	Running bool                         `json:"running"`
	Report  *GroupMonitorProbeSyncReport `json:"report"`
}

type GroupMonitorState struct {
	Groups      []GroupMonitorGroupView    `json:"groups"`
	Records     []GroupMonitorRecord       `json:"records"`
	Page        int64                      `json:"page"`
	Total       int64                      `json:"total"`
	Stats       GroupMonitorStats          `json:"stats"`
	WeChat      GroupMonitorWeChatPublic   `json:"wechat"`
	NextPush    int64                      `json:"next_push"`
	LatestBatch *GroupMonitorLatestBatch   `json:"latest_batch"`
	Plaza       GroupMonitorPlazaState     `json:"plaza"`
	ProbeSync   GroupMonitorProbeSyncState `json:"probe_sync"`
	Question    string                     `json:"question"`
}

type GroupMonitorFilter struct {
	Days   int
	Group  *int64
	Status string
	Page   int
}

func (f *GroupMonitorFilter) Validate() error {
	if f.Days == 0 {
		f.Days = 1
	}
	if !slices.Contains([]int{1, 7, 30, 90}, f.Days) {
		return errors.New("统计范围或状态无效")
	}
	if f.Status != "" && !slices.Contains([]string{"ok", "degraded", "error"}, f.Status) {
		return errors.New("统计范围或状态无效")
	}
	if f.Page < 0 {
		f.Page = 0
	}
	return nil
}

type GroupMonitorOptionInput struct {
	Enabled   bool   `json:"enabled"`
	Minutes   int64  `json:"minutes"`
	Model     string `json:"model"`
	API       string `json:"api"`
	Effort    string `json:"effort"`
	StartHour *uint8 `json:"start_hour"`
	EndHour   *uint8 `json:"end_hour"`
}

type GroupMonitorWeChatInput struct {
	URL              string   `json:"url"`
	AccessToken      string   `json:"access_token"`
	ClearAccessToken bool     `json:"clear_access_token"`
	Recipient        string   `json:"recipient"`
	Enabled          bool     `json:"enabled"`
	Times            []string `json:"times"`
}

type GroupMonitorProvisionResult struct {
	Created int      `json:"created"`
	Skipped int      `json:"skipped"`
	Names   []string `json:"names"`
}

func gmShortGroupName(name string) string {
	before, _, _ := strings.Cut(name, "⭐")
	trimmed := strings.TrimSpace(before)
	if trimmed == "" {
		return strings.TrimSpace(name)
	}
	return trimmed
}

func gmStripOpenAIPrefix(name string) string {
	short := gmShortGroupName(name)
	for _, sep := range []string{"-", "–", "—", "－"} {
		if prefix, rest, ok := strings.Cut(short, sep); ok {
			if strings.EqualFold(strings.TrimSpace(prefix), "openai") && strings.TrimSpace(rest) != "" {
				return strings.TrimSpace(rest)
			}
		}
	}
	return short
}

func gmValidModelName(model string) bool {
	if len(model) > 160 || strings.Contains(model, "..") {
		return false
	}
	for i := 0; i < len(model); i++ {
		b := model[i]
		ok := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') ||
			b == '.' || b == '_' || b == '-' || b == ':' || b == '/'
		if !ok {
			return false
		}
	}
	return true
}

func extractGroupMonitorAnswer(raw []byte) (string, error) {
	ans, _, _, err := extractGroupMonitorAnswerDetailed(raw)
	return ans, err
}

func extractGroupMonitorAnswerDetailed(raw []byte) (answer, reasoning, fullReply string, err error) {
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		return "", "", "", errors.New("返回格式错误")
	}
	if body["status"] == "incomplete" || body["status"] == "failed" || body["stop_reason"] == "max_tokens" {
		return "", "", "", errors.New("模型输出不完整")
	}
	if choices, ok := body["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok && first["finish_reason"] == "length" {
			return "", "", "", errors.New("模型输出不完整")
		}
	}
	if cands, ok := body["candidates"].([]any); ok && len(cands) > 0 {
		if first, ok := cands[0].(map[string]any); ok && first["finishReason"] == "MAX_TOKENS" {
			return "", "", "", errors.New("模型输出不完整")
		}
	}

	var text strings.Builder
	var reasonBuf strings.Builder
	var direct string
	if choices, ok := body["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if msg, ok := first["message"].(map[string]any); ok {
				if s, ok := msg["content"].(string); ok {
					direct = s
				}
				if rs, ok := msg["reasoning_content"].(string); ok && strings.TrimSpace(rs) != "" {
					reasonBuf.WriteString(strings.TrimSpace(rs))
				} else if rs, ok := msg["reasoning"].(string); ok && strings.TrimSpace(rs) != "" {
					reasonBuf.WriteString(strings.TrimSpace(rs))
				}
			}
		}
	}
	if direct == "" {
		if s, ok := body["output_text"].(string); ok {
			direct = s
		}
	}
	appendReason := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if reasonBuf.Len() > 0 {
			reasonBuf.WriteString("\n")
		}
		reasonBuf.WriteString(s)
	}
	collectReasonParts := func(v any) {
		arr, ok := v.([]any)
		if !ok {
			return
		}
		for _, item := range arr {
			p, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if s, ok := p["text"].(string); ok {
				appendReason(s)
			}
		}
	}
	addParts := func(v any) {
		arr, ok := v.([]any)
		if !ok {
			return
		}
		for _, item := range arr {
			p, ok := item.(map[string]any)
			if !ok {
				continue
			}
			typ, hasType := p["type"]
			thought, _ := p["thought"].(bool)
			if thought || typ == "thinking" {
				if s, ok := p["thinking"].(string); ok {
					appendReason(s)
				} else if s, ok := p["text"].(string); ok {
					appendReason(s)
				}
				continue
			}
			typeOK := !hasType || typ == nil || typ == "text" || typ == "output_text"
			if typeOK {
				if s, ok := p["text"].(string); ok {
					text.WriteString(s)
				}
			}
		}
	}
	if outputs, ok := body["output"].([]any); ok {
		for _, item := range outputs {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if m["type"] == "reasoning" {
				collectReasonParts(m["summary"])
				collectReasonParts(m["content"])
			} else if m["type"] == "message" && direct == "" {
				addParts(m["content"])
			}
		}
	}
	if direct != "" {
		text.WriteString(direct)
	} else {
		addParts(body["content"])
		if cands, ok := body["candidates"].([]any); ok && len(cands) > 0 {
			if first, ok := cands[0].(map[string]any); ok {
				if content, ok := first["content"].(map[string]any); ok {
					addParts(content["parts"])
				}
			}
		}
	}

	fullReply = truncateRunes(strings.TrimSpace(text.String()), iqLiveMaxReplyRunes)
	reasoning = truncateRunes(strings.TrimSpace(reasonBuf.String()), iqLiveMaxReasoningRunes)
	if fullReply == "" {
		return "", reasoning, "", errors.New("模型未返回答案")
	}

	if extracted := extractIntegerAnswer(fullReply); extracted != "" {
		answer = extracted
	} else {
		answer = strings.TrimSpace(fullReply)
		answer = strings.TrimLeft(answer, "*`\n")
		answer = strings.TrimRight(answer, "*`。！!.\n")
		answer = strings.TrimSpace(answer)
		if runes := []rune(answer); len(runes) > 500 {
			answer = string(runes[:500])
		}
	}
	if answer == "" {
		return "", reasoning, fullReply, errors.New("模型未返回答案")
	}
	return answer, reasoning, fullReply, nil
}

func formatGroupMonitorReport(started int64, records []GroupMonitorRecord) string {
	var okCount, badCount int
	for _, r := range records {
		switch r.Status {
		case "ok":
			okCount++
		case "degraded":
			badCount++
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "智算糖果题测智\n没降智 %d · 降智 %d\n", okCount, badCount)
	for _, r := range records {
		var label string
		switch r.Status {
		case "ok":
			label = "没降智"
		case "degraded":
			label = "降智"
		default:
			continue
		}
		name := gmStripOpenAIPrefix(r.Name)
		ans := strings.Join(strings.Fields(r.Answer), " ")
		runes := []rune(ans)
		if len(runes) > 60 {
			ans = string(runes[:60])
		}
		fmt.Fprintf(&sb, "\n%s\n%s · %s\n", name, label, ans)
	}
	sb.WriteByte('\n')
	sb.WriteString(gmTimeLabel(started))
	return strings.TrimRight(sb.String(), "\n")
}

func normalizePushTimes(times []string) []string {
	set := make(map[string]struct{}, len(times))
	out := make([]string, 0, len(times))
	for _, t := range times {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, dup := set[t]; dup {
			continue
		}
		set[t] = struct{}{}
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}
