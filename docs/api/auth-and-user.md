# 认证、用户端与公开功能 API

本文档涵盖 `/api/v1` 下的认证体系、用户自助管理接口，以及模型广场、测智实验室（IQ Test Lab）、娱乐中心（Games Hub）与自定义页面等公开/半公开能力。

> 返回总览：[API 参考总览](README.md)

---

## 1. 公开站点设置（无需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/settings/public` | 获取站点名称、Logo、注册/OAuth 开关、验证码配置、自定义菜单、功能模块开关等公开配置 |
| `GET` | `/api/v1/settings/email-unsubscribe` | 通知邮件一键退订回调 |

---

## 2. 认证与第三方 OAuth（`/api/v1/auth/*`）

### 账号注册、登录与凭证管理

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `POST` | `/api/v1/auth/register` | 公开 | 邮箱注册（支持邮箱验证码、邀请码 `invitation_code`、返利码 `aff_code` 及 Turnstile/腾讯验证码） |
| `POST` | `/api/v1/auth/login` | 公开 | 邮箱 + 密码登录，返回 `access_token` / `refresh_token` 或要求 2FA 校验 |
| `POST` | `/api/v1/auth/login/2fa` | 公开 | 完成 TOTP 二次验证登录 |
| `POST` | `/api/v1/auth/passkey/login/begin` | 公开 | 发起 WebAuthn Passkey 登录挑战 |
| `POST` | `/api/v1/auth/passkey/login/finish` | 公开 | 提交 Passkey 签名并签发会话令牌 |
| `POST` | `/api/v1/auth/send-verify-code` | 公开 | 发送邮箱注册验证码 |
| `POST` | `/api/v1/auth/validate-invitation-code` | 公开 | 校验邀请码有效性 |
| `POST` | `/api/v1/auth/forgot-password` | 公开 | 发起忘记密码邮件 |
| `POST` | `/api/v1/auth/reset-password` | 公开 | 使用重置令牌修改密码 |
| `POST` | `/api/v1/auth/refresh` | 公开 | 使用 `refresh_token` 换取新的 `access_token` |
| `POST` | `/api/v1/auth/logout` | 公开 | 注销并撤销 Refresh Token |
| `GET` | `/api/v1/auth/me` | JWT | 获取当前登录用户信息与角色 |
| `POST` | `/api/v1/auth/revoke-all-sessions` | JWT | 撤销当前账号全部活跃会话 |
| `POST` | `/api/v1/auth/oauth/bind-token` | JWT | 为已登录用户准备第三方 OAuth 绑定用的短时 Cookie |

### 第三方 OAuth 登录与绑定

支持 `github`、`google`、`linuxdo`、`wechat`、`oidc`、`dingtalk` 六大身份源：

| 路径模式 | 方法 | 说明 |
|----------|------|------|
| `/api/v1/auth/oauth/{provider}/start` | `GET` / `POST` | 发起 OAuth 登录重定向或返回授权 URL |
| `/api/v1/auth/oauth/{provider}/callback` | `GET` | OAuth 回调处理 |
| `/api/v1/auth/oauth/{provider}/bind/start` | `GET` | 已登录用户发起绑定（支持 `linuxdo`、`wechat`、`oidc`、`dingtalk`） |
| `/api/v1/auth/oauth/{provider}/complete-registration` | `POST` | 补充信息完成 OAuth 注册 |
| `/api/v1/auth/oauth/{provider}/bind-login` | `POST` | OAuth 身份绑定到已有账号（支持 `linuxdo`、`wechat`、`oidc`、`dingtalk`） |
| `/api/v1/auth/oauth/{provider}/create-account` | `POST` | OAuth 首次登录直接创建新账号（支持 `linuxdo`、`wechat`、`oidc`、`dingtalk`） |
| `/api/v1/auth/oauth/wechat/payment/start` & `callback` | `GET` | 微信支付 OpenID 获取专用 OAuth 流程 |
| `/api/v1/auth/oauth/pending/exchange` | `POST` | 换取待完成 OAuth 引导会话信息 |
| `/api/v1/auth/oauth/pending/send-verify-code` | `POST` | 待完成 OAuth 注册流程发送邮箱验证码 |
| `/api/v1/auth/oauth/pending/create-account` | `POST` | 通过待完成 OAuth 会话创建新账号 |
| `/api/v1/auth/oauth/pending/bind-login` | `POST` | 通过待完成 OAuth 会话绑定已有账号 |

---

## 3. 用户中心（需 JWT 认证）

