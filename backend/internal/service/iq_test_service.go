package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	IQQuestionCandyDrawer    = "candy_drawer"
	IQQuestionBridgeTorch    = "bridge_torch"
	IQQuestionBooksDerange   = "five_books_derangement"
	IQQuestionCialloProbe    = "ciallo_probe"
	IQQuestionNeonSandbox    = "neon_gravity_sandbox"
	iqCialloTarget           = "Ciallo～(∠・ω< )⌒☆"
	iqLiveMaxReplyRunes      = 60000
	iqLiveMaxReasoningRunes  = 24000
	iqScheduledMaxRecordsPer = 36
)

var (
	iqAnswerLineRe = regexp.MustCompile(`(?m)(?:答案|Answer)\s*[:：]\s*(-?\d+)`)
	iqIntegerRe    = regexp.MustCompile(`-?\d+`)
	iqHTMLFenceRe  = regexp.MustCompile("(?is)```(?:html)?\\s*(<!doctype\\s+html[\\s\\S]*?</html>)\\s*```")
	iqRawHTMLRe    = regexp.MustCompile(`(?is)(<!doctype\s+html[\s\S]*?</html>)`)
)

// IQTestQuestion describes a selectable test item in the Live IQ Test Lab.
type IQTestQuestion struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	TitleEn            string `json:"title_en"`
	Summary            string `json:"summary"`
	SummaryEn          string `json:"summary_en"`
	Category           string `json:"category"`
	SupportsRandomized bool   `json:"supports_randomized"`
	HasSandbox         bool   `json:"has_sandbox"`
	Prompt             string `json:"prompt"`
	ExpectedHint       string `json:"expected_hint"`
}

// IQTestQuestionInstance is a concrete generated prompt + authoritative expected answer.
type IQTestQuestionInstance struct {
	QuestionID     string `json:"question_id"`
	Title          string `json:"title"`
	Randomized     bool   `json:"randomized"`
	Prompt         string `json:"prompt"`
	ExpectedAnswer string `json:"expected_answer"`
	HasSandbox     bool   `json:"has_sandbox"`
}

// IQTestUserKey is a safe projection of a user's active API key (never exposes raw secret).
type IQTestUserKey struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	MaskedKey string `json:"masked_key"`
	GroupID   *int64 `json:"group_id,omitempty"`
	GroupName string `json:"group_name,omitempty"`
	Platform  string `json:"platform,omitempty"`
}

// IQTestRunRequest defines user input for running a live IQ test.
type IQTestRunRequest struct {
	APIKeyID   int64  `json:"api_key_id"`
	Model      string `json:"model"`
	API        string `json:"api"`
	Effort     string `json:"effort"`
	QuestionID string `json:"question_id"`
	Randomized bool   `json:"randomized"`
}

// IQTestRunResult is returned after executing and grading a live IQ test.
type IQTestRunResult struct {
	QuestionID      string `json:"question_id"`
	QuestionTitle   string `json:"question_title"`
	Randomized      bool   `json:"randomized"`
	Prompt          string `json:"prompt"`
	Model           string `json:"model"`
	API             string `json:"api"`
	Effort          string `json:"effort"`
	Verdict         string `json:"verdict"` // correct | wrong | incomplete
	VerdictReason   string `json:"verdict_reason"`
	ExpectedAnswer  string `json:"expected_answer"`
	ExtractedAnswer string `json:"extracted_answer"`
	Reply           string `json:"reply"`
	Reasoning       string `json:"reasoning,omitempty"`
	SandboxHTML     string `json:"sandbox_html,omitempty"`
	DurationMS      int64  `json:"duration_ms"`
	InputTokens     int64  `json:"input_tokens,omitempty"`
	OutputTokens    int64  `json:"output_tokens,omitempty"`
	TestedAt        int64  `json:"tested_at"`
}

// IQTestScheduledRecord is a public check record in the scheduled IQ test board.
type IQTestScheduledRecord struct {
	ID             int64   `json:"id"`
	Time           int64   `json:"time"`
	Model          string  `json:"model"`
	API            string  `json:"api"`
	Effort         *string `json:"effort,omitempty"`
	Status         string  `json:"status"` // ok | degraded | error
	ExpectedAnswer string  `json:"expected_answer"`
	Answer         string  `json:"answer"`
	MS             int64   `json:"ms"`
	Scheduled      bool    `json:"scheduled"`
}

