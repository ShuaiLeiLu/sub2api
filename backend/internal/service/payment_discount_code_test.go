//go:build unit

package service

import (
	"context"
	"math"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestValidateDiscountCodePercent(t *testing.T) {
	for _, valid := range []float64{0.01, 1, 12.5, 15, 50, 99.99} {
		require.NoError(t, ValidateDiscountCodePercent(valid), "expected %.4f to be valid", valid)
	}
	for _, invalid := range []float64{0, -1, -15, 100, 105, 12.345, math.NaN(), math.Inf(1), math.Inf(-1)} {
		require.Error(t, ValidateDiscountCodePercent(invalid), "expected %v to be invalid", invalid)
	}
}

func TestApplyDiscountCodeToQuote_StacksWithRechargeBonus(t *testing.T) {
	// 核心场景：10% 充值赠送 + 15% 优惠码；充值 100 元 → 实付 85 元，到账 110 元。
	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 1,
		RechargeBonusMode:         RechargeBonusModeBonus,
		RechargeBonusTiers: []RechargeBonusTier{
			{MinAmount: 100, BonusPercent: 10},
		},
	}

	baseQuote := quoteRechargeBonus(cfg, 100, "CNY")
	require.Equal(t, 100.0, baseQuote.PayBase)
	require.Equal(t, 110.0, baseQuote.Credited)
	require.Equal(t, 10.0, baseQuote.Bonus)

	stacked, err := applyDiscountCodeToQuote(baseQuote, 15, cfg.BalanceRechargeMultiplier, "CNY")
	require.NoError(t, err)
	require.Equal(t, 85.0, stacked.PayBase)
	require.Equal(t, 110.0, stacked.Credited)
	require.Equal(t, 25.0, stacked.Bonus)

	// 推广返利基数剔除免费额度后应为实付对应的 85
	order := &dbent.PaymentOrder{
		OrderType:   payment.OrderTypeBalance,
		Amount:      stacked.Credited,
		BonusAmount: stacked.Bonus,
	}
	require.Equal(t, 85.0, paymentOrderAmountWithoutBonus(order))
}

func TestApplyDiscountCodeToQuote_NonUnitMultiplier(t *testing.T) {
	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 0.14,
		RechargeBonusMode:         RechargeBonusModeBonus,
		RechargeBonusTiers: []RechargeBonusTier{
			{MinAmount: 100, BonusPercent: 10},
		},
	}

	baseQuote := quoteRechargeBonus(cfg, 100, "CNY")
	require.Equal(t, 100.0, baseQuote.PayBase)
	require.Equal(t, 15.4, baseQuote.Credited)
	require.Equal(t, 1.4, baseQuote.Bonus)

	stacked, err := applyDiscountCodeToQuote(baseQuote, 15, cfg.BalanceRechargeMultiplier, "CNY")
	require.NoError(t, err)
	require.Equal(t, 85.0, stacked.PayBase)
	require.Equal(t, 15.4, stacked.Credited)
	require.Equal(t, 3.5, stacked.Bonus) // 15.40 - (85 * 0.14 = 11.90) = 3.50
}

func TestApplyDiscountCodeToQuote_StacksWithDiscountTierMode(t *testing.T) {
	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 1,
		RechargeBonusMode:         RechargeBonusModeDiscount,
		RechargeBonusTiers: []RechargeBonusTier{
			{MinAmount: 100, BonusPercent: 10},
		},
	}

	baseQuote := quoteRechargeBonus(cfg, 100, "CNY")
	require.Equal(t, 90.0, baseQuote.PayBase)
	require.Equal(t, 100.0, baseQuote.Credited)

	stacked, err := applyDiscountCodeToQuote(baseQuote, 15, cfg.BalanceRechargeMultiplier, "CNY")
	require.NoError(t, err)
	require.Equal(t, 76.5, stacked.PayBase)
	require.Equal(t, 100.0, stacked.Credited)
	require.Equal(t, 23.5, stacked.Bonus)
}

func TestApplyDiscountCodeToQuote_NoTiers(t *testing.T) {
	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 1,
	}
	baseQuote := quoteRechargeBonus(cfg, 100, "CNY")
	stacked, err := applyDiscountCodeToQuote(baseQuote, 15, cfg.BalanceRechargeMultiplier, "CNY")
	require.NoError(t, err)
	require.Equal(t, 85.0, stacked.PayBase)
	require.Equal(t, 100.0, stacked.Credited)
	require.Equal(t, 15.0, stacked.Bonus)
}

