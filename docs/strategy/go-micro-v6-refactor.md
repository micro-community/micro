# 参考 go-micro v6 重构：边界方案与小切片验证

## 1. 结论摘要

- 方向：以 `go-micro.dev/v6` 为参考做选择性重构，不直接依赖该模块，也不整体 fork。最终目标已确认：公开 API 全量采用上游 v6 类型与包结构；迁移期的自有契约与适配层最终移除。
- 切片（`spike/v6-slice/`）已经验证：从 v6.18.0 搬运最小 RPC 闭环 + `gateway/api` + `gateway/mcp` + `gateway/a2a` + `web`（76 个包、271 个非测试 Go 文件、约 4.8 万行，含 `config`/`auth`/`store`/`events`/`model` 等内部依赖）到独立嵌套模块，仅机械改写 import 路径，即可跑通真实 HTTP RPC、HTTP→RPC 网关和 MCP 工具发现/调用。前两个切片 0 新增外部模块；`gateway/mcp` 引入 `dario.cat/mergo` 与 `go.opentelemetry.io/otel`（含 trace/metric/log/auto-sdk 及 logr/stdr 间接依赖）；`gateway/a2a` 与 `web` 无新增外部依赖。根模块 `go.mod` 未改动。
- 建议进入下一阶段前先冻结边界：只搬运明确列入清单的包；不引入 v6 的 agent/app/gateway/web/MCP 及 CLI 生态。

## 2. 上游来源与许可证

- 上游仓库：<https://github.com/micro/go-micro>，模块 `go-micro.dev/v6`。
- 固定版本：`v6.18.0`（2026-11-23 发布）；模块 zip SHA-256：`c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45`。
- 许可证：Apache License 2.0；上游无 `NOTICE` 文件。本仓库根 `LICENSE` 含 `Required Notice: Copyright Micro Community Team.`。
- 合规要求（开源要求按 Apache-2.0 执行）：
  1. 保留并附带上游 LICENSE 副本（`spike/v6-slice/upstream/LICENSE`）。
  2. 保留上游版权/许可声明，并在 `PROVENANCE.md` 中记录来源仓库、版本、制品哈希、搬运包清单。
  3. 对修改文件作显著标记：当前仅改写 import 路径并排除测试文件，已在 `PROVENANCE.md` 中声明；后续任何本地改动必须持续登记。
  4. 若上游未来新增 `NOTICE`，同步搬运时必须一并保留；分发时继续保留本仓库既有 Required Notice。

## 3. 目标架构与边界

### 3.1 我们拥有的部分（稳定契约层）

- 对外 API 与包结构、`client`/`server`/`registry`/`store`/`events`/`broker`/`config`/`auth` 的接口契约由本仓库定义。
- 具体传输/编解码/注册发现实现可替换；上游搬运代码只作为实现细节，不直接暴露给业务方。
- 自定义与创新优先放在契约层与本仓库自研组件中；上游代码默认少改、可追踪。

### 3.2 AI 现代化能力纳入目标架构（分阶段引入）

`agent`、`gateway`（含 MCP/A2A/API）、`web`、CLI/TUI 是明确要纳入规划的能力层，作为**第二阶段能力层**分阶段引入；核心 RPC 切片不整体搬运它们，原因是体量大、依赖重、变动快。基于 `v6.18.0` 源码的实测规模：

