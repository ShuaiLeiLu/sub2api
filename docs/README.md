# Sub2API 文档中心

欢迎查阅 Sub2API 项目文档。本目录按 **API 参考、功能与运维指南、部署安全、扩展开发与合规** 分类整理。

---

## 1. API 参考文档

| 文档 | 说明 |
|------|------|
| [API 参考总览](api/README.md) | 认证方式、响应信封、分页格式、错误码约定与健康检查端点 |
| [AI 网关推理 API](api/gateway.md) | OpenAI / Anthropic / Gemini / Grok / Antigravity / System One / 图像 / 视频 / 语音全量推理接口 |
| [认证、用户与公开功能 API](api/auth-and-user.md) | 登录注册、第三方 OAuth、2FA/Passkey、API Key、用量看板、模型广场、测智实验室与娱乐中心 |
| [支付与 Webhook API](api/payment.md) | 内置支付下单、公开状态回跳、五通道 Webhook 与管理端订单/套餐接口 |
| [管理后台、运维与 MCP API](api/admin.md) | 账号/分组/渠道/代理/监控/Ops/风控/审计/备份/热更新全量管理端点与 MCP OAuth |

---

## 2. 功能与运维指南

| 文档 | 说明 |
|------|------|
| [合成分组（Composite Groups）](COMPOSITE_GROUPS.md) | 多供应商按模型路由、显式别名映射与跨平台账号池调度指南 |
| [支付系统配置指南（中文）](PAYMENT_CN.md) · [English](PAYMENT.md) | 内置 EasyPay / 支付宝 / 微信支付 / Stripe / Airwallex 支付渠道与套餐配置 |
| [外部支付系统集成 API](ADMIN_PAYMENT_INTEGRATION_API.md) | 第三方商城/发卡站通过 Admin API 实现用户查询与幂等充值的接口规范 |
| [受限管理员密钥](admin-api-keys.md) | 细粒度权限目录、资源作用域规则、全权兼容模式与轮换审计 |
| [平台管理 MCP（OAuth）](mcp.md) | 通过 Streamable HTTP + OAuth 2.1 PKCE 接入平台远程 MCP 服务 |
| [异步生图任务](ASYNC_IMAGE_TASKS.md) | 借助 S3 对象存储提交长耗时生图/编辑任务并轮询结果，规避 CDN 超时 |
| [批量生图 MVP](BATCH_IMAGE_MVP.md) | Gemini API / Vertex AI 异步批量生图作业提交、状态查询与产物下载 |
| [Seedance 原生视频 API](seedance-api.md) | 火山方舟 Ark 异步视频生成任务原生协议配置与调用 |

---

## 3. 部署、安全与基础设施

| 文档 | 说明 |
|------|------|
| [部署总指南](../deploy/README.md) | Docker Compose、二进制一键脚本与环境变量全量说明 |
| [边缘接入与安全配置](../deploy/EDGE_SECURITY.md) | 请求体内存预算、慢速头防护、信任代理 CIDR 与自定义客户端 IP 头迁移 |
| [Docker 镜像说明](../deploy/DOCKER.md) | 官方容器镜像快速启动与环境变量 |
| [Apple Container 部署](../deploy/APPLE_CONTAINER.md) | macOS 26 (Apple Silicon) 原生容器栈部署说明 |
| [datamanagementd 数据管理部署](../deploy/DATAMANAGEMENTD_CN.md) | 宿主机独立数据管理守护进程部署与 Unix Socket 联动 |
| [安全策略](../.github/SECURITY.md) | 安全漏洞上报流程 |

---

## 4. 开发与扩展

| 文档 | 说明 |
|------|------|
| [前端设计规范（DESIGN.md）](../DESIGN.md) | Sub2API Apple Vibrant 浅色视觉体系、色彩令牌与移动端原生化规范 |
| [插件开发教程](PLUGIN_DEVELOPMENT.md) | 从零编写、打包与调试 Sub2API 本地进程插件 |
| [插件协议规范](../backend/pkg/pluginapi/README.md) | `.s2plugin` 包格式、gRPC 契约、UI Bridge 与安全边界 |
| [数据库迁移指南](../backend/migrations/README.md) | SQL 迁移命名规范、校验和机制与 `_notx.sql` 并发索引说明 |
| [模型定价镜像说明](../backend/resources/model-pricing/README.md) | 内置模型定价回退数据与同步源说明 |
| [Ingress 拒绝日志清理工具](../backend/cmd/cleanup-ingress-reject-logs/README.md) | 历史准入拒绝日志清理 CLI 工具用法 |
| [发布矩阵说明](../.github/release-tools/README.md) | CI 跨平台构建与 GoReleaser 发布流程 |

---

## 5. 合规与协议

| 文档 | 说明 |
|------|------|
| [部署与运营合规承诺（中文）](legal/admin-compliance.zh.md) · [English](legal/admin-compliance.en.md) | 控制台部署与运营主体合规声明（内嵌于系统控制台） |
| [贡献者许可协议（CLA）](../CLA.md) | 个人贡献者许可协议 |
| [开源许可证（LGPL-3.0）](../LICENSE) | GNU Lesser General Public License v3.0 |
