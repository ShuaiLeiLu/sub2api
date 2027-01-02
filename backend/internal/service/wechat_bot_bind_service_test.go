package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type memWeChatBotBindRepo struct {
	byWx      map[string]*WeChatBotBinding
	byUser    map[int64]*WeChatBotBinding
	codes     map[string]*WeChatBotPendingCode
	recharges map[string]*WeChatBotRechargeRecord
	orders    []*WeChatBotPaymentOrderRecord
}

func newMemWeChatBotBindRepo() *memWeChatBotBindRepo {
	return &memWeChatBotBindRepo{
		byWx:      map[string]*WeChatBotBinding{},
		byUser:    map[int64]*WeChatBotBinding{},
		codes:     map[string]*WeChatBotPendingCode{},
		recharges: map[string]*WeChatBotRechargeRecord{},
	}
}

func (m *memWeChatBotBindRepo) GetByWxID(_ context.Context, wxid string) (*WeChatBotBinding, error) {
	return m.byWx[wxid], nil
}

func (m *memWeChatBotBindRepo) GetByUserID(_ context.Context, userID int64) (*WeChatBotBinding, error) {
	return m.byUser[userID], nil
}

func (m *memWeChatBotBindRepo) UpsertBinding(_ context.Context, b *WeChatBotBinding) error {
	cp := *b
	m.byWx[b.WxID] = &cp
	m.byUser[b.UserID] = &cp
	return nil
}

func (m *memWeChatBotBindRepo) DeleteByWxID(_ context.Context, wxid string) (bool, error) {
	b, ok := m.byWx[wxid]
	if !ok {
		return false, nil
	}
	delete(m.byWx, wxid)
	delete(m.byUser, b.UserID)
	return true, nil
}

func (m *memWeChatBotBindRepo) DeleteByUserID(_ context.Context, userID int64) (bool, error) {
	b, ok := m.byUser[userID]
	if !ok {
		return false, nil
	}
	delete(m.byUser, userID)
	delete(m.byWx, b.WxID)
	return true, nil
}

func (m *memWeChatBotBindRepo) SaveBindCode(_ context.Context, p *WeChatBotPendingCode, _ time.Duration) error {
	cp := *p
	m.codes[p.Code] = &cp
	return nil
}

func (m *memWeChatBotBindRepo) GetBindCode(_ context.Context, code string) (*WeChatBotPendingCode, error) {
	return m.codes[code], nil
}

func (m *memWeChatBotBindRepo) ConsumeBindCode(_ context.Context, code string) (*WeChatBotPendingCode, error) {
	p, ok := m.codes[code]
	if !ok {
		return nil, nil
	}
	delete(m.codes, code)
	return p, nil
}

func (m *memWeChatBotBindRepo) GetRechargeByIdempotencyKey(_ context.Context, key string) (*WeChatBotRechargeRecord, error) {
	return m.recharges[key], nil
}

func (m *memWeChatBotBindRepo) ClaimRecharge(_ context.Context, rec *WeChatBotRechargeRecord) (bool, error) {
	if _, exists := m.recharges[rec.IdempotencyKey]; exists {
		return false, nil
	}
	cp := *rec
	m.recharges[rec.IdempotencyKey] = &cp
	return true, nil
}

func (m *memWeChatBotBindRepo) DeleteRechargeClaim(_ context.Context, key string) error {
	delete(m.recharges, key)
	return nil
}

func (m *memWeChatBotBindRepo) RecordPaymentOrder(_ context.Context, order *WeChatBotPaymentOrderRecord) error {
	cp := *order
	m.orders = append(m.orders, &cp)
	return nil
}

func (m *memWeChatBotBindRepo) ListBoundBalances(_ context.Context) ([]WeChatBotBoundBalance, error) {
	return []WeChatBotBoundBalance{}, nil
}

func (m *memWeChatBotBindRepo) ListAdminBindings(_ context.Context) ([]WeChatBotAdminRecipient, error) {
	return []WeChatBotAdminRecipient{}, nil
}

type fakeAdminBalanceService struct {
	AdminService
	balance float64
	calls   int
	failErr error
}

