# AI 网关推理 API

Sub2API 网关层对外提供统一、多协议兼容的 AI 模型推理与多模态调用入口，自动完成 API Key 鉴权、分组路由、合成分组模型解析、并发/限速控制、粘性会话调度、故障转移与 Token 级计费。

> 返回总览：[API 参考总览](README.md)

---

## 支持的上游平台

| 平台标识 (`platform`) | 说明 | 常见接入协议 |
|-----------------------|------|--------------|
| `anthropic` | Anthropic Claude (OAuth / Setup Token / API Key) | Anthropic Messages (`/v1/messages`)、Chat Completions、Responses |
| `openai` | OpenAI / ChatGPT Codex (OAuth / API Key) | OpenAI Responses (HTTP/SSE/WS)、Chat Completions、Embeddings、Images、Live、Seedance (Ark) |
| `gemini` | Google Gemini / Vertex AI (OAuth / API Key) | Gemini v1beta (`/v1beta/*`)、Chat Completions、Batch Images |
| `antigravity` | Antigravity (Claude + Gemini 混合/专用) | `/antigravity/v1/*`、`/antigravity/v1beta/*`（开启混合调度后支持通用入口） |
| `grok` | xAI Grok (OAuth 订阅 / API Key) | Responses (HTTP/SSE/WS)、Messages、Chat Completions、Images、Videos、Voice (TTS/STT/Realtime)、Search |
| `kimi` | Kimi / Moonshot (Coding Plan / PayG) | OpenAI Chat Completions / Responses / Messages |
| `zhipu` | 智谱 GLM (BigModel) | OpenAI Chat Completions / Responses / Messages |
| `deepseek` | DeepSeek | OpenAI Chat Completions / Responses / Messages |
| `minimax` | MiniMax (M 系列) | OpenAI Chat Completions / Responses / Messages |
| `typesafe` | TypeSafe AI System One (Jev) | System One (`POST /v1/systemone`) |
| `ollama_cloud` | Ollama Cloud 订阅聚合上游 | OpenAI 兼容协议、System One (`POST /v1/systemone`) |
| `opencode_go` | OpenCode (Zen 按量 / Go 订阅) | OpenAI 兼容协议 |
| `command_code` | Command Code Provider API | OpenAI 兼容协议 |
| `cline` | Cline API | OpenAI 兼容 Chat Completions |
| `composite` | **合成分组**（虚拟路由层） | 根据请求模型自动分发至上述任意具体平台，详见 [合成分组指南](../COMPOSITE_GROUPS.md) |

---

## 认证与通用请求头

- **通用网关（`/v1/*`、`/antigravity/v1/*`、`/backend-api/codex/*`、根路径别名）**：
  - `Authorization: Bearer <API_KEY>` 或 `x-api-key: <API_KEY>`
- **Gemini 原生网关（`/v1beta/*`、`/antigravity/v1beta/*`）**：
  - `x-goog-api-key: <API_KEY>` 或 `Authorization: Bearer <API_KEY>` 或 `x-api-key: <API_KEY>`
- **常用可选请求头**：
  - `session_id`：粘性会话标识（Codex CLI 等工具使用，Nginx 反代需开启 `underscores_in_headers on;`）
  - `X-Codex-Image-Turn-Id`：Codex 原生非流式生图标识，用于禁用空白心跳以保留真实 HTTP 错误状态码
  - `X-Request-ID`：客户端请求追踪 ID

---

## 1. 文本对话、推理与模型发现（`/v1/*`）

> 以下多数核心路径同时提供不带 `/v1` 前缀的根路径别名（如 `/chat/completions`、`/responses`、`/models`、`/embeddings` 等），便于兼容各类客户端配置。

