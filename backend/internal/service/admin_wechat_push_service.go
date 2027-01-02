package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	SettingKeyAdminWeChatOrderPushEnabled    = "admin_wechat_order_push_enabled"
	SettingKeyAdminWeChatDailySummaryEnabled = "admin_wechat_daily_summary_enabled"

	adminDailySummaryScheduleHour   = 23
	adminDailySummaryScheduleMinute = 59
	adminDailySummaryScheduleText   = "23:59"

	adminWeChatSendTimeout         = 30 * time.Second
	adminDailySummaryRunTimeout    = 60 * time.Second
	adminDailySummaryLeaderLockKey = "admin_wechat:daily_summary:leader"
	adminDailySummaryLeaderLockTTL = 2 * time.Minute
	adminDailySummaryDedupPrefix   = "admin_wechat:daily_summary:sent:"
	adminDailySummaryDedupTTL      = 36 * time.Hour
)

var adminWeChatReleaseLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)

func adminWeChatScheduleLocation() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil && loc != nil {
		return loc
	}
	return time.FixedZone("Asia/Shanghai", 8*3600)
}

// nextAdminDailySummaryRun returns the next daily 23:59:00 time in loc strictly after now.
func nextAdminDailySummaryRun(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = adminWeChatScheduleLocation()
	}
	localNow := now.In(loc)
	candidate := time.Date(
		localNow.Year(),
		localNow.Month(),
		localNow.Day(),
		adminDailySummaryScheduleHour,
		adminDailySummaryScheduleMinute,
		0,
		0,
		loc,
	)
	if !candidate.After(localNow) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}

// AdminWeChatSender delivers a text message directly to a WeChat wxid via WeChatPadPro.
type AdminWeChatSender interface {
	SendWeChatTextToWxID(ctx context.Context, toWxid, text string) error
}

// AdminWeChatRecipientStore lists active admin accounts bound to WeChat.
type AdminWeChatRecipientStore interface {
	ListAdminBindings(ctx context.Context) ([]WeChatBotAdminRecipient, error)
}

// AdminDailySummaryStats holds real-time system usage, cost, profit, and order metrics for one day.
type AdminDailySummaryStats struct {
	Date             string             `json:"date"`
	Requests         int64              `json:"requests"`
	TotalTokens      int64              `json:"total_tokens"`
	ActiveUsers      int64              `json:"active_users"`
	ActualCost       float64            `json:"actual_cost"`
	AccountCost      float64            `json:"account_cost"`
	StandardCost     float64            `json:"standard_cost"`
	NetProfit        float64            `json:"net_profit"`
	OrderCount       int64              `json:"order_count"`
	OrderAmounts     map[string]float64 `json:"order_amounts"`
	OrderCreditedUSD float64            `json:"order_credited_usd"`
}

// AdminWeChatDailySummaryRepository queries daily system usage & order totals.
type AdminWeChatDailySummaryRepository interface {
	GetDailySummaryStats(ctx context.Context, dayStart, dayEnd time.Time) (*AdminDailySummaryStats, error)
}

// AdminWeChatRecipientView describes a bound admin recipient for display in admin settings.
type AdminWeChatRecipientView struct {
	UserID     int64  `json:"user_id"`
	Email      string `json:"email"`
	Username   string `json:"username,omitempty"`
	WeChatName string `json:"wechat_name,omitempty"`
	WxIDMasked string `json:"wxid_masked"`
}

// AdminWeChatPushSettings holds toggle switches for admin WeChat notifications.
type AdminWeChatPushSettings struct {
	OrderPushEnabled    bool `json:"order_push_enabled"`
	DailySummaryEnabled bool `json:"daily_summary_enabled"`
}

// AdminWeChatPushStatus is returned to the admin UI for viewing and configuring admin pushes.
type AdminWeChatPushStatus struct {
	OrderPushEnabled    bool                       `json:"order_push_enabled"`
	DailySummaryEnabled bool                       `json:"daily_summary_enabled"`
	ScheduleTime        string                     `json:"schedule_time"`
	NextDailyPush       int64                      `json:"next_daily_push"`
	Recipients          []AdminWeChatRecipientView `json:"recipients"`
}

