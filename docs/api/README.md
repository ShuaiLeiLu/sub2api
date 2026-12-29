# Sub2API API 参考文档

本文档涵盖 Sub2API 全部 HTTP / SSE / WebSocket 接口，基于后端路由实现整理，分为五大模块。

## 模块导航

| 模块 | 文档 | 路径前缀 | 适用对象 |
|------|------|----------|----------|
| **AI 网关推理 API** | [gateway.md](gateway.md) | `/v1/*` · `/v1beta/*` · `/antigravity/*` · `/backend-api/codex/*` · `/api/v3/*` | 开发者、AI 编程工具、SDK / 应用接入 |
| **认证、用户与公开功能 API** | [auth-and-user.md](auth-and-user.md) | `/api/v1/auth/*` · `/api/v1/user/*` · `/api/v1/keys/*` · `/api/v1/model-plaza` · `/api/v1/iq-tests/*` · `/api/v1/games/*` | Web 前端、客户端、用户自助集成 |
| **支付与 Webhook API** | [payment.md](payment.md) | `/api/v1/payment/*` · `/api/v1/admin/payment/*` | 在线充值、支付回调、外部支付系统对接 |
| **管理后台与运维 API** | [admin.md](admin.md) | `/api/v1/admin/*` · `/api/v1/mcp` · `/.well-known/oauth-*` | 管理员面板、自动化脚本、受限管理密钥、MCP 客户端 |

> 专项深度指南：[异步生图任务](../ASYNC_IMAGE_TASKS.md) · [批量生图 MVP](../BATCH_IMAGE_MVP.md) · [Seedance 视频 API](../seedance-api.md) · [合成分组路由](../COMPOSITE_GROUPS.md) · [受限管理员密钥](../admin-api-keys.md) · [平台管理 MCP](../mcp.md) · [外部支付集成 API](../ADMIN_PAYMENT_INTEGRATION_API.md)

---

## 认证方式一览

| 认证类型 | 适用路由 | 请求头 / 参数 | 说明 |
|----------|----------|---------------|------|
| **用户 API Key** | `/v1/*`、`/antigravity/*`、`/backend-api/codex/*`、根路径别名 | `Authorization: Bearer sk-xxx` 或 `x-api-key: sk-xxx` | 用于模型推理、生图、视频、语音及 Key 用量查询 |
| **Gemini API Key** | `/v1beta/*`、`/antigravity/v1beta/*` | `x-goog-api-key: sk-xxx` 或 `Authorization: Bearer sk-xxx` 或 `x-api-key: sk-xxx` | 兼容 Google GenAI SDK / Gemini CLI（查询参数 `key` / `api_key` 已废弃或受限） |
| **用户 JWT** | `/api/v1/user/*`、`/api/v1/keys/*`、`/api/v1/usage/*` 等 | `Authorization: Bearer <access_token>` | 通过 `/api/v1/auth/login` 或 OAuth 流程获取，配合 `/api/v1/auth/refresh` 刷新 |
| **管理员 JWT** | `/api/v1/admin/*` | `Authorization: Bearer <admin_access_token>` | 管理员完整会话；高危写操作（如凭证导出、备份恢复、插件管理、密钥管理）需先完成 Step-Up 二次验证 (`POST /api/v1/user/totp/step-up`) |
| **管理员 API Key** | `/api/v1/admin/*`（不含密钥生命周期接口） | `x-api-key: <admin_api_key>` | 默认**受限模式**（按权限目录与资源规则放行）；也可显式开启全权兼容模式，详见 [受限管理员密钥](../admin-api-keys.md) |
| **MCP OAuth Bearer** | `/api/v1/mcp` | `Authorization: Bearer <mcp_oauth_token>` | 通过 OAuth 2.1 Authorization Code + S256 PKCE 签发，详见 [平台管理 MCP](../mcp.md) |
| **WebSocket 认证** | `/api/v1/admin/ops/ws/qps` | `Sec-WebSocket-Protocol` 子协议传 Token | 浏览器 WebSocket 无法自定义 `Authorization` 请求头时使用 |

---

## 响应格式约定

### 管理面 / 用户面（`/api/v1/*`）

除文件/图片/Markdown 原始内容、SSE 流、Webhook 原始响应外，平台接口统一返回标准 JSON 信封：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

发生错误时返回对应的 HTTP 状态码及错误详情（部分业务错误附带 `reason` 与 `metadata`）：

```json
{
  "code": 400,
  "message": "Invalid request parameters",
  "reason": "BAD_REQUEST",
  "metadata": {}
}
```

#### 分页结构

列表接口通用查询参数为 `page`（默认 `1`）与 `page_size`（默认 `20`），响应 `data` 结构：

```json
{
  "items": [],
  "total": 120,
  "page": 1,
  "page_size": 20,
  "pages": 6
}
```

### AI 网关面（`/v1/*`、`/v1beta/*`）

网关接口严格遵循对应上游协议的原生响应格式与错误信封：
- **OpenAI / Grok 协议**：`{"error": {"type": "...", "message": "..."}}`
- **Anthropic Messages 协议**：`{"type": "error", "error": {"type": "...", "message": "..."}}`
- **Google Gemini 协议**：`{"error": {"code": 400, "message": "...", "status": "..."}}`

---

## 通用系统与探针接口

以下接口挂载在根路径，不要求鉴权（`/setup/*` 仅在初始化向导阶段生效）：

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` / `HEAD` | `/health` | 健康检查；正常返回 `200 {"status":"ok"}`，优雅停机排空期间返回 `503 {"status":"draining"}`，响应头附带 `X-Sub2API-Boot-ID` |
| `GET` | `/setup/status` | 初始化状态查询；正常运行模式返回 `{"code":0,"data":{"needs_setup":false,"step":"completed"}}` |
| `POST` | `/setup/test-db` | 初始化向导测试 PostgreSQL 连接（仅首次安装向导模式） |
| `POST` | `/setup/test-redis` | 初始化向导测试 Redis 连接（仅首次安装向导模式） |
| `POST` | `/setup/install` | 执行初始化安装并写入配置与管理员账号（仅首次安装向导模式） |
| `POST` | `/api/event_logging/batch` | Claude Code 遥测日志兼容占位端点，直接返回 `200` |

---

## 限流、幂等与安全头

- **面板限流**：认证接口（注册/登录/2FA/验证码/密码重置/OAuth）采用 Redis Fail-Close 限流；登录后的用户面板应用全局限流与重查询（Usage / V2 Monitor / IQ Run）叠加限流；公开接口按客户端 IP 限流。
- **幂等键**：财务及关键变更接口支持传入 `Idempotency-Key` 请求头防止重复执行。
- **关联追踪**：网关支持客户端传入 `X-Request-ID`，并记录请求错误与上游重试链路以便在 Ops 面板排障。
- **反向代理注意**：若前端使用 Nginx 反代并接入 Codex CLI，务必在 `http` 块启用 `underscores_in_headers on;` 以免 `session_id` 请求头被丢弃导致粘性会话失效。
