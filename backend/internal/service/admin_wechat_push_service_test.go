package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type memAdminPushSettingRepo struct {
	mu   sync.Mutex
	vals map[string]string
}

func (m *memAdminPushSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.vals[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: v}, nil
}

func (m *memAdminPushSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.vals[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (m *memAdminPushSettingRepo) Set(_ context.Context, key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.vals == nil {
		m.vals = map[string]string{}
	}
	m.vals[key] = value
	return nil
}

func (m *memAdminPushSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := m.vals[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (m *memAdminPushSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.vals == nil {
		m.vals = map[string]string{}
	}
	for k, v := range settings {
		m.vals[k] = v
	}
	return nil
}

func (m *memAdminPushSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]string, len(m.vals))
	for k, v := range m.vals {
		out[k] = v
	}
	return out, nil
}

func (m *memAdminPushSettingRepo) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.vals, key)
	return nil
}

type fakeAdminRecipientStore struct {
	recipients []WeChatBotAdminRecipient
	err        error
}

func (f *fakeAdminRecipientStore) ListAdminBindings(_ context.Context) ([]WeChatBotAdminRecipient, error) {
	if f.err != nil {
		return nil, f.err
	}
	return append([]WeChatBotAdminRecipient(nil), f.recipients...), nil
}

type fakeAdminDailySummaryRepo struct {
	mu        sync.Mutex
	stats     *AdminDailySummaryStats
	err       error
	lastStart time.Time
	lastEnd   time.Time
	calls     int
}

func (f *fakeAdminDailySummaryRepo) GetDailySummaryStats(_ context.Context, dayStart, dayEnd time.Time) (*AdminDailySummaryStats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.lastStart = dayStart
	f.lastEnd = dayEnd
	if f.err != nil {
		return nil, f.err
	}
	return f.stats, nil
}

type sentWeChatMessage struct {
	WxID string
	Text string
}

type fakeAdminWeChatSender struct {
	mu       sync.Mutex
	sent     []sentWeChatMessage
	failWxID map[string]error
}

func (f *fakeAdminWeChatSender) SendWeChatTextToWxID(_ context.Context, toWxid, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failWxID != nil {
		if err, ok := f.failWxID[toWxid]; ok {
			return err
		}
	}
	f.sent = append(f.sent, sentWeChatMessage{WxID: toWxid, Text: text})
	return nil
}

func (f *fakeAdminWeChatSender) snapshot() []sentWeChatMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentWeChatMessage(nil), f.sent...)
}

func TestNextAdminDailySummaryRun(t *testing.T) {
	loc := time.FixedZone("Asia/Shanghai", 8*3600)

	// 23:58:30 -> same day 23:59:00
	before := time.Date(2027, 1, 1, 23, 58, 30, 0, loc)
	got := nextAdminDailySummaryRun(before, loc)
	want := time.Date(2027, 1, 1, 23, 59, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("before 23:59: got %v, want %v", got, want)
	}

	// Exactly 23:59:00 -> next day 23:59:00
	at := time.Date(2027, 1, 1, 23, 59, 0, 0, loc)
	got = nextAdminDailySummaryRun(at, loc)
	want = time.Date(2027, 1, 2, 23, 59, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("at 23:59: got %v, want %v", got, want)
	}

	// 00:05 Beijing (16:05 UTC previous day) -> same Beijing day 23:59:00
	earlyUTC := time.Date(2027, 1, 1, 16, 5, 0, 0, time.UTC) // 2027-01-02 00:05 CST
	got = nextAdminDailySummaryRun(earlyUTC, loc)
	want = time.Date(2027, 1, 2, 23, 59, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("early morning CST from UTC: got %v, want %v", got, want)
	}
}

