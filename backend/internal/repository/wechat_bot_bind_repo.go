package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

const (
	wechatBindCodeKeyPrefix = "wechat_bind:code:"
	wechatBindWxIDKeyPrefix = "wechat_bind:wxid:"
)

type weChatBotBindRepository struct {
	db  *sql.DB
	rdb *redis.Client
}

// NewWeChatBotBindRepository constructs a PostgreSQL + Redis repository for WeChat bot bindings.
func NewWeChatBotBindRepository(db *sql.DB, rdb *redis.Client) service.WeChatBotBindRepository {
	return &weChatBotBindRepository{db: db, rdb: rdb}
}

func (r *weChatBotBindRepository) GetByWxID(ctx context.Context, wxid string) (*service.WeChatBotBinding, error) {
	if r.db == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	var b service.WeChatBotBinding
	err := r.db.QueryRowContext(
		ctx,
		`SELECT wxid, user_id, wechat_name, bound_at, updated_at FROM wechat_bot_bindings WHERE wxid = $1`,
		wxid,
	).Scan(&b.WxID, &b.UserID, &b.WeChatName, &b.BoundAt, &b.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query wechat_bot_bindings by wxid: %w", err)
	}
	return &b, nil
}

func (r *weChatBotBindRepository) GetByUserID(ctx context.Context, userID int64) (*service.WeChatBotBinding, error) {
	if r.db == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	var b service.WeChatBotBinding
	err := r.db.QueryRowContext(
		ctx,
		`SELECT wxid, user_id, wechat_name, bound_at, updated_at FROM wechat_bot_bindings WHERE user_id = $1`,
		userID,
	).Scan(&b.WxID, &b.UserID, &b.WeChatName, &b.BoundAt, &b.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query wechat_bot_bindings by user_id: %w", err)
	}
	return &b, nil
}

