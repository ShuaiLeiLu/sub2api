-- 移除旧版注册优惠码表及设置项，并为充值订单添加兑换码优惠码字段。
DROP TABLE IF EXISTS promo_code_usages;
DROP TABLE IF EXISTS promo_codes;
DELETE FROM settings WHERE key = 'promo_code_enabled';

ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS discount_code VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS discount_percent DECIMAL(10,2) NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_payment_orders_discount_code ON payment_orders (discount_code) WHERE discount_code <> '';