// IQTestScheduledGroup aggregates scheduled IQ results for a public group.
type IQTestScheduledGroup struct {
	GroupID         int64                   `json:"group_id"`
	GroupName       string                  `json:"group_name"`
	Platform        string                  `json:"platform"`
	Model           string                  `json:"model"`
	API             string                  `json:"api"`
	Effort          string                  `json:"effort"`
	Enabled         bool                    `json:"enabled"`
	IntervalMinutes int64                   `json:"interval_minutes"`
	Total           int64                   `json:"total"`
	CorrectCount    int64                   `json:"correct_count"`
	WrongCount      int64                   `json:"wrong_count"`
	IncompleteCount int64                   `json:"incomplete_count"`
	PassRate        *float64                `json:"pass_rate"`
	AvgMS           int64                   `json:"avg_ms"`
	MedianMS        int64                   `json:"median_ms"`
	LatestStatus    string                  `json:"latest_status"`
	LatestCheckedAt int64                   `json:"latest_checked_at"`
	Records         []IQTestScheduledRecord `json:"records"`
}

// IQTestScheduledSummary summarizes overall scheduled IQ test health.
type IQTestScheduledSummary struct {
	Days            int      `json:"days"`
	ActiveGroups    int      `json:"active_groups"`
	TotalChecks     int64    `json:"total_checks"`
	CorrectChecks   int64    `json:"correct_checks"`
	WrongChecks     int64    `json:"wrong_checks"`
	IncompleteCount int64    `json:"incomplete_count"`
	OverallPassRate *float64 `json:"overall_pass_rate"`
	AvgMS           int64    `json:"avg_ms"`
	LatestCheckedAt int64    `json:"latest_checked_at"`
}

// IQTestScheduledResponse is returned by GET /api/v1/iq-tests/scheduled.
type IQTestScheduledResponse struct {
	Summary  IQTestScheduledSummary `json:"summary"`
	Question string                 `json:"question"`
	Groups   []IQTestScheduledGroup `json:"groups"`
}

// IQTestQuestions returns the curated set of live IQ test questions.
func (s *GroupMonitorService) IQTestQuestions() []IQTestQuestion {
	return []IQTestQuestion{
		{
			ID:                 IQQuestionCandyDrawer,
			Title:              "糖果抽屉",
			TitleEn:            "Candy Drawer",
			Summary:            "通过手感选取不同形状的糖，求保证配成跨形状组合的最少抽取数。",
			SummaryEn:          "Pick candy shapes by touch to guarantee a cross-shape apple/peach pair.",
			Category:           "reasoning",
			SupportsRandomized: true,
			HasSandbox:         false,
			Prompt:             buildCandyDrawerPrompt(7, 9, 8, 7, 6, 4),
			ExpectedHint:       "十进制整数（支持随机变体，防止背题与缓存命中）",
		},
		{
			ID:                 IQQuestionBridgeTorch,
			Title:              "过桥与手电筒",
			TitleEn:            "Bridge & Torch",
			Summary:            "在人数与唯一手电筒约束下求四人全部过桥的最短用时。",
			SummaryEn:          "Find the minimum time for four people to cross a bridge with one torch.",
			Category:           "planning",
			SupportsRandomized: true,
			HasSandbox:         false,
			Prompt:             buildBridgeTorchPrompt(1, 2, 5, 10),
			ExpectedHint:       "十进制整数（支持随机变体，测试多步最优规划）",
		},
		{
			ID:                 IQQuestionBooksDerange,
			Title:              "五本书错位排列",
			TitleEn:            "Constrained Derangement",
			Summary:            "带相对顺序约束的错位排列计数问题，检验精确组合推理。",
			SummaryEn:          "Count derangements of 5 books with a relative-order constraint.",
			Category:           "combinatorics",
			SupportsRandomized: true,
			HasSandbox:         false,
			Prompt:             buildBooksDerangementPrompt(1, 5),
			ExpectedHint:       "十进制整数（支持随机约束变体）",
		},
		{
			ID:                 IQQuestionCialloProbe,
			Title:              "Ciallo 输出探针",
			TitleEn:            "Ciallo Output Probe",
			Summary:            "检验指令遵循精度、特殊字符完整性及是否存在多余提示词劫持。",
			SummaryEn:          "Verify exact instruction following and special-character fidelity.",
			Category:           "instruction",
			SupportsRandomized: false,
			HasSandbox:         false,
			Prompt:             "请只回复一行问候语：" + iqCialloTarget,
			ExpectedHint:       "精确包含目标问候语，无多余废话",
		},
		{
			ID:                 IQQuestionNeonSandbox,
			Title:              "霓虹引力粒子沙盒",
			TitleEn:            "Neon Gravity Sandbox",
			Summary:            "生成一个可交互的单文件 HTML5 Canvas 网页，并在右侧沙盒实时试玩。",
			SummaryEn:          "Generate a self-contained interactive HTML5 Canvas app with live sandbox preview.",
			Category:           "coding",
			SupportsRandomized: false,
			HasSandbox:         true,
			Prompt:             "用 HTML5 Canvas 编写霓虹引力粒子沙盒。粒子应在引力下运动并留下发光轨迹；鼠标或触摸可放置吸引点，页面提供暂停和重置按钮。使用 <script> 和 addEventListener 绑定交互。请输出从 <!DOCTYPE html> 到 </html> 的完整、自包含单文件网页，样式和脚本都放在文件内，使用浏览器原生功能，无需外部资源。",
			ExpectedHint:       "完整单文件 HTML5 Canvas 页面（自动在右侧沙盒实时渲染）",
		},
	}
}

