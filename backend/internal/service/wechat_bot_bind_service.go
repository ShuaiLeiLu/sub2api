package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const (
	wechatBotBindCodeTTL      = 5 * time.Minute
	wechatBotBindCodeLength   = 8
	wechatBotBindCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxWeChatWxIDLen          = 128
	maxWeChatNameLen          = 120
	maxWeChatRechargeFen      = 10_000_000 // ¥100,000 sanity cap per single payment
	maxWeChatRechargeRate     = 100.0
)

var (
	ErrWeChatBotWxIDInvalid      = infraerrors.BadRequest("WECHAT_WXID_INVALID", "invalid WeChat ID")
	ErrWeChatBotCodeInvalid      = infraerrors.BadRequest("WECHAT_BIND_CODE_INVALID", "invalid or expired binding code")
	ErrWeChatBotNotBound         = infraerrors.NotFound("WECHAT_NOT_BOUND", "WeChat account is not bound")
	ErrWeChatBotAlreadyBound     = infraerrors.Conflict("WECHAT_ALREADY_BOUND", "this WeChat account is already bound to another Sub2API account")
	ErrWeChatBotUserAlreadyBound = infraerrors.Conflict("USER_ALREADY_BOUND", "this Sub2API account is already bound to another WeChat account")
	ErrWeChatBotStoreUnavailable = infraerrors.ServiceUnavailable("WECHAT_BIND_STORE_UNAVAILABLE", "WeChat binding service is temporarily unavailable")
	ErrWeChatBotRechargeInvalid  = infraerrors.BadRequest("WECHAT_RECHARGE_INVALID", "invalid WeChat recharge request")
)

// WeChatBotBinding represents a persisted binding between a WeChat Pad user and a Sub2API user.
type WeChatBotBinding struct {
	WxID       string    `json:"wxid"`
	UserID     int64     `json:"user_id"`
	WeChatName string    `json:"wechat_name"`
	BoundAt    time.Time `json:"bound_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// WeChatBotPendingCode represents a short-lived one-time binding code stored in Redis.
type WeChatBotPendingCode struct {
	Code       string `json:"code"`
	WxID       string `json:"wxid"`
	WeChatName string `json:"wechat_name"`
	CreatedAt  int64  `json:"created_at"`
	ExpiresAt  int64  `json:"expires_at"`
}

// WeChatBotBindRepository persists WeChat bot bindings and manages short-lived bind codes.
type WeChatBotBindRepository interface {
	GetByWxID(ctx context.Context, wxid string) (*WeChatBotBinding, error)
	GetByUserID(ctx context.Context, userID int64) (*WeChatBotBinding, error)
	UpsertBinding(ctx context.Context, binding *WeChatBotBinding) error
	DeleteByWxID(ctx context.Context, wxid string) (bool, error)
	DeleteByUserID(ctx context.Context, userID int64) (bool, error)

	SaveBindCode(ctx context.Context, pending *WeChatBotPendingCode, ttl time.Duration) error
	GetBindCode(ctx context.Context, code string) (*WeChatBotPendingCode, error)
	ConsumeBindCode(ctx context.Context, code string) (*WeChatBotPendingCode, error)

	GetRechargeByIdempotencyKey(ctx context.Context, key string) (*WeChatBotRechargeRecord, error)
	ClaimRecharge(ctx context.Context, rec *WeChatBotRechargeRecord) (bool, error)
	DeleteRechargeClaim(ctx context.Context, key string) error
	RecordPaymentOrder(ctx context.Context, order *WeChatBotPaymentOrderRecord) error
	ListBoundBalances(ctx context.Context) ([]WeChatBotBoundBalance, error)
	ListAdminBindings(ctx context.Context) ([]WeChatBotAdminRecipient, error)
}

// WeChatBotAdminRecipient describes an active admin user who has bound a WeChat account.
type WeChatBotAdminRecipient struct {
	WxID       string `json:"wxid"`
	UserID     int64  `json:"user_id"`
	Email      string `json:"email"`
	Username   string `json:"username"`
	WeChatName string `json:"wechat_name"`
}

// WeChatBotBoundBalance describes a bound user's current balance for low-balance alerts.
type WeChatBotBoundBalance struct {
	WxID    string  `json:"wxid"`
	UserID  int64   `json:"user_id"`
	Email   string  `json:"email"`
	Balance float64 `json:"balance"`
	Status  string  `json:"status"`
}

// WeChatBotPaymentOrderRecord stores a completed payment_orders entry for a WeChat recharge.
type WeChatBotPaymentOrderRecord struct {
	UserID         int64
	UserEmail      string
	UserName       string
	UserNotes      string
	AmountUSD      float64
	PayAmountCNY   float64
	OutTradeNo     string
	PaymentTradeNo string
	SourceType     string
	CreatedAt      time.Time
}

// WeChatBotRechargeRecord represents one idempotent WeChat transfer/red-packet credit.
type WeChatBotRechargeRecord struct {
	ID             int64     `json:"id"`
	IdempotencyKey string    `json:"idempotency_key"`
	WxID           string    `json:"wxid"`
	UserID         int64     `json:"user_id"`
	SourceType     string    `json:"source_type"`
	AmountFen      int64     `json:"amount_fen"`
	CreditUSD      float64   `json:"credit_usd"`
	RateUSDPerCNY  float64   `json:"rate_usd_per_cny"`
	ExternalRef    string    `json:"external_ref"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
}

