<div align="center">

<img src="assets/logo.svg" alt="Sub2API Logo" width="112" />

# Sub2API

**一体化 AI API 网关、多供应商配额调度与自托管管理平台**

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat-square&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791?style=flat-square&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D?style=flat-square&logo=redis&logoColor=white)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-GHCR-2496ED?style=flat-square&logo=docker&logoColor=white)](https://github.com/ShuaiLeiLu/sub2api/pkgs/container/sub2api%2Fserver)
[![License](https://img.shields.io/badge/License-LGPL--3.0-blue?style=flat-square)](LICENSE)

[English](README.md) | 简体中文

[核心特性](#核心特性) · [系统架构](#系统架构) · [快速开始](#快速开始) · [客户端接入](#客户端接入) · [API 文档](docs/api/README.md) · [文档中心](docs/README.md)

</div>

> [!WARNING]
> **重要提醒与合规声明** — 使用本项目接入上游订阅账号可能违反部分服务商的服务条款。本项目仅供技术学习与研究使用，请在遵守当地法律法规及上游协议的前提下部署和运行，由此产生的一切风险与责任均由部署运营方自行承担。

---

## 项目简介

**Sub2API** 是一个面向个人与团队的自托管 AI API 网关平台，可将多厂商 AI 订阅账号与上游 API Key 统一聚合为标准化接口。客户端只需配置一把 API Key，即可通过 **OpenAI**、**Anthropic**、**Google Gemini**、**xAI Grok**、**Seedance** 或 **TypeSafe System One** 协议无缝调用；平台内置智能调度、粘性会话、合成分组路由、Token 级计费、在线支付、渠道监控与风控审计。

---

## 核心特性

### 统一多协议网关与智能调度
- **15+ 上游平台接入**：原生支持 Anthropic、OpenAI / Codex、Google Gemini / Vertex、Antigravity、xAI Grok、Kimi、智谱 GLM、DeepSeek、MiniMax、TypeSafe (Jev)、Ollama Cloud、OpenCode Go、Command Code 与 Cline。
- **合成分组（Composite Groups）**：按请求模型将公开别名自动路由至不同上游供应商，支持协议转换与跨账号池故障转移（[合成分组指南](docs/COMPOSITE_GROUPS.md)）。
- **粘性会话与精细限控**：支持会话钉选、用户级与账号级并发队列控制，以及 5 小时 / 日 / 7 天消费窗口与 RPM 限速。
- **全模态推理能力**：支持文本流式（HTTP/SSE 与 Responses WebSocket）、同步/异步/批量生图、Grok 与火山方舟 Seedance 视频生成，以及 xAI 语音、实时对话与搜索。

### 精确计费、内置支付与现代控制台
- **Token 级透明计费**：精确核算输入、输出、缓存创建/读取及推理档位价格，支持分组倍率与用户专属倍率覆写。
- **开箱即用内置支付**：原生支持 **EasyPay 易支付**、**支付宝官方**、**微信支付官方**、**Stripe** 与 **Airwallex**，内置订阅套餐、卡密兑换与邀请返利体系（[支付配置指南](docs/PAYMENT_CN.md)）。
- **全新浅色视觉与拓展页面**：基于 Apple Vibrant 规范重构的响应式控制台（[DESIGN.md](DESIGN.md)），内置 **模型广场**、**实时测智实验室与定时评测榜单**、**娱乐中心（Games Hub）** 及自定义 Markdown 页面。

### 可观测性、安全防线与可扩展生态
- **运维监控与渠道探测**：提供实时 QPS/TPS WebSocket 看板、请求与上游错误链路追踪、V1 主动探测 / V2 被动聚合监控，以及支持微信告警推送的分组监测。
- **纵深安全防护**：支持 TOTP / WebAuthn Passkey 双因素认证、高危操作 Step-Up 二次验证、细粒度受限管理员密钥（[配置指南](docs/admin-api-keys.md)）、提示词输入审计与风控审核、TLS 指纹模板及全量操作审计日志。
- **MCP 与本地插件体系**：内置远程平台管理 **MCP 服务**（Streamable HTTP + OAuth 2.1 PKCE，[使用说明](docs/mcp.md)）、本地进程插件 `.s2plugin`（[插件开发指南](docs/PLUGIN_DEVELOPMENT.md)）、S3 自动备份恢复及应用内一键热更新。

---

## 系统架构

```mermaid
flowchart LR
  subgraph Clients["客户端与 AI 编程工具"]
    CC["Claude Code / Anthropic SDK"]
    CX["Codex CLI / OpenAI SDK"]
    GM["Gemini CLI / GenAI SDK"]
    GK["Grok CLI / 自研应用"]
    MCP["MCP 客户端 (OAuth 2.1)"]
  end

  subgraph Core["Sub2API（Go 1.27 + 内嵌 Vue 3）"]
    GW["多协议网关<br/>鉴权 · 白名单 · 合成分组路由"]
    SCH["智能调度引擎<br/>粘性会话 · 故障转移 · 并发限流"]
    ADM["控制台与管理面<br/>计费 · 支付 · Ops · 监控 · 插件"]
  end

  subgraph Infra["状态与存储"]
    PG[("PostgreSQL 15+")]
    RD[("Redis 7+")]
    S3[("S3 对象存储<br/>数据备份与异步生图")]
  end

  subgraph Upstreams["上游 AI 供应商"]
    P1["Anthropic · OpenAI · Gemini · Antigravity"]
    P2["Grok · Kimi · 智谱 · DeepSeek · MiniMax"]
    P3["TypeSafe · Ollama Cloud · Seedance Ark 等"]
  end

  Clients --> GW
  MCP --> ADM
  GW --> SCH --> Upstreams
  GW -.-> ADM
  Core --> PG
  Core --> RD
  ADM -.-> S3
```

---

## 支持协议与核心入口

| 协议 / 能力 | 公开接口路径 | 说明 |
|-------------|--------------|------|
| **OpenAI Chat & Responses** | `POST /v1/chat/completions`、`POST /v1/responses`、`WS /v1/responses` | 同时提供无 `/v1` 前缀别名与 `/backend-api/codex/*` |
| **Anthropic Messages** | `POST /v1/messages`、`POST /v1/messages/count_tokens` | 自动路由或跨平台协议转换 |
| **Google Gemini 原生** | `POST /v1beta/models/{model}:{action}`、`/v1beta/cachedContents` | 直连 Gemini SDK / Gemini CLI |
| **Antigravity 专用** | `/antigravity/v1/*`、`/antigravity/v1beta/*` | 与原生 Anthropic 账号隔离调度 |
| **图像生成（同步 / 异步 / 批量）** | `/v1/images/{generations,edits}`、`/v1/images/*/async`、`/v1/images/batches` | [异步生图](docs/ASYNC_IMAGE_TASKS.md) · [批量生图](docs/BATCH_IMAGE_MVP.md) |
| **视频生成（Grok & Seedance）** | `/v1/videos/*`、`/api/v3/contents/generations/tasks` | [Seedance 文档](docs/seedance-api.md) |
| **xAI 语音与搜索** | `/v1/tts`、`/v1/stt`、`/v1/custom-voices`、`WS /v1/realtime`、`/v1/{web,x}_search` | 仅限 Grok 分组 |
| **TypeSafe System One** | `POST /v1/systemone` | 原生非流式 `noul` / `choice` / `score` 协议 |
| **平台管理与用户 API** | `/api/v1/*`、`/api/v1/mcp` | 完整接口文档见 [docs/api/README.md](docs/api/README.md) |

---

## 快速开始

### 方式一：Docker Compose 部署（推荐）

环境要求：**Docker 20.10+** 与 **Docker Compose v2+**。

```bash
git clone https://github.com/ShuaiLeiLu/sub2api.git
cd sub2api/deploy

cp .env.example .env
chmod 600 .env
```

生成持久化密钥并写入 `.env`（至少填写 `POSTGRES_PASSWORD`、`JWT_SECRET`、`TOTP_ENCRYPTION_KEY`）：

```bash
openssl rand -hex 32  # 分别生成 POSTGRES_PASSWORD、JWT_SECRET、TOTP_ENCRYPTION_KEY
```

启动服务（推荐使用本地目录挂载版本，便于整体打包备份与迁移）：

```bash
mkdir -p data postgres_data redis_data
docker compose -f docker-compose.local.yml up -d
docker compose -f docker-compose.local.yml logs -f sub2api
```

浏览器访问 **`http://你的服务器IP:8080`**。若未在 `.env` 指定初始管理员账号密码，可从启动日志查看自动生成的凭据：

```bash
docker compose -f docker-compose.local.yml logs sub2api | grep "Generated admin"
```

> **预构建镜像**：GitHub Actions 自动构建并推送至 `ghcr.io/shuaileilu/sub2api/server:latest`。完整 Docker Compose、systemd 二进制安装与升级说明见 [deploy/README.md](deploy/README.md)。

### 方式二：源码编译构建

环境要求：**Go 1.27.5**、**Node.js 20+**、**pnpm**、**PostgreSQL 15+**、**Redis 7+**。

```bash
git clone https://github.com/ShuaiLeiLu/sub2api.git
cd sub2api

# 1. 构建前端（产物输出至 backend/internal/web/dist/）
cd frontend && pnpm install && pnpm run build

# 2. 构建内嵌前端的单文件二进制
cd ../backend
VERSION="$(./scripts/resolve-version.sh)"
go build -tags embed -ldflags="-X main.Version=${VERSION}" -o sub2api ./cmd/server

# 3. 启动服务，浏览器访问 http://localhost:8080 完成可视化初始化向导
./sub2api
```

> [!TIP]
> **Nginx 反向代理必读**：使用 Nginx 反代 Sub2API 并搭配 Codex CLI 时，请在 `http` 块中启用 `underscores_in_headers on;`，防止 `session_id` 请求头被丢弃导致粘性会话失效。生产环境可信代理 CIDR、HTTP 安全限制与长连接调优请阅读 [deploy/EDGE_SECURITY.md](deploy/EDGE_SECURITY.md)。

### 方式三：Apple Container（macOS 26 / Apple Silicon）

```bash
cd deploy
./apple-container.sh init && ./apple-container.sh up && ./apple-container.sh status
```

详细用法见 [deploy/APPLE_CONTAINER.md](deploy/APPLE_CONTAINER.md)。

---

## 客户端接入

<details open>
<summary><b>Claude Code</b></summary>

```bash
export ANTHROPIC_BASE_URL="https://your-sub2api.example.com"
export ANTHROPIC_AUTH_TOKEN="sk-your-sub2api-key"
```

*（若需使用 Antigravity 专用 Claude 通道，将 `ANTHROPIC_BASE_URL` 设为 `https://your-sub2api.example.com/antigravity`。）*

</details>

<details>
<summary><b>OpenAI SDK / 通用客户端</b></summary>

```bash
curl https://your-sub2api.example.com/v1/chat/completions \
  -H "Authorization: Bearer sk-your-sub2api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-5.4","messages":[{"role":"user","content":"你好！"}]}'
```

</details>

<details>
<summary><b>Grok CLI</b></summary>

保存至 `~/.grok/config.toml`（也可在控制台 API Key 页面点击 **使用密钥 → Grok CLI** 一键生成）：

```toml
[models]
default = "grok"
web_search = "grok"

[model."grok"]
model = "grok-4.5"
base_url = "https://your-sub2api.example.com/v1"
name = "Grok 4.5"
api_key = "sk-your-sub2api-key"
api_backend = "responses"
```

</details>

<details>
<summary><b>极简模式（Simple Mode，个人 / 内部团队自用）</b></summary>

无需 SaaS 计费与充值流程时，可通过环境变量开启极简模式：

```bash
RUN_MODE=simple
SIMPLE_MODE_CONFIRM=true # 生产环境必须显式确认
```

可选配置：`SIMPLE_MODE_KEY_RATE_LIMIT_ENABLED=true` 开启按 Key 5h/日/7d 消费窗口限制；`SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS=false` 关闭默认分组自动创建。

</details>

---

## 文档中心

完整目录索引请访问 **[docs/README.md](docs/README.md)**：

| 分类 | 核心文档 |
|------|----------|
| **API 参考文档** | [总览](docs/api/README.md) · [AI 网关推理](docs/api/gateway.md) · [认证与用户端](docs/api/auth-and-user.md) · [支付与 Webhook](docs/api/payment.md) · [管理后台与 MCP](docs/api/admin.md) |
| **核心功能指南** | [合成分组](docs/COMPOSITE_GROUPS.md) · [支付配置指南](docs/PAYMENT_CN.md) · [外部支付集成 API](docs/ADMIN_PAYMENT_INTEGRATION_API.md) |
| **多模态专题** | [异步生图任务](docs/ASYNC_IMAGE_TASKS.md) · [批量生图 MVP](docs/BATCH_IMAGE_MVP.md) · [Seedance 视频 API](docs/seedance-api.md) |
| **部署与安全** | [部署指南](deploy/README.md) · [边缘安全配置](deploy/EDGE_SECURITY.md) · [受限管理员密钥](docs/admin-api-keys.md) · [平台管理 MCP](docs/mcp.md) |
| **设计与扩展** | [前端设计规范](DESIGN.md) · [插件开发教程](docs/PLUGIN_DEVELOPMENT.md) · [插件协议规范](backend/pkg/pluginapi/README.md) |

---

## 本地开发

```bash
# 启动后端开发服务
cd backend && go run ./cmd/server

# 启动前端开发服务（热重载）
cd frontend && pnpm install && pnpm run dev

# 修改 backend/ent/schema 或依赖注入后重新生成代码
cd backend && go generate ./ent && go generate ./cmd/server

# 运行测试与静态检查
cd backend && go test -tags=unit ./...
cd frontend && pnpm run typecheck && pnpm run test:run
```

### 目录结构

```text
sub2api/
├── backend/                 # Go 1.27 后端（Gin、Ent ORM、Wire DI、网关与管理接口）
│   ├── cmd/                 # 可执行入口（server、jwtgen、profit-preview、日志清理工具）
│   ├── ent/                 # Ent Schema 与生成的 ORM 代码
│   ├── internal/            # 领域模型、业务逻辑、仓储、HTTP Handler、路由与支付模块
│   ├── migrations/          # 带 SHA256 校验和的 SQL 迁移脚本
│   └── pkg/pluginapi/       # 公开的 .s2plugin 插件协议与 gRPC SDK
├── frontend/                # Vue 3.5 + TypeScript + Tailwind CSS + Pinia 前端控制台
├── modules/games-engine/    # 娱乐中心内嵌 Rust 游戏引擎
├── deploy/                  # Docker Compose、Apple Container、systemd 与配置模板
└── docs/                    # 文档中心与完整 API 参考文档
```

---

## 致谢与许可

- 本项目基于 [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) 开源项目进行持续演进与定制。
- 采用 **GNU Lesser General Public License v3.0** 协议开源（[LICENSE](LICENSE)）。
- 安全漏洞请通过 [.github/SECURITY.md](.github/SECURITY.md) 私下报告。