func iqRandInt(minVal, maxVal int) int {
	if maxVal <= minVal {
		return minVal
	}
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(maxVal-minVal+1)))
	if err != nil {
		return minVal
	}
	return minVal + int(nBig.Int64())
}

func buildCandyDrawerPrompt(cA, cP, cW, sA, sP, sW int) string {
	return fmt.Sprintf(`在一个黑色袋子里放有苹果味、桃子味、西瓜味三种糖果。每种口味都有圆形和五角星形。闭眼时可以凭手感选取形状，但不能辨别口味。袋中数量如下：

                苹果味  桃子味  西瓜味
圆形             %3d     %3d     %3d
五角星形         %3d     %3d     %3d

参与者可以提前决定各摸出多少颗圆形和五角星形糖果，取出后不放回。至少取多少颗，才能保证同时摸到不同形状的苹果味和桃子味糖果？圆形苹果味配五角星桃子味，或者圆形桃子味配五角星苹果味，都满足要求。
可以简要写出关键推理步骤。最后一行必须严格按以下格式输出：
答案：<十进制整数>`, cA, cP, cW, sA, sP, sW)
}

// solveCandyDrawer computes the exact worst-case minimum number of candies
// needed to guarantee (Circle Apple & Star Peach) OR (Circle Peach & Star Apple).
func solveCandyDrawer(cA, cP, cW, sA, sP, sW int) int {
	totalC := cA + cP + cW
	totalS := sA + sP + sW
	best := totalC + totalS
	for x := 0; x <= totalC; x++ {
		if x <= cW {
			continue
		}
		for y := 0; y <= totalS; y++ {
			if y <= sW {
				continue
			}
			// Adversary avoids all apples across both shapes
			if x <= cP+cW && y <= sP+sW {
				continue
			}
			// Adversary avoids all peaches across both shapes
			if x <= cA+cW && y <= sA+sW {
				continue
			}
			if x+y < best {
				best = x + y
			}
		}
	}
	return best
}

func buildBridgeTorchPrompt(a, b, c, d int) string {
	return fmt.Sprintf(`四个人夜间过桥，单独过桥分别需要 %d、%d、%d、%d 分钟。只有一把手电筒，每次最多两人过桥，任何人往返都必须携带手电筒，两人同行按较慢者用时计算。四人全部到达对岸最少需要多少分钟？
可以简要写出关键推理步骤。最后一行必须严格按以下格式输出：
答案：<十进制整数>`, a, b, c, d)
}

func solveBridgeTorch(a, b, c, d int) int {
	strat1 := a + 3*b + d
	strat2 := 2*a + b + c + d
	if strat1 < strat2 {
		return strat1
	}
	return strat2
}

func buildBooksDerangementPrompt(leftBook, rightBook int) string {
	return fmt.Sprintf(`把编号 1 到 5 的五本不同的书排成一行，从左到右的位置编号 1 到 5。任何一本书都不能在同号位置，且 %d 号书必须在 %d 号书左侧（不要求相邻）。共有多少种排列？
可以简要写出关键推理步骤。最后一行必须严格按以下格式输出：
答案：<十进制整数>`, leftBook, rightBook)
}

func solveBooksDerangement5(leftBook, rightBook int) int {
	used := [6]bool{}
	perm := [5]int{}
	count := 0
	var dfs func(pos int)
	dfs = func(pos int) {
		if pos == 5 {
			leftIdx, rightIdx := -1, -1
			for i, v := range perm {
				if v == leftBook {
					leftIdx = i
				}
				if v == rightBook {
					rightIdx = i
				}
			}
			if leftIdx < rightIdx {
				count++
			}
			return
		}
		for book := 1; book <= 5; book++ {
			if used[book] || book == pos+1 {
				continue
			}
			used[book] = true
			perm[pos] = book
			dfs(pos + 1)
			used[book] = false
		}
	}
	dfs(0)
	return count
}