| 能力 | 自身非测试 Go 规模 | 独立依赖闭包规模 | 新增外部模块（相对根 go.mod） | 备注 |
|---|---:|---:|---:|---|
| `gateway/api` | 1 个入口包 | 6 包 / 23 文件 / 约 4.0k 行 | 无 | 最轻，适合作为首个 AI/现代表达切片 |
| `gateway/a2a` | 4 文件 | 30 包 / 106 文件 / 约 16.2k 行 | 无 | A2A 协议与客户端能力 |
| `gateway/mcp` | 20 文件 / 约 5.7k 行 | 56 包 / 202 文件 / 约 29.7k 行 | `dario.cat/mergo`、`go.opentelemetry.io/otel`（grpc/websocket 根模块已有） | 服务工具化/MCP 暴露的主入口，依赖 config/auth/store/service 等 |
| `web` | 4 文件 / 约 1.7k 行 | 73 包 / 255 文件 / 约 44.2k 行（含 root micro、agent、12 个 model provider） | 无（相对当前切片新增 18 包 / 64 文件 / 约 16.2k 行） | 强耦合 root `micro.Service`：`web/options.go`、`web/service.go`  import `go-micro.dev/v6`，会拉入整个 agent 与 model provider；自研 web 层需解除该耦合 |
| `agent` | 39 文件 / 约 10.2k 行 | 70 包 / 243 文件 / 约 42.3k 行 | 14 个外部模块根，含 OTel、模型 provider 及配置/认证/缓存/事件/CLI 依赖 | 含 anthropic/gemini/groq/atlascloud 等 provider，变动最快 |
| `cmd/micro`（CLI/TUI） | 66 文件 / 约 19.4k 行 | 119 包 / 383 文件 / 约 71.0k 行 | 34 个外部模块根（charmbracelet、nats、rabbitmq、redis、etcd、consul、sqlite/CGO 等） | 整体搬运会破坏轻量核心边界，不建议整体复制 |

补充：`v6.18.0` 模块中没有顶层 `app` 包；上游 README 说明 `app`/`--type app` 属于后续源码开发能力，若需要应跟踪后续版本（如 v6.19+）再评估。

AI 能力层的边界原则：

- 优先以协议/接口方式接入：MCP、A2A、HTTP gateway、Web/SSE、Agent runtime、模型 provider、CLI/TUI 均作为可插拔能力层，核心 RPC 不反向依赖它们。
- 模型 provider 走适配器/插件，不把全部 provider 实现硬拷贝进核心。
- 有外部协议标准的模块（MCP/A2A/HTTP gateway）可搬运最小协议实现 + 自有适配层；`agent`、`web`、CLI/TUI 优先在自有契约上重构或按切片引入，禁止直接拷贝 `cmd/micro` 全量。
- 迁移顺序按“价值/依赖/耦合度”排序：先 `gateway/api` 或 `gateway/mcp`，再 `gateway/a2a`/`web`，最后 `agent` 与 CLI/TUI；每个都单独做切片与依赖核算。

### 3.3 当前不搬运（需单独评估）

- 上游 `cmd`、`client/grpc`、`server/grpc` 当前切片未搬运：`client/grpc` 会引入 `cmd` 包，依赖面会显著扩大；如果后续要支持 gRPC 传输，需单独评估依赖与裁剪方案。

### 3.4 搬运边界约定

- 上游代码放在隔离目录（切片阶段：`spike/v6-slice/upstream/`；正式阶段建议统一在独立子树并由适配层接入），避免与自研代码混写。
- 默认只允许“import 路径改写 + 最少适配”；每次功能性修改都记录到来源清单，降低后续同步成本。

## 4. 切片内容与依赖影响

- 切片：76 个包（在原先 33 个包基础上新增 gateway/mcp、gateway/a2a、gateway/schema、auth、cache、cmd、config 系、debug/profile 系、events、internal/util/http、model 及 12 个 provider、service/profile、store、wrapper/x402、root micro、agent 系、web）。
- 规模：271 个非测试 Go 文件、约 4.8 万行（v6 全仓为 769 个 Go 文件、约 13.4 万行）。
- 外部依赖：核心 RPC + gateway/api 切片时与根模块共用依赖（新增模块数为 0）；加入 gateway/mcp 后新增 `dario.cat/mergo`、`go.opentelemetry.io/otel`（含 trace/metric/log/auto-sdk 及 logr/stdr 间接依赖），根模块 `go.mod` 保持不变。
- 风险提示：v6 全量 `go.mod` 有约 123 个直接依赖（含 sqlite3/CGO、etcd、nats、consul、rabbitmq 等）；扩大搬运范围时必须逐包核算依赖增量，禁止整体引入。

## 5. 验证记录

命令与结果：

```sh
cd spike/v6-slice
GOPROXY=off go test -v ./
```

结果：`TestVerticalSlice` 通过。验证链路：