// AdminWeChatPushSendResult reports delivery counts for manual send/test actions.
type AdminWeChatPushSendResult struct {
	SentCount       int                     `json:"sent_count"`
	TotalRecipients int                     `json:"total_recipients"`
	Summary         *AdminDailySummaryStats `json:"summary,omitempty"`
}

// AdminOrderPushEvent carries details of a newly paid/completed order for admin push.
type AdminOrderPushEvent struct {
	OrderNo       string
	OrderType     string // "balance" | "subscription" | "wechat_transfer" | "wechat_red_packet"
	PaymentMethod string
	UserID        int64
	UserEmail     string
	UserName      string
	PayAmount     float64
	Currency      string
	CreditedUSD   float64
	BonusUSD      float64
	PlanSummary   string
	CompletedAt   time.Time
}

// AdminWeChatPushService handles admin WeChat notifications:
//  1. Real-time push to bound admin WeChat accounts when an order completes/is credited.
//  2. Scheduled daily system summary push at 23:59 Asia/Shanghai.
type AdminWeChatPushService struct {
	settingRepo    SettingRepository
	recipientStore AdminWeChatRecipientStore
	summaryRepo    AdminWeChatDailySummaryRepository
	sender         AdminWeChatSender
	redisClient    *redis.Client

	instanceID       string
	nowFunc          func() time.Time
	scheduleLocation *time.Location

	mu      sync.Mutex
	started bool
	stopped bool
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// NewAdminWeChatPushService constructs an AdminWeChatPushService without starting its background loop.
func NewAdminWeChatPushService(
	settingRepo SettingRepository,
	recipientStore AdminWeChatRecipientStore,
	summaryRepo AdminWeChatDailySummaryRepository,
	sender AdminWeChatSender,
	redisClient *redis.Client,
) *AdminWeChatPushService {
	return &AdminWeChatPushService{
		settingRepo:      settingRepo,
		recipientStore:   recipientStore,
		summaryRepo:      summaryRepo,
		sender:           sender,
		redisClient:      redisClient,
		instanceID:       uuid.NewString(),
		nowFunc:          func() time.Time { return time.Now().UTC() },
		scheduleLocation: adminWeChatScheduleLocation(),
	}
}

// ProvideAdminWeChatPushService constructs and starts AdminWeChatPushService for Wire DI.
func ProvideAdminWeChatPushService(
	settingRepo SettingRepository,
	bindRepo WeChatBotBindRepository,
	summaryRepo AdminWeChatDailySummaryRepository,
	groupMonitor *GroupMonitorService,
	redisClient *redis.Client,
) *AdminWeChatPushService {
	svc := NewAdminWeChatPushService(settingRepo, bindRepo, summaryRepo, groupMonitor, redisClient)
	svc.Start()
	return svc
}

// Start launches the daily 23:59 Asia/Shanghai summary scheduler loop. Idempotent.
func (s *AdminWeChatPushService) Start() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return
	}
	s.started = true
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.wg.Add(1)
	go s.runLoop()
}

// Stop cancels the scheduler loop and waits for in-flight notifications to complete. Idempotent.
func (s *AdminWeChatPushService) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	cancel := s.cancel
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

func (s *AdminWeChatPushService) runLoop() {
	defer s.wg.Done()

	for {
		now := s.now()
		nextRun := nextAdminDailySummaryRun(now, s.location())
		delay := nextRun.Sub(now)
		if delay < time.Second {
			delay = time.Second
		}
		timer := time.NewTimer(delay)

		select {
		case <-s.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			s.runScheduledDailySummary()
		}
	}
}

func (s *AdminWeChatPushService) now() time.Time {
	if s != nil && s.nowFunc != nil {
		return s.nowFunc()
	}
	return time.Now().UTC()
}

func (s *AdminWeChatPushService) location() *time.Location {
	if s != nil && s.scheduleLocation != nil {
		return s.scheduleLocation
	}
	return adminWeChatScheduleLocation()
}