func (f *fakeAdminBalanceService) UpdateUserBalance(_ context.Context, userID int64, balance float64, operation string, _ string) (*User, error) {
	f.calls++
	if f.failErr != nil {
		return nil, f.failErr
	}
	if operation == "add" {
		f.balance += balance
	}
	return &User{ID: userID, Email: "alice@example.com", Balance: f.balance, Status: StatusActive}, nil
}

func TestWeChatBotBindLifecycleAndConflicts(t *testing.T) {
	ctx := context.Background()
	repo := newMemWeChatBotBindRepo()
	svc := NewWeChatBotBindService(repo, nil, nil, nil, nil, nil, nil, nil)

	// Reject chatroom IDs as wxid.
	_, err := svc.CreateBindCode(ctx, "12345@chatroom", "Group")
	require.True(t, errors.Is(err, ErrWeChatBotWxIDInvalid))

	// Issue bind code for wxid_alice.
	issued, err := svc.CreateBindCode(ctx, "wxid_alice001", "Alice")
	require.NoError(t, err)
	require.False(t, issued.AlreadyBound)
	require.Len(t, issued.Code, wechatBotBindCodeLength)
	require.Equal(t, "/bind-wechat?code="+issued.Code, issued.BindPath)

	// Preview does not consume the code.
	preview, err := svc.PreviewBindCode(ctx, 101, issued.Code)
	require.NoError(t, err)
	require.Equal(t, "Alice", preview.WeChatName)
	require.False(t, preview.CurrentUserBound)
	require.False(t, preview.WxIDBoundToOther)

	// Confirm binds user 101 -> wxid_alice001 and consumes the code.
	status, err := svc.ConfirmBindCode(ctx, 101, issued.Code)
	require.NoError(t, err)
	require.True(t, status.Bound)
	require.Equal(t, "Alice", status.WeChatName)

	// Reusing the same code fails.
	_, err = svc.ConfirmBindCode(ctx, 101, issued.Code)
	require.True(t, errors.Is(err, ErrWeChatBotCodeInvalid))

	// Issuing again for already-bound wxid reports AlreadyBound.
	again, err := svc.CreateBindCode(ctx, "wxid_alice001", "Alice")
	require.NoError(t, err)
	require.True(t, again.AlreadyBound)

	// Another wxid cannot bind to user 101 while user 101 is still bound.
	issued2, err := svc.CreateBindCode(ctx, "wxid_bob002", "Bob")
	require.NoError(t, err)
	_, err = svc.ConfirmBindCode(ctx, 101, issued2.Code)
	require.True(t, errors.Is(err, ErrWeChatBotUserAlreadyBound))

	// Unbinding user 101 allows re-binding cleanly.
	removed, err := svc.UnbindByUserID(ctx, 101)
	require.NoError(t, err)
	require.True(t, removed)

	issued3, err := svc.CreateBindCode(ctx, "wxid_bob002", "Bob")
	require.NoError(t, err)
	status3, err := svc.ConfirmBindCode(ctx, 101, issued3.Code)
	require.NoError(t, err)
	require.True(t, status3.Bound)
	require.Equal(t, "Bob", status3.WeChatName)
}

func TestWeChatBotMaskHelpers(t *testing.T) {
	require.Contains(t, MaskEmail("alice@example.com"), "***")
	require.Contains(t, MaskEmail("alice@example.com"), "@example.com")
	require.Equal(t, "wxid***112", MaskWxID("wxid_0267592675112"))
	require.Equal(t, "sk-123...90ab", MaskAPIKey("sk-1234567890ab"))
}