1. 使用搬运后的 `server` 包启动服务（memory registry、memory broker、HTTP transport），注册 `Greeter.Hello` handler；
2. 使用搬运后的 `client` 包（JSON codec、memory registry、selector）发起真实 unary RPC；
3. 返回 `hello v6`，且注册中心中存在服务及 `Greeter.Hello` endpoint。

`gateway/api` 切片验证（2026-12-18）：

```sh
cd spike/v6-slice
GOPROXY=off go test -count=1 -v .
```

结果：`TestGatewayAPISlice` 通过。验证链路：启动搬运后的 v6 RPC 服务 → 用搬运后的 `gateway/api.New` 启动 HTTP 网关（`:0` 自动分配端口）→ 通过我们编写的 `HandlerRegistrar` 适配器把 `GET /greet?name=gateway` 转成对 `Greeter.Hello` 的 RPC 调用 → 返回 `hello gateway`。`gateway/api` 仅增加 1 个包/1 个文件（已有闭包已包含其 registry/logger 等依赖），无新增外部模块。

重要说明：上游 `gateway/api` 只提供 HTTP 网关的生命周期骨架（监听、mux、注册器注入），真正的 HTTP→RPC 代理 handler、鉴权与模板实现在上游 `cmd/micro/api` 和 `cmd/micro/gateway` 中，并依赖 `store`/`auth`/CLI 模板，本次未搬运；切片证明的是“上游骨架 + 自有适配器”的接入模式可行。

`gateway/mcp` 切片验证（2026-12-18）：

```sh
cd spike/v6-slice
GOPROXY=off go test -count=1 -v -run TestMCPSlice .
```

结果：`TestMCPSlice` 通过。验证链路：
1. 启动搬运后的 v6 RPC 服务（Greeter.Hello）；
2. 用搬运后的 `gateway/mcp.NewRegistryResolver` + `NewHandler` 启动 JSON-RPC MCP handler；
3. `tools/list` 发现工具 `greeter_Greeter_Hello`（来自 `model.Tools` 的服务发现命名：`service.endpoint` 把 `.` 替换为 `_`）；
4. `tools/call` 调用该工具经 RPC 返回 `{"message":"hello mcp"}`；
5. 另用 `NewServer(Options{Registry, Client})` 验证独立 Server 的目录发现路径包含该工具。

规模与依赖：新增 24 个内部包、83 个非测试 Go 文件（总计 57 包 / 203 文件 / 约 3.0 万行）；外部依赖新增 `dario.cat/mergo` 与 `go.opentelemetry.io/otel` 系列模块（当前解析版本见 `spike/v6-slice/go.mod`），根模块 `go.mod` 不变。

`gateway/a2a` 切片验证（2026-12-18）：

```sh
cd spike/v6-slice
GOPROXY=off go test -count=1 -v -run TestA2ASlice .
```

结果：`TestA2ASlice` 通过。验证链路：用 `gateway/a2a.NewAgentHandler` 暴露一个嵌入式 echo agent（含 canonical `/.well-known/agent-card.json` 发现）；用 `gateway/a2a.NewClient` 获取 Agent Card 并通过 JSON-RPC `message/send` 发送消息，返回 artifact `echo: hello a2a`。新增 1 个包 / 4 个文件（共 58 包 / 207 文件 / 约 3.2 万行），无新增外部依赖。

`web` 切片验证（2026-12-18）：

```sh
cd spike/v6-slice
GOPROXY=off go test -count=1 -v -run 'TestWeb' .
```

结果：`TestWebSlice` 与 `TestWebSSESlice` 通过。验证链路：
1. `web.NewService`（内存注册中心、`:0` 自动端口）注册 `/hello` handler，`Start()` 后从注册中心取得节点地址，HTTP GET 返回 `hello web`，随后 `Stop()` 清理；
2. `web.NewSSEBroadcaster` 启动后客户端收到 `Content-Type: text/event-stream` 与 `event: connected`，通过 `BroadcastEvent` 收到 `event=greeting` 的数据事件。