// GetSettings loads the current admin WeChat notification toggles.
func (s *AdminWeChatPushService) GetSettings(ctx context.Context) (AdminWeChatPushSettings, error) {
	var cfg AdminWeChatPushSettings
	if s == nil || s.settingRepo == nil {
		return cfg, nil
	}
	vals, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyAdminWeChatOrderPushEnabled,
		SettingKeyAdminWeChatDailySummaryEnabled,
	})
	if err != nil {
		return cfg, fmt.Errorf("load admin wechat push settings: %w", err)
	}
	cfg.OrderPushEnabled = vals[SettingKeyAdminWeChatOrderPushEnabled] == "true"
	cfg.DailySummaryEnabled = vals[SettingKeyAdminWeChatDailySummaryEnabled] == "true"
	return cfg, nil
}

// SaveSettings persists the admin WeChat notification toggles and returns the refreshed status.
func (s *AdminWeChatPushService) SaveSettings(ctx context.Context, input AdminWeChatPushSettings) (*AdminWeChatPushStatus, error) {
	if s == nil || s.settingRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ADMIN_WECHAT_PUSH_UNAVAILABLE", "推送配置服务暂不可用")
	}
	err := s.settingRepo.SetMultiple(ctx, map[string]string{
		SettingKeyAdminWeChatOrderPushEnabled:    strconv.FormatBool(input.OrderPushEnabled),
		SettingKeyAdminWeChatDailySummaryEnabled: strconv.FormatBool(input.DailySummaryEnabled),
	})
	if err != nil {
		return nil, fmt.Errorf("save admin wechat push settings: %w", err)
	}
	return s.GetStatus(ctx)
}

// GetStatus returns current toggle state, next scheduled 23:59 timestamp, and bound admin recipients.
func (s *AdminWeChatPushService) GetStatus(ctx context.Context) (*AdminWeChatPushStatus, error) {
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	status := &AdminWeChatPushStatus{
		OrderPushEnabled:    cfg.OrderPushEnabled,
		DailySummaryEnabled: cfg.DailySummaryEnabled,
		ScheduleTime:        adminDailySummaryScheduleText,
		Recipients:          []AdminWeChatRecipientView{},
	}
	if cfg.DailySummaryEnabled {
		status.NextDailyPush = nextAdminDailySummaryRun(s.now(), s.location()).Unix()
	}
	if s.recipientStore != nil {
		bindings, bErr := s.recipientStore.ListAdminBindings(ctx)
		if bErr != nil {
			slog.Warn("list bound admin wechat recipients failed", "error", bErr)
		} else {
			for _, b := range bindings {
				status.Recipients = append(status.Recipients, AdminWeChatRecipientView{
					UserID:     b.UserID,
					Email:      b.Email,
					Username:   b.Username,
					WeChatName: b.WeChatName,
					WxIDMasked: MaskWxID(b.WxID),
				})
			}
		}
	}
	return status, nil
}

// NotifyOrderCompletedAsync dispatches an order notification in the background if order push is enabled.
func (s *AdminWeChatPushService) NotifyOrderCompletedAsync(event AdminOrderPushEvent) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), adminWeChatSendTimeout)
		defer cancel()
		if err := s.NotifyOrderCompleted(ctx, event); err != nil {
			slog.Warn("admin wechat order push failed", "order_no", event.OrderNo, "user_id", event.UserID, "error", err)
		}
	}()
}

// NotifyOrderCompleted synchronously pushes an order notification to all bound admin WeChat accounts
// when admin_wechat_order_push_enabled is enabled.
func (s *AdminWeChatPushService) NotifyOrderCompleted(ctx context.Context, event AdminOrderPushEvent) error {
	if s == nil {
		return nil
	}
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return err
	}
	if !cfg.OrderPushEnabled {
		return nil
	}
	if event.CompletedAt.IsZero() {
		event.CompletedAt = s.now()
	}
	text := FormatAdminOrderPushMessage(event, s.location())
	sent, total, sendErr := s.broadcastToAdmins(ctx, text)
	if total == 0 {
		slog.Warn("admin wechat order push skipped: no bound admin wechat recipient", "order_no", event.OrderNo)
		return nil
	}
	if sent == 0 && sendErr != nil {
		return sendErr
	}
	return nil
}

