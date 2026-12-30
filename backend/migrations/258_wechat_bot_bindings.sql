-- 258_wechat_bot_bindings.sql
-- Account-level bindings between WeChat Pad bot users (wxid) and Sub2API accounts.

CREATE TABLE IF NOT EXISTS wechat_bot_bindings (
    wxid        TEXT PRIMARY KEY,
    user_id     BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    wechat_name TEXT NOT NULL DEFAULT '',
    bound_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wechat_bot_bindings_user_id
    ON wechat_bot_bindings (user_id);