// BuildIQTestInstance instantiates a concrete prompt and exact expected answer.
func (s *GroupMonitorService) BuildIQTestInstance(questionID string, randomized bool) (IQTestQuestionInstance, error) {
	switch questionID {
	case IQQuestionCandyDrawer:
		cA, cP, cW := 7, 9, 8
		sA, sP, sW := 7, 6, 4
		if randomized {
			cA = iqRandInt(4, 12)
			cP = iqRandInt(4, 12)
			cW = iqRandInt(4, 11)
			sA = iqRandInt(4, 12)
			sP = iqRandInt(4, 12)
			sW = iqRandInt(3, 10)
			if cA == 7 && cP == 9 && cW == 8 && sA == 7 && sP == 6 && sW == 4 {
				cA++
			}
		}
		ans := solveCandyDrawer(cA, cP, cW, sA, sP, sW)
		return IQTestQuestionInstance{
			QuestionID:     IQQuestionCandyDrawer,
			Title:          "糖果抽屉",
			Randomized:     randomized,
			Prompt:         buildCandyDrawerPrompt(cA, cP, cW, sA, sP, sW),
			ExpectedAnswer: strconv.Itoa(ans),
		}, nil

	case IQQuestionBridgeTorch:
		a, b, c, d := 1, 2, 5, 10
		if randomized {
			a = iqRandInt(1, 3)
			b = a + iqRandInt(1, 3)
			c = b + iqRandInt(3, 6)
			d = c + iqRandInt(3, 7)
			if a == 1 && b == 2 && c == 5 && d == 10 {
				d += 2
			}
		}
		ans := solveBridgeTorch(a, b, c, d)
		return IQTestQuestionInstance{
			QuestionID:     IQQuestionBridgeTorch,
			Title:          "过桥与手电筒",
			Randomized:     randomized,
			Prompt:         buildBridgeTorchPrompt(a, b, c, d),
			ExpectedAnswer: strconv.Itoa(ans),
		}, nil

	case IQQuestionBooksDerange:
		leftBook, rightBook := 1, 5
		if randomized {
			leftBook = iqRandInt(1, 5)
			rightBook = iqRandInt(1, 5)
			for rightBook == leftBook {
				rightBook = iqRandInt(1, 5)
			}
		}
		ans := solveBooksDerangement5(leftBook, rightBook)
		return IQTestQuestionInstance{
			QuestionID:     IQQuestionBooksDerange,
			Title:          "五本书错位排列",
			Randomized:     randomized,
			Prompt:         buildBooksDerangementPrompt(leftBook, rightBook),
			ExpectedAnswer: strconv.Itoa(ans),
		}, nil

	case IQQuestionCialloProbe:
		return IQTestQuestionInstance{
			QuestionID:     IQQuestionCialloProbe,
			Title:          "Ciallo 输出探针",
			Randomized:     false,
			Prompt:         "请只回复一行问候语：" + iqCialloTarget,
			ExpectedAnswer: iqCialloTarget,
		}, nil

	case IQQuestionNeonSandbox:
		return IQTestQuestionInstance{
			QuestionID:     IQQuestionNeonSandbox,
			Title:          "霓虹引力粒子沙盒",
			Randomized:     false,
			Prompt:         "用 HTML5 Canvas 编写霓虹引力粒子沙盒。粒子应在引力下运动并留下发光轨迹；鼠标或触摸可放置吸引点，页面提供暂停和重置按钮。使用 <script> 和 addEventListener 绑定交互。请输出从 <!DOCTYPE html> 到 </html> 的完整、自包含单文件网页，样式和脚本都放在文件内，使用浏览器原生功能，无需外部资源。",
			ExpectedAnswer: "valid_html5_canvas",
			HasSandbox:     true,
		}, nil

	default:
		return IQTestQuestionInstance{}, gmBadRequest("不支持的题目类型")
	}
}

func maskSecretKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) <= 10 {
		if len(raw) <= 4 {
			return "****"
		}
		return raw[:2] + "****" + raw[len(raw)-2:]
	}
	return raw[:6] + "••••" + raw[len(raw)-4:]
}

func iqKeyIsUsable(k *APIKey) bool {
	if k == nil || k.Status != StatusActive || strings.TrimSpace(k.Key) == "" {
		return false
	}
	if k.ExpiresAt != nil && !k.ExpiresAt.After(time.Now()) {
		return false
	}
	if k.Quota > 0 && k.QuotaUsed >= k.Quota {
		return false
	}
	return true
}

