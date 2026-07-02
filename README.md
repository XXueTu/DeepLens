# DeepLens — Enterprise AI Agent Platform

DeepLens 是一个企业级 AI Agent 平台，基于 **Go + CloudWeGo Eino + Next.js + assistant-ui + MCP** 构建，目标是提供媲美 Codex 客户端的对话体验，并支持多渠道（Web、OpenAPI、钉钉机器人，预留微信/飞书）接入。

## Architecture

```
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│   Web Chat  │  │  OpenAPI    │  │  DingTalk   │
│  (Next.js)  │  │  REST/WS    │  │    Bot      │
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │   SSE/WS        │  REST/WS       │ Webhook
       └─────────────────┴────────────────┘
                          │
              ┌───────────▼───────────┐
              │   API Gateway (chi)   │
              └───────────┬───────────┘
                          │
     ┌────────────────────┼────────────────────┐
     │                    │                    │
┌────▼─────┐    ┌─────────▼─────────┐  ┌──────▼──────┐
│ IM Gateway│    │   Agent Engine    │  │ Admin/Config│
│(DingTalk) │    │ (Eino Graph/Chain)│  │  agent.md   │
└────┬─────┘    └─────────┬─────────┘  └─────────────┘
     │                    │
     │      ┌─────────────┼─────────────┐
     │      │             │             │
     │  ┌───▼────┐   ┌────▼────┐  ┌─────▼─────┐
     │  │ Models │   │ Skills  │  │ Datasets  │
     │  │OpenAI  │   │(custom) │  │  /RAG     │
     │  │Ark     │   └────┬────┘  └─────┬─────┘
     │  │Claude  │        │             │
     │  └────┬───┘   ┌────▼─────┐ ┌─────▼──────┐
     │       │       │ MCP      │ │  Vector DB │
     │       │       │ Runtime  │ │ (pgvector) │
     │       │       └──────────┘ └────────────┘
     │       │
     │  ┌────┴────────────────────────┐
     │  │   PostgreSQL  │  Redis      │
     │  └─────────────────────────────┘
     │
┌────▼────────────────────────────────────┐
│           Cron Scheduler                │
└─────────────────────────────────────────┘
```

## Tech Stack

- **Frontend**: Next.js 14 (App Router), assistant-ui Base theme, Tailwind CSS, shadcn/ui primitives
- **Backend**: Go 1.25, chi router, pgx, Redis
- **Agent Engine**: CloudWeGo Eino（当前因网络离线使用 MockExecutor，Eino Graph 代码已保留）
- **Protocol**: MCP (Model Context Protocol) — 预留接入槽位
- **Vector DB**: pgvector
- **IM Gateway**: 钉钉机器人（微信/飞书适配器桩已预留）

## Project Structure

```
DeepLens/
├── cmd/
│   ├── api/               # HTTP API + Agent 引擎入口
│   └── im-gateway/        # IM 网关入口
├── frontend/              # Next.js + assistant-ui Base
├── internal/
│   ├── agent/             # Agent 配置解析、运行时、Eino Graph 骨架
│   ├── channel/           # IM 适配器接口 + 钉钉实现
│   ├── database/          # pgx、Redis、迁移
│   ├── model/             # 模型厂商/密钥类型
│   ├── server/            # chi 路由、HTTP handlers
│   ├── session/           # 会话 CRUD 与续聊
│   └── skills/            # 技能类型
├── agents/                # 默认 agent.md 模板
└── docker-compose.yml
```

## Quick Start

### 1. 环境准备

```bash
cp .env.example .env
# 根据需要修改 .env 中的数据库、Redis、钉钉凭证
```

### 2. 启动数据库（Docker）

```bash
make docker-run
```

这会启动 `pgvector/pgvector:pg16` 和 Redis。

### 3. 启动后端

```bash
go run ./cmd/api
# 默认监听 :8080
```

### 4. 启动前端

```bash
cd frontend
npm install
npm run dev
# 默认监听 :3000，/api 代理到 :8080
```

### 5. 启动 IM 网关（可选）

```bash
CORE_API_URL=http://localhost:8080 \
IM_GATEWAY_AGENT_ID=<agent-uuid> \
DINGTALK_WEBHOOK_SECRET=xxx \
DINGTALK_ACCESS_TOKEN=xxx \
go run ./cmd/im-gateway
# 默认监听 :8081
```

## API Endpoints

### Agents
- `GET    /api/v1/agents`
- `POST   /api/v1/agents`
- `GET    /api/v1/agents/:id`
- `PUT    /api/v1/agents/:id`
- `DELETE /api/v1/agents/:id`
- `POST   /api/v1/agents/:id/chat` — SSE 流式对话

### Sessions
- `GET    /api/v1/sessions?user_id=...`
- `POST   /api/v1/sessions`
- `GET    /api/v1/sessions/:id`
- `DELETE /api/v1/sessions/:id`

### Admin
- `GET/POST/DELETE /api/v1/skills`
- `GET/POST/DELETE /api/v1/datasets`
- `GET/POST/DELETE /api/v1/model-keys`
- `GET/POST/DELETE /api/v1/mcp-servers`
- `GET/POST/DELETE /api/v1/cron-jobs`

### MCP Discovery
- `GET /api/v1/mcp-tools` — list tools exposed by connected MCP servers

## agent.md Format

```markdown
---
name: Researcher
description: A research agent
llm:
  provider: openai
  model: gpt-4o
  temperature: 0.7
tools:
  - web_search
  - calculator
datasets:
  - company_kb
---

You are a helpful research assistant.
```

## Eino Integration

当前环境无法下载 `github.com/cloudwego/eino`，因此默认使用 `MockExecutor` 模拟完整的流式执行事件（thinking → tool_call → tool_result → final）。

真实的 Eino Graph 编排代码已保留在 `internal/agent/graph_eino.go`（带 `//go:build eino` 构建标签）。待网络恢复后：

```bash
go get github.com/cloudwego/eino@latest
go get github.com/cloudwego/eino-ext/components/model/openai@latest
go get github.com/cloudwego/eino-ext/components/model/ark@latest
go get github.com/cloudwego/eino-ext/components/model/claude@latest
go build -tags eino ./...
```

然后在 `internal/server/server.go` 中将 `agent.NewMockExecutor()` 替换为 Eino 执行器即可。

## Makefile

```bash
make all      # build + test
make build    # 构建后端
make run      # 运行后端
make docker-run   # 启动数据库
make docker-down  # 停止数据库
make watch    # air 热重载
make test     # 运行测试
make clean    # 清理二进制
```

## Roadmap Status

- [x] 基础架构：Next.js + assistant-ui Base、数据库迁移、路由
- [x] Agent 声明式配置（agent.md）解析与 CRUD
- [x] 会话管理：创建/列表/删除/续聊
- [x] SSE 流式对话 API（当前 Mock 引擎）
- [x] 工具调用详情 UI（折叠/展开）
- [x] Admin APIs：skills/datasets/model-keys/mcp-servers/cron-jobs
- [x] 钉钉机器人 Webhook + HMAC 验签 + 异步回复
- [x] 微信/飞书适配器桩
- [ ] Eino 真实 LLM 编排（待依赖可下载）
- [ ] RAG 检索流水线
- [x] Cron 调度器执行 Agent
- [x] MCP Client/Runtime 完整实现（stdio/SSE、健康检查、工具发现、Eino 适配器）

## License

MIT