### 个人资料、安全与绑定（`/api/v1/user/*`）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/user/profile` | 获取个人资料、余额、并发与绑定状态 |
| `PUT` | `/api/v1/user` | 更新个人资料（用户名等） |
| `PUT` | `/api/v1/user/password` | 修改登录密码 |
| `GET` | `/api/v1/user/aff` | 获取邀请返利统计与专属邀请码 |
| `POST` | `/api/v1/user/aff/transfer` | 将邀请返利额度划转至账户余额 |
| `GET` | `/api/v1/user/platform-quotas` | 查询个人各平台配额窗口用量 |
| `GET` | `/api/v1/user/api-keys/:id/usage/daily` | 查询指定 API Key 的按日用量明细（重查询限流） |
| `POST` | `/api/v1/user/account-bindings/email/send-code` | 发送邮箱绑定验证码 |
| `POST` | `/api/v1/user/account-bindings/email` | 绑定邮箱身份 |
| `DELETE` | `/api/v1/user/account-bindings/:provider` | 解绑指定第三方身份 |
| `POST` | `/api/v1/user/auth-identities/bind/start` | 发起第三方身份绑定流程 |
| `POST` | `/api/v1/user/notify-email/send-code` | 发送通知邮箱验证码 |
| `POST` | `/api/v1/user/notify-email/verify` | 验证并保存通知邮箱 |
| `PUT` | `/api/v1/user/notify-email/toggle` | 开启/关闭通知邮箱推送 |
| `DELETE` | `/api/v1/user/notify-email` | 移除通知邮箱 |

### TOTP 双因素认证与 Passkeys

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/user/totp/status` | 查询 TOTP 启用状态 |
| `GET` | `/api/v1/user/totp/verification-method` | 获取启用/禁用 TOTP 所需的校验方式 |
| `POST` | `/api/v1/user/totp/send-code` | 发送 TOTP 操作邮件验证码 |
| `POST` | `/api/v1/user/totp/setup` | 生成 TOTP 密钥与二维码 URI |
| `POST` | `/api/v1/user/totp/enable` | 验证一次性验证码并启用 TOTP |
| `POST` | `/api/v1/user/totp/disable` | 禁用 TOTP |
| `POST` | `/api/v1/user/totp/step-up` | **高危操作二次验证**，为当前会话授予短时 Step-Up 权限 |
| `GET` | `/api/v1/user/passkeys` | 列出已绑定的 Passkey 设备 |
| `POST` | `/api/v1/user/passkeys/register/begin` | 发起 Passkey 注册挑战 |
| `POST` | `/api/v1/user/passkeys/register/finish` | 完成 Passkey 注册 |
| `PATCH` | `/api/v1/user/passkeys/:id` | 重命名 Passkey |
| `DELETE` | `/api/v1/user/passkeys/:id` | 删除 Passkey |

### 用户 MCP 授权管理

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/user/mcp/config` | 获取当前用户的 MCP 客户端接入配置 |
| `GET` | `/api/v1/user/mcp/grants` | 列出已授权的 MCP 客户端与令牌 |
| `DELETE` | `/api/v1/user/mcp/grants/:id` | 撤销指定 MCP 授权 |
| `GET` | `/api/v1/user/mcp/authorize` | 预览待确认的 MCP OAuth 授权请求 |
| `POST` | `/api/v1/user/mcp/authorize` | 批准或拒绝 MCP OAuth 授权请求 |

---

## 4. API Key、分组、用量与订阅（需 JWT 认证）

### API Key 管理（`/api/v1/keys/*`）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/keys` | 分页列出当前用户的 API Key |
| `GET` | `/api/v1/keys/:id` | 获取单个 API Key 详情 |
| `POST` | `/api/v1/keys` | 创建 API Key（支持 `name`、`group_id`、`custom_key`、`ip_whitelist`、`ip_blacklist`、`quota`、`expires_in_days`、`rate_limit_5h/1d/7d`） |
| `PUT` | `/api/v1/keys/:id` | 更新 API Key 状态、分组、IP ACL、配额或限速窗口 |
| `DELETE` | `/api/v1/keys/:id` | 删除 API Key |