// SendTestOrderPush sends a sample order push to all bound admin WeChat accounts regardless of toggle state.
func (s *AdminWeChatPushService) SendTestOrderPush(ctx context.Context) (*AdminWeChatPushSendResult, error) {
	if s == nil {
		return nil, infraerrors.ServiceUnavailable("ADMIN_WECHAT_PUSH_UNAVAILABLE", "推送服务未初始化")
	}
	sample := AdminOrderPushEvent{
		OrderNo:       "TEST_" + s.now().In(s.location()).Format("20060102150405"),
		OrderType:     "balance",
		PaymentMethod: "alipay",
		UserEmail:     "test-user@example.com",
		UserName:      "测试用户",
		PayAmount:     100.00,
		Currency:      "CNY",
		CreditedUSD:   100.00,
		BonusUSD:      10.00,
		CompletedAt:   s.now(),
	}
	text := "【测试消息】\n" + FormatAdminOrderPushMessage(sample, s.location())
	sent, total, err := s.broadcastToAdmins(ctx, text)
	if total == 0 {
		return nil, infraerrors.BadRequest("NO_ADMIN_WECHAT_BOUND", "暂无已绑定微信的管理员账号，请先让管理员在「个人中心」绑定微信")
	}
	if sent == 0 && err != nil {
		return nil, err
	}
	if err != nil {
		return &AdminWeChatPushSendResult{SentCount: sent, TotalRecipients: total}, err
	}
	return &AdminWeChatPushSendResult{SentCount: sent, TotalRecipients: total}, nil
}

// SendDailySummaryNow immediately queries today's system stats and pushes them to all bound admin WeChat accounts.
func (s *AdminWeChatPushService) SendDailySummaryNow(ctx context.Context) (*AdminWeChatPushSendResult, error) {
	if s == nil || s.summaryRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ADMIN_WECHAT_PUSH_UNAVAILABLE", "今日总结统计服务暂不可用")
	}
	now := s.now()
	dayStart, dayEnd := adminWeChatLocalDayBounds(now, s.location())
	stats, err := s.summaryRepo.GetDailySummaryStats(ctx, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("查询今日系统总结失败: %w", err)
	}
	text := FormatAdminDailySummaryMessage(stats, now, s.location())
	sent, total, sendErr := s.broadcastToAdmins(ctx, text)
	if total == 0 {
		return nil, infraerrors.BadRequest("NO_ADMIN_WECHAT_BOUND", "暂无已绑定微信的管理员账号，请先让管理员在「个人中心」绑定微信")
	}
	res := &AdminWeChatPushSendResult{
		SentCount:       sent,
		TotalRecipients: total,
		Summary:         stats,
	}
	if sendErr != nil {
		return res, sendErr
	}
	return res, nil
}

func (s *AdminWeChatPushService) runScheduledDailySummary() {
	runCtx, cancel := context.WithTimeout(s.ctx, adminDailySummaryRunTimeout)
	defer cancel()

	if err := s.RunScheduledDailySummaryOnce(runCtx); err != nil && runCtx.Err() == nil {
		logger.LegacyPrintf("service.admin_wechat_push", "[AdminWeChatPush] scheduled daily summary failed: %v", err)
	}
}

