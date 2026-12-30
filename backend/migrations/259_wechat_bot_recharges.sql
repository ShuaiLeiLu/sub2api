-- 259_wechat_bot_recharges.sql
-- Idempotent audit ledger for WeChat Pad bot transfer & red-packet recharges.

CREATE TABLE IF NOT EXISTS wechat_bot_recharges (
    id               BIGSERIAL PRIMARY KEY,
    idempotency_key  TEXT NOT NULL UNIQUE,
    wxid             TEXT NOT NULL,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_type      TEXT NOT NULL CHECK (source_type IN ('transfer', 'red_packet')),
    amount_fen       BIGINT NOT NULL CHECK (amount_fen > 0),
    credit_usd       DOUBLE PRECISION NOT NULL CHECK (credit_usd > 0),
    rate_usd_per_cny DOUBLE PRECISION NOT NULL CHECK (rate_usd_per_cny > 0),
    external_ref     TEXT NOT NULL DEFAULT '',
    notes            TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wechat_bot_recharges_user_id
    ON wechat_bot_recharges (user_id, created_at DESC);