// WeChatBotRechargeInput describes one WeChat payment credit request.
type WeChatBotRechargeInput struct {
	IdempotencyKey string
	SourceType     string
	AmountFen      int64
	RateUSDPerCNY  float64
	ExternalRef    string
	Notes          string
}

// WeChatBotRechargeResult summarizes the outcome of a WeChat recharge credit.
type WeChatBotRechargeResult struct {
	AlreadyCredited bool    `json:"already_credited"`
	IdempotencyKey  string  `json:"idempotency_key"`
	SourceType      string  `json:"source_type"`
	AmountFen       int64   `json:"amount_fen"`
	AmountCNY       float64 `json:"amount_cny"`
	CreditUSD       float64 `json:"credit_usd"`
	RateUSDPerCNY   float64 `json:"rate_usd_per_cny"`
	NewBalance      float64 `json:"new_balance"`
	Email           string  `json:"email"`
}

// WeChatBotBindCodeResult is returned to the bot when issuing a one-time bind code.
type WeChatBotBindCodeResult struct {
	AlreadyBound bool   `json:"already_bound"`
	BoundEmail   string `json:"bound_email,omitempty"`
	Code         string `json:"code,omitempty"`
	ExpiresIn    int    `json:"expires_in,omitempty"`
	BindPath     string `json:"bind_path,omitempty"`
	BindURL      string `json:"bind_url,omitempty"`
}

// WeChatBotBindPreview is returned to the logged-in web user before confirming binding.
type WeChatBotBindPreview struct {
	Code                  string `json:"code"`
	WxIDMasked            string `json:"wxid_masked"`
	WeChatName            string `json:"wechat_name"`
	ExpiresIn             int    `json:"expires_in"`
	CurrentUserBound      bool   `json:"current_user_bound"`
	CurrentUserWxIDMasked string `json:"current_user_wxid_masked,omitempty"`
	CurrentUserWeChatName string `json:"current_user_wechat_name,omitempty"`
	SameBinding           bool   `json:"same_binding"`
	WxIDBoundToOther      bool   `json:"wxid_bound_to_other"`
}

// WeChatBotUserBindingStatus describes the current user's WeChat bot binding in web Profile.
type WeChatBotUserBindingStatus struct {
	Bound      bool       `json:"bound"`
	WxIDMasked string     `json:"wxid_masked,omitempty"`
	WeChatName string     `json:"wechat_name,omitempty"`
	BoundAt    *time.Time `json:"bound_at,omitempty"`
}

// WeChatBotSubscriptionView summarizes an active user subscription for WeChat display.
type WeChatBotSubscriptionView struct {
	GroupName     string               `json:"group_name"`
	Status        string               `json:"status"`
	ExpiresAt     *time.Time           `json:"expires_at,omitempty"`
	ExpiresInDays int                  `json:"expires_in_days,omitempty"`
	Daily         *UsageWindowProgress `json:"daily,omitempty"`
	Weekly        *UsageWindowProgress `json:"weekly,omitempty"`
	Monthly       *UsageWindowProgress `json:"monthly,omitempty"`
}