func TestFormatAdminOrderPushMessage(t *testing.T) {
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	ts := time.Date(2027, 1, 1, 21, 30, 5, 0, loc)

	msg := FormatAdminOrderPushMessage(AdminOrderPushEvent{
		OrderNo:       "sub2_20270101abc",
		OrderType:     "balance",
		PaymentMethod: "alipay",
		UserEmail:     "alice@example.com",
		UserName:      "Alice",
		PayAmount:     100,
		Currency:      "CNY",
		CreditedUSD:   110,
		BonusUSD:      10,
		CompletedAt:   ts,
	}, loc)
	for _, want := range []string{
		"【新订单到账】",
		"订单号：sub2_20270101abc",
		"类型：余额充值（支付宝）",
		"用户：alice@example.com（Alice）",
		"实付金额：¥100.00",
		"到账额度：$110.00（含赠送 $10.00）",
		"完成时间：2027-01-01 21:30:05 北京时间",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("balance order message missing %q:\n%s", want, msg)
		}
	}

	subMsg := FormatAdminOrderPushMessage(AdminOrderPushEvent{
		OrderNo:       "sub2_sub_1",
		OrderType:     "subscription",
		PaymentMethod: "stripe",
		UserEmail:     "bob@example.com",
		PayAmount:     29.9,
		Currency:      "USD",
		PlanSummary:   "Pro · 30 天",
		CompletedAt:   ts,
	}, loc)
	for _, want := range []string{
		"类型：订阅购买（Stripe）",
		"实付金额：$29.90",
		"订阅方案：Pro · 30 天",
	} {
		if !strings.Contains(subMsg, want) {
			t.Fatalf("subscription order message missing %q:\n%s", want, subMsg)
		}
	}
}

func TestFormatAdminDailySummaryMessage(t *testing.T) {
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	now := time.Date(2027, 1, 1, 23, 59, 0, 0, loc)

	msg := FormatAdminDailySummaryMessage(&AdminDailySummaryStats{
		Date:             "2027-01-01",
		Requests:         1234,
		TotalTokens:      12_340_000,
		ActiveUsers:      45,
		ActualCost:       128.45,
		AccountCost:      62.12,
		NetProfit:        66.33,
		OrderCount:       8,
		OrderAmounts:     map[string]float64{"CNY": 500.0, "USD": 20.0},
		OrderCreditedUSD: 520.0,
	}, now, loc)

	for _, want := range []string{
		"【系统今日总结】2027-01-01",
		"今日总使用金额：$128.4500",
		"今日成本：$62.1200",
		"今日净利润：$66.3300（利润率 51.6%）",
		"今日请求：1,234 次 · 活跃用户：45 人",
		"今日 Token：12.34M",
		"今日收款订单：8 笔（实收 ¥500.00 + $20.00 / 到账 $520.00）",
		"统计时间：2027-01-01 23:59:00 北京时间",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("daily summary message missing %q:\n%s", want, msg)
		}
	}

	// Zero usage and negative profit edge case
	negMsg := FormatAdminDailySummaryMessage(&AdminDailySummaryStats{
		Date:        "2027-01-02",
		ActualCost:  0,
		AccountCost: 2.5,
		NetProfit:   -2.5,
	}, now, loc)
	if !strings.Contains(negMsg, "今日净利润：-$2.5000") || !strings.Contains(negMsg, "今日收款订单：0 笔") {
		t.Fatalf("unexpected negative/zero summary:\n%s", negMsg)
	}
}