### 可用分组与渠道

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/groups/available` | 获取当前用户可用的分组列表 |
| `GET` | `/api/v1/groups/rates` | 获取当前用户在各分组下的生效倍率 |
| `GET` | `/api/v1/channels/available` | 获取当前用户可见的可用渠道列表 |

### 用量日志与个人仪表盘（`/api/v1/usage/*`，重查询限流）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/usage` | 分页查询调用日志 |
| `GET` | `/api/v1/usage/:id` | 查询单条调用日志详情 |
| `GET` | `/api/v1/usage/errors` | 分页查询个人请求错误日志 |
| `GET` | `/api/v1/usage/errors/:id` | 查询单条错误日志详情 |
| `GET` | `/api/v1/usage/stats` | 获取区间汇总统计（请求数、Token、费用） |
| `GET` | `/api/v1/usage/dashboard/stats` | 个人仪表盘核心指标 |
| `GET` | `/api/v1/usage/dashboard/trend` | 个人用量趋势序列 |
| `GET` | `/api/v1/usage/dashboard/models` | 按模型维度聚合统计 |
| `GET` | `/api/v1/usage/dashboard/snapshot-v2` | 个人仪表盘 V2 聚合快照 |
| `POST` | `/api/v1/usage/dashboard/api-keys-usage` | 批量查询指定 API Key 列表的用量统计 |

### 公告、卡密与订阅

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/api/v1/announcements` | JWT | 获取当前用户可见的公告列表 |
| `POST` | `/api/v1/announcements/:id/read` | JWT | 标记公告已读 |
| `GET` | `/api/v1/announcements/images/:filename` | 公开 | 获取公告内嵌 Markdown 图片资源 |
| `POST` | `/api/v1/redeem` | JWT | 兑换卡密（余额、订阅或并发） |
| `GET` | `/api/v1/redeem/history` | JWT | 查询历史兑换记录 |
| `GET` | `/api/v1/subscriptions` | JWT | 获取个人全部订阅记录 |
| `GET` | `/api/v1/subscriptions/active` | JWT | 获取当前生效中的订阅 |
| `GET` | `/api/v1/subscriptions/progress` | JWT | 查询各订阅的 5 小时 / 日 / 周配额进度 |
| `GET` | `/api/v1/subscriptions/summary` | JWT | 获取订阅汇总信息 |

### 渠道监控只读视图（用户侧）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/channel-monitors` | 获取用户可见的 V1 渠道监控列表（按分组排序） |
| `GET` | `/api/v1/channel-monitors/:id/status` | 获取指定渠道监控的最近探测状态与历史时间线 |
| `GET` | `/api/v1/channel-monitor-v2/dimensions` | V2 被动监控维度选项（需开启 V2 模式） |
| `GET` | `/api/v1/channel-monitor-v2/snapshot` | V2 被动监控汇总快照 |
| `GET` | `/api/v1/channel-monitor-v2/models` | V2 按模型统计 |
| `GET` | `/api/v1/channel-monitor-v2/matrix` | V2 健康矩阵 |
| `GET` | `/api/v1/channel-monitor-v2/errors` | V2 错误明细 |
| `GET` | `/api/v1/channel-monitor-v2/users` | V2 用户视图 |

---

## 5. 模型广场、测智实验室、娱乐中心与自定义页面

### 模型广场（Model Plaza）

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/api/v1/model-plaza` | 可选 JWT | 获取展示模型列表、定价、上下文窗口与分组支持状态；登录后自动展示个人专属分组与专属倍率 |

### 测智实验室（Live IQ Test Lab & 定时评测榜单）

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/api/v1/iq-tests/questions` | 可选 JWT | 获取内置测智题目清单与评测维度 |
| `GET` | `/api/v1/iq-tests/scheduled` | 可选 JWT | 获取定时测智公开榜单与分组健康评分 |
| `GET` | `/api/v1/iq-tests/my-keys` | JWT | 列出可用于在线测智的个人 API Key |
| `GET` | `/api/v1/iq-tests/keys/:id/models` | JWT | 获取指定 API Key 支持的模型列表 |
| `POST` | `/api/v1/iq-tests/run` | JWT | 发起单次实时测智运行（含随机变体与评分，重查询限流） |

### 娱乐中心（Games Hub）

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/api/v1/games/events` | `player_token` | 游戏对局实时 **SSE** 事件流 |
| `POST` | `/api/v1/games/session` | 可选 JWT | 创建或恢复游戏会话并签发 `player_token`（游客支持娱乐模式，登录用户支持排位积分） |
| `POST` | `/api/v1/games/action` | 可选 JWT | 提交对局操作（落子、匹配、观战等） |
| `GET` | `/api/v1/games/leaderboard` | 可选 JWT | 获取排行榜 |
| `GET` | `/api/v1/games/history` | 可选 JWT | 获取历史对局列表 |
| `GET` | `/api/v1/games/history/:id` | 可选 JWT | 获取单场对局回放详情 |
| `GET` | `/api/v1/games/points/rules` | 可选 JWT | 获取积分规则说明 |
| `GET` | `/api/v1/games/rewards` | 可选 JWT | 获取积分奖品目录 |
| `GET` | `/api/v1/games/rewards/orders` | JWT | 获取个人奖品兑换订单 |
| `POST` | `/api/v1/games/rewards/redeem` | JWT | 消耗积分兑换奖品 |

### 自定义 Markdown 页面（`/api/v1/pages/*`）

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/api/v1/pages` | 管理员 JWT / Key | 列出 `data/pages/` 下全部可用页面 slug |
| `GET` | `/api/v1/pages/:slug` | JWT | 获取指定自定义页面的原始 Markdown 内容（遵循菜单可见性权限） |
| `GET` | `/api/v1/pages/:slug/images/*filename` | 公开 | 获取非管理员专属页面引用的图片资源 |