// WeChatBotAccountSummary is returned to the bot for /账户 or /余额 queries.
type WeChatBotAccountSummary struct {
	Bound         bool                           `json:"bound"`
	UserID        int64                          `json:"user_id,omitempty"`
	Email         string                         `json:"email,omitempty"`
	EmailMasked   string                         `json:"email_masked,omitempty"`
	Username      string                         `json:"username,omitempty"`
	Status        string                         `json:"status,omitempty"`
	Balance       float64                        `json:"balance"`
	Concurrency   int                            `json:"concurrency,omitempty"`
	BoundAt       *time.Time                     `json:"bound_at,omitempty"`
	ActiveAPIKeys int64                          `json:"active_api_keys"`
	TotalAPIKeys  int64                          `json:"total_api_keys"`
	Subscriptions []WeChatBotSubscriptionView    `json:"subscriptions"`
	Usage         *usagestats.UserDashboardStats `json:"usage,omitempty"`
}

// WeChatBotAPIKeyView summarizes one user API key with masked secret for WeChat display.
type WeChatBotAPIKeyView struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	KeyMasked string     `json:"key_masked"`
	GroupName string     `json:"group_name,omitempty"`
	Status    string     `json:"status"`
	Quota     float64    `json:"quota"`
	QuotaUsed float64    `json:"quota_used"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// WeChatBotRedeemResult summarizes a card code redemption performed via WeChat.
type WeChatBotRedeemResult struct {
	Code       *RedeemCode `json:"redeem_code"`
	NewBalance float64     `json:"new_balance"`
}

// WeChatBotBindService coordinates account-level WeChat Pad bot binding and account queries.
type WeChatBotBindService struct {
	repo                WeChatBotBindRepository
	userRepo            UserRepository
	subscriptionService *SubscriptionService
	usageService        *UsageService
	redeemService       *RedeemService
	apiKeyService       *APIKeyService
	settingService         *SettingService
	adminService           AdminService
	adminWeChatPushService *AdminWeChatPushService
}

// NewWeChatBotBindService constructs a WeChatBotBindService.
func NewWeChatBotBindService(
	repo WeChatBotBindRepository,
	userRepo UserRepository,
	subscriptionService *SubscriptionService,
	usageService *UsageService,
	redeemService *RedeemService,
	apiKeyService *APIKeyService,
	settingService *SettingService,
	adminService AdminService,
) *WeChatBotBindService {
	return &WeChatBotBindService{
		repo:                repo,
		userRepo:            userRepo,
		subscriptionService: subscriptionService,
		usageService:        usageService,
		redeemService:       redeemService,
		apiKeyService:       apiKeyService,
		settingService:      settingService,
		adminService:        adminService,
	}
}

// SetAdminWeChatPushService attaches admin WeChat push delivery for completed WeChat recharges.
func (s *WeChatBotBindService) SetAdminWeChatPushService(svc *AdminWeChatPushService) {
	if s == nil {
		return
	}
	s.adminWeChatPushService = svc
}

func validateWeChatWxID(raw string) (string, error) {
	wxid := strings.TrimSpace(raw)
	if wxid == "" || len(wxid) > maxWeChatWxIDLen || strings.Contains(wxid, "@") {
		return "", ErrWeChatBotWxIDInvalid
	}
	for _, r := range wxid {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", ErrWeChatBotWxIDInvalid
		}
	}
	return wxid, nil
}

func sanitizeWeChatName(raw string) string {
	clean := strings.TrimSpace(raw)
	runes := []rune(clean)
	if len(runes) > maxWeChatNameLen {
		return string(runes[:maxWeChatNameLen])
	}
	return clean
}

func normalizeWeChatBindCode(raw string) (string, error) {
	cleaned := strings.ToUpper(strings.TrimSpace(raw))
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if len(cleaned) != wechatBotBindCodeLength {
		return "", ErrWeChatBotCodeInvalid
	}
	for i := 0; i < len(cleaned); i++ {
		if !strings.ContainsRune(wechatBotBindCodeAlphabet, rune(cleaned[i])) {
			return "", ErrWeChatBotCodeInvalid
		}
	}
	return cleaned, nil
}

func generateWeChatBindCode() (string, error) {
	max := big.NewInt(int64(len(wechatBotBindCodeAlphabet)))
	buf := make([]byte, wechatBotBindCodeLength)
	for i := range buf {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate bind code: %w", err)
		}
		buf[i] = wechatBotBindCodeAlphabet[n.Int64()]
	}
	return string(buf), nil
}

// MaskWxID masks a WeChat ID for display in web confirmation views.
func MaskWxID(wxid string) string {
	runes := []rune(strings.TrimSpace(wxid))
	if len(runes) <= 6 {
		return "***"
	}
	return string(runes[:4]) + "***" + string(runes[len(runes)-3:])
}

// MaskAPIKey masks an API key while preserving a recognizable prefix and suffix.
func MaskAPIKey(key string) string {
	key = strings.TrimSpace(key)
	if len(key) <= 10 {
		return "****"
	}
	return key[:6] + "..." + key[len(key)-4:]
}

// CreateBindCode issues a short-lived one-time binding code for a WeChat user.
func (s *WeChatBotBindService) CreateBindCode(ctx context.Context, rawWxID, rawWeChatName string) (*WeChatBotBindCodeResult, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return nil, err
	}
	wechatName := sanitizeWeChatName(rawWeChatName)

	existing, err := s.repo.GetByWxID(ctx, wxid)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		emailMasked := ""
		if s.userRepo != nil {
			if user, uErr := s.userRepo.GetByID(ctx, existing.UserID); uErr == nil && user != nil {
				emailMasked = MaskEmail(user.Email)
			}
		}
		return &WeChatBotBindCodeResult{
			AlreadyBound: true,
			BoundEmail:   emailMasked,
		}, nil
	}

	code, err := generateWeChatBindCode()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	pending := &WeChatBotPendingCode{
		Code:       code,
		WxID:       wxid,
		WeChatName: wechatName,
		CreatedAt:  now.Unix(),
		ExpiresAt:  now.Add(wechatBotBindCodeTTL).Unix(),
	}
	if err := s.repo.SaveBindCode(ctx, pending, wechatBotBindCodeTTL); err != nil {
		return nil, err
	}

	bindPath := "/bind-wechat?code=" + code
	bindURL := ""
	if s.settingService != nil {
		if frontend := strings.TrimRight(strings.TrimSpace(s.settingService.GetFrontendURL(ctx)), "/"); frontend != "" {
			bindURL = frontend + bindPath
		}
	}

	return &WeChatBotBindCodeResult{
		AlreadyBound: false,
		Code:         code,
		ExpiresIn:    int(wechatBotBindCodeTTL.Seconds()),
		BindPath:     bindPath,
		BindURL:      bindURL,
	}, nil
}

// PreviewBindCode inspects a pending bind code for the currently logged-in web user without consuming it.
func (s *WeChatBotBindService) PreviewBindCode(ctx context.Context, userID int64, rawCode string) (*WeChatBotBindPreview, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	code, err := normalizeWeChatBindCode(rawCode)
	if err != nil {
		return nil, err
	}
	pending, err := s.repo.GetBindCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if pending == nil {
		return nil, ErrWeChatBotCodeInvalid
	}
	remaining := int(pending.ExpiresAt - time.Now().UTC().Unix())
	if remaining <= 0 {
		return nil, ErrWeChatBotCodeInvalid
	}

	preview := &WeChatBotBindPreview{
		Code:       pending.Code,
		WxIDMasked: MaskWxID(pending.WxID),
		WeChatName: pending.WeChatName,
		ExpiresIn:  remaining,
	}

	if userBinding, err := s.repo.GetByUserID(ctx, userID); err == nil && userBinding != nil {
		preview.CurrentUserBound = true
		preview.CurrentUserWxIDMasked = MaskWxID(userBinding.WxID)
		preview.CurrentUserWeChatName = userBinding.WeChatName
		preview.SameBinding = userBinding.WxID == pending.WxID
	}
	if wxBinding, err := s.repo.GetByWxID(ctx, pending.WxID); err == nil && wxBinding != nil && wxBinding.UserID != userID {
		preview.WxIDBoundToOther = true
	}

	return preview, nil
}

// ConfirmBindCode validates and consumes a pending bind code, binding the WeChat wxid to userID.
func (s *WeChatBotBindService) ConfirmBindCode(ctx context.Context, userID int64, rawCode string) (*WeChatBotUserBindingStatus, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	code, err := normalizeWeChatBindCode(rawCode)
	if err != nil {
		return nil, err
	}
	if s.userRepo != nil {
		user, uErr := s.userRepo.GetByID(ctx, userID)
		if uErr != nil || user == nil {
			return nil, ErrUserNotFound
		}
		if !user.IsActive() {
			return nil, ErrUserNotActive
		}
	}

	// Pre-check before consuming so conflict errors keep the code usable only when needed?
	// Consume atomically to prevent concurrent double-claim of the same code.
	pending, err := s.repo.ConsumeBindCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if pending == nil || pending.ExpiresAt <= time.Now().UTC().Unix() {
		return nil, ErrWeChatBotCodeInvalid
	}

	if existingWx, err := s.repo.GetByWxID(ctx, pending.WxID); err != nil {
		return nil, err
	} else if existingWx != nil && existingWx.UserID != userID {
		return nil, ErrWeChatBotAlreadyBound
	}

	if existingUser, err := s.repo.GetByUserID(ctx, userID); err != nil {
		return nil, err
	} else if existingUser != nil && existingUser.WxID != pending.WxID {
		return nil, ErrWeChatBotUserAlreadyBound
	}

	now := time.Now().UTC()
	binding := &WeChatBotBinding{
		WxID:       pending.WxID,
		UserID:     userID,
		WeChatName: pending.WeChatName,
		BoundAt:    now,
		UpdatedAt:  now,
	}
	if err := s.repo.UpsertBinding(ctx, binding); err != nil {
		return nil, err
	}

	return &WeChatBotUserBindingStatus{
		Bound:      true,
		WxIDMasked: MaskWxID(binding.WxID),
		WeChatName: binding.WeChatName,
		BoundAt:    &binding.BoundAt,
	}, nil
}

// GetUserBindingStatus returns the logged-in web user's current WeChat binding status.
func (s *WeChatBotBindService) GetUserBindingStatus(ctx context.Context, userID int64) (*WeChatBotUserBindingStatus, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	binding, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return &WeChatBotUserBindingStatus{Bound: false}, nil
	}
	boundAt := binding.BoundAt
	return &WeChatBotUserBindingStatus{
		Bound:      true,
		WxIDMasked: MaskWxID(binding.WxID),
		WeChatName: binding.WeChatName,
		BoundAt:    &boundAt,
	}, nil
}

// UnbindByUserID removes the WeChat binding owned by userID.
func (s *WeChatBotBindService) UnbindByUserID(ctx context.Context, userID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrWeChatBotStoreUnavailable
	}
	return s.repo.DeleteByUserID(ctx, userID)
}

// UnbindByWxID removes the binding associated with a WeChat wxid.
func (s *WeChatBotBindService) UnbindByWxID(ctx context.Context, rawWxID string) (bool, error) {
	if s.repo == nil {
		return false, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return false, err
	}
	return s.repo.DeleteByWxID(ctx, wxid)
}

// GetAccountSummaryByWxID returns balance, active subscriptions, and usage statistics for a bound WeChat user.
func (s *WeChatBotBindService) GetAccountSummaryByWxID(ctx context.Context, rawWxID string) (*WeChatBotAccountSummary, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return nil, err
	}
	binding, err := s.repo.GetByWxID(ctx, wxid)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return &WeChatBotAccountSummary{
			Bound:         false,
			Subscriptions: []WeChatBotSubscriptionView{},
		}, nil
	}

	user, err := s.userRepo.GetByID(ctx, binding.UserID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return &WeChatBotAccountSummary{
				Bound:         false,
				Subscriptions: []WeChatBotSubscriptionView{},
			}, nil
		}
		return nil, err
	}

	boundAt := binding.BoundAt
	summary := &WeChatBotAccountSummary{
		Bound:         true,
		UserID:        user.ID,
		Email:         user.Email,
		EmailMasked:   MaskEmail(user.Email),
		Username:      user.Username,
		Status:        user.Status,
		Balance:       user.Balance,
		Concurrency:   user.Concurrency,
		BoundAt:       &boundAt,
		Subscriptions: []WeChatBotSubscriptionView{},
	}

	if s.usageService != nil {
		if stats, uErr := s.usageService.GetUserDashboardStats(ctx, user.ID); uErr == nil && stats != nil {
			summary.Usage = stats
			summary.ActiveAPIKeys = stats.ActiveAPIKeys
			summary.TotalAPIKeys = stats.TotalAPIKeys
		}
	}

	if s.subscriptionService != nil {
		if subs, sErr := s.subscriptionService.ListActiveUserSubscriptions(ctx, user.ID); sErr == nil {
			for i := range subs {
				sub := &subs[i]
				item := WeChatBotSubscriptionView{
					Status: sub.Status,
				}
				if sub.Group != nil {
					item.GroupName = sub.Group.Name
				}
				if !sub.ExpiresAt.IsZero() {
					exp := sub.ExpiresAt
					item.ExpiresAt = &exp
				}
				if prog, pErr := s.subscriptionService.GetSubscriptionProgress(ctx, sub.ID); pErr == nil && prog != nil {
					if prog.GroupName != "" {
						item.GroupName = prog.GroupName
					}
					item.ExpiresInDays = prog.ExpiresInDays
					item.Daily = prog.Daily
					item.Weekly = prog.Weekly
					item.Monthly = prog.Monthly
				}
				summary.Subscriptions = append(summary.Subscriptions, item)
			}
		}
	}

	return summary, nil
}

// ListAPIKeysByWxID lists masked API keys belonging to the Sub2API user bound to wxid.
func (s *WeChatBotBindService) ListAPIKeysByWxID(ctx context.Context, rawWxID string) ([]WeChatBotAPIKeyView, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return nil, err
	}
	binding, err := s.repo.GetByWxID(ctx, wxid)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return nil, ErrWeChatBotNotBound
	}
	if s.apiKeyService == nil {
		return []WeChatBotAPIKeyView{}, nil
	}
	keys, _, err := s.apiKeyService.List(ctx, binding.UserID, pagination.PaginationParams{Page: 1, PageSize: 20}, APIKeyListFilters{})
	if err != nil {
		return nil, err
	}
	out := make([]WeChatBotAPIKeyView, 0, len(keys))
	for i := range keys {
		k := &keys[i]
		groupName := ""
		if k.Group != nil {
			groupName = k.Group.Name
		}
		out = append(out, WeChatBotAPIKeyView{
			ID:        k.ID,
			Name:      k.Name,
			KeyMasked: MaskAPIKey(k.Key),
			GroupName: groupName,
			Status:    k.Status,
			Quota:     k.Quota,
			QuotaUsed: k.QuotaUsed,
			ExpiresAt: k.ExpiresAt,
		})
	}
	return out, nil
}

// RedeemByWxID redeems a Sub2API card code on behalf of the user bound to wxid.
func (s *WeChatBotBindService) RedeemByWxID(ctx context.Context, rawWxID, rawCode string) (*WeChatBotRedeemResult, error) {
	if s.repo == nil || s.redeemService == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(rawCode)
	if code == "" {
		return nil, infraerrors.BadRequest("REDEEM_CODE_EMPTY", "redeem code is required")
	}
	binding, err := s.repo.GetByWxID(ctx, wxid)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return nil, ErrWeChatBotNotBound
	}
	if s.userRepo != nil {
		user, uErr := s.userRepo.GetByID(ctx, binding.UserID)
		if uErr != nil || user == nil {
			return nil, ErrUserNotFound
		}
		if !user.IsActive() {
			return nil, ErrUserNotActive
		}
	}

	redeemed, err := s.redeemService.Redeem(ctx, binding.UserID, code)
	if err != nil {
		return nil, err
	}

	newBalance := 0.0
	if s.userRepo != nil {
		if user, uErr := s.userRepo.GetByID(ctx, binding.UserID); uErr == nil && user != nil {
			newBalance = user.Balance
		}
	}

	return &WeChatBotRedeemResult{
		Code:       redeemed,
		NewBalance: newBalance,
	}, nil
}

// RechargeByWxID credits a bound user's Sub2API balance from a confirmed WeChat transfer or red packet.
// Strictly idempotent on input.IdempotencyKey so retries never double-credit.
func (s *WeChatBotBindService) RechargeByWxID(ctx context.Context, rawWxID string, input WeChatBotRechargeInput) (*WeChatBotRechargeResult, error) {
	if s.repo == nil || s.adminService == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	wxid, err := validateWeChatWxID(rawWxID)
	if err != nil {
		return nil, err
	}
	idemKey := strings.TrimSpace(input.IdempotencyKey)
	if idemKey == "" || len(idemKey) > 180 {
		return nil, ErrWeChatBotRechargeInvalid
	}
	sourceType := strings.TrimSpace(input.SourceType)
	if sourceType != "transfer" && sourceType != "red_packet" {
		return nil, ErrWeChatBotRechargeInvalid
	}
	if input.AmountFen <= 0 || input.AmountFen > maxWeChatRechargeFen {
		return nil, ErrWeChatBotRechargeInvalid
	}
	rate := input.RateUSDPerCNY
	if rate <= 0 {
		rate = 1.0
	}
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate > maxWeChatRechargeRate {
		return nil, ErrWeChatBotRechargeInvalid
	}
	creditUSD := math.Round(float64(input.AmountFen)*rate) / 100.0
	if creditUSD <= 0 {
		return nil, ErrWeChatBotRechargeInvalid
	}

	// Fast path: return prior record if this payment was already credited.
	if existing, err := s.repo.GetRechargeByIdempotencyKey(ctx, idemKey); err != nil {
		return nil, err
	} else if existing != nil {
		bal, email := 0.0, ""
		if s.userRepo != nil {
			if user, uErr := s.userRepo.GetByID(ctx, existing.UserID); uErr == nil && user != nil {
				bal = user.Balance
				email = user.Email
			}
		}
		return &WeChatBotRechargeResult{
			AlreadyCredited: true,
			IdempotencyKey:  existing.IdempotencyKey,
			SourceType:      existing.SourceType,
			AmountFen:       existing.AmountFen,
			AmountCNY:       float64(existing.AmountFen) / 100.0,
			CreditUSD:       existing.CreditUSD,
			RateUSDPerCNY:   existing.RateUSDPerCNY,
			NewBalance:      bal,
			Email:           email,
		}, nil
	}

	binding, err := s.repo.GetByWxID(ctx, wxid)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return nil, ErrWeChatBotNotBound
	}
	userEmail := ""
	userName := ""
	if s.userRepo != nil {
		user, uErr := s.userRepo.GetByID(ctx, binding.UserID)
		if uErr != nil || user == nil {
			return nil, ErrUserNotFound
		}
		if !user.IsActive() {
			return nil, ErrUserNotActive
		}
		userEmail = user.Email
		userName = strings.TrimSpace(user.Username)
	}

	label := "微信转账"
	if sourceType == "red_packet" {
		label = "微信红包"
	}
	extRef := strings.TrimSpace(input.ExternalRef)
	if len(extRef) > 120 {
		extRef = extRef[:120]
	}
	notes := strings.TrimSpace(input.Notes)
	if notes == "" {
		notes = fmt.Sprintf("%s自动充值 ¥%.2f (倍率 %.4g, ref=%s)", label, float64(input.AmountFen)/100.0, rate, idemKey)
	}
	if len(notes) > 240 {
		notes = notes[:240]
	}

	rec := &WeChatBotRechargeRecord{
		IdempotencyKey: idemKey,
		WxID:           wxid,
		UserID:         binding.UserID,
		SourceType:     sourceType,
		AmountFen:      input.AmountFen,
		CreditUSD:      creditUSD,
		RateUSDPerCNY:  rate,
		ExternalRef:    extRef,
		Notes:          notes,
		CreatedAt:      time.Now().UTC(),
	}
	claimed, err := s.repo.ClaimRecharge(ctx, rec)
	if err != nil {
		return nil, err
	}
	if !claimed {
		// Concurrent duplicate won the unique constraint race.
		existing, gErr := s.repo.GetRechargeByIdempotencyKey(ctx, idemKey)
		if gErr != nil || existing == nil {
			return nil, ErrWeChatBotStoreUnavailable
		}
		bal := 0.0
		if s.userRepo != nil {
			if user, uErr := s.userRepo.GetByID(ctx, existing.UserID); uErr == nil && user != nil {
				bal = user.Balance
				userEmail = user.Email
			}
		}
		return &WeChatBotRechargeResult{
			AlreadyCredited: true,
			IdempotencyKey:  existing.IdempotencyKey,
			SourceType:      existing.SourceType,
			AmountFen:       existing.AmountFen,
			AmountCNY:       float64(existing.AmountFen) / 100.0,
			CreditUSD:       existing.CreditUSD,
			RateUSDPerCNY:   existing.RateUSDPerCNY,
			NewBalance:      bal,
			Email:           userEmail,
		}, nil
	}

	updatedUser, err := s.adminService.UpdateUserBalance(ctx, binding.UserID, creditUSD, "add", notes)
	if err != nil {
		// Release the idempotency claim so a legitimate retry can credit the user.
		_ = s.repo.DeleteRechargeClaim(ctx, idemKey)
		return nil, err
	}

	newBal := 0.0
	if updatedUser != nil {
		newBal = updatedUser.Balance
		if updatedUser.Email != "" {
			userEmail = updatedUser.Email
		}
		if userName == "" && strings.TrimSpace(updatedUser.Username) != "" {
			userName = strings.TrimSpace(updatedUser.Username)
		}
	}
	if userName == "" {
		userName = userEmail
	}
	if len(userName) > 100 {
		userName = userName[:100]
	}

	outTradeNo := buildWeChatOrderOutTradeNo(sourceType, extRef, idemKey)
	paymentTradeNo := extRef
	if paymentTradeNo == "" {
		paymentTradeNo = outTradeNo
	}
	if err := s.repo.RecordPaymentOrder(ctx, &WeChatBotPaymentOrderRecord{
		UserID:         binding.UserID,
		UserEmail:      userEmail,
		UserName:       userName,
		UserNotes:      notes,
		AmountUSD:      creditUSD,
		PayAmountCNY:   float64(input.AmountFen) / 100.0,
		OutTradeNo:     outTradeNo,
		PaymentTradeNo: paymentTradeNo,
		SourceType:     sourceType,
		CreatedAt:      rec.CreatedAt,
	}); err != nil {
		slog.Warn("record payment_orders row for wechat recharge failed", "user_id", binding.UserID, "out_trade_no", outTradeNo, "error", err)
	}

	if s.adminWeChatPushService != nil {
		orderType := "wechat_transfer"
		if sourceType == "red_packet" {
			orderType = "wechat_red_packet"
		}
		s.adminWeChatPushService.NotifyOrderCompletedAsync(AdminOrderPushEvent{
			OrderNo:       outTradeNo,
			OrderType:     orderType,
			PaymentMethod: "wxpay",
			UserID:        binding.UserID,
			UserEmail:     userEmail,
			UserName:      userName,
			PayAmount:     float64(input.AmountFen) / 100.0,
			Currency:      "CNY",
			CreditedUSD:   creditUSD,
			CompletedAt:   rec.CreatedAt,
		})
	}

	return &WeChatBotRechargeResult{
		AlreadyCredited: false,
		IdempotencyKey:  idemKey,
		SourceType:      sourceType,
		AmountFen:       input.AmountFen,
		AmountCNY:       float64(input.AmountFen) / 100.0,
		CreditUSD:       creditUSD,
		RateUSDPerCNY:   rate,
		NewBalance:      newBal,
		Email:           userEmail,
	}, nil
}

// ListBoundBalances returns current balances of all bound WeChat users for alert checks.
func (s *WeChatBotBindService) ListBoundBalances(ctx context.Context) ([]WeChatBotBoundBalance, error) {
	if s.repo == nil {
		return nil, ErrWeChatBotStoreUnavailable
	}
	items, err := s.repo.ListBoundBalances(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []WeChatBotBoundBalance{}
	}
	return items, nil
}

func buildWeChatOrderOutTradeNo(sourceType, externalRef, idempotencyKey string) string {
	prefix := "WXTF"
	if sourceType == "red_packet" {
		prefix = "WXRP"
	}
	cleanRef := strings.TrimSpace(externalRef)
	if cleanRef != "" && len(prefix)+len(cleanRef) <= 64 {
		asciiOK := true
		for _, r := range cleanRef {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || r == '-') {
				asciiOK = false
				break
			}
		}
		if asciiOK {
			return prefix + cleanRef
		}
	}
	sum := sha256.Sum256([]byte(idempotencyKey))
	return prefix + strings.ToUpper(hex.EncodeToString(sum[:12]))
}