func TestAdminWeChatPushServiceOrderAndDailySummary(t *testing.T) {
	ctx := context.Background()
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	fixedNow := time.Date(2027, 1, 1, 23, 59, 0, 0, loc)

	settings := &memAdminPushSettingRepo{vals: map[string]string{}}
	recipients := &fakeAdminRecipientStore{
		recipients: []WeChatBotAdminRecipient{
			{WxID: "wxid_admin_1", UserID: 1, Email: "admin1@example.com", WeChatName: "管理员A"},
			{WxID: "wxid_admin_2", UserID: 2, Email: "admin2@example.com", WeChatName: "管理员B"},
			{WxID: "wxid_admin_1", UserID: 1, Email: "admin1@example.com", WeChatName: "管理员A"}, // duplicate should be deduped
		},
	}
	summaryRepo := &fakeAdminDailySummaryRepo{
		stats: &AdminDailySummaryStats{
			Date:             "2027-01-01",
			Requests:         100,
			TotalTokens:      50000,
			ActiveUsers:      10,
			ActualCost:       20.0,
			AccountCost:      8.0,
			NetProfit:        12.0,
			OrderCount:       2,
			OrderAmounts:     map[string]float64{"CNY": 100},
			OrderCreditedUSD: 100,
		},
	}
	sender := &fakeAdminWeChatSender{}

	svc := NewAdminWeChatPushService(settings, recipients, summaryRepo, sender, nil)
	svc.nowFunc = func() time.Time { return fixedNow }
	svc.scheduleLocation = loc

	// 1. Disabled by default: order push and scheduled daily summary do nothing.
	if err := svc.NotifyOrderCompleted(ctx, AdminOrderPushEvent{OrderNo: "ord_1", PayAmount: 10}); err != nil {
		t.Fatalf("disabled order push error: %v", err)
	}
	if err := svc.RunScheduledDailySummaryOnce(ctx); err != nil {
		t.Fatalf("disabled daily summary error: %v", err)
	}
	if len(sender.snapshot()) != 0 {
		t.Fatalf("expected 0 messages when disabled, got %d", len(sender.snapshot()))
	}

	// 2. Manual daily summary works even when scheduled toggle is off.
	res, err := svc.SendDailySummaryNow(ctx)
	if err != nil {
		t.Fatalf("SendDailySummaryNow failed: %v", err)
	}
	if res.SentCount != 2 || res.TotalRecipients != 2 {
		t.Fatalf("SendDailySummaryNow counts = %d/%d, want 2/2", res.SentCount, res.TotalRecipients)
	}
	if !summaryRepo.lastStart.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, loc)) ||
		!summaryRepo.lastEnd.Equal(time.Date(2027, 1, 2, 0, 0, 0, 0, loc)) {
		t.Fatalf("unexpected local day bounds: %v .. %v", summaryRepo.lastStart, summaryRepo.lastEnd)
	}

	// 3. Enable both toggles via SaveSettings and verify GetStatus.
	status, err := svc.SaveSettings(ctx, AdminWeChatPushSettings{
		OrderPushEnabled:    true,
		DailySummaryEnabled: true,
	})
	if err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}
	if !status.OrderPushEnabled || !status.DailySummaryEnabled || len(status.Recipients) != 3 {
		t.Fatalf("unexpected status after save: %+v", status)
	}
	wantNext := time.Date(2027, 1, 2, 23, 59, 0, 0, loc).Unix()
	if status.NextDailyPush != wantNext {
		t.Fatalf("NextDailyPush = %d, want %d", status.NextDailyPush, wantNext)
	}

	// 4. Order push sends to all unique bound admins even if one fails.
	sender.failWxID = map[string]error{"wxid_admin_1": errors.New("offline")}
	if err := svc.NotifyOrderCompleted(ctx, AdminOrderPushEvent{
		OrderNo:       "sub2_live_1",
		OrderType:     "balance",
		PaymentMethod: "wxpay",
		UserEmail:     "buyer@example.com",
		PayAmount:     50,
		Currency:      "CNY",
		CreditedUSD:   50,
	}); err != nil {
		t.Fatalf("partial success order push should succeed, got: %v", err)
	}
	msgs := sender.snapshot()
	lastMsg := msgs[len(msgs)-1]
	if lastMsg.WxID != "wxid_admin_2" || !strings.Contains(lastMsg.Text, "sub2_live_1") {
		t.Fatalf("unexpected last sent message: %+v", lastMsg)
	}

	// 5. Scheduled daily summary sends when enabled.
	sender.failWxID = nil
	beforeCount := len(sender.snapshot())
	if err := svc.RunScheduledDailySummaryOnce(ctx); err != nil {
		t.Fatalf("RunScheduledDailySummaryOnce failed: %v", err)
	}
	if got := len(sender.snapshot()) - beforeCount; got != 2 {
		t.Fatalf("expected 2 scheduled summary sends, got %d", got)
	}

	// 6. Manual test order push returns clear error when no admins are bound.
	recipients.recipients = nil
	if _, err := svc.SendTestOrderPush(ctx); err == nil || !strings.Contains(err.Error(), "暂无已绑定微信的管理员") {
		t.Fatalf("expected NO_ADMIN_WECHAT_BOUND error, got: %v", err)
	}
}