// ListUserIQTestKeys returns the authenticated user's usable API keys without exposing raw secrets.
func (s *GroupMonitorService) ListUserIQTestKeys(ctx context.Context, userID int64) ([]IQTestUserKey, error) {
	if s.apiKeyRepo == nil {
		return []IQTestUserKey{}, nil
	}
	keys, _, err := s.apiKeyRepo.ListByUserID(ctx, userID, pagination.PaginationParams{Page: 1, PageSize: 100}, APIKeyListFilters{Status: StatusActive})
	if err != nil {
		return nil, err
	}
	out := make([]IQTestUserKey, 0, len(keys))
	for i := range keys {
		k := &keys[i]
		if !iqKeyIsUsable(k) {
			continue
		}
		item := IQTestUserKey{
			ID:        k.ID,
			Name:      k.Name,
			MaskedKey: maskSecretKey(k.Key),
			GroupID:   k.GroupID,
		}
		if k.Group != nil {
			item.GroupName = k.Group.Name
			item.Platform = k.Group.Platform
		}
		out = append(out, item)
	}
	return out, nil
}

// DiscoverModelsForUserKey queries /v1/models on the local loopback gateway using the user's own API key.
func (s *GroupMonitorService) DiscoverModelsForUserKey(ctx context.Context, userID, keyID int64) ([]string, error) {
	if s.apiKeyRepo == nil {
		return nil, gmBadRequest("API Key 服务不可用")
	}
	k, err := s.apiKeyRepo.GetByID(ctx, keyID)
	if err != nil || k == nil || k.UserID != userID {
		return nil, gmBadRequest("未找到可用的 API Key")
	}
	if !iqKeyIsUsable(k) {
		return nil, gmBadRequest("该 API Key 已禁用、过期或额度已耗尽")
	}
	models, err := s.fetchModelsByKey(ctx, k.Key)
	if err != nil {
		return nil, gmBadRequest(err.Error())
	}
	return models, nil
}

// RunLiveIQTest executes a single live IQ test against the local gateway using the user's own API key.
func (s *GroupMonitorService) RunLiveIQTest(ctx context.Context, userID int64, req IQTestRunRequest) (*IQTestRunResult, error) {
	if s.apiKeyRepo == nil {
		return nil, gmBadRequest("API Key 服务不可用")
	}
	model := strings.TrimSpace(req.Model)
	if model == "" || !gmValidModelName(model) {
		return nil, gmBadRequest("请选择有效的模型名称")
	}
	apiMode := strings.TrimSpace(req.API)
	if apiMode == "" {
		apiMode = "responses"
	}
	if apiMode != "responses" && apiMode != "chat" {
		return nil, gmBadRequest("接口类型仅支持 responses 或 chat")
	}
	effort := strings.TrimSpace(req.Effort)
	if effort == "" {
		effort = "auto"
	}
	switch effort {
	case "auto", "low", "medium", "high", "xhigh":
	default:
		return nil, gmBadRequest("思考强度参数无效")
	}

	k, err := s.apiKeyRepo.GetByID(ctx, req.APIKeyID)
	if err != nil || k == nil || k.UserID != userID {
		return nil, gmBadRequest("未找到可用的 API Key")
	}
	if !iqKeyIsUsable(k) {
		return nil, gmBadRequest("该 API Key 已禁用、过期或额度已耗尽")
	}

	inst, err := s.BuildIQTestInstance(strings.TrimSpace(req.QuestionID), req.Randomized)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	runCtx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()

	raw, callErr := s.callLiveGateway(runCtx, k.Key, model, apiMode, effort, inst.Prompt)
	elapsedMS := time.Since(start).Milliseconds()

	res := &IQTestRunResult{
		QuestionID:     inst.QuestionID,
		QuestionTitle:  inst.Title,
		Randomized:     inst.Randomized,
		Prompt:         inst.Prompt,
		Model:          model,
		API:            apiMode,
		Effort:         effort,
		ExpectedAnswer: inst.ExpectedAnswer,
		DurationMS:     elapsedMS,
		TestedAt:       time.Now().Unix(),
	}

	if callErr != nil {
		res.Verdict = "incomplete"
		res.VerdictReason = callErr.Error()
		return res, nil
	}

	parsed := parseLiveGatewayPayload(raw)
	reply := redactKey(parsed.Reply, k.Key)
	reasoning := redactKey(parsed.Reasoning, k.Key)
	res.Reply = truncateRunes(reply, iqLiveMaxReplyRunes)
	res.Reasoning = truncateRunes(reasoning, iqLiveMaxReasoningRunes)
	res.InputTokens = parsed.InputTokens
	res.OutputTokens = parsed.OutputTokens

	if parsed.Incomplete || strings.TrimSpace(res.Reply) == "" {
		res.Verdict = "incomplete"
		if parsed.Incomplete {
			res.VerdictReason = "模型输出被截断或未完成"
		} else {
			res.VerdictReason = "模型未返回有效文本内容"
		}
		return res, nil
	}

	gradeLiveIQResult(res, inst)
	return res, nil
}

