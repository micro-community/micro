# go-micro v6 迁移状态清单（2026-12-22）

> 专题文档：
> - 架构决策与边界：`go-micro-v6-architecture-decisions.md`
> - 核心工程技术纪实：`go-micro-v6-engineering-journal.md`
> - AI 能力与协议实践：`go-micro-v6-ai-capabilities.md`

## 已完成

### 公开 API facade

- 核心：client、server、registry、codec、transport、broker、selector、metadata、logger、errors。
- AI 与状态：agent、agent/proto、model、store、gateway/api、gateway/mcp、gateway/a2a、web。
- Model providers：anthropic、atlascloud、gemini、groq、litellm、minimax、mistral、ollama、openai、openrouter、together。
- 支撑：auth、cache、config、events、debug/log、debug/trace。
- 生成器：`scripts/gen_v6_public_api.go`；上游同步：`scripts/sync_gmicro_v6.py`（含 errors/protorpc 兼容补丁与 `--check`）。
- 公共 `api/api.go` 提供 `api.WithEndpoint`（返回公开 `server.HandlerOption`）。

### 端到端验证

- 公开 core RPC、metadata、默认 DefaultClient/DefaultRegistry（`client/public_api_test.go`）。
- 生成的 unary + streaming client/server（Greeter）。
- Agent mock provider + 自定义工具；checkpoint 跨实例恢复、审批暂停/恢复、StreamAsk 工具事件、会话历史与搜索。
- MCP tools/list + tools/call；streamable HTTP 会话、WebSocket、stdio 子进程端到端、Auth/Scope/Audit、限流与熔断。
- A2A Agent Card + message/send → Agent.Chat RPC；增量 message/stream、tasks/get/resubscribe、推送通知与 SSRF 策略。
- Web HTTP 服务 + SSE；静态目录与自签名 TLS。
- gateway/api 公开路由端到端。

### 调用方与 proto

- `util/cache`、`util/namespace`、`util/ctx`、`util/helper`：公开 client/metadata。
- `protoc-gen-micro`：生成公开 client/server/api；client-streaming 使用 `CloseSend`。
- `proto/` 15 个服务包已全部重新生成公开 API：alert、api、auth、broker、build、client、config、debug、events、network、registry、router、runtime、store、transport。
- 成对迁移（公开 proto + compat server/client + 调用方）：
  - config、auth、api、client、registry、router、broker、events、store、runtime。
- debug、network：仅重新生成公开 proto（handler 通用注册，无调用方改动）。
- build、transport：公开生成 + build client 迁移；仓库内无对应 server 注册点。
- `cmd/protoc-gen-micro/examples/greeter` 已重新生成并有公开 client/server + streaming 测试。
- protorpc canonical 模型/实现在公开 `codec/protorpc`；旧 `util/codec/protorpc` 为兼容 wrapper。
- 上游 client/server/AI 路径通过 `--use-public-codec` 接到公开 codec。
- 旧 `service/client/mucp/stream.go` 增加 `CloseSend` half-close（发 EOS、不关闭接收侧）。

### compat/v3 兼容层

- `WrapServer` / `WrapClient` / `WrapRegistry`（unary 通用；streaming 显式适配）。
- 显式流式适配：Registry.Watch、Router.Watch、Broker.Publish/Subscribe、Events.Stream (Publish/Consume)、Store.List / BlobStore.Read/Write。
- Runtime：Logs、Build.Read、Source.Upload、proto/build Build（`RegisterBuildServiceHandler`）。
- Agent：Chat + StreamChat（`RegisterAgentHandler`）。
- 所有适配均有对应测试。

### CLI 薄封装

- `micro mcp`：公开 MCP gateway，支持地址、Bearer token、Origin 白名单和工具白名单。
- `micro a2a`：公开 A2A gateway，支持地址和公开 Base URL。
- `micro api`：自有最小 `POST /rpc` JSON→RPC gateway，支持 Bearer token 与请求超时。
- `micro agent list`：发现 registry 中的 agent（含 legacy node metadata）。
- `micro agent ask`：公开 `Agent.Chat` 调用，支持指定节点、超时和 raw/json 输出。
- `micro agent stream`：公开 `Agent.StreamChat` 调用，按到达顺序输出流式回复。
- 网关与 agent 命令均通过 `compat/v3` 接入现有 legacy registry/client；已有真实 legacy 服务发现与 MCP/A2A/API/Agent.Chat RPC 集成测试。
- 已修复 raw Frame 转换、legacy endpoint 命名和 CallOptions 零值覆盖默认超时三个 AI gateway 兼容问题。

## 当前状态

- 标准全量测试：`go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全部通过（**86 个测试包**）。
- 模块路径仍为 `github.com/micro-community/micro/v3`，最终 `/v6` 主版本迁移未开始。
- 根目录旧 `service` 包仍在，公开 upstream `service` facade 未建立。
- 根 `micro` 便捷入口未建立（仓库根 `main.go` 为 package main，需单独包结构调整）。
- Batch 2 已完成；Batch 3 正在收尾：公开 AI API、行为验证与 MCP/A2A/Agent CLI 已落地。
- 遗留旧 import 主要是旧实现内部与未迁移 CLI/测试辅助代码，按计划留给 compat/v3 与 Batch 4 清理。

## 剩余旧 import 规模（非测试+测试文件，排除 spike/internal/upstream/mu）

| 旧路径 | 文件数 |
|---|---:|
| `service/client` | 78 |
| `service/server` | 65 |
| `service/registry` | 70 |
| `service/context/metadata` | 22 |
| `util/codec` | 48 |
| `service/network/transport` | 39 |
| `service/broker` | 26 |
| `service/api` | 15 |
| `service/logger` | 103 |
| `service/errors` | 54 |

- 仍有旧生成代码的位置：`cmd/usage/proto`、`service/network/mucp/proto`、`service/server/grpc/proto/test`、`test/dep-test/...`（非正式服务）。
- 上述旧包在 Batch 4 处理：公开 API 完全采用 v6 后，兼容能力收敛到独立入口包 `compat/v3`，核心路径删除 `toV6Xxx`/旧适配。

## 下一步顺序

1. **Batch 3 收尾**：完整 micro server 多进程场景；真实 provider 已提供环境变量门控测试，但外部模型调用需单独授权和凭据，目前未实测。
2. **Batch 4 兼容收敛与清理**：模块路径 `/v3` → `/v6`、全量 proto 重生成、核心删除 `toV6Xxx`/旧适配、`compat/v3` 单一入口包（import 即补全兼容能力、幂等、不覆盖显式配置）、旧平台服务冻结/清理。

## 验收命令

```sh
go build ./...
go vet ./...
go test -count=1 ./...
python3 scripts/sync_gmicro_v6.py --help
```

所有本地提交前需先 review 文件清单与 diff。