重要发现（已修正上方规模表）：上游 `web` 自身仅 4 个文件，但 `web/options.go`、`web/service.go` 直接 import 根包 `go-micro.dev/v6`（默认 `micro.NewService`），完整闭包为 73 包 / 255 文件 / 约 44.2k 行，会连带拉入 root `micro`、`agent`、`agent/proto`、`agent/run` 与 12 个模型 provider 包。本次按真实闭包搬运（新增 18 包 / 64 文件 / 约 16.2k 行），未做功能改动，无新增外部依赖。后续自研/裁剪 `web` 层时应把对 `micro.Service` 的依赖解耦为自有接口。

`agent` 功能验证与 `gateway/a2a` Gateway 注册发现验证（2026-12-18）：

```sh
cd spike/v6-slice
GOPROXY=off go test -count=1 -v -run 'TestAgentSlice|TestA2AGatewayRegistrySlice' .
```

结果均通过：
1. `TestAgentSlice`：通过 `model.Register("slice-mock", ...)` 注册 mock 模型 provider，构造 `agent.New(...)`（自定义工具 `greet_tool`），`ag.Ask(...)` 触发 mock 模型调用 `model.Options.ToolHandler` 执行自定义工具，返回 `final answer: hello world`，并确认 `greet_tool` 已提供给模型；
2. `TestA2AGatewayRegistrySlice`：注册带 `metadata.type=agent` 的 `Agent.Chat` RPC 服务，`gateway/a2a.Gateway` 从内存注册中心生成 Agent Card（`/agents/echo/.well-known/agent-card.json`，名称 `echo`、URL `http://gw/agents/echo`），POST `message/send` 经 RPC 桥接返回 completed task 与 artifact `pong: ping`。

尚未验证：真实模型 provider 调用（需要 API Key，本切片只用 mock provider；各 provider 协议请求路径未实测）；`web` 的静态目录服务、TLS、Run 信号生命周期与 profile 启动/停止路径、`web.NewService.Init` 的完整 CLI 选项行为；`gateway/a2a` 的 `message/stream` SSE、push notification、`tasks/resubscribe`、AP2 支付签名、多 agent/技能路由高级路径；`gateway/mcp` 的 SSE/Streamable HTTP/WebSocket/stdio 传输（除 JSON-RPC handler 外未起真实网络服务）、鉴权/Scope/JWT、限流/熔断、x402 支付、gRPC reflection 工具、上游 `cmd`/模板接线；gRPC transport、流式 RPC、protobuf 代码生成链路、TLS、mdns 发现、高并发/长稳、完整上游 API 网关 handler/鉴权/模板、与根模块现有 `service/client` 等接口的并存或迁移方式。

## 6. 同步与演进策略

- 固定基线：任何搬运以指定上游 tag + 制品哈希为准（当前 `v6.18.0` + 上述 SHA-256），先记录再搬运。已落地自动化同步脚本 `scripts/sync_gmicro_v6.py`（支持生成与 `--check` 一致性校验）；正式阶段方案见 `docs/strategy/go-micro-v6-formal-refactor-plan.md`。
- 来源清单：持续维护 `PROVENANCE.md`（包清单、文件数、修改说明、版本与哈希）。
- 同步节奏：定期（建议按上游 release 或季度）对比上游改动，按需 cherry-pick；每次同步跑切片测试和 `go vet`/`govulncheck`。
- 禁止无记录改动：上游子树内的功能性改动必须登记原因与补丁点，便于下次合并。
- 退出条件：若维护成本持续高于收益（同步冲突多、依赖膨胀、无业务增量），重新评估改回锁定版本直接依赖或缩减到更小自研实现。

## 7. 下一步

1. 评审本边界方案与切片结果，确认正式重构的目录边界和首批迁移目标：核心 RPC（codec/client/server 契约适配）+ AI 能力层按上表顺序逐个做切片（建议优先 `gateway/api` 或 `gateway/mcp`）。
2. 为正式搬运建立自动化脚本：按清单复制、改 import、生成来源清单、跑编译与测试。
3. 在正式阶段先做影子验证（新旧实现并行 + 对比测试），再逐步替换根模块实现。
4. 针对 AI 能力层单独做依赖与安全评审（模型 provider、otel、CLI 重依赖按需引入）。
