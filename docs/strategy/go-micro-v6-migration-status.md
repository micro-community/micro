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

## 当前阶段

| 批次 | 内容 | 状态 |
|---|---|---|
| **Batch 1** | 去快照：直接依赖 `go-micro.dev/v6 v6.18.0`，删除 `internal/upstream/gmicro` | ✅ 已完成（`672bcd12`） |
| **Batch 2** | 切换默认实现：可选开关，默认 client/server/codec 切换到上游实现 | ✅ 已完成 |
| **Batch 3** | AI 能力适配：MCP/A2A/API/Agent/Web 使用上游实现，解耦 legacy 依赖 | ✅ 已完成 |
| **Batch 4** | 旧平台服务冻结/清理，兼容层（compat/v3、compat/v5）固化 | ✅ 已完成 |

- 根模块路径为 `github.com/micro-community/micro/v6`；根模块预检 `/v3` 残留为 0。
- 根目录旧 `service` 包仍在，公开 upstream `service` facade 未建立。
- 根 `micro` 便捷入口未建立（仓库根 `main.go` 为 package main，需单独包结构调整）。
- 遗留旧 import 为 legacy 实现与测试辅助代码，按计划由 compat/v3 与后续批次处理。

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

## Batch 3 验收结论

| 项目 | 结果 |
|---|---|
| `go build ./...` / `go vet ./...` | 通过 |
| `go test -count=1 ./...` | 87 个测试包通过 |
| 上游固定快照 `--check` | 通过：272 文件、76 包 |
| MCP/A2A/API/Agent legacy 集成 | 通过真实后端 RPC 测试 |
| MCP stdio / Agent.StreamChat | 子进程与 legacy 流式测试通过 |
| 真实 provider | 门控测试已提供；默认 skip，未发起外部请求 |
| 完整 micro server 多进程部署 | 已验证基线 server + 8443；旧 8081 proxy/全局 flags 转发问题仍存在 |
| `govulncheck ./...` | 本机 Go 1.27.4 标准库 6 条，均在 Go 1.27.5 修复；无代码实际调用的模块漏洞 |

Batch 3 可以进入完成状态，但“真实模型网络调用”和“完整 micro server 多进程部署”不能写成已验证。

## 下一步顺序

1. **Batch 2**：切换默认实现 — 可选开关控制默认 client/server/codec 使用上游实现，`compat/v3` 保持旧路径可用。见 `go-micro-v6-batch4-plan.md`（历史参考）与 `micro-community-distribution-contract.md`（当前契约）。
2. **Batch 3**：AI 能力适配 — MCP/A2A/API/Agent/Web 解耦 legacy 依赖。
3. **Batch 4**：旧平台服务冻结/清理。

各批次分批提交，不同方向和性质的改动不混在一起。

> ---
> 
> **以下为旧批次系统的历史记录**（Batch 2/3/4 被原方案视为已完成，新方案重新拆分为不同阶段）。旧批次记录不再更新，保留作技术参考。

## 验收命令

```sh
go build ./...
go vet ./...
go test -count=1 ./...
python3 scripts/sync_gmicro_v6.py --help
```

所有本地提交前需先 review 文件清单与 diff。

## Batch 4.3/4.4 验证补充