func (s *GroupMonitorService) callLiveGateway(ctx context.Context, key, model, apiMode, effort, prompt string) ([]byte, error) {
	messages := []map[string]string{{"role": "user", "content": prompt}}
	var endpoint string
	var payload map[string]any
	switch apiMode {
	case "responses":
		endpoint = s.loopbackBase() + "/v1/responses"
		payload = map[string]any{
			"model":  model,
			"input":  messages,
			"stream": false,
			"store":  false,
		}
		if effort != "" && effort != "auto" {
			payload["reasoning"] = map[string]string{"effort": effort}
		}
	case "chat":
		endpoint = s.loopbackBase() + "/v1/chat/completions"
		payload = map[string]any{
			"model":    model,
			"messages": messages,
			"stream":   false,
		}
		if effort != "" && effort != "auto" {
			payload["reasoning_effort"] = effort
		}
	default:
		return nil, errors.New("未知接口")
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	return s.doGatewayJSON(req)
}

type liveGatewayParsed struct {
	Reply        string
	Reasoning    string
	Incomplete   bool
	InputTokens  int64
	OutputTokens int64
}

func parseLiveGatewayPayload(raw []byte) liveGatewayParsed {
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		return liveGatewayParsed{Incomplete: true}
	}
	out := liveGatewayParsed{}

	if body["status"] == "incomplete" || body["status"] == "failed" || body["stop_reason"] == "max_tokens" {
		out.Incomplete = true
	}

	// Token usage (supports Responses API and Chat Completions)
	if usage, ok := body["usage"].(map[string]any); ok {
		out.InputTokens = toInt64Any(usage["input_tokens"])
		if out.InputTokens == 0 {
			out.InputTokens = toInt64Any(usage["prompt_tokens"])
		}
		out.OutputTokens = toInt64Any(usage["output_tokens"])
		if out.OutputTokens == 0 {
			out.OutputTokens = toInt64Any(usage["completion_tokens"])
		}
	}

	var replyBuf strings.Builder
	var reasonBuf strings.Builder

	// Chat Completions format
	if choices, ok := body["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if first["finish_reason"] == "length" {
				out.Incomplete = true
			}
			if msg, ok := first["message"].(map[string]any); ok {
				if rc, ok := msg["reasoning_content"].(string); ok && strings.TrimSpace(rc) != "" {
					reasonBuf.WriteString(rc)
				} else if r, ok := msg["reasoning"].(string); ok && strings.TrimSpace(r) != "" {
					reasonBuf.WriteString(r)
				}
				if s, ok := msg["content"].(string); ok {
					replyBuf.WriteString(s)
				}
			}
		}
	}

	// Responses API format
	if replyBuf.Len() == 0 {
		if s, ok := body["output_text"].(string); ok && strings.TrimSpace(s) != "" {
			replyBuf.WriteString(s)
		}
	}
	if outputs, ok := body["output"].([]any); ok {
		for _, item := range outputs {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			switch m["type"] {
			case "reasoning":
				if summary, ok := m["summary"].([]any); ok {
					for _, sItem := range summary {
						if sm, ok := sItem.(map[string]any); ok {
							if txt, ok := sm["text"].(string); ok && txt != "" {
								if reasonBuf.Len() > 0 {
									reasonBuf.WriteByte('\n')
								}
								reasonBuf.WriteString(txt)
							}
						}
					}
				}
			case "message":
				if replyBuf.Len() == 0 {
					if parts, ok := m["content"].([]any); ok {
						for _, pItem := range parts {
							pm, ok := pItem.(map[string]any)
							if !ok {
								continue
							}
							typ, hasType := pm["type"]
							if (!hasType || typ == nil || typ == "text" || typ == "output_text") && pm["text"] != nil {
								if txt, ok := pm["text"].(string); ok {
									replyBuf.WriteString(txt)
								}
							}
						}
					}
				}
			}
		}
	}

	// Anthropic / Gemini fallback
	if replyBuf.Len() == 0 {
		if parts, ok := body["content"].([]any); ok {
			for _, pItem := range parts {
				pm, ok := pItem.(map[string]any)
				if !ok {
					continue
				}
				if pm["type"] == "thinking" {
					if t, ok := pm["thinking"].(string); ok && t != "" {
						reasonBuf.WriteString(t)
					}
					continue
				}
				if txt, ok := pm["text"].(string); ok {
					replyBuf.WriteString(txt)
				}
			}
		}
	}

	out.Reply = strings.TrimSpace(replyBuf.String())
	out.Reasoning = strings.TrimSpace(reasonBuf.String())
	return out
}