| 方法 | 路径 | 别名路径 | 说明 |
|------|------|----------|------|
| `POST` | `/v1/messages` | — | Anthropic Messages 协议；按分组平台自动分发或协议转换（支持 SSE 流式） |
| `POST` | `/v1/messages/count_tokens` | `/messages/count_tokens` | Token 计数预检（OpenAI 桥接上游、Grok 本地估算、Anthropic 原生） |
| `POST` | `/v1/chat/completions` | `/chat/completions` | OpenAI Chat Completions 协议（支持 SSE 流式与多平台转换） |
| `POST` | `/v1/responses` | `/responses`、`/backend-api/codex/responses` | OpenAI Responses API（支持 HTTP/SSE 及 `compaction_trigger`） |
| `POST` | `/v1/responses/*subpath` | `/responses/*subpath`、`/backend-api/codex/responses/*subpath` | Responses 受控子路径（如 `/v1/responses/compact`、`/v1/responses/input_tokens`） |
| `GET` | `/v1/responses` | `/responses`、`/backend-api/codex/responses` | OpenAI / Grok Responses **WebSocket** 接入入口 |
| `POST` | `/v1/embeddings` | `/embeddings` | 向量嵌入接口（仅 OpenAI 平台；纯文本体积限制） |
| `GET` | `/v1/models` | `/models`、`/backend-api/codex/models` | 获取可用模型列表；带 `client_version` 或 `format=codex` 时返回 Codex Manifest |
| `GET` | `/v1/models/:model` | `/models/:model` | 查询单个模型信息 |
| `POST` | `/v1/live` | `/backend-api/codex/realtime/calls` | OpenAI Live / Realtime 会话建立 |
| `GET` | `/v1/live/:call_id` | `/backend-api/codex/:call_id` | OpenAI Live Sideband 连接 |
| `POST` | `/v1/alpha/search` | `/alpha/search`、`/backend-api/codex/alpha/search` | Codex Alpha 搜索接口 |
| `POST` | `/v1/systemone` | — | TypeSafe (Jev) / Ollama Cloud 原生非流式 System One 协议（`noul` / `choice` / `score`） |
| `GET` | `/v1/usage` | — | 查询当前 API Key 用量摘要 |
| `GET` | `/v1/sub2api/billing` | — | 查询当前 API Key 计费与余额/配额信息（无分组绑定也可查询） |

### 调用示例

#### OpenAI Chat Completions

```bash
curl https://your-domain.com/v1/chat/completions \
  -H "Authorization: Bearer sk-your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-5.4",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

#### Anthropic Messages（Claude Code 兼容）

```bash
curl https://your-domain.com/v1/messages \
  -H "x-api-key: sk-your-api-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-sonnet-4-6",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

#### TypeSafe System One

```bash
curl https://your-domain.com/v1/systemone \
  -H "Authorization: Bearer sk-your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "jev-latest",
    "state": "Text to evaluate",
    "questions": {
      "safety": {"type": "noul", "instructions": "Evaluate whether the text is unsafe"}
    }
  }'
```

---

## 2. Google Gemini 原生 API（`/v1beta/*`）