- 根模块 `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 通过。
- `scripts/check_v6_module_migration.py --enforce-v6` 通过，根模块 `/v3` 残留 0。
- 上游 `/v6` 同步 `--check` 通过：272 文件、76 包。
- 二进制 `go version -m` 的 module path 为 `/v6`，CLI help 正常。
- `internal/adapters/gmicro` 已删除，Go 代码中无 toV6Xxx/fromV6Xxx；删除迁移期适配测试包后全量为 86 包。
- dep-test 为独立 legacy 夹具；旧插件和 dep-test 的独立构建仍待补验。
- 预览版本已在本地设置为 `v6.0.0-alpha.1`；尚未推送、打 tag 或发布。

## Batch 4 最终离线验收

| 检查 | 结果 |
|---|---|
| 根构建 / vet / 全量测试 | 通过，86 个测试包 |
| 根 `/v3` 预检 | 0 残留；compat 注释与历史/嵌套模块按边界排除 |
| 上游同步 check | 272 文件、76 包一致 |
| proto 全量重生成 | 通过；15 个 pb.go 更新，micro/grpc 绑定无额外差异 |
| 公开 facade 重生成 | 无 diff，幂等 |
| `go mod tidy -diff` | 0 diff |
| `go mod verify` | all modules verified |
| `govulncheck ./...` | Go 1.27.4 标准库 6 条，Go 1.27.5 修复；无实际调用的模块漏洞 |

Batch 4 工程迁移完成不代表已经发布：旧插件仍有各自编译问题；真实 provider 未执行。dep-test 已修复并编译通过，多进程基线场景已验证；`cmd/version.go` 版本号未改；没有远端推送、tag 或发布。

已确认按 v6.0.0-alpha.1 准备预览；升级与发布说明见 `docs/upgrade-guide/v3-to-v6.md`，稳定 v6.0.0 仍需发布边界和部署验收评审。

## 发布前补验更新

- dep-test：修复 go_package、proto 重生成、Go 1.26、Micro v3.10.13 和 import alias 后，`go test ./...` 全部编译通过。
- 旧插件：redis/blocklist 通过；cockroach 无 Go package；其余插件的既有编译/API/依赖问题已分类记录，未宣称通过。
- 多进程：MCP、API、A2A、Agent CLI 均完成真实 RPC；使用 8443 network proxy。
- gateway client：Call/Stream 显式启用 ServiceToken，解决下游 401；入口 Bearer 不等于下游身份透传。
- 旧平台全局 flags 转发和默认 8081 proxy 问题未修复，实验性参数顺序改动已撤回。

## 远端 CI 工具链修复

首次 `master` 推送后，Downstream、Dependency Graph 和 Pages 成功；Push cells 因 Go 1.18 Bullseye 镜像 apt upgrade 包 404 失败，Kubernetes profile 因 Go 1.15 无法解析 go 1.26.0 失败。已将 cells Dockerfile 简化为使用镜像自带 git，并将 test/Dockerfile 对齐 Go 1.27/Alpine 3.22。本机无 Docker，镜像修复需由后续 GitHub Actions 实测。

## 远端 CI 第二轮修复

cells:go 和主 Docker 镜像已成功构建推送。cells:micro 因生产 micro 基镜像改为非 root 且无 Go 工具而失败，已改为独立 golang:1.27-alpine 构建环境。cells:v3 loader 本地 tidy 在 600 秒下载窗口超时，未留下部分模块文件；Dockerfile 改为构建时先 tidy 再 go build，需由 CI 实测。本机没有 Docker，以上镜像结果以 Actions 日志为准。

## 远端 CI 第三轮修复

cells:micro 在 Go 官方镜像中已有 /go，不能直接 mkdir go，已改为 clone 到 /tmp/micro。cells:v3 loader 是独立 remote v3 模块，其源码却引入了已发布 v3 中不存在的 client 与 compat/v3 包；已恢复为与 v3.10.4 匹配的 service/client 和 WithAuthToken 调用。两项均需下一轮 Actions 验证。

## 原始上游 v5 兼容切片

- 新增独立嵌套模块 `compat/v5`，与当前 fork 的 `compat/v3` 分开。
- 当前支持原始 `micro/micro/v5@v5.0.0` Registry、unary client/server/raw Frame 与 Registry.Watch server streaming；Router/Broker/Events/Store/Runtime/Build/Agent 的计划内 streaming 和 Network 映射已补齐，逐项证据见 `compat/v5/README.md`。
- 原始上游 v4 不处理；client、Proxy/Network、Transport/DialTimeout 与默认值差异仍待单独评审。

## Batch 1 验收结论（去快照迁移）

- 直接依赖 `go-micro.dev/v6 v6.18.0`，无 replace；`internal/upstream/gmicro` 已移除（272 文件），旧同步脚本 `scripts/sync_gmicro_v6.py` 已删除。
- 36 个公开 facade `api_alias.go` 指向 `go-micro.dev/v6` 公开类型；生成器 `scripts/gen_v6_public_api.go` 通过 `go list -m` 从模块缓存读取上游源码。
- errors：上游 `Error`/`MultiError` 与描述符唯一化，`proto/errors` 为薄别名。
- protorpc：上游 `Request`/`Response` 别名，描述符从 `protoregistry.GlobalFiles` 解析。
- codec：`codec/bytes` 直接别名上游 `Codec`/`Frame`/`NewCodec`；`compat/v3` 显式转换 public↔legacy Frame。
- `scripts/check_v6_module_migration.py --enforce-v6` 检查快照不存在、go.mod 精确版本和无 replace。
- 全量验证：`go build/vet ./...` 通过；86 个测试包通过；`go mod verify` / `go mod tidy -diff` 通过；facade 公开符号 0 缺失；6 个核心类型与上游 reflect 身份一致。
- 提交 `672bcd12`，已推送 `origin/master`。

## Batch 2 验收结论（切换默认实现）

- 新增 `compat/v3/legacy_adapter.go`：`UpstreamClient(publicclient.Client) legacyclient.Client` 适配器，实现上游→legacy client 双向转换，含 Frame/Message/Request/Stream/Codec 显式转换路径。
- 新增 `compat/v3/switch.go`：`UseUpstreamDefaults()` 一次性替换 `service/client.DefaultClient` 和 `service/server.DefaultServer` 为上游实现；`UpstreamServer()` 适配器含 Handler/Subscriber/Endpoint 结构转换。
- 新增 `compat/v3/upstream_adapter_test.go`：8 个测试覆盖 client Frame round-trip、Message 适配、CallOptions 转换、UseUpstreamDefaults 不 panic、server 适配。
- 全量 build/vet 通过，86 个测试包通过。

## Batch 3 验收结论（AI 能力适配）

- 新增 `compat/v3/ai.go`：`GatewayClient()` 和 `GatewayRegistry()` 自适应 helpers。检测到 `UpstreamBacked` 接口时直接使用上游默认值避免双重包装，否则回退到 `WrapClient`/`WrapRegistry`。
- `compat/v3/legacy_adapter.go`：导出 `LegacyClientAdapter` 并实现 `UpstreamBacked` 接口，供 gateway helpers 自动检测。
- `client/cli/ai/cli.go`：`gatewayClient()` 改用 `compatv3.GatewayClient()` 自适应路径，MCP/A2A registry 改用 `GatewayRegistry()`；保留 `jsonGatewayClient` 供测试。
- 新增 `compat/v3/ai_test.go`：验证 `GatewayClient` 在 upstream-backed 和兼容模式下的正确行为。

## Batch 4 验收结论（旧平台冻结/清理）

- `plugin/LEGACY.md`：9 个旧插件模块状态清单与冻结声明，说明迁移路径。
- `docs/upgrade-guide/v3-to-v6.md`：更新 module path、上游依赖、`UseUpstreamDefaults()`、`GatewayClient`/`GatewayRegistry`、`compat/v5` 说明和验证边界。
- `toV6Xxx`/`fromV6Xxx` 遗留命名：0 残留。
- 版本号保持 `v6.0.0-alpha.1`；tag 和 release 待单独授权。
- protorpc：上游 envelope 唯一化，legacy 使用旧 proto API。
- codec：公开 `codec/bytes` 别名上游，compat 显式处理同名 Frame，JSON/raw/streaming 测试通过。
- `scripts/check_v6_module_migration.py --enforce-v6` 现在检查快照、replace 和精确版本。
- 本迁移工作树未提交、未推送、未发布。

## 去快照最终验收结果

| 检查 | 结果 |
|---|---|
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| `go test -count=1 ./...` | 86 个测试包通过 |
| `go test -count=1 ./agent ./client ./codec/... ./gateway/... ./model/...` | 通过 |
| `go test -count=1 ./compat/v3 ./client/cli/ai ./service/server/grpc` | 通过 |
| `go test -count=1 ./proto/errors ./proto/client` | 通过 |
| `go mod verify` | `all modules verified` |
| `go mod tidy -diff` | 0 diff |
| 快照 Go 引用 | 0 |
| 快照目录 / 上游 replace | 不存在 |
| facade 公开符号 | 无缺失；仅新增上游 `File_errors_proto` |

上游固定版本没有变化，MVS 同时提升了若干传递依赖（包括 bbolt、urfave/cli、gorilla/websocket、grpc/examples、zap、runewidth、uniseg 等），这是根模块依赖解析结果，不是上游升级。未执行真实 Provider、支付、生产部署或外部账户验收；旧嵌套插件结果不因根测试通过而扩展。