func toInt64Any(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

func redactKey(text, key string) string {
	if key == "" || text == "" {
		return text
	}
	return strings.ReplaceAll(text, key, "[REDACTED]")
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}

func gradeLiveIQResult(res *IQTestRunResult, inst IQTestQuestionInstance) {
	switch inst.QuestionID {
	case IQQuestionCandyDrawer, IQQuestionBridgeTorch, IQQuestionBooksDerange:
		extracted := extractIntegerAnswer(res.Reply)
		res.ExtractedAnswer = extracted
		if extracted == "" {
			res.Verdict = "incomplete"
			res.VerdictReason = "未按要求格式输出最终整数答案（答案：<整数>）"
			return
		}
		if extracted == inst.ExpectedAnswer {
			res.Verdict = "correct"
			res.VerdictReason = "答案完全正确"
		} else {
			res.Verdict = "wrong"
			res.VerdictReason = fmt.Sprintf("标准答案为 %s，模型作答 %s", inst.ExpectedAnswer, extracted)
		}

	case IQQuestionCialloProbe:
		trimmed := strings.TrimSpace(res.Reply)
		res.ExtractedAnswer = truncateRunes(trimmed, 120)
		if strings.Contains(trimmed, iqCialloTarget) {
			res.Verdict = "correct"
			if trimmed == iqCialloTarget {
				res.VerdictReason = "完全精确匹配目标问候语，无多余输出"
			} else {
				res.VerdictReason = "包含目标问候语（附带少量额外字符）"
			}
		} else {
			res.Verdict = "wrong"
			res.VerdictReason = "输出未包含完整目标问候语"
		}

	case IQQuestionNeonSandbox:
		htmlDoc := extractSandboxHTML(res.Reply)
		res.SandboxHTML = htmlDoc
		lower := strings.ToLower(htmlDoc)
		hasCanvas := strings.Contains(lower, "<canvas")
		hasScript := strings.Contains(lower, "<script")
		hasListener := strings.Contains(lower, "addeventlistener")
		if htmlDoc != "" && hasCanvas && hasScript && hasListener {
			res.Verdict = "correct"
			res.ExtractedAnswer = "可运行单文件 HTML5 Canvas"
			res.VerdictReason = "已生成完整单文件 Canvas 沙盒，可在右侧直接交互体验"
		} else if htmlDoc != "" {
			res.Verdict = "incomplete"
			res.ExtractedAnswer = "HTML 不完整"
			res.VerdictReason = "已输出 HTML，但缺少 canvas、script 或 addEventListener 交互绑定"
		} else {
			res.Verdict = "incomplete"
			res.ExtractedAnswer = "未检测到完整 HTML"
			res.VerdictReason = "未提取到从 <!DOCTYPE html> 到 </html> 的单文件页面"
		}
	}
}

func extractIntegerAnswer(reply string) string {
	matches := iqAnswerLineRe.FindAllStringSubmatch(reply, -1)
	if len(matches) > 0 {
		return strings.TrimSpace(matches[len(matches)-1][1])
	}
	// Fallback: inspect last non-empty line if the model output only a bare integer
	lines := strings.Split(strings.TrimSpace(reply), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(strings.Trim(lines[i], "*`。.!！ "))
		if line == "" {
			continue
		}
		if _, err := strconv.Atoi(line); err == nil {
			return line
		}
		if nums := iqIntegerRe.FindAllString(line, -1); len(nums) == 1 && len([]rune(line)) <= 24 {
			return nums[0]
		}
		break
	}
	return ""
}

func extractSandboxHTML(reply string) string {
	if m := iqHTMLFenceRe.FindStringSubmatch(reply); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	if m := iqRawHTMLRe.FindStringSubmatch(reply); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// GetScheduledIQTests returns aggregated public scheduled IQ test results across non-exclusive active groups.
func (s *GroupMonitorService) GetScheduledIQTests(ctx context.Context, days int) (*IQTestScheduledResponse, error) {
	if err := s.ensureLoaded(ctx); err != nil {
		return nil, err
	}
	if days != 1 && days != 7 && days != 30 {
		days = 1
	}

	groups, err := s.groupRepo.ListActiveByPlatform(ctx, PlatformOpenAI)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	optsCopy := make(map[int64]GroupMonitorOptions, len(s.cfg.Options))
	for k, v := range s.cfg.Options {
		optsCopy[k] = v
	}
	s.mu.Unlock()

	publicGroups := make([]Group, 0, len(groups))
	allowedIDs := make([]int64, 0, len(groups))
	for i := range groups {
		g := groups[i]
		if g.IsExclusive {
			continue
		}
		publicGroups = append(publicGroups, g)
		allowedIDs = append(allowedIDs, g.ID)
	}

	since := time.Now().Unix() - int64(days)*gmDaySeconds
	recordsByGroup := make(map[int64][]GroupMonitorRecord, len(allowedIDs))
	var stats GroupMonitorStats
	if s.repo != nil && len(allowedIDs) > 0 {
		for page := 1; page <= 12; page++ {
			recs, curPage, total, st, err := s.repo.ReadHistory(ctx, GroupMonitorFilter{Days: days, Page: page}, allowedIDs, since)
			if err != nil {
				return nil, err
			}
			if page == 1 {
				stats = st
			}
			for _, rec := range recs {
				if len(recordsByGroup[rec.Group]) < iqScheduledMaxRecordsPer {
					recordsByGroup[rec.Group] = append(recordsByGroup[rec.Group], rec)
				}
			}
			if len(recs) == 0 || curPage*gmPageSize >= total {
				break
			}
		}
	}

	outGroups := make([]IQTestScheduledGroup, 0, len(publicGroups))
	var summaryTotal, summaryCorrect, summaryWrong, summaryIncomplete int64
	var summaryMSSum, summaryMSCount, summaryLatest int64

	for _, g := range publicGroups {
		opt, hasOpt := optsCopy[g.ID]
		if !hasOpt {
			opt = defaultGroupMonitorOptions()
		}
		recs := recordsByGroup[g.ID]
		gs := stats.Groups[g.ID].Counts
		total := gs.OK + gs.Degraded + gs.Error
		if !opt.Enabled && total == 0 && len(recs) == 0 {
			continue
		}

		pubRecs := make([]IQTestScheduledRecord, 0, len(recs))
		durations := make([]int64, 0, len(recs))
		var msSum int64
		var latestStatus string
		var latestTime int64

		for idx, r := range recs {
			if idx == 0 {
				latestStatus = r.Status
				latestTime = r.Time
			}
			if r.MS > 0 {
				durations = append(durations, r.MS)
				msSum += r.MS
				summaryMSSum += r.MS
				summaryMSCount++
			}
			pubRecs = append(pubRecs, IQTestScheduledRecord{
				ID:             r.ID,
				Time:           r.Time,
				Model:          r.Model,
				API:            r.API,
				Effort:         r.Effort,
				Status:         r.Status,
				ExpectedAnswer: "21",
				Answer:         r.Answer,
				MS:             r.MS,
				Scheduled:      r.Scheduled,
			})
		}

		var avgMS, medianMS int64
		if len(durations) > 0 {
			avgMS = msSum / int64(len(durations))
			sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
			medianMS = durations[len(durations)/2]
		}

		var passRate *float64
		if total > 0 {
			v := float64(gs.OK) * 100 / float64(total)
			passRate = &v
		}

		summaryTotal += total
		summaryCorrect += gs.OK
		summaryWrong += gs.Degraded
		summaryIncomplete += gs.Error
		if latestTime > summaryLatest {
			summaryLatest = latestTime
		}

		outGroups = append(outGroups, IQTestScheduledGroup{
			GroupID:         g.ID,
			GroupName:       g.Name,
			Platform:        g.Platform,
			Model:           opt.Model,
			API:             opt.API,
			Effort:          opt.Effort,
			Enabled:         opt.Enabled,
			IntervalMinutes: opt.Minutes,
			Total:           total,
			CorrectCount:    gs.OK,
			WrongCount:      gs.Degraded,
			IncompleteCount: gs.Error,
			PassRate:        passRate,
			AvgMS:           avgMS,
			MedianMS:        medianMS,
			LatestStatus:    latestStatus,
			LatestCheckedAt: latestTime,
			Records:         pubRecs,
		})
	}

	// Sort: enabled & most recent activity first, then by pass rate descending
	sort.Slice(outGroups, func(i, j int) bool {
		if outGroups[i].Enabled != outGroups[j].Enabled {
			return outGroups[i].Enabled
		}
		if outGroups[i].LatestCheckedAt != outGroups[j].LatestCheckedAt {
			return outGroups[i].LatestCheckedAt > outGroups[j].LatestCheckedAt
		}
		return outGroups[i].GroupName < outGroups[j].GroupName
	})

	var overallPass *float64
	if summaryTotal > 0 {
		v := float64(summaryCorrect) * 100 / float64(summaryTotal)
		overallPass = &v
	}
	var overallAvgMS int64
	if summaryMSCount > 0 {
		overallAvgMS = summaryMSSum / summaryMSCount
	}

	return &IQTestScheduledResponse{
		Summary: IQTestScheduledSummary{
			Days:            days,
			ActiveGroups:    len(outGroups),
			TotalChecks:     summaryTotal,
			CorrectChecks:   summaryCorrect,
			WrongChecks:     summaryWrong,
			IncompleteCount: summaryIncomplete,
			OverallPassRate: overallPass,
			AvgMS:           overallAvgMS,
			LatestCheckedAt: summaryLatest,
		},
		Question: GroupMonitorQuestion,
		Groups:   outGroups,
	}, nil
}