// RunScheduledDailySummaryOnce executes one scheduled 23:59 daily summary pass if enabled,
// protected by a Redis leader lock and per-day deduplication key.
func (s *AdminWeChatPushService) RunScheduledDailySummaryOnce(ctx context.Context) error {
	if s == nil || s.summaryRepo == nil {
		return nil
	}
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return err
	}
	if !cfg.DailySummaryEnabled {
		return nil
	}

	releaseLock, acquired := s.tryAcquireLeaderLock(ctx)
	if !acquired {
		return nil
	}
	defer releaseLock()

	now := s.now()
	dayStart, dayEnd := adminWeChatLocalDayBounds(now, s.location())
	dateKey := dayStart.Format("2006-01-02")

	claimed, releaseDedup := s.claimDailyDedup(ctx, dateKey)
	if !claimed {
		return nil
	}

	stats, err := s.summaryRepo.GetDailySummaryStats(ctx, dayStart, dayEnd)
	if err != nil {
		releaseDedup()
		return fmt.Errorf("query daily summary: %w", err)
	}
	text := FormatAdminDailySummaryMessage(stats, now, s.location())
	sent, total, sendErr := s.broadcastToAdmins(ctx, text)
	if total == 0 {
		releaseDedup()
		logger.LegacyPrintf("service.admin_wechat_push", "[AdminWeChatPush] daily summary skipped: no bound admin wechat recipient")
		return nil
	}
	if sent == 0 {
		releaseDedup()
		return sendErr
	}
	logger.LegacyPrintf("service.admin_wechat_push",
		"[AdminWeChatPush] daily summary sent: date=%s sent=%d/%d actual=$%.4f cost=$%.4f profit=$%.4f orders=%d",
		dateKey, sent, total, stats.ActualCost, stats.AccountCost, stats.NetProfit, stats.OrderCount,
	)
	return sendErr
}

func (s *AdminWeChatPushService) broadcastToAdmins(ctx context.Context, text string) (sent int, total int, err error) {
	if s.recipientStore == nil || s.sender == nil {
		return 0, 0, infraerrors.ServiceUnavailable("ADMIN_WECHAT_PUSH_UNAVAILABLE", "微信推送通道未就绪")
	}
	bindings, listErr := s.recipientStore.ListAdminBindings(ctx)
	if listErr != nil {
		return 0, 0, fmt.Errorf("查询管理员微信绑定失败: %w", listErr)
	}
	seen := make(map[string]struct{}, len(bindings))
	wxids := make([]string, 0, len(bindings))
	for _, b := range bindings {
		wxid := strings.TrimSpace(b.WxID)
		if wxid == "" {
			continue
		}
		if _, dup := seen[wxid]; dup {
			continue
		}
		seen[wxid] = struct{}{}
		wxids = append(wxids, wxid)
	}
	total = len(wxids)
	if total == 0 {
		return 0, 0, nil
	}

	var errs []error
	for _, wxid := range wxids {
		if sendErr := s.sender.SendWeChatTextToWxID(ctx, wxid, text); sendErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", MaskWxID(wxid), sendErr))
			continue
		}
		sent++
	}
	return sent, total, errors.Join(errs...)
}

func (s *AdminWeChatPushService) tryAcquireLeaderLock(ctx context.Context) (func(), bool) {
	if s.redisClient == nil {
		return func() {}, true
	}
	ok, err := s.redisClient.SetNX(ctx, adminDailySummaryLeaderLockKey, s.instanceID, adminDailySummaryLeaderLockTTL).Result()
	if err != nil {
		logger.LegacyPrintf("service.admin_wechat_push", "[AdminWeChatPush] leader lock SetNX failed (proceeding): %v", err)
		return func() {}, true
	}
	if !ok {
		return func() {}, false
	}
	return func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := adminWeChatReleaseLockScript.Run(releaseCtx, s.redisClient, []string{adminDailySummaryLeaderLockKey}, s.instanceID).Err(); err != nil && err != redis.Nil {
			logger.LegacyPrintf("service.admin_wechat_push", "[AdminWeChatPush] leader lock release failed: %v", err)
		}
	}, true
}

func (s *AdminWeChatPushService) claimDailyDedup(ctx context.Context, dateKey string) (bool, func()) {
	if s.redisClient == nil {
		return true, func() {}
	}
	key := adminDailySummaryDedupPrefix + dateKey
	ok, err := s.redisClient.SetNX(ctx, key, s.instanceID, adminDailySummaryDedupTTL).Result()
	if err != nil {
		logger.LegacyPrintf("service.admin_wechat_push", "[AdminWeChatPush] dedup SetNX failed (proceeding): %v", err)
		return true, func() {}
	}
	if !ok {
		return false, func() {}
	}
	return true, func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.redisClient.Del(releaseCtx, key).Err()
	}
}