func TestApplyDiscountCodeToQuote_RejectsZeroDiscountedPayBase(t *testing.T) {
	quote := rechargeBonusQuote{PayBase: 0.01, Credited: 0.01}
	_, err := applyDiscountCodeToQuote(quote, 99, 1, "CNY")
	require.Error(t, err)
}

func TestRedeemService_DiscountCodeValidationAndRedeemRejection(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)

	codes := map[string]*RedeemCode{
		"DISC-OK":       {ID: 1, Code: "DISC-OK", Type: RedeemTypeDiscount, Value: 15, Status: StatusUnused, ExpiresAt: &future},
		"DISC-USED":     {ID: 2, Code: "DISC-USED", Type: RedeemTypeDiscount, Value: 15, Status: StatusUsed},
		"DISC-EXPIRED":  {ID: 3, Code: "DISC-EXPIRED", Type: RedeemTypeDiscount, Value: 15, Status: StatusUnused, ExpiresAt: &past},
		"DISC-DISABLED": {ID: 4, Code: "DISC-DISABLED", Type: RedeemTypeDiscount, Value: 15, Status: StatusDisabled},
		"BAL-CODE":      {ID: 5, Code: "BAL-CODE", Type: RedeemTypeBalance, Value: 10, Status: StatusUnused},
	}

	repo := &discountCodeRepoStub{codes: codes}
	svc := NewRedeemService(repo, nil, nil, nil, nil, nil, nil, nil)

	// 1. ValidateDiscountCode succeeds for valid unused discount code
	rc, err := svc.ValidateDiscountCode(context.Background(), 42, "DISC-OK")
	require.NoError(t, err)
	require.Equal(t, 15.0, rc.Value)

	// 2. ValidateDiscountCode returns specific errors
	_, err = svc.ValidateDiscountCode(context.Background(), 42, "NO-SUCH")
	require.ErrorIs(t, err, ErrRedeemCodeNotFound)

	_, err = svc.ValidateDiscountCode(context.Background(), 42, "DISC-USED")
	require.ErrorIs(t, err, ErrRedeemCodeUsed)

	_, err = svc.ValidateDiscountCode(context.Background(), 42, "DISC-EXPIRED")
	require.ErrorIs(t, err, ErrRedeemCodeExpired)

	_, err = svc.ValidateDiscountCode(context.Background(), 42, "DISC-DISABLED")
	require.ErrorIs(t, err, ErrRedeemCodeDisabled)

	_, err = svc.ValidateDiscountCode(context.Background(), 42, "BAL-CODE")
	require.ErrorIs(t, err, ErrRedeemCodeNotDiscount)

	// 3. Normal Redeem rejects discount code with clear error message
	_, err = svc.Redeem(context.Background(), 42, "DISC-OK")
	require.Error(t, err)
	require.Equal(t, "discount codes can only be used during recharge", infraerrors.Message(err))

	// 4. ClaimDiscountCodeInTx claims once and rejects duplicate claim
	claimed, err := svc.ClaimDiscountCodeInTx(context.Background(), 42, "DISC-OK")
	require.NoError(t, err)
	require.Equal(t, "DISC-OK", claimed.Code)
	require.Equal(t, StatusUsed, codes["DISC-OK"].Status)

	_, err = svc.ClaimDiscountCodeInTx(context.Background(), 42, "DISC-OK")
	require.ErrorIs(t, err, ErrRedeemCodeUsed)
}

type discountCodeRepoStub struct {
	RedeemCodeRepository
	codes map[string]*RedeemCode
}

func (r *discountCodeRepoStub) GetByCode(_ context.Context, code string) (*RedeemCode, error) {
	rc, ok := r.codes[code]
	if !ok {
		return nil, ErrRedeemCodeNotFound
	}
	clone := *rc
	return &clone, nil
}

func (r *discountCodeRepoStub) Use(_ context.Context, id, userID int64) error {
	for _, rc := range r.codes {
		if rc.ID == id {
			if rc.Status != StatusUnused {
				return ErrRedeemCodeUsed
			}
			now := time.Now()
			rc.Status = StatusUsed
			rc.UsedBy = &userID
			rc.UsedAt = &now
			return nil
		}
	}
	return ErrRedeemCodeNotFound
}
