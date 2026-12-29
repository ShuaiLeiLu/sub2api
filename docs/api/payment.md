# 支付、Webhook 与外部支付集成 API

Sub2API 内置完整的在线支付与订阅购买能力，支持 **EasyPay（易支付）**、**支付宝官方**、**微信支付官方**、**Stripe** 与 **Airwallex**，同时保留外部支付系统通过 Admin API 对接的能力。

> 返回总览：[API 参考总览](README.md)  
> 配置与部署指南：[支付配置指南（中文）](../PAYMENT_CN.md) · [Payment Guide (EN)](../PAYMENT.md)  
> 外部支付系统集成规范：[ADMIN_PAYMENT_INTEGRATION_API.md](../ADMIN_PAYMENT_INTEGRATION_API.md)

---

## 1. 用户支付接口（需 JWT 认证）

路径前缀：`/api/v1/payment`

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/payment/config` | 获取当前启用的支付开关、货币汇率、最低/最高充值金额等公开配置 |
| `GET` | `/api/v1/payment/checkout-info` | 获取收银台可用支付渠道列表与费率信息 |
| `GET` | `/api/v1/payment/plans` | 获取在售订阅套餐列表 |
| `GET` | `/api/v1/payment/limits` | 获取当前用户的限额与各支付通道限额状态 |
| `POST` | `/api/v1/payment/validate-discount-code` | 校验优惠码 / 折扣码并返回折后金额预览 |
| `POST` | `/api/v1/payment/orders` | 创建余额充值或订阅购买订单，返回支付链接 / 二维码 / SDK 参数 |
| `POST` | `/api/v1/payment/orders/verify` | 主动校验订单支付状态并触发履约 |
| `GET` | `/api/v1/payment/orders/my` | 分页查询当前用户的历史订单 |
| `GET` | `/api/v1/payment/orders/:id` | 查询单个订单详情 |
| `POST` | `/api/v1/payment/orders/:id/cancel` | 取消未支付订单 |
| `POST` | `/api/v1/payment/orders/:id/refund-request` | 发起订单退款申请 |
| `GET` | `/api/v1/payment/orders/refund-eligible-providers` | 查询支持原路退款的支付渠道 |

---

## 2. 公开支付结果回跳查询（无需认证）

用于浏览器从第三方收银台跳回支付结果页（如微信内跳转或新标签打开场景）时恢复订单状态：

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/v1/payment/public/orders/resolve` | **推荐**：通过签名 `resume_token` 安全恢复并查询订单状态 |
| `POST` | `/api/v1/payment/public/orders/verify` | 兼容路径：通过 `out_trade_no` 查询状态（按 IP 限流 20 次/分钟以防枚举） |

---

## 3. 支付渠道 Webhook 回调（无需认证，内置签名校验）

请在对应支付服务商后台配置下列回调地址：

| 方法 | 路径 | 支付渠道 |
|------|------|----------|
| `GET` / `POST` | `/api/v1/payment/webhook/easypay` | EasyPay 易支付异步通知 |
| `POST` | `/api/v1/payment/webhook/alipay` | 支付宝官方异步通知 |
| `POST` | `/api/v1/payment/webhook/wxpay` | 微信支付 V3 异步通知 |
| `POST` | `/api/v1/payment/webhook/stripe` | Stripe Webhook（校验 `Stripe-Signature`） |
| `POST` | `/api/v1/payment/webhook/airwallex` | Airwallex Webhook |

---

## 4. 管理员支付管理接口（需管理员认证）

路径前缀：`/api/v1/admin/payment`

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/admin/payment/dashboard` | 支付收入、订单数、成功率与渠道统计看板 |
| `GET` | `/api/v1/admin/payment/config` | 获取全局支付配置 |
| `PUT` | `/api/v1/admin/payment/config` | 更新全局支付配置（开关、限额、通知、退款策略等） |
| `GET` | `/api/v1/admin/payment/orders` | 分页筛选全站订单 |
| `GET` | `/api/v1/admin/payment/orders/:id` | 获取订单完整详情与履约/审计记录 |
| `POST` | `/api/v1/admin/payment/orders/:id/cancel` | 管理员取消订单 |
| `POST` | `/api/v1/admin/payment/orders/:id/retry` | 重试支付成功但未完成发货/入账的订单履约 |
| `POST` | `/api/v1/admin/payment/orders/:id/refund` | 执行订单退款 |
| `POST` | `/api/v1/admin/payment/orders/:id/refund/query` | 查询上游退款终态并同步本地状态 |
| `GET` | `/api/v1/admin/payment/plans` | 列出所有订阅套餐 |
| `POST` | `/api/v1/admin/payment/plans` | 创建订阅套餐 |
| `PUT` | `/api/v1/admin/payment/plans/:id` | 更新订阅套餐 |
| `DELETE` | `/api/v1/admin/payment/plans/:id` | 删除订阅套餐 |
| `GET` | `/api/v1/admin/payment/providers` | 列出所有支付渠道实例（支持多实例负载与启停） |
| `POST` | `/api/v1/admin/payment/providers` | 创建支付渠道实例 |
| `PUT` | `/api/v1/admin/payment/providers/:id` | 更新支付渠道实例配置 |
| `DELETE` | `/api/v1/admin/payment/providers/:id` | 删除支付渠道实例 |

---

## 5. 外部支付系统对接（Admin Balance / Redeem API）

若通过外部自建商城或发卡平台为 Sub2API 用户充值，可使用受限管理员密钥 (`x-api-key`) 调用以下幂等接口（务必携带 `Idempotency-Key`）：

- **用户查询**：`GET /api/v1/admin/users?search=<email>` / `GET /api/v1/admin/users/:id`
- **人工余额调整**：`POST /api/v1/admin/users/:id/balance`
- **生成并即时兑换卡密（推荐用于外部充值入账）**：`POST /api/v1/admin/redeem-codes/create-and-redeem`

完整请求字段、错误码与重试规范请参阅 [外部支付集成 API 文档](../ADMIN_PAYMENT_INTEGRATION_API.md)。
