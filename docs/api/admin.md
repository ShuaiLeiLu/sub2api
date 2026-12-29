# 管理后台、运维与 MCP API

本文档涵盖 `/api/v1/admin/*` 全部管理端接口，以及平台管理 MCP（OAuth + Streamable HTTP）接口。

> 返回总览：[API 参考总览](README.md)  
> 权限与安全指南：[受限管理员密钥](../admin-api-keys.md) · [平台管理 MCP](../mcp.md) · [插件开发指南](../PLUGIN_DEVELOPMENT.md)

## 鉴权与安全前置条件

1. **认证方式**：支持管理员 JWT（`Authorization: Bearer <token>`）或管理员 API Key（`x-api-key: <key>`）。
2. **合规守卫**：所有 `/api/v1/admin/*` 接口均受部署合规确认守卫保护；首次使用需先调用 `POST /api/v1/admin/compliance/accept` 确认。
3. **二次验证（Step-Up 2FA）**：表中标注 **`[Step-Up]`** 的高危操作需使用管理员 JWT 会话，并在启用二次验证时先通过 `POST /api/v1/user/totp/step-up` 获得短时授权（机器密钥会被拒绝）。
4. **审计日志**：所有管理端变更及敏感读取自动写入操作审计日志。

---

## 1. 合规确认与仪表盘

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/admin/compliance` | 获取管理员部署合规确认状态与文档版本 |
| `POST` | `/api/v1/admin/compliance/accept` | 确认并接受合规承诺 |
| `GET` | `/api/v1/admin/dashboard/snapshot-v2` | 管理端仪表盘 V2 聚合快照 |
| `GET` | `/api/v1/admin/dashboard/stats` | 全站核心运营指标 |
| `GET` | `/api/v1/admin/dashboard/realtime` | 实时 QPS / 并发 / 活跃状态 |
| `GET` | `/api/v1/admin/dashboard/trend` | 用量与收入趋势 |
| `GET` | `/api/v1/admin/dashboard/models` | 模型调用排行与成本分布 |
| `GET` | `/api/v1/admin/dashboard/groups` | 分组维度用量统计 |
| `GET` | `/api/v1/admin/dashboard/api-keys-trend` | API Key 维度趋势 |
| `GET` | `/api/v1/admin/dashboard/users-trend` | 用户维度趋势 |
| `GET` | `/api/v1/admin/dashboard/users-ranking` | 用户消费排行 |
| `POST` | `/api/v1/admin/dashboard/users-usage` | 批量查询指定用户用量 |
| `POST` | `/api/v1/admin/dashboard/api-keys-usage` | 批量查询指定 API Key 用量 |
| `GET` | `/api/v1/admin/dashboard/user-breakdown` | 单用户消费明细拆解 |
| `POST` | `/api/v1/admin/dashboard/aggregation/backfill` | 触发历史聚合表数据回填 |

---

## 2. 用户、属性与 API Key 管理

### 用户管理（`/api/v1/admin/users/*`）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` / `POST` | `/api/v1/admin/users` | 分页查询用户列表 / 创建用户 |
| `GET` / `PUT` / `DELETE` | `/api/v1/admin/users/:id` | 获取 / 更新 / 删除用户 |
| `POST` | `/api/v1/admin/users/:id/balance` | 增加、扣减或设置用户余额（支持 `Idempotency-Key`） |
| `GET` | `/api/v1/admin/users/:id/balance-history` | 查询用户余额变动记录 |
| `GET` | `/api/v1/admin/users/:id/api-keys` | 列出用户的 API Key |
| `GET` | `/api/v1/admin/users/:id/usage` | 查询用户用量日志 |
| `GET` | `/api/v1/admin/users/:id/subscriptions` | 查询用户订阅列表 |
| `GET` | `/api/v1/admin/users/:id/rpm-status` | 查看用户当前 RPM 限速状态 |
| `POST` | `/api/v1/admin/users/:id/replace-group` | 批量替换用户 API Key 所属分组 |
| `POST` | `/api/v1/admin/users/:id/auth-identities` | 手动为用户绑定外部认证身份 |
| `GET` / `PUT` | `/api/v1/admin/users/:id/platform-quotas` | 查询 / 配置用户平台级配额限制 |
| `POST` | `/api/v1/admin/users/:id/platform-quotas/reset` | 重置用户平台级配额窗口 |
| `GET` / `PUT` | `/api/v1/admin/users/:id/attributes` | 读取 / 更新用户自定义属性值 |
| `POST` | `/api/v1/admin/users/batch-concurrency` | 批量调整用户并发上限 |
| `POST` | `/api/v1/admin/users/batch-limits` | 批量调整用户限额 |
| `POST` | `/api/v1/admin/users/batch-disable` | 批量禁用用户 |
| `POST` | `/api/v1/admin/users/blacklist-matches` | 查找命中注册邮箱黑名单的已有用户 |

### 用户自定义属性 & API Key 调整

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` / `POST` | `/api/v1/admin/user-attributes` | 列出 / 创建用户属性定义 |
| `PUT` / `DELETE` | `/api/v1/admin/user-attributes/:id` | 更新 / 删除用户属性定义 |
| `PUT` | `/api/v1/admin/user-attributes/reorder` | 调整属性排序 |
| `POST` | `/api/v1/admin/user-attributes/batch` | 批量读取多个用户的属性值 |
| `PUT` | `/api/v1/admin/api-keys/:id` | 管理员直接修改指定 API Key 绑定的分组 |

---

## 3. 分组与合成分组路由（`/api/v1/admin/groups/*`）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` / `POST` | `/api/v1/admin/groups` | 分页查询 / 创建分组 |
| `GET` | `/api/v1/admin/groups/all` | 获取全量分组列表 |
| `GET` | `/api/v1/admin/groups/usage-summary` | 分组用量汇总 |
| `GET` | `/api/v1/admin/groups/capacity-summary` | 分组容量与并发汇总 |
| `GET` | `/api/v1/admin/groups/live-capability` | 查询分组实时语音/Live 能力 |
| `PUT` | `/api/v1/admin/groups/sort-order` | 批量更新分组排序 |
| `GET` / `PUT` / `DELETE` | `/api/v1/admin/groups/:id` | 获取 / 更新 / 删除分组 |
| `POST` | `/api/v1/admin/groups/:id/duplicate` | 复制分组配置 |
| `GET` | `/api/v1/admin/groups/:id/stats` | 获取分组详细统计 |
| `GET` | `/api/v1/admin/groups/:id/api-keys` | 获取绑定该分组的 API Key 列表 |
| `GET` | `/api/v1/admin/groups/:id/subscriptions` | 获取绑定该分组的订阅列表 |
| `GET` | `/api/v1/admin/groups/:id/model-allowlist-candidates` | 获取分组模型白名单候选集合 |
| `GET` / `PUT` / `DELETE` | `/api/v1/admin/groups/:id/rate-multipliers` | 查询 / 批量设置 / 清空用户专属分组倍率 |
| `PUT` / `DELETE` | `/api/v1/admin/groups/:id/rpm-overrides` | 批量设置 / 清空用户专属分组 RPM 覆写 |
| `GET` / `POST` | `/api/v1/admin/groups/:id/composite-routes` | 列出 / 新增合成分组模型路由规则 |
| `POST` | `/api/v1/admin/groups/:id/composite-routes/preview` | 预览模型在合成分组中的解析命中结果 |
| `PUT` / `DELETE` | `/api/v1/admin/groups/:id/composite-routes/:route_id` | 更新 / 删除合成分组路由规则 |

---

## 4. 上游账号与 OAuth / 额度管理

### 账号核心管理（`/api/v1/admin/accounts/*`）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` / `POST` | `/api/v1/admin/accounts` | 分页查询 / 创建上游账号 |
| `GET` / `PUT` / `DELETE` | `/api/v1/admin/accounts/:id` | 获取 / 更新 / 删除账号 |
| `POST` | `/api/v1/admin/accounts/:id/duplicate` | 复制账号配置 |
| `POST` | `/api/v1/admin/accounts/:id/test` | 测试账号连通性与推理可用性 |
| `POST` | `/api/v1/admin/accounts/:id/refresh` | 刷新 OAuth Token |
| `POST` | `/api/v1/admin/accounts/:id/apply-oauth-credentials` | 应用新的 OAuth 凭据到已有账号 |
| `POST` | `/api/v1/admin/accounts/:id/recover-state` | 恢复异常账号状态 |
| `POST` | `/api/v1/admin/accounts/:id/clear-error` | 清除账号错误标记 |
| `POST` | `/api/v1/admin/accounts/:id/clear-rate-limit` | 清除账号限流冷却 |
| `POST` | `/api/v1/admin/accounts/:id/reset-quota` | 重置账号配额计数 |
| `POST` | `/api/v1/admin/accounts/:id/schedulable` | 切换账号可调度开关 |
| `GET` / `DELETE` | `/api/v1/admin/accounts/:id/temp-unschedulable` | 查看 / 解除临时不可调度状态 |
| `POST` | `/api/v1/admin/accounts/:id/revert-proxy-fallback` | 恢复代理回退状态 |
| `POST` | `/api/v1/admin/accounts/:id/set-privacy` | 设置账号隐私开关 |
| `POST` | `/api/v1/admin/accounts/:id/refresh-tier` | 刷新账号订阅等级 (Tier) |
| `GET` | `/api/v1/admin/accounts/:id/stats` · `usage` · `today-stats` | 账号统计、用量与今日汇总 |
| `POST` | `/api/v1/admin/accounts/usage/batch` · `today-stats/batch` | 批量查询多账号用量与今日统计 |
| `GET` | `/api/v1/admin/accounts/:id/models` | 获取账号可用模型列表 |
| `POST` | `/api/v1/admin/accounts/:id/models/sync-upstream` | 从上游同步账号支持的模型列表（预览：`POST /models/sync-upstream-preview`） |
| `GET` / `POST` | `/api/v1/admin/accounts/data` | `[Step-Up]` 导出账号数据（含上游凭证） / 导入账号数据 |
| `POST` | `/api/v1/admin/accounts/batch` · `bulk-update` · `batch-delete` · `batch-clear-error` · `batch-refresh` · `batch-refresh-tier` · `batch-update-credentials` | 批量创建、更新、删除、清除错误、刷新 Token/Tier、批量改凭据 |
| `POST` | `/api/v1/admin/accounts/check-mixed-channel` | 校验混合渠道账号配置 |
| `POST` | `/api/v1/admin/accounts/import/codex-session` | 导入 Codex Session 账号 |
| `POST` | `/api/v1/admin/accounts/sync/crs` & `/preview` | 从 CRS 同步账号及预览 |
| `GET` / `POST` | `/api/v1/admin/accounts/:id/claude/reset-credits` & `/redeem` | 查询 / 兑换 Claude 额外额度重置积分 |
| `GET` / `PUT` | `/api/v1/admin/accounts/:id/grok-media-eligibility` | 查询 / 覆写 Grok 媒体生成资格 |
| `POST` | `/api/v1/admin/accounts/:id/shadow` | 创建 Spark 影子账号 |
| `GET` | `/api/v1/admin/accounts/antigravity/default-model-mapping` | 获取 Antigravity 默认模型映射 |

### 上游计费探测、Ollama Cloud 与 OpenCode Go 用量

| 路径 | 方法 | 说明 |
|------|------|------|
| `/api/v1/admin/accounts/upstream-billing-rates` | `GET` | 获取上游计费汇率 |
| `/api/v1/admin/accounts/upstream-billing-probe/settings` | `GET` / `PUT` | 上游账单探测全局设置 |
| `/api/v1/admin/accounts/upstream-billing-probe/batch` & `/group-preview` | `POST` | 批量探测上游账单与分组预览 |
| `/api/v1/admin/accounts/:id/upstream-billing-probe` | `PUT` / `POST` | 开启/关闭单账号探测 / 立即探测 |
| `/api/v1/admin/accounts/ollama-cloud-usage/settings` | `GET` / `PUT` | Ollama Cloud 用量自动刷新设置 |
| `/api/v1/admin/accounts/:id/ollama-cloud-usage`（及 `/session`、`/auto-refresh`、`/refresh`） | `GET`/`PUT`/`DELETE`/`POST` | 管理 Ollama Cloud 账号用量与会话 |
| `/api/v1/admin/accounts/opencode-go-usage/settings` | `GET` / `PUT` | OpenCode Go 用量全局设置 |
| `/api/v1/admin/accounts/:id/opencode-go-usage`（及 `/auto-refresh`、`/refresh`） | `GET`/`PUT`/`POST` | 管理 OpenCode Go 账号用量 |

### 各平台 OAuth 与国产供应商额度

| 模块 | 关键接口 |
|------|----------|
| **Claude OAuth** | `POST /api/v1/admin/accounts/{generate-auth-url, generate-setup-token-url, exchange-code, exchange-setup-token-code, cookie-auth, setup-token-cookie-auth}` |
| **OpenAI OAuth** | `POST /api/v1/admin/openai/{generate-auth-url, exchange-code, refresh-token, create-from-oauth, create-from-codex-pat}`、`POST /accounts/:id/{refresh, quota/refresh, reset-quota, referrals/refresh, referrals/invite}`、`GET /accounts/:id/quota` |
| **Gemini OAuth** | `POST /api/v1/admin/gemini/oauth/{auth-url, exchange-code}`、`GET /api/v1/admin/gemini/oauth/capabilities` |
| **Antigravity OAuth** | `POST /api/v1/admin/antigravity/oauth/{auth-url, exchange-code, refresh-token}` |
| **Grok OAuth** | `GET /api/v1/admin/grok/{oauth/capabilities, runtime-sanity, accounts/:id/quota}`、`POST /api/v1/admin/grok/{oauth/auth-url, oauth/exchange-code, oauth/refresh-token, oauth/sso-token, oauth/password, oauth/create-from-oauth, sso-to-oauth, oauth/reconcile, accounts/:id/refresh, accounts/:id/reset-quota}` |
| **国产供应商** | `GET /api/v1/admin/cn-providers/accounts/:id/quota`（Kimi/智谱 Coding Plan）、`GET /api/v1/admin/cn-providers/accounts/:id/balance`（Kimi/DeepSeek PayG） |

---

## 5. 代理、渠道、订阅、卡密、用量与返利

| 模块 | 路径前缀 | 核心接口 |
|------|----------|----------|
| **代理管理** | `/api/v1/admin/proxies` | `GET`/`POST` `""`，`GET /all`，`GET` `[Step-Up]` / `POST` `/data`，`GET`/`PUT`/`DELETE /:id`，`POST /:id/test`、`:id/quality-check`，`GET /:id/stats`、`:id/accounts`，`POST /batch`、`/batch-delete` |
| **渠道与定价** | `/api/v1/admin/channels` | `GET`/`POST` `""`，`GET`/`PUT`/`DELETE /:id`，`GET /model-pricing`，`GET /pricing/sync-models` |
| **订阅管理** | `/api/v1/admin/subscriptions` | `GET` `""`，`GET /:id`，`GET /:id/progress`，`POST /assign`、`/bulk-assign`、`/bulk-action`，`POST /:id/{extend, reset-quota, revoke, restore}`，`DELETE /:id` |
| **卡密管理** | `/api/v1/admin/redeem-codes` | `GET` `""`，`GET /stats`，`GET /export`，`GET /:id`，`POST /generate`，`POST /create-and-redeem`，`POST /:id/expire`，`DELETE /:id`，`POST /batch-delete`、`/batch-update` |
| **使用记录与清理** | `/api/v1/admin/usage` | `GET` `""`，`GET /stats`，`GET /search-users`、`/search-api-keys`，`GET`/`POST /cleanup-tasks`，`POST /cleanup-tasks/:id/cancel` |
| **公告管理** | `/api/v1/admin/announcements` | `GET`/`POST` `""`，`POST /images`（上传 Markdown 图片），`GET`/`PUT`/`DELETE /:id`，`GET /:id/read-status` |
| **邀请返利** | `/api/v1/admin/affiliates` | `GET /invites`、`/rebates`、`/transfers`，`GET /users`、`/users/lookup`，`POST /users/batch-rate`，`GET /users/:user_id/overview`，`POST /users/:user_id/withdraw`，`PUT`/`DELETE /users/:user_id` |
| **错误透传规则** | `/api/v1/admin/error-passthrough-rules` | `GET`/`POST` `""`，`GET`/`PUT`/`DELETE /:id` |
| **TLS 指纹模板** | `/api/v1/admin/tls-fingerprint-profiles` | `GET`/`POST` `""`，`GET`/`PUT`/`DELETE /:id` |
| **定时测试计划** | `/api/v1/admin/scheduled-test-plans` | `POST` `""`，`PUT`/`DELETE /:id`，`GET /:id/results`，`GET /api/v1/admin/accounts/:id/scheduled-test-plans` |

---

## 6. 渠道监控、分组监测、运维 Ops 与风控审计

### 渠道监控 V1 & V2

- **V1 主动探测**：`/api/v1/admin/channel-monitors`（CRUD、`POST /:id/duplicate`、`POST /:id/run`、`GET /:id/history`）及模板 `/api/v1/admin/channel-monitor-templates`（CRUD、`GET /:id/monitors`、`POST /:id/apply`）
- **V2 被动聚合**：`GET`/`PUT /api/v1/admin/channel-monitor-v2/config`，以及只读分析 `GET /api/v1/admin/channel-monitor-v2/{dimensions, snapshot, models, matrix, errors, users}`

### 分组监测（测智、模型广场同步与微信推送）

路径前缀：`/api/v1/admin/group-monitor`
- `GET /state` · `POST /provision-keys` · `PUT /groups/:id` · `GET /groups/:id/models` · `POST /groups/:id/run` · `POST /batch/run`
- 模型广场同步：`POST /plaza/preview` · `POST /plaza/sync` · `PUT /plaza/settings`
- 探测同步：`POST /probe-sync/preview` · `POST /probe-sync/sync` · `PUT /probe-sync/settings`
- 微信推送：`PUT /wechat` · `POST /wechat/verify` · `POST /wechat/test`

### 运维监控中心（`/api/v1/admin/ops/*`）

- **实时信号**：`GET /concurrency` · `GET /user-concurrency` · `GET /account-availability` · `GET /realtime-traffic` · `GET /ws/qps`（WebSocket 实时 QPS/TPS）
- **仪表盘分析**：`GET /dashboard/{snapshot-v2, overview, throughput-trend, latency-histogram, error-trend, error-distribution, openai-token-stats}`
- **错误与链路追踪**：`GET /requests`、`GET /request-errors`（含 `/:id`、`/:id/upstream-errors`、`PUT /:id/resolve`）、`GET /upstream-errors`（含 `/:id`、`PUT /:id/resolve`）、`GET /ingress-rejections`（含 `/health`）、`GET /auth-cache-invalidation/health`、`GET /errors`（遗留）
- **告警规则与事件**：`GET`/`POST /alert-rules`、`PUT`/`DELETE /alert-rules/:id`、`GET /alert-events`（含 `/:id`、`PUT /:id/status`）、`POST /alert-silences`
- **系统日志与运行时配置**：`GET /system-logs`、`POST /system-logs/cleanup`、`GET /system-logs/health`、`GET`/`PUT /email-notification/config`、`GET`/`PUT /runtime/alert`、`GET`/`PUT /runtime/logging`、`POST /runtime/logging/reset`、`GET`/`PUT /advanced-settings`、`GET`/`PUT /settings/metric-thresholds`

### 风控中心、提示词输入审计与操作审计

- **风控内容审核** (`/api/v1/admin/risk-control/*`)：`GET`/`PUT /config` · `GET /accounts/search` · `POST /api-keys/test` · `GET /status` · `GET /logs` · `POST /users/:user_id/unban` · `DELETE /hashes` · `DELETE /hashes/all`
- **提示词输入审计** (`/api/v1/admin/prompt-audit/*`)：`GET`/`PUT /config` · `POST /endpoints/probe` · `GET /runtime` · `GET /events` · `GET`/`DELETE /events/:id` · `POST /events/{batch-delete, delete-preview, delete-by-filter}`
- **操作审计日志** (`/api/v1/admin/audit-logs/*`)：`GET` `""` · `GET /:id` · `POST /clear`（强制现场 TOTP 校验）

---

## 7. 系统设置、备份恢复、插件、娱乐中心与热更新

### 系统设置与受限管理员密钥（`/api/v1/admin/settings/*`）

- 基础设置：`GET`/`PUT ""` · `POST /test-smtp` · `POST /send-test-email`
- 邮件模板：`GET /email-templates` · `POST /email-template-preview` · `GET`/`PUT /email-templates/:event/:locale` · `POST /email-templates/:event/:locale/restore-official`
- 策略配置：`GET`/`PUT /{overload-cooldown, rate-limit-429-cooldown, openai-images-oauth-unavailable-cooldown, registration-email-blacklist, panel-rate-limit, stream-timeout, rectifier, beta-policy}`
- Web Search 模拟：`GET`/`PUT /web-search-emulation` · `POST /web-search-emulation/{test, reset-usage}`
- 旧版管理员密钥：`GET /admin-api-key` · `POST /admin-api-key/regenerate` `[Step-Up]` · `DELETE /admin-api-key` `[Step-Up]`
- **受限管理员密钥**（仅限管理员 JWT 会话）：`GET /admin-api-keys` · `POST /admin-api-keys` `[Step-Up]` · `PUT /admin-api-keys/:id` `[Step-Up]` · `POST /admin-api-keys/:id/rotate` `[Step-Up]` · `DELETE /admin-api-keys/:id` `[Step-Up]` · `DELETE /admin-api-keys/:id/record` `[Step-Up]`

### 备份、对象存储与数据管理（`datamanagementd`）

- **内置备份与对象存储** (`/api/v1/admin/backups/*`)：
  - S3 备份存储：`GET /s3-config` · `PUT /s3-config` `[Step-Up]` · `POST /s3-config/test`
  - 异步生图对象存储：`GET /image-storage` · `PUT /image-storage` `[Step-Up]` · `POST /image-storage/test`
  - 定时任务：`GET`/`PUT /schedule`
  - 备份与恢复：`GET` `""` · `POST` `""` `[Step-Up]` · `GET`/`DELETE /:id` · `GET /:id/download-url` `[Step-Up]` · `POST /:id/restore` `[Step-Up]`
- **数据管理代理** (`/api/v1/admin/data-management/*`)：`GET /agent/health` · `GET`/`PUT /config` · 数据源配置 `/sources/:source_type/profiles/*` · S3 配置 `/s3/test`、`/s3/profiles/*`（写操作 `[Step-Up]`）· 备份任务 `GET`/`POST` `[Step-Up]` `/backups`、`GET /backups/:job_id`

### 插件系统、娱乐中心后台与热更新

- **本地插件管理** (`/api/v1/admin/plugins/*`)：`GET` `""` · `GET /:id` · `POST /upload` `[Step-Up]` · `POST /:id/{enable, disable, test}` `[Step-Up]` · `DELETE /:id` `[Step-Up]` · `GET /:id/config` · `PUT /:id/config` `[Step-Up]` · `GET /:id/status` · `POST /:id/ui-session`；静态资源入口：`GET /api/v1/plugin-ui/:token/*path`
- **娱乐中心后台** (`/api/v1/admin/games/*`)：`GET /engine/status` · `GET`/`POST /prizes` · `GET /orders` · `POST /fulfill` · `GET`/`POST /points/rules` · `GET /points/users` · `GET`/`POST /points/users/:id/adjustments` · `GET`/`POST /score-reviews`
- **系统版本与热更新** (`/api/v1/admin/system/*`)：`GET /version` · `GET /check-updates` · `GET /rollback-versions` · `POST /update` · `POST /rollback` · `POST /restart`

---

## 8. 平台管理 MCP（Streamable HTTP + OAuth 2.1）

需显式配置 `MCP_PUBLIC_URL=https://<domain>/api/v1/mcp` 后启用，详见 [平台管理 MCP 文档](../mcp.md)：

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| `GET` | `/.well-known/oauth-protected-resource` | 公开 | RFC 9728 受保护资源元数据 |
| `GET` | `/.well-known/oauth-protected-resource/api/v1/mcp` | 公开 | MCP 资源路径元数据 |
| `GET` | `/.well-known/oauth-authorization-server` | 公开 | OAuth 授权服务器发现文档 |
| `POST` | `/api/v1/mcp/oauth/register` | 公开（限流） | 动态客户端注册 (DCR) |
| `POST` | `/api/v1/mcp/oauth/token` | 公开（限流） | 授权码换取 / 刷新 Access Token（强制 S256 PKCE） |
| `POST` | `/api/v1/mcp/oauth/revoke` | 公开（限流） | 撤销 MCP OAuth 令牌 |
| `POST` / `GET` / `DELETE` | `/api/v1/mcp` | MCP Bearer | MCP Streamable HTTP 传输端点，复用用户与管理员内部路由及审计/权限守卫 |