func adminWeChatLocalDayBounds(now time.Time, loc *time.Location) (time.Time, time.Time) {
	if loc == nil {
		loc = adminWeChatScheduleLocation()
	}
	localNow := now.In(loc)
	dayStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	return dayStart, dayStart.AddDate(0, 0, 1)
}

// FormatAdminOrderPushMessage formats a newly completed order into a concise WeChat message.
func FormatAdminOrderPushMessage(ev AdminOrderPushEvent, loc *time.Location) string {
	if loc == nil {
		loc = adminWeChatScheduleLocation()
	}
	orderNo := strings.TrimSpace(ev.OrderNo)
	if orderNo == "" {
		orderNo = "-"
	}
	typeLabel := formatAdminOrderTypeLabel(ev.OrderType, ev.PaymentMethod)
	userLabel := formatAdminOrderUserLabel(ev.UserEmail, ev.UserName, ev.UserID)
	payStr := formatCurrencyMoney(ev.Currency, ev.PayAmount)

	var sb strings.Builder
	sb.WriteString("【新订单到账】\n")
	fmt.Fprintf(&sb, "订单号：%s\n", orderNo)
	fmt.Fprintf(&sb, "类型：%s\n", typeLabel)
	fmt.Fprintf(&sb, "用户：%s\n", userLabel)
	fmt.Fprintf(&sb, "实付金额：%s\n", payStr)

	if ev.OrderType == "subscription" {
		if summary := strings.TrimSpace(ev.PlanSummary); summary != "" {
			fmt.Fprintf(&sb, "订阅方案：%s\n", summary)
		}
	} else if ev.CreditedUSD > 0 {
		if ev.BonusUSD > 0 {
			fmt.Fprintf(&sb, "到账额度：$%.2f（含赠送 $%.2f）\n", ev.CreditedUSD, ev.BonusUSD)
		} else {
			fmt.Fprintf(&sb, "到账额度：$%.2f\n", ev.CreditedUSD)
		}
	}

	ts := ev.CompletedAt
	if ts.IsZero() {
		ts = time.Now()
	}
	fmt.Fprintf(&sb, "完成时间：%s 北京时间", ts.In(loc).Format("2006-01-02 15:04:05"))
	return sb.String()
}

// FormatAdminDailySummaryMessage formats the daily system summary into a WeChat message.
func FormatAdminDailySummaryMessage(stats *AdminDailySummaryStats, now time.Time, loc *time.Location) string {
	if loc == nil {
		loc = adminWeChatScheduleLocation()
	}
	if stats == nil {
		stats = &AdminDailySummaryStats{}
	}
	dateStr := strings.TrimSpace(stats.Date)
	if dateStr == "" {
		dateStr = now.In(loc).Format("2006-01-02")
	}

	profitLine := formatSignedUSD(stats.NetProfit)
	if stats.ActualCost > 0 {
		margin := (stats.NetProfit / stats.ActualCost) * 100
		profitLine = fmt.Sprintf("%s（利润率 %.1f%%）", profitLine, margin)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "【系统今日总结】%s\n", dateStr)
	fmt.Fprintf(&sb, "今日总使用金额：%s\n", formatUSD4(stats.ActualCost))
	fmt.Fprintf(&sb, "今日成本：%s\n", formatUSD4(stats.AccountCost))
	fmt.Fprintf(&sb, "今日净利润：%s\n", profitLine)
	fmt.Fprintf(&sb, "今日请求：%s 次 · 活跃用户：%s 人\n", formatIntWithCommas(stats.Requests), formatIntWithCommas(stats.ActiveUsers))
	fmt.Fprintf(&sb, "今日 Token：%s\n", formatCompactTokens(stats.TotalTokens))
	if stats.OrderCount > 0 {
		orderAmt := formatCurrencyMap(stats.OrderAmounts)
		if stats.OrderCreditedUSD > 0 {
			fmt.Fprintf(&sb, "今日收款订单：%d 笔（实收 %s / 到账 $%.2f）\n", stats.OrderCount, orderAmt, stats.OrderCreditedUSD)
		} else {
			fmt.Fprintf(&sb, "今日收款订单：%d 笔（实收 %s）\n", stats.OrderCount, orderAmt)
		}
	} else {
		sb.WriteString("今日收款订单：0 笔\n")
	}
	fmt.Fprintf(&sb, "统计时间：%s 北京时间", now.In(loc).Format("2006-01-02 15:04:05"))
	return sb.String()
}