func (r *weChatBotBindRepository) UpsertBinding(ctx context.Context, binding *service.WeChatBotBinding) error {
	if r.db == nil {
		return service.ErrWeChatBotStoreUnavailable
	}
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO wechat_bot_bindings (wxid, user_id, wechat_name, bound_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (wxid) DO UPDATE
		 SET wechat_name = EXCLUDED.wechat_name,
		     updated_at  = EXCLUDED.updated_at
		 WHERE wechat_bot_bindings.user_id = EXCLUDED.user_id`,
		binding.WxID,
		binding.UserID,
		binding.WeChatName,
		binding.BoundAt,
		binding.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert wechat_bot_bindings: %w", err)
	}
	return nil
}

func (r *weChatBotBindRepository) DeleteByWxID(ctx context.Context, wxid string) (bool, error) {
	if r.db == nil {
		return false, service.ErrWeChatBotStoreUnavailable
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM wechat_bot_bindings WHERE wxid = $1`, wxid)
	if err != nil {
		return false, fmt.Errorf("delete wechat_bot_bindings by wxid: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *weChatBotBindRepository) DeleteByUserID(ctx context.Context, userID int64) (bool, error) {
	if r.db == nil {
		return false, service.ErrWeChatBotStoreUnavailable
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM wechat_bot_bindings WHERE user_id = $1`, userID)
	if err != nil {
		return false, fmt.Errorf("delete wechat_bot_bindings by user_id: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *weChatBotBindRepository) SaveBindCode(ctx context.Context, pending *service.WeChatBotPendingCode, ttl time.Duration) error {
	if r.rdb == nil {
		return service.ErrWeChatBotStoreUnavailable
	}
	raw, err := json.Marshal(pending)
	if err != nil {
		return fmt.Errorf("marshal wechat bind code: %w", err)
	}
	wxKey := wechatBindWxIDKeyPrefix + pending.WxID
	if prevCode, err := r.rdb.Get(ctx, wxKey).Result(); err == nil && prevCode != "" && prevCode != pending.Code {
		_ = r.rdb.Del(ctx, wechatBindCodeKeyPrefix+prevCode).Err()
	}
	pipe := r.rdb.TxPipeline()
	pipe.Set(ctx, wechatBindCodeKeyPrefix+pending.Code, raw, ttl)
	pipe.Set(ctx, wxKey, pending.Code, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("save wechat bind code: %w", err)
	}
	return nil
}

func (r *weChatBotBindRepository) GetBindCode(ctx context.Context, code string) (*service.WeChatBotPendingCode, error) {
	if r.rdb == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	raw, err := r.rdb.Get(ctx, wechatBindCodeKeyPrefix+code).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get wechat bind code: %w", err)
	}
	var pending service.WeChatBotPendingCode
	if err := json.Unmarshal(raw, &pending); err != nil {
		return nil, fmt.Errorf("unmarshal wechat bind code: %w", err)
	}
	return &pending, nil
}

func (r *weChatBotBindRepository) ConsumeBindCode(ctx context.Context, code string) (*service.WeChatBotPendingCode, error) {
	if r.rdb == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	raw, err := r.rdb.GetDel(ctx, wechatBindCodeKeyPrefix+code).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("consume wechat bind code: %w", err)
	}
	var pending service.WeChatBotPendingCode
	if err := json.Unmarshal(raw, &pending); err != nil {
		return nil, fmt.Errorf("unmarshal wechat bind code: %w", err)
	}
	_ = r.rdb.Del(ctx, wechatBindWxIDKeyPrefix+pending.WxID).Err()
	return &pending, nil
}

func (r *weChatBotBindRepository) GetRechargeByIdempotencyKey(ctx context.Context, key string) (*service.WeChatBotRechargeRecord, error) {
	if r.db == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	var rec service.WeChatBotRechargeRecord
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, idempotency_key, wxid, user_id, source_type, amount_fen, credit_usd, rate_usd_per_cny, external_ref, notes, created_at
		 FROM wechat_bot_recharges
		 WHERE idempotency_key = $1`,
		key,
	).Scan(
		&rec.ID,
		&rec.IdempotencyKey,
		&rec.WxID,
		&rec.UserID,
		&rec.SourceType,
		&rec.AmountFen,
		&rec.CreditUSD,
		&rec.RateUSDPerCNY,
		&rec.ExternalRef,
		&rec.Notes,
		&rec.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query wechat_bot_recharges: %w", err)
	}
	return &rec, nil
}

func (r *weChatBotBindRepository) ClaimRecharge(ctx context.Context, rec *service.WeChatBotRechargeRecord) (bool, error) {
	if r.db == nil {
		return false, service.ErrWeChatBotStoreUnavailable
	}
	res, err := r.db.ExecContext(
		ctx,
		`INSERT INTO wechat_bot_recharges
		 (idempotency_key, wxid, user_id, source_type, amount_fen, credit_usd, rate_usd_per_cny, external_ref, notes, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		rec.IdempotencyKey,
		rec.WxID,
		rec.UserID,
		rec.SourceType,
		rec.AmountFen,
		rec.CreditUSD,
		rec.RateUSDPerCNY,
		rec.ExternalRef,
		rec.Notes,
		rec.CreatedAt,
	)
	if err != nil {
		return false, fmt.Errorf("insert wechat_bot_recharges: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *weChatBotBindRepository) DeleteRechargeClaim(ctx context.Context, key string) error {
	if r.db == nil {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM wechat_bot_recharges WHERE idempotency_key = $1`, key)
	return err
}

func (r *weChatBotBindRepository) RecordPaymentOrder(ctx context.Context, order *service.WeChatBotPaymentOrderRecord) error {
	if r.db == nil || order == nil {
		return nil
	}
	snapshot, err := json.Marshal(map[string]any{
		"schema_version": 1,
		"provider_key":   "wechat_bot",
		"payment_mode":   order.SourceType,
		"currency":       "CNY",
	})
	if err != nil {
		return fmt.Errorf("marshal wechat payment snapshot: %w", err)
	}
	_, err = r.db.ExecContext(
		ctx,
		`INSERT INTO payment_orders (
			user_id, user_email, user_name, user_notes,
			amount, pay_amount, fee_rate, bonus_amount,
			discount_code, discount_percent, recharge_code,
			out_trade_no, payment_type, payment_trade_no,
			order_type, provider_key, provider_snapshot,
			status, refund_amount, force_refund,
			expires_at, paid_at, completed_at,
			client_ip, src_host, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, 0, 0,
			'', 0, $7,
			$8, 'wxpay', $9,
			'balance', 'wechat_bot', $10::jsonb,
			'COMPLETED', 0, false,
			$11, $11, $11,
			'wechat-bot', 'wechat-bot', $11, $11
		)
		ON CONFLICT (out_trade_no) WHERE out_trade_no <> '' DO NOTHING`,
		order.UserID,
		order.UserEmail,
		order.UserName,
		order.UserNotes,
		order.AmountUSD,
		order.PayAmountCNY,
		order.OutTradeNo,
		order.OutTradeNo,
		order.PaymentTradeNo,
		string(snapshot),
		order.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert payment_orders for wechat recharge: %w", err)
	}
	return nil
}

func (r *weChatBotBindRepository) ListBoundBalances(ctx context.Context) ([]service.WeChatBotBoundBalance, error) {
	if r.db == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT b.wxid, b.user_id, u.email, u.balance, u.status
		 FROM wechat_bot_bindings b
		 JOIN users u ON u.id = b.user_id
		 WHERE u.deleted_at IS NULL
		 ORDER BY b.bound_at ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query bound wechat user balances: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.WeChatBotBoundBalance, 0)
	for rows.Next() {
		var item service.WeChatBotBoundBalance
		if err := rows.Scan(&item.WxID, &item.UserID, &item.Email, &item.Balance, &item.Status); err != nil {
			return nil, fmt.Errorf("scan bound wechat user balance: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bound wechat user balances: %w", err)
	}
	return items, nil
}

func (r *weChatBotBindRepository) ListAdminBindings(ctx context.Context) ([]service.WeChatBotAdminRecipient, error) {
	if r.db == nil {
		return nil, service.ErrWeChatBotStoreUnavailable
	}
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT b.wxid, b.user_id, u.email, COALESCE(u.username, ''), COALESCE(b.wechat_name, '')
		 FROM wechat_bot_bindings b
		 JOIN users u ON u.id = b.user_id
		 WHERE u.deleted_at IS NULL
		   AND u.role = $1
		   AND u.status = $2
		 ORDER BY b.bound_at ASC`,
		service.RoleAdmin,
		service.StatusActive,
	)
	if err != nil {
		return nil, fmt.Errorf("query bound admin wechat recipients: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.WeChatBotAdminRecipient, 0)
	for rows.Next() {
		var item service.WeChatBotAdminRecipient
		if err := rows.Scan(&item.WxID, &item.UserID, &item.Email, &item.Username, &item.WeChatName); err != nil {
			return nil, fmt.Errorf("scan bound admin wechat recipient: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bound admin wechat recipients: %w", err)
	}
	return items, nil
}
