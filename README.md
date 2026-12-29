<div align="center">

<img src="assets/logo.svg" alt="Sub2API Logo" width="112" />

# Sub2API

**All-in-One AI API Gateway, Multi-Provider Quota Router & Self-Hosted Management Platform**

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat-square&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791?style=flat-square&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D?style=flat-square&logo=redis&logoColor=white)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-GHCR-2496ED?style=flat-square&logo=docker&logoColor=white)](https://github.com/ShuaiLeiLu/sub2api/pkgs/container/sub2api%2Fserver)
[![License](https://img.shields.io/badge/License-LGPL--3.0-blue?style=flat-square)](LICENSE)

English | [简体中文](README_CN.md)

[Features](#features) · [Architecture](#architecture) · [Quick Start](#quick-start) · [Client Setup](#client-integration) · [API Docs](docs/api/README.md) · [Docs Hub](docs/README.md)

</div>

> [!WARNING]
> **Terms & Compliance Notice** — Using this project with upstream subscription accounts may violate upstream providers' Terms of Service. Sub2API is provided strictly for technical learning and research; deploy and operate only in compliance with local laws and upstream policies. All risks and liabilities rest solely with the operator.

---

## Overview

**Sub2API** turns multi-provider AI subscriptions and upstream API keys into a unified, observable, production-ready AI gateway. Developers connect with a single API key using standard **OpenAI**, **Anthropic**, **Google Gemini**, **xAI Grok**, **Seedance**, or **TypeSafe System One** protocols—while Sub2API handles smart scheduling, sticky sessions, composite model routing, token-level billing, built-in payments, monitoring, and security auditing.

---

## Features

### Unified Gateway & Smart Routing
- **15+ Upstream Platforms**: Native support for Anthropic, OpenAI/Codex, Google Gemini/Vertex, Antigravity, xAI Grok, Kimi, Zhipu GLM, DeepSeek, MiniMax, TypeSafe (Jev), Ollama Cloud, OpenCode Go, Command Code, and Cline.
- **Composite Groups**: Route public model aliases across multiple upstream providers with automatic protocol adaptation and failover ([Composite Groups Guide](docs/COMPOSITE_GROUPS.md)).
- **Sticky Sessions & Concurrency Control**: Session-pinned scheduling, per-user & per-account concurrency queues, and 5-hour / daily / 7-day spending & RPM limits.
- **Full Multimodal Surface**: Text streaming (HTTP/SSE & Responses WebSocket), synchronous/asynchronous/batch image generation, Grok & Seedance Ark video generation, and xAI Voice/Realtime/Search.

### Billing, Payment & Self-Service Console
- **Precise Token Billing**: Tracks input, output, cache creation/read, and reasoning-effort pricing with per-group multipliers and user-specific rate overrides.
- **Built-in Payment System**: Native checkout & webhooks for **EasyPay**, **Alipay**, **WeChat Pay**, **Stripe**, and **Airwallex**, plus subscription plans, redeem codes, and affiliate rebates ([Payment Guide](docs/PAYMENT.md)).
- **Modern Web Experience**: Light-first Apple Vibrant UI ([DESIGN.md](DESIGN.md)) featuring **Model Plaza**, **Live IQ Test Lab & Scheduled Benchmarks**, **Games Hub**, and custom Markdown pages.

### Observability, Security & Extensibility
- **Ops & Channel Monitoring**: Real-time QPS/TPS WebSocket telemetry, request & upstream error drilldown, active (V1) and passive (V2) channel monitoring, plus Group Monitor with WeChat push alerts.
- **Defense-in-Depth Security**: TOTP & WebAuthn Passkey 2FA, Step-Up authorization for sensitive actions, scoped Admin API Keys ([Guide](docs/admin-api-keys.md)), Prompt Input Audit & Content Moderation, TLS fingerprint profiles, and full audit logs.
- **MCP & Plugin Ecosystem**: Built-in remote management **MCP Server** (Streamable HTTP + OAuth 2.1 PKCE, [Guide](docs/mcp.md)), local `.s2plugin` process plugins ([Guide](docs/PLUGIN_DEVELOPMENT.md)), S3 backups, and in-app hot updates.

---

## Architecture

```mermaid
flowchart LR
  subgraph Clients["Clients & AI Coding Tools"]
    CC["Claude Code / Anthropic SDK"]
    CX["Codex CLI / OpenAI SDK"]
    GM["Gemini CLI / GenAI SDK"]
    GK["Grok CLI / Custom Apps"]
    MCP["MCP Clients (OAuth 2.1)"]
  end

  subgraph Core["Sub2API (Go 1.27 + Embedded Vue 3)"]
    GW["Multi-Protocol Gateway<br/>Auth · Allowlist · Composite Router"]
    SCH["Smart Scheduler<br/>Sticky Sessions · Failover · Limits"]
    ADM["Console & Admin API<br/>Billing · Payment · Ops · Monitor · Plugins"]
  end

  subgraph Infra["State & Storage"]
    PG[("PostgreSQL 15+")]
    RD[("Redis 7+")]
    S3[("S3 Object Storage<br/>Backups & Async Images")]
  end

  subgraph Upstreams["Upstream AI Providers"]
    P1["Anthropic · OpenAI · Gemini · Antigravity"]
    P2["Grok · Kimi · Zhipu · DeepSeek · MiniMax"]
    P3["TypeSafe · Ollama Cloud · Seedance Ark · More"]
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

## Supported Protocols & Endpoints

| Protocol / Capability | Public Entrypoint(s) | Notes |
|-----------------------|----------------------|-------|
| **OpenAI Chat & Responses** | `POST /v1/chat/completions`, `POST /v1/responses`, `WS /v1/responses` | Also supports no-prefix aliases & `/backend-api/codex/*` |
| **Anthropic Messages** | `POST /v1/messages`, `POST /v1/messages/count_tokens` | Auto-routes or adapts across compatible platforms |
| **Google Gemini Native** | `POST /v1beta/models/{model}:{action}`, `/v1beta/cachedContents` | Direct Gemini SDK / CLI compatibility |
| **Antigravity Dedicated** | `/antigravity/v1/*`, `/antigravity/v1beta/*` | Isolated from native Anthropic accounts |
| **Images (Sync / Async / Batch)** | `/v1/images/{generations,edits}`, `/v1/images/*/async`, `/v1/images/batches` | [Async Images](docs/ASYNC_IMAGE_TASKS.md) · [Batch Images](docs/BATCH_IMAGE_MVP.md) |
| **Video (Grok & Seedance Ark)** | `/v1/videos/*`, `/api/v3/contents/generations/tasks` | [Seedance Guide](docs/seedance-api.md) |
| **xAI Voice & Search** | `/v1/tts`, `/v1/stt`, `/v1/custom-voices`, `WS /v1/realtime`, `/v1/{web,x}_search` | Grok groups only |
| **TypeSafe System One** | `POST /v1/systemone` | Native non-streaming `noul` / `choice` / `score` protocol |
| **Management & User API** | `/api/v1/*`, `/api/v1/mcp` | Full reference in [docs/api/README.md](docs/api/README.md) |

---

## Quick Start

### Option 1: Docker Compose (Recommended)

Requires **Docker 20.10+** and **Docker Compose v2+**.

```bash
git clone https://github.com/ShuaiLeiLu/sub2api.git
cd sub2api/deploy

cp .env.example .env
chmod 600 .env
```

Generate persistent secrets and edit `.env` (at minimum set `POSTGRES_PASSWORD`, `JWT_SECRET`, and `TOTP_ENCRYPTION_KEY`):

```bash
openssl rand -hex 32  # Run 3 times for POSTGRES_PASSWORD, JWT_SECRET, TOTP_ENCRYPTION_KEY
```

Start the stack (using local directories for effortless backup & migration):

```bash
mkdir -p data postgres_data redis_data
docker compose -f docker-compose.local.yml up -d
docker compose -f docker-compose.local.yml logs -f sub2api
```

Open **`http://YOUR_SERVER_IP:8080`**. If `ADMIN_EMAIL` / `ADMIN_PASSWORD` were left blank, check startup logs for the generated credentials:

```bash
docker compose -f docker-compose.local.yml logs sub2api | grep "Generated admin"
```

> **Pre-built Image**: CI publishes container images to `ghcr.io/shuaileilu/sub2api/server:latest`. See [deploy/README.md](deploy/README.md) for full Docker Compose, systemd binary install, and upgrade instructions.

### Option 2: Build from Source

Requires **Go 1.27.5**, **Node.js 20+**, **pnpm**, **PostgreSQL 15+**, and **Redis 7+**.

```bash
git clone https://github.com/ShuaiLeiLu/sub2api.git
cd sub2api

# 1. Build frontend (outputs into backend/internal/web/dist/)
cd frontend && pnpm install && pnpm run build

# 2. Build single binary with embedded frontend
cd ../backend
VERSION="$(./scripts/resolve-version.sh)"
go build -tags embed -ldflags="-X main.Version=${VERSION}" -o sub2api ./cmd/server

# 3. Start and open http://localhost:8080 to complete the Setup Wizard
./sub2api
```

> [!TIP]
> **Nginx Reverse Proxy Note**: When proxying Sub2API for Codex CLI, add `underscores_in_headers on;` inside your Nginx `http` block so headers like `session_id` are preserved for sticky session routing. For production hardening, trusted proxy CIDRs, and WebSocket/SSE tuning, read [deploy/EDGE_SECURITY.md](deploy/EDGE_SECURITY.md).

### Option 3: Apple Container (macOS 26 / Apple Silicon)

```bash
cd deploy
./apple-container.sh init && ./apple-container.sh up && ./apple-container.sh status
```

See [deploy/APPLE_CONTAINER.md](deploy/APPLE_CONTAINER.md) for details.

---

## Client Integration

<details open>
<summary><b>Claude Code</b></summary>

```bash
export ANTHROPIC_BASE_URL="https://your-sub2api.example.com"
export ANTHROPIC_AUTH_TOKEN="sk-your-sub2api-key"
```

*(For dedicated Antigravity Claude routing, set `ANTHROPIC_BASE_URL="https://your-sub2api.example.com/antigravity"`.)*

</details>

<details>
<summary><b>OpenAI SDK / Compatible Clients</b></summary>

```bash
curl https://your-sub2api.example.com/v1/chat/completions \
  -H "Authorization: Bearer sk-your-sub2api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-5.4","messages":[{"role":"user","content":"Hello!"}]}'
```

</details>

<details>
<summary><b>Grok CLI</b></summary>

Save to `~/.grok/config.toml` (or generate automatically via **Use Key → Grok CLI** in the Web UI):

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
<summary><b>Simple Mode (Personal / Internal Team)</b></summary>

Run without SaaS billing overhead by setting:

```bash
RUN_MODE=simple
SIMPLE_MODE_CONFIRM=true # Required in production mode
```

Optional: set `SIMPLE_MODE_KEY_RATE_LIMIT_ENABLED=true` to enforce per-key 5h/daily/7d spending windows, or `SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS=false` to manage groups manually.

</details>

---

## Documentation Hub

Browse the complete index in **[docs/README.md](docs/README.md)**:

| Category | Key Documents |
|----------|---------------|
| **API Reference** | [Overview](docs/api/README.md) · [AI Gateway](docs/api/gateway.md) · [Auth & User](docs/api/auth-and-user.md) · [Payment](docs/api/payment.md) · [Admin & MCP](docs/api/admin.md) |
| **Feature Guides** | [Composite Groups](docs/COMPOSITE_GROUPS.md) · [Payment Setup (EN)](docs/PAYMENT.md) / [(中文)](docs/PAYMENT_CN.md) · [External Payment API](docs/ADMIN_PAYMENT_INTEGRATION_API.md) |
| **Multimodal** | [Async Image Tasks](docs/ASYNC_IMAGE_TASKS.md) · [Batch Images](docs/BATCH_IMAGE_MVP.md) · [Seedance Video API](docs/seedance-api.md) |
| **Security & Ops** | [Edge Security](deploy/EDGE_SECURITY.md) · [Scoped Admin Keys](docs/admin-api-keys.md) · [Remote MCP (OAuth)](docs/mcp.md) · [Deployment Guide](deploy/README.md) |
| **Design & Plugins** | [Frontend Design Spec](DESIGN.md) · [Plugin Development](docs/PLUGIN_DEVELOPMENT.md) · [Plugin Protocol](backend/pkg/pluginapi/README.md) |

---

## Development

```bash
# Backend dev server
cd backend && go run ./cmd/server

# Frontend dev server (with hot reload)
cd frontend && pnpm install && pnpm run dev

# Regenerate Ent ORM & Wire DI after schema/provider edits
cd backend && go generate ./ent && go generate ./cmd/server

# Run tests & linters
cd backend && go test -tags=unit ./...
cd frontend && pnpm run typecheck && pnpm run test:run
```

### Project Layout

```text
sub2api/
├── backend/                 # Go 1.27 backend (Gin, Ent ORM, Wire DI, Gateway & Admin API)
│   ├── cmd/                 # Entrypoints (server, jwtgen, profit-preview, cleanup CLI)
│   ├── ent/                 # Ent schemas & generated ORM code
│   ├── internal/            # Domain, service, repository, handler, server routes & payment
│   ├── migrations/          # Checksum-verified SQL migrations
│   └── pkg/pluginapi/       # Public .s2plugin protocol & gRPC SDK
├── frontend/                # Vue 3.5 + TypeScript + Tailwind CSS + Pinia console
├── modules/games-engine/    # Embedded Rust engine for Games Hub
├── deploy/                  # Docker Compose, Apple Container, systemd & config templates
└── docs/                    # Documentation hub & complete API reference
```

---

## Acknowledgements & License

- Built upon the open-source foundation of [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api).
- Licensed under the **GNU Lesser General Public License v3.0** ([LICENSE](LICENSE)).
- Security issues should be reported privately per [.github/SECURITY.md](.github/SECURITY.md).
