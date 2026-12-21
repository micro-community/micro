# go-micro v6 迁移状态清单（2026-12-21）

## 已完成

### 公开 API facade

- 核心：client、server、registry、codec、transport、broker、selector、metadata、logger、errors。
- AI 与状态：agent、agent/proto、model、store、gateway/api、gateway/mcp、gateway/a2a、web。
- 支撑：auth、cache、config、events、debug/log、debug/trace。
- 生成器：`scripts/gen_v6_public_api.go`；上游同步：`scripts/sync_gmicro_v6.py`（含 errors/protorpc 兼容补丁与 `--check`）。
- 公共 `api/api.go` 提供 `api.WithEndpoint`（返回公开 `server.HandlerOption`）。

### 端到端验证

- 公开 core RPC、metadata、默认 DefaultClient/DefaultRegistry（`client/public_api_test.go`）。
- 生成的 unary + streaming client/server（Greeter）。
- Agent mock provider + 自定义工具。
- MCP tools/list + tools/call。
- A2A Agent Card + message/send → Agent.Chat RPC。
- Web HTTP 服务 + SSE。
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

- `WrapServer` / `WrapClient`（unary 通用；streaming 显式适配）。
- 显式流式适配：Registry.Watch、Router.Watch、Broker.Publish/Subscribe、Events.Stream (Publish/Consume)、Store.List / BlobStore.Read/Write。
- Runtime：Logs、Build.Read、Source.Upload、proto/build Build（`RegisterBuildServiceHandler`）。
- 所有适配均有对应测试。

## 当前状态

- 标准全量测试：`go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全部通过（**85 个测试包**）。
- 模块路径仍为 `github.com/micro-community/micro/v3`，最终 `/v6` 主版本迁移未开始。
- 根目录旧 `service` 包仍在，公开 upstream `service` facade 未建立。
- 根 `micro` 便捷入口未建立（仓库根 `main.go` 为 package main，需单独包结构调整）。
- Batch 2 处于收尾：新代码已走公开 API；遗留旧 import 主要是旧实现内部与未迁移 CLI/测试辅助代码，按计划留给 compat/v3 与 Batch 4 清理。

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

1. **Batch 2 收尾提交**：proto/build + proto/transport + build client + compat build 适配，提交前 review。
2. **Batch 3 AI 能力适配**：MCP/A2A/API/Agent/Web 的 CLI 与配置接入（薄封装）、MCP/CLI 服务化。
3. **Batch 4 兼容收敛与清理**：模块路径 `/v3` → `/v6`、全量 proto 重生成、核心删除 `toV6Xxx`/旧适配、`compat/v3` 单一入口包（import 即补全兼容能力、幂等、不覆盖显式配置）、旧平台服务冻结/清理。

## 验收命令

```sh
go build ./...
go vet ./...
go test -count=1 ./...
python3 scripts/sync_gmicro_v6.py --help
```

所有本地提交前需先 review 文件清单与 diff。
