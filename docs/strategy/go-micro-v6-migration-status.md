# go-micro v6 迁移状态清单（2026-12-21）

## 已完成

### 公开 API facade

- 核心：client、server、registry、codec、transport、broker、selector、metadata、logger、errors。
- AI 与状态：agent、agent/proto、model、store、gateway/api、gateway/mcp、gateway/a2a、web。
- 支撑：auth、cache、config、events、debug/log、debug/trace。
- 生成器：`scripts/gen_v6_public_api.go`；上游同步：`scripts/sync_gmicro_v6.py`（含 errors/protorpc 兼容补丁与 `--check`）。

### 端到端验证

- 公开 core RPC、metadata、默认 DefaultClient/DefaultRegistry。
- 生成的 unary + streaming client/server（Greeter）。
- Agent mock provider + 自定义工具。
- MCP tools/list + tools/call。
- A2A Agent Card + message/send → Agent.Chat RPC。
- Web HTTP 服务 + SSE。

### 调用方与 proto

- `util/cache`：公开 client/metadata；最小 Request 接口同时兼容旧 v3 与新 v6。
- `util/namespace`、`util/ctx`、`util/helper`：公开 metadata。
- `protoc-gen-micro`：生成公开 client/server/api。
- `proto/alert`、`util/report`：公开 client。
- `cmd/protoc-gen-micro/examples/greeter`：公开 client/server + streaming 测试。
- errors/protorpc 已消除重复 proto 注册；公开 client 可与旧实现共存。
- protorpc canonical proto/实现已迁到公开 `codec/protorpc`，旧 `util/codec/protorpc` 为兼容 wrapper。

## 当前状态

- 标准全量测试最近一次为 **81 个包全部通过**；构建与 vet 通过。
- 模块路径仍为 `/v3`，最终 `/v6` 主版本迁移未开始。
- 根目录旧 `service` 包仍在，公开 upstream `service` facade 未建立。
- 根 `micro` 便捷入口未建立：当前仓库根有 `main.go`（package main），需要单独做包结构调整，不能直接 alias 到根。
- `compat/v3` 尚未实现；最终兼容要求已写入正式方案。

## 剩余旧 import 规模（按文件数，含测试）

| 旧路径 | 文件数 |
|---|---:|
| `service/client` | 84 |
| `service/server` | 63 |
| `service/registry` | 69 |
| `service/context/metadata` | 22 |
| `util/codec` | 46 |
| `service/network/transport` | 39 |
| `service/api` | 29 |

- `proto/` 下仍有 14 个 `.pb.micro.go` 使用旧 client/server；`proto/alert` 已切公开。
- 其余 examples/dep-test 也有旧生成代码，需按服务逐个迁移，不能一次性盲改。

## 下一步顺序

1. **proto/codec 统一优先**：把 canonical proto 模型逐步迁到公开 codec 路径，再让旧 `util/codec` 进入兼容层；每次迁移跑全量测试，避免重复注册。
2. **proto 与所属服务成对迁移**：client 与 server 一起看；涉及旧平台 server 注册的 proto（auth/config/broker/events/registry/runtime/store 等）不能只重新生成 client 而不处理 server。
3. **调用方自底向上迁移**：先 metadata/codec，再 client/server，再 CLI/平台服务；过渡期使用最小接口隔离，不强改不兼容的 import。
4. **公开 service 与根 micro 入口单独设计**：处理现有 `service` 包冲突和根 `main.go` 包冲突。
5. **Batch 4**：模块路径 `/v3` → `/v6`、proto 重生成、核心删除 toV6Xxx、独立 `compat/v3`、旧平台服务清理。

## 验收命令

```sh
go build ./...
go vet ./...
go test -count=1 ./...
python3 scripts/sync_gmicro_v6.py --help
```

所有本地提交前需先 review 文件清单与 diff。