兼容 Google GenAI SDK 与 Gemini CLI 直连：

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/v1beta/models` | 列出分组支持的 Gemini 模型 |
| `GET` | `/v1beta/models/:model` | 查询单个 Gemini 模型元数据 |
| `POST` | `/v1beta/models/*modelAction` | 模型推理调用，格式为 `/v1beta/models/{model}:generateContent`、`:streamGenerateContent`、`:countTokens` 等 |
| `POST` | `/v1beta/interactions` | Gemini Interactions API |
| `POST` | `/v1beta/cachedContents` | 创建显式上下文缓存（网关托管缓存 ID 与账号绑定） |
| `GET` | `/v1beta/cachedContents` | 列出当前 API Key 的上下文缓存 |
| `GET` | `/v1beta/cachedContents/:cacheID` | 查询指定上下文缓存详情 |
| `PATCH` | `/v1beta/cachedContents/:cacheID` | 更新上下文缓存 TTL / 元数据 |
| `DELETE` | `/v1beta/cachedContents/:cacheID` | 删除指定上下文缓存 |

---

## 3. Antigravity 专用 API（`/antigravity/*`）

仅调度 `antigravity` 平台账号，避免与原生 Anthropic 账号在同会话内混用：

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/antigravity/models` | 获取 Antigravity 模型列表 |
| `POST` | `/antigravity/v1/messages` | Antigravity Claude Messages 推理 |
| `POST` | `/antigravity/v1/messages/count_tokens` | Antigravity Token 计数 |
| `GET` | `/antigravity/v1/models` | 获取 Antigravity 模型列表 |
| `GET` | `/antigravity/v1/usage` | 查询当前 Key 用量 |
| `GET` | `/antigravity/v1beta/models` | Antigravity Gemini 模型列表 |
| `GET` | `/antigravity/v1beta/models/:model` | Antigravity Gemini 模型详情 |
| `POST` | `/antigravity/v1beta/models/*modelAction` | Antigravity Gemini 推理调用 |

---

## 4. 图像生成、异步任务与批量生图

### 同步与异步生图（OpenAI / Grok）

| 方法 | 路径 | 别名路径 | 说明 |
|------|------|----------|------|
| `POST` | `/v1/images/generations` | `/images/generations` | 同步图像生成（JSON） |
| `POST` | `/v1/images/edits` | `/images/edits` | 同步图像编辑（JSON / Multipart） |
| `POST` | `/v1/images/generations/async` | `/images/generations/async` | 提交异步生图任务，避免 CDN 超时（需配置 S3 对象存储，详见 [异步生图指南](../ASYNC_IMAGE_TASKS.md)） |
| `POST` | `/v1/images/edits/async` | `/images/edits/async` | 提交异步图像编辑任务 |
| `GET` | `/v1/images/tasks/:task_id` | `/images/tasks/:task_id` | 轮询异步生图任务状态与最终结果 |

> **提示**：请求 `output_format` 与 `output_compression` 实际效果取决于上游模型支持情况；保存图片前请以响应中返回的实际格式为准。非流式请求若携带 `X-Codex-Image-Turn-Id` 将跳过保活空白心跳，从而完整保留真实 HTTP 状态码，此时反代需预留足够的响应头超时。

### 批量生图（Gemini / Vertex Batch Image）

详见 [批量生图文档](../BATCH_IMAGE_MVP.md)：

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/v1/images/batches` | 提交批量生图作业 |
| `GET` | `/v1/images/batches` | 列出当前 API Key 的批量作业 |
| `GET` | `/v1/images/batches/models` | 获取支持批量生图的模型列表 |
| `GET` | `/v1/images/batches/:id` | 查询批量作业状态 |
| `GET` | `/v1/images/batches/:id/items` | 列出作业下的明细项 |
| `GET` | `/v1/images/batches/:id/items/:custom_id/content` | 下载单个明细项生成的图片内容 |
| `GET` | `/v1/images/batches/:id/download` | 打包下载作业全部输出 |
| `POST` | `/v1/images/batches/:id/cancel` | 取消进行中的批量作业 |
| `DELETE` | `/v1/images/batches/:id` | 删除批量作业记录 |
| `DELETE` | `/v1/images/batches/:id/outputs` | 清理批量作业产物文件 |

---

## 5. 视频生成、文件暂存与 Seedance Ark

### Grok / xAI 视频生成与暂存文件

> 生成/编辑/延长需分组开启媒体生成权限；状态查询与内容下载同时兼容 `grok` 与 `composite` 分组。

| 方法 | 路径 | 别名路径 | 说明 |
|------|------|----------|------|
| `POST` | `/v1/files` | `/files` | 上传视频暂存文件（供 OpenAI `video_read` 等使用） |
| `DELETE` | `/v1/files/:file_id` | `/files/:file_id` | 删除暂存文件 |
| `POST` | `/v1/videos` | `/videos` | 创建视频生成任务（OpenAI 兼容入口，转发至 xAI） |
| `POST` | `/v1/videos/generations` | `/videos/generations` | 创建视频生成任务 |
| `POST` | `/v1/videos/edits` | `/videos/edits` | 创建视频编辑任务（仅 Grok） |
| `POST` | `/v1/videos/extensions` | `/videos/extensions` | 创建视频续写/延长任务（仅 Grok） |
| `GET` | `/v1/videos/:request_id` | `/videos/:request_id`、`/v1/videos/{generations,edits,extensions}/:request_id` | 查询视频任务状态 |
| `GET` | `/v1/videos/:request_id/content` | `/videos/:request_id/content`、`/v1/videos/{generations,edits,extensions}/:request_id/content` | 获取/代理下载视频内容 |

### 火山方舟 Seedance 原生视频 API

支持 `/api/v3`、`/v3`、`/v1` 与无前缀四种路径形式，详见 [Seedance API 文档](../seedance-api.md)：

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/v3/contents/generations/tasks` | 提交 Seedance 异步视频生成任务 |
| `GET` | `/api/v3/contents/generations/tasks/:task_id` | 查询视频任务状态与结果 |
| `DELETE` | `/api/v3/contents/generations/tasks/:task_id` | 取消或删除视频任务 |

---

## 6. xAI Grok 语音、实时对话与搜索（仅 Grok 平台）

| 方法 | 路径 | 别名路径 | 说明 |
|------|------|----------|------|
| `POST` | `/v1/tts` | `/tts` | 文本转语音 (TTS) |
| `POST` | `/v1/stt` | `/stt` | 语音转文本 (STT) |
| `POST` | `/v1/custom-voices` | `/custom-voices` | 创建自定义音色 |
| `GET` | `/v1/custom-voices` | `/custom-voices` | 列出自定义音色 |
| `GET` | `/v1/custom-voices/:voice_id` | `/custom-voices/:voice_id` | 获取自定义音色详情 |
| `GET` | `/v1/custom-voices/:voice_id/audio` | `/custom-voices/:voice_id/audio` | 下载自定义音色音频样本 |
| `PATCH` | `/v1/custom-voices/:voice_id` | `/custom-voices/:voice_id` | 更新自定义音色 |
| `DELETE` | `/v1/custom-voices/:voice_id` | `/custom-voices/:voice_id` | 删除自定义音色 |
| `GET` | `/v1/realtime` | `/realtime` | xAI Realtime 语音 **WebSocket** 接入 |
| `POST` | `/v1/web_search` | `/web_search` | Grok 网页搜索 |
| `POST` | `/v1/x_search` | `/x_search` | Grok X (Twitter) 搜索 |