func TestWeChatBotRechargeIdempotencyAndValidation(t *testing.T) {
	ctx := context.Background()
	repo := newMemWeChatBotBindRepo()
	adminSvc := &fakeAdminBalanceService{balance: 5.0}
	svc := NewWeChatBotBindService(repo, nil, nil, nil, nil, nil, nil, adminSvc)

	// Unbound user must be rejected without touching balance.
	_, err := svc.RechargeByWxID(ctx, "wxid_unbound", WeChatBotRechargeInput{
		IdempotencyKey: "transfer:t0",
		SourceType:     "transfer",
		AmountFen:      1000,
		RateUSDPerCNY:  1.0,
	})
	require.True(t, errors.Is(err, ErrWeChatBotNotBound))
	require.Equal(t, 0, adminSvc.calls)

	// Bind wxid_alice -> user 42.
	require.NoError(t, repo.UpsertBinding(ctx, &WeChatBotBinding{
		WxID:   "wxid_alice",
		UserID: 42,
	}))

	// Invalid inputs are rejected.
	for _, bad := range []WeChatBotRechargeInput{
		{IdempotencyKey: "", SourceType: "transfer", AmountFen: 100},
		{IdempotencyKey: "k1", SourceType: "other", AmountFen: 100},
		{IdempotencyKey: "k2", SourceType: "transfer", AmountFen: 0},
		{IdempotencyKey: "k3", SourceType: "transfer", AmountFen: -50},
		{IdempotencyKey: "k4", SourceType: "transfer", AmountFen: maxWeChatRechargeFen + 1},
	} {
		_, err = svc.RechargeByWxID(ctx, "wxid_alice", bad)
		require.True(t, errors.Is(err, ErrWeChatBotRechargeInvalid))
	}

	// First recharge succeeds (1000 fen * 1.0 = $10.00 -> new balance $15.00).
	res1, err := svc.RechargeByWxID(ctx, "wxid_alice", WeChatBotRechargeInput{
		IdempotencyKey: "transfer:tx1001",
		SourceType:     "transfer",
		AmountFen:      1000,
		RateUSDPerCNY:  1.0,
	})
	require.NoError(t, err)
	require.False(t, res1.AlreadyCredited)
	require.InDelta(t, 10.0, res1.CreditUSD, 1e-6)
	require.InDelta(t, 15.0, res1.NewBalance, 1e-6)
	require.Equal(t, 1, adminSvc.calls)
	require.Len(t, repo.orders, 1)
	require.InDelta(t, 10.0, repo.orders[0].AmountUSD, 1e-6)
	require.InDelta(t, 10.0, repo.orders[0].PayAmountCNY, 1e-6)

	// Duplicate with same idempotency_key MUST NOT double-credit.
	res2, err := svc.RechargeByWxID(ctx, "wxid_alice", WeChatBotRechargeInput{
		IdempotencyKey: "transfer:tx1001",
		SourceType:     "transfer",
		AmountFen:      1000,
		RateUSDPerCNY:  1.0,
	})
	require.NoError(t, err)
	require.True(t, res2.AlreadyCredited)
	require.Equal(t, 1, adminSvc.calls)
	require.Len(t, repo.orders, 1)

	// Red packet with custom rate (500 fen = ¥5.00 * 1.5 = $7.50 -> new balance $22.50).
	res3, err := svc.RechargeByWxID(ctx, "wxid_alice", WeChatBotRechargeInput{
		IdempotencyKey: "red_packet:rp9001",
		SourceType:     "red_packet",
		AmountFen:      500,
		RateUSDPerCNY:  1.5,
	})
	require.NoError(t, err)
	require.False(t, res3.AlreadyCredited)
	require.InDelta(t, 7.5, res3.CreditUSD, 1e-6)
	require.InDelta(t, 22.5, res3.NewBalance, 1e-6)
	require.Equal(t, 2, adminSvc.calls)

	// Transient balance failure releases claim so retry succeeds.
	adminSvc.failErr = errors.New("db hiccup")
	_, err = svc.RechargeByWxID(ctx, "wxid_alice", WeChatBotRechargeInput{
		IdempotencyKey: "transfer:tx_retry",
		SourceType:     "transfer",
		AmountFen:      200,
		RateUSDPerCNY:  1.0,
	})
	require.Error(t, err)

	adminSvc.failErr = nil
	resRetry, err := svc.RechargeByWxID(ctx, "wxid_alice", WeChatBotRechargeInput{
		IdempotencyKey: "transfer:tx_retry",
		SourceType:     "transfer",
		AmountFen:      200,
		RateUSDPerCNY:  1.0,
	})
	require.NoError(t, err)
	require.False(t, resRetry.AlreadyCredited)
	require.InDelta(t, 24.5, resRetry.NewBalance, 1e-6)
}