func TestWeChatBotRechargeTriggersAdminOrderPushOnce(t *testing.T) {
	ctx := context.Background()
	bindRepo := newMemWeChatBotBindRepo()
	if err := bindRepo.UpsertBinding(ctx, &WeChatBotBinding{
		WxID:       "wxid_buyer_001",
		UserID:     42,
		WeChatName: "Buyer",
		BoundAt:    time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}); err != nil {
		t.Fatalf("UpsertBinding failed: %v", err)
	}
	adminBal := &fakeAdminBalanceService{balance: 10}
	settings := &memAdminPushSettingRepo{vals: map[string]string{
		SettingKeyAdminWeChatOrderPushEnabled: "true",
	}}
	recipients := &fakeAdminRecipientStore{
		recipients: []WeChatBotAdminRecipient{
			{WxID: "wxid_boss_001", UserID: 1, Email: "boss@example.com"},
		},
	}
	sender := &fakeAdminWeChatSender{}
	pushSvc := NewAdminWeChatPushService(settings, recipients, nil, sender, nil)

	bindSvc := NewWeChatBotBindService(bindRepo, nil, nil, nil, nil, nil, nil, adminBal)
	bindSvc.SetAdminWeChatPushService(pushSvc)

	input := WeChatBotRechargeInput{
		IdempotencyKey: "transfer:msg-9001",
		SourceType:     "transfer",
		AmountFen:      5000,
		RateUSDPerCNY:  1.0,
		ExternalRef:    "TX9001",
	}
	res1, err := bindSvc.RechargeByWxID(ctx, "wxid_buyer_001", input)
	if err != nil || res1.AlreadyCredited {
		t.Fatalf("first recharge failed: res=%+v err=%v", res1, err)
	}
	res2, err := bindSvc.RechargeByWxID(ctx, "wxid_buyer_001", input)
	if err != nil || !res2.AlreadyCredited {
		t.Fatalf("duplicate recharge should be idempotent: res=%+v err=%v", res2, err)
	}
	// Wait for async goroutine via Stop().
	pushSvc.Stop()

	msgs := sender.snapshot()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 admin order push, got %d", len(msgs))
	}
	if msgs[0].WxID != "wxid_boss_001" || !strings.Contains(msgs[0].Text, "微信转账充值") || !strings.Contains(msgs[0].Text, "¥50.00") {
		t.Fatalf("unexpected recharge push message: %+v", msgs[0])
	}
}

func TestGroupMonitorSendWeChatTextToWxIDWorksWhenGroupMonitorDisabled(t *testing.T) {
	var (
		gotToken string
		gotBody  map[string]any
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/Msg/SendTxt" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotToken = r.Header.Get("X-Access-Token")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":200,"Success":true,"Message":"ok"}`))
	}))
	defer srv.Close()

	gm := &GroupMonitorService{
		loaded: true,
		cfg: gmStoredConfig{
			WeChat: GroupMonitorWeChatSettings{
				URL:         srv.URL,
				AccessToken: "pad-token-123",
				Recipient:   "",    // intentionally empty
				Enabled:     false, // intentionally disabled
			},
		},
	}

	if err := gm.SendWeChatTextToWxID(context.Background(), "wxid_admin_99", "hello admin"); err != nil {
		t.Fatalf("SendWeChatTextToWxID failed: %v", err)
	}
	if gotToken != "pad-token-123" {
		t.Fatalf("X-Access-Token = %q, want pad-token-123", gotToken)
	}
	if gotBody["ToWxid"] != "wxid_admin_99" || gotBody["Content"] != "hello admin" {
		t.Fatalf("unexpected SendTxt body: %+v", gotBody)
	}
}