func formatAdminOrderTypeLabel(orderType, paymentMethod string) string {
	switch strings.ToLower(strings.TrimSpace(orderType)) {
	case "wechat_transfer":
		return "微信转账充值"
	case "wechat_red_packet":
		return "微信红包充值"
	case "subscription":
		if m := formatPaymentMethodLabel(paymentMethod); m != "" {
			return fmt.Sprintf("订阅购买（%s）", m)
		}
		return "订阅购买"
	default:
		if m := formatPaymentMethodLabel(paymentMethod); m != "" {
			return fmt.Sprintf("余额充值（%s）", m)
		}
		return "余额充值"
	}
}

func formatPaymentMethodLabel(method string) string {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "":
		return ""
	case "alipay", "alipay_direct":
		return "支付宝"
	case "wxpay", "wxpay_direct", "wechat", "wechat_pay":
		return "微信支付"
	case "stripe":
		return "Stripe"
	case "airwallex":
		return "Airwallex"
	case "easypay":
		return "易支付"
	case "creem":
		return "Creem"
	default:
		return strings.TrimSpace(method)
	}
}

func formatAdminOrderUserLabel(email, name string, userID int64) string {
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)
	switch {
	case email != "" && name != "" && !strings.EqualFold(email, name):
		return fmt.Sprintf("%s（%s）", email, name)
	case email != "":
		return email
	case name != "":
		return name
	case userID > 0:
		return fmt.Sprintf("用户 #%d", userID)
	default:
		return "未知用户"
	}
}

func formatCurrencyMoney(currency string, amount float64) string {
	cur := strings.ToUpper(strings.TrimSpace(currency))
	switch cur {
	case "", "CNY":
		return fmt.Sprintf("¥%.2f", amount)
	case "USD":
		return fmt.Sprintf("$%.2f", amount)
	case "EUR":
		return fmt.Sprintf("€%.2f", amount)
	case "GBP":
		return fmt.Sprintf("£%.2f", amount)
	default:
		return fmt.Sprintf("%s %.2f", cur, amount)
	}
}

func formatCurrencyMap(amounts map[string]float64) string {
	if len(amounts) == 0 {
		return "¥0.00"
	}
	keys := make([]string, 0, len(amounts))
	for k := range amounts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, formatCurrencyMoney(k, amounts[k]))
	}
	return strings.Join(parts, " + ")
}

func formatUSD4(v float64) string {
	if math.Abs(v) < 1e-9 {
		v = 0
	}
	if v < 0 {
		return fmt.Sprintf("-$%.4f", -v)
	}
	return fmt.Sprintf("$%.4f", v)
}

func formatSignedUSD(v float64) string {
	if math.Abs(v) < 1e-9 {
		return "$0.0000"
	}
	if v < 0 {
		return fmt.Sprintf("-$%.4f", -v)
	}
	return fmt.Sprintf("$%.4f", v)
}

func formatIntWithCommas(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out strings.Builder
	if neg {
		out.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

func formatCompactTokens(tokens int64) string {
	switch {
	case tokens >= 1_000_000_000:
		return fmt.Sprintf("%.2fB", float64(tokens)/1_000_000_000)
	case tokens >= 1_000_000:
		return fmt.Sprintf("%.2fM", float64(tokens)/1_000_000)
	case tokens >= 1_000:
		return fmt.Sprintf("%.2fK", float64(tokens)/1_000)
	default:
		return strconv.FormatInt(tokens, 10)
	}
}
