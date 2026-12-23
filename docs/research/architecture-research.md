# micro 架构研究

## 合同与基线

- 研究日期：2026-12-22。
- 仓库：`/Users/admin/Documents/kimi-code/micro`，公开远端 `https://github.com/micro-community/micro.git`。
- 分支与固定提交：`master`，`378d8635cd22347a70ce6b84e30aa423ca34646b`。
- **架构更新（2026-12）**：本研究基于"内嵌快照"架构。自提交 `672bcd12` 起，`internal/upstream/gmicro` 快照已删除，改为直接依赖 `go-micro.dev/v6 v6.18.0`。文中以 `internal/upstream/gmicro` 路径引用的源码证据在新架构中对应 `go-micro.dev/v6` 模块的对应路径。架构契约见 `docs/strategy/micro-community-distribution-contract.md`。
- 基线状态：研究开始前工作区干净；此前的 CI 修复提交和推送不属于本研究产物。
- 范围：整个根模块及仓内嵌套模块，面向需要源码证据的接手负责人、架构师、安全负责人和技术尽调人员。
- 默认授权：只读业务代码，仅新增 `docs/research/` 研究材料；运行经过安全检查的本地构建和测试；不调用真实外部账户、Provider、支付或生产服务，不推送、不部署、不发布。
- 证据边界：固定提交用于源码判断；本研究新执行的命令标为“本地实测”。既有文档或测试只分别标为“文档声明”“测试设计”，不冒充本研究实测。

## 范围与覆盖矩阵

根模块在基线版本包含 370 个 Go package。初始覆盖矩阵按架构所有者分组，Round 2 将为每一行补专题证据或具体缺口。

| 维度 | 涉及模块/范围 | 状态 | 证据 | 边界、风险与未确认 |
|---|---|---|---|---|
| 入口与装配 | `main.go`、`cmd`、`client/cli`、`profile` | 完整 | `main.go:5`、`cmd/server/server.go:20`、AI 命令专题 | 全局 flags 转发是已知旧平台限制 |
| 公开核心框架 | `client`、`server`、`registry`、`broker`、`codec`、`transport`、`selector`、`metadata` | 完整 | Round 1 链路；compat 与 runtime 专题 | 公开 v6 与 legacy 并存，禁止默认路径混用 |
| AI 能力 | `agent`、`model`、`gateway/mcp`、`gateway/a2a`、`web` | 部分 | Agent/MCP/A2A 专题与 8 包实测 | 离线行为完整；真实 Provider/成本/外部客户端未验收 |
| 兼容与演进 | `compat/v3`、legacy `service`、`proto`、生成器 | 完整 | `compat/v3/doc.go`、Round 1 实测、边界表 | 仅支持矩阵内能力，不承诺任意旧类型互换 |
| 旧平台服务 | `service/api`、`auth`、`broker`、`config`、`events`、`network`、`proxy`、`registry`、`runtime`、`store`、`web` | 部分 | `cmd/server/server.go:20`、Deprecated package docs | 已冻结；8081 proxy 与全局 flags 转发限制未修复 |
| 数据与恢复 | `store`、`cache`、`config`、`events`、Agent checkpoint/session、数据插件 | 部分 | Store/Checkpoint/Session 源码与 Agent 测试 | 核心键与恢复明确；统一事务、备份和外部插件恢复未确认 |
| 安全控制 | auth、metadata、wrapper、gateway 安全、CORS、供应链 | 部分 | auth rules、CORS、SSRF、ServiceToken 与负向测试 | 默认账号、旧平台部署和工具链漏洞仍需运营控制 |
| 上游与扩展 | `internal/upstream/gmicro`、同步脚本、`plugin/*` | 部分 | `scripts/sync_gmicro_v6.py:23`、固定 SHA | 上游快照可校验；多数嵌套旧插件构建未通过 |
| 测试与发布 | 根测试、`test`、Docker、GitHub Actions、goreleaser | 部分 | 本轮实测、既有 CI/部署记录 | 根测试不能覆盖嵌套模块；发布与外部验收分开 |

嵌套模块范围明确如下，不能因 `go test ./...` 不覆盖而遗漏：

- 生成器：`cmd/protoc-gen-client`。
- 数据/基础设施插件：cockroach、etcd、minio、NATS broker/stream、Postgres、Prometheus、Redis blocklist/broker/stream、S3。
- Cells：`service/runtime/cells/go/util/entrypoint`、`service/runtime/cells/v3/loader`。
- 依赖测试：`test/dep-test` 与 `test/dep-test/dep-test-service`。

## 项目地图

| 层 | 所有者与入口 | 职责 |
|---|---|---|
| 进程入口 | `main.go:5`、`main.go:16` | blank import 注册 CLI/server/service，再执行 `cmd.Run` |
| 命令与装配 | `cmd`、`client/cli`、`profile` | 全局 flags、认证、proxy、profile、平台服务和 AI 命令 |
| 公开 v6 API | 根 `client/server/registry/...` | 对上提供 go-micro v6 类型和包结构 |
| 上游实现 | `internal/upstream/gmicro` | 固定 go-micro v6.18.0 实现快照，由同步脚本治理 |
| 兼容层 | `compat/v3` | 显式适配 legacy client/server/registry 与公开 v6 契约 |
| 旧平台 | `service/*` | micro server、runtime/network/proxy、数据与控制面服务 |
| AI 与协议 | `agent`、`model`、`gateway`、`web` | Agent/provider、MCP/A2A/API、Web/SSE |
| 数据与集成 | `store/cache/config/events/plugin` | 状态接口、事件、配置和外部存储/ broker 插件 |
| 生成与发布 | `proto`、`scripts`、Makefile、Docker/CI | proto/facade/上游同步、构建、镜像和发布 |

## 核心垂直链路：MCP tools/call

选择该链路是因为它跨越 CLI、入口认证、公开 AI 协议、legacy 服务发现、下游权限和 RPC 返回，能校准当前架构的主要信任边界。

### 1. 入口与装配

- 【源码确认】`main.go:10` 加载 `client/cli`，AI 包通过 init 注册命令。
- 【源码确认】`client/cli/ai/cli.go:55` 的 `runMCP` 使用 legacy registry/client 经 `compat/v3` 包装后启动公开 MCP Server。
- 【源码确认】`client/cli/ai/cli.go:22` 在请求边界强制 JSON content-type；`:27`、`:32` 对 Call/Stream 启用 ServiceToken。

### 2. 身份与信任传递

- 【源码确认】`client/cli/ai/cli.go:41` 的 Bearer 校验只保护 MCP HTTP 入口。
- 【源码确认】`util/wrapper/wrapper.go:41` 仅在 legacy AuthToken 选项启用时注入 Authorization；compat 的 ServiceToken 映射是该路径的连接点。
- 【源码确认】`util/wrapper/wrapper.go:75` 的服务端 AuthHandler inspect token、构造资源并验证权限。
- 边界判断：入口 Bearer 与下游 RPC 身份是两层，不能把 HTTP 认证成功等同于下游已授权；下游使用 gateway 进程配置的身份。

### 3. 执行、数据与外部副作用

- 【源码确认】`internal/upstream/gmicro/gateway/mcp/streamable.go:112` 处理 Streamable HTTP，`:261` 将 tools/call 交给共享调用管线。
- 【源码确认】`internal/upstream/gmicro/gateway/mcp/mcp.go:775` 的 `invokeTool` 负责工具查找、认证/scope、限流、熔断、audit 和 RPC 分发。
- 【源码确认】`compat/v3/registry.go:59` 将 legacy registry 暴露为公开 registry，服务目录的权威仍是底层 registry，不是 MCP 的内存映射。
- MCP session、工具目录、限流器和熔断器属于 gateway 进程内状态；具体工具的外部副作用由被调用 RPC 决定。`Registry.ListServices` 是只读链路，不能据此推断其他工具无副作用。

### 4. 返回、失败与恢复

- 【源码确认】`internal/upstream/gmicro/gateway/mcp/mcp.go:988`、`:1006`、`:1020` 分别执行限流、熔断检查和结果记录。
- 工具执行失败可编码为 MCP `isError` result；传输层 HTTP 200 不代表业务调用成功。
- gateway 故障域包括自身进程内 session/治理状态和下游 RPC；重启会丢失进程内状态，底层 registry 数据不随 MCP 重启自动删除。

## 首轮验证记录

### 安全检查

- `Makefile:40` 的标准测试只执行 vet/go test；integration 和 kind 为显式 tags，未在本轮启用。
- `.github/workflows/tests.yml:22` 的 CI 依赖下载和本地单测不构成外部业务验收。
- 本轮选择 AI CLI、MCP 和 compat 包，测试使用内存 registry、legacy 本地服务、mock/httptest 和本地子进程；未启用 live provider。

### 本地实测

命令：

```sh
timeout 240 go test -count=1 ./client/cli/ai ./gateway/mcp ./compat/v3
```

结果：三个包全部通过，命令 exit 0。

- `client/cli/ai`：1.359s。
- `gateway/mcp`：1.380s，含协议和 stdio 子进程测试。
- `compat/v3`：2.110s，含 legacy client/server/registry 和流式适配。

## 未确认事项、阻塞与下一步

- 本轮只完成核心抽象与 MCP 垂直链路校准，不宣称全项目研究完成。
- 根 370 包之外的嵌套模块需要独立证据，旧插件/Cells/dep-test 不由根测试覆盖。
- 数据权威、删除/恢复、Agent 成本与主动执行、安全负向路径、完整产品旅程待 Round 2。
- 真实 Provider、生产服务和外部部署不在默认授权内；已有本地多进程验证记录将在专题中与本研究新测试区分。

进入 Round 2 的条件已满足：核心链路源码位置清晰，相关测试已实际执行并通过；可在默认授权内开展全项目专题覆盖。

## 全项目专题（Round 2）

### 产品能力

**主体与角色。**

- 服务开发者：使用公开 v6 client/server/registry、proto 生成器和 compat 迁移入口。
- 平台操作者：使用 `micro server`、profile、CLI、认证和 runtime/network/proxy。
- AI 集成方：使用 MCP/A2A/API gateway、Agent CLI 和 11 个公开 model provider 包。
- 身份主体：anonymous、登录用户、service account 和带 scope 的 admin；权限由 auth rules 与 endpoint metadata 共同决定。

**主要用户旅程。**

1. 【源码确认】平台启动：`cmd/server/server.go:20` 定义 registry、broker、network、runtime、config、store、events、auth、proxy、api、web 11 个子服务；`:181` 以独立进程启动，`:190` 注入 JWT key。
2. 【源码确认】服务调用：根 `main.go:10` 注册 CLI，公开生成 client 经 compat 可复用 legacy 基础设施。
3. 【源码确认】AI 使用：`client/cli/ai/cli.go:81`、`:92` 注册 MCP/A2A，`client/cli/ai/api.go:59` 注册 API，`client/cli/ai/agent.go:158` 注册 agent；`:76`、`:84`、`:129` 分别支持 list、ask、stream。
4. 【源码确认】权限拒绝：`internal/upstream/gmicro/auth/rules.go:49` 按优先级匹配 public/account/scope 规则，`:78` 无匹配默认 forbidden。

**当前与规划。** 当前版本是 `v6.0.0-alpha.1` 预览，升级指南属于【文档声明】，不能把其中“发布后 go get”写成已发布事实。旧 service/runtime/network/proxy 的 Deprecated package docs 表明冻结新功能；兼容修复仍属于当前范围。

### 运行时与集成

**分层与装配。**

- 公开 facade 对上暴露 v6 类型，`internal/upstream/gmicro` 是固定实现树；`compat/v3` 是唯一显式 legacy 适配入口。
- 【源码确认】上游治理由 `scripts/sync_gmicro_v6.py:23` 固定 v6.18.0，`:27` 固定 zip SHA-256，`:32` 声明核心与 AI 种子包。
- legacy 平台仍负责 micro server 控制面；公开 AI gateway 通过 compat 使用同一 registry/client，而不是另起 mDNS 数据面。

**进程与故障域。**

- micro server 的子服务是独立进程，registry、network、auth 等可分别失败；父 runtime 负责重启，但配置错误可能形成重启循环。
- MCP 的 session、工具目录、limiter/circuit breaker 在 gateway 进程内；底层 registry 是独立权威。
- Agent 可通过 store-backed checkpoint 跨进程恢复；无 checkpoint 的普通内存运行状态不属于持久恢复承诺。
- 【文档声明+既有本地实测】多进程 MCP/API/A2A/Agent 曾通过 8443 network proxy 验证；默认 8081 proxy 未监听和全局 flags 转发问题仍未修复。本研究未重新启动外部部署。

**扩展指南。** 新代码依赖公开 v6 包；仅在组合边界使用 `WrapClient/WrapServer/WrapRegistry` 或服务专用 Register 函数。新 streaming 不在支持矩阵中时，应新增显式适配和负向测试，禁止把通用 WrapServer 当作自动 streaming 兼容。

### 数据与恢复

| 数据所有者 | 键/权威与生命周期 | 权限与失败恢复 | 未确认 |
|---|---|---|---|
| Store 实现 | 【源码确认】`internal/upstream/gmicro/store/store.go:20` 定义 Read/Write/Delete/List/Close；`:40` Record 含 key/value/metadata/expiry；`:15` 默认 file store | 单记录操作，无跨记录事务承诺；权限由上层服务控制 | 备份、跨后端迁移、统一 retention 未见通用状态机 |
| Registry | 服务目录由底层 registry 所有，compat 只做转换 | MCP/A2A 只读取 Projection；写入权限由 registry 服务与 auth 决定 | 不同 registry 后端的一致性/备份不统一 |
| Agent checkpoint | 【源码确认】`internal/upstream/gmicro/agent/run/run.go:77` 定义 Save/Load/Delete/List；`:96` scope 为 `flow/<scope>`，`:111` key 为 run ID | 可恢复 done/失败/中断运行；`:119` not found 返回 false | 外部 Store 的持久性与备份决定真实恢复能力 |
| Agent session | 【源码确认】`internal/upstream/gmicro/agent/session.go:71` history record；`:97` 对 `[agentName,sessionID]` 做 SHA-256 scope；`:31` 串行化同 session 请求 | session ID 不是凭证，`:15` 明确要求 host 授权；存储错误向上返回 | 会话保留期、删除 API 和跨实例锁未形成通用承诺 |
| MCP/A2A gateway | 进程内 session/task/watchers/push config | 进程重启丢失内存视图，可从 registry 重建发现；任务持久性不等于 Agent checkpoint | A2A task 的持久化与跨 gateway 共享未确认 |

【源码确认】`internal/upstream/gmicro/agent/run/run.go:149` 的 List 只加入可成功 Load 的 run；损坏记录可能不会在 List 中直接暴露，需要运维侧单独监控。数据插件属于独立嵌套模块，不能由根 Store 接口推断备份或恢复能力。

### AI Capability

**模型与工具。** 公开 `agent` 自动注册内置 providers，公开 `model/<provider>` 子包支持直接 model 使用。MCP 将 registry endpoint 暴露为工具；A2A 将 `type=agent`/`agent=v1` 服务暴露为 Agent Card 和任务协议。

**上下文、记忆与主动执行。**

- 【源码确认】`internal/upstream/gmicro/agent/options.go:95`、`:101` 提供 memory compaction 和 recall limit；session history 与 checkpoint 分开拥有。
- 【源码确认】`internal/upstream/gmicro/agent/options.go:106`、`:113` 的 MaxSteps 与 LoopLimit 限制执行步数和重复调用，`:116`、`:117` 提供同步审批与持久审批入口。
- 【源码确认】`internal/upstream/gmicro/agent/approval.go:55` 的 ResumeApproval 在保存决定后恢复精确工具调用；`internal/upstream/gmicro/agent/checkpoint.go:146` 支持人工输入恢复。

**成本、预算与可观测性。**

- 【源码确认】`internal/upstream/gmicro/agent/options.go:120` MaxSpend 限制每次 Ask 的付费工具 spend，`:125` Budget 限制 x402 自动支付；它们不是 LLM token 成本预算。
- 【源码确认】`:131` TraceProvider 开启 OTel；运行时间线仍可持久化。未进行真实 Provider 价格、token 或延迟测量。
- 【测试设计】`model/live_provider_test.go:13` 只有显式 provider/model env 才执行，`:35` 才会发真实 Generate；本研究未设置这些变量。

**失败降级与安全。** Agent mock 测试覆盖 checkpoint、审批和 stream；A2A 支持 streaming unsupported 降级。真实 Provider 网络故障、限流和内容安全评估不在本研究实测范围。

### 安全控制

| 威胁/边界 | 控制与拒绝路径 | 验证证据 | 剩余风险 |
|---|---|---|---|
| 未认证 RPC | AuthHandler inspect token 并验证 resource；auth rules 无匹配默认拒绝 | `util/wrapper/wrapper.go:75`、`internal/upstream/gmicro/auth/rules.go:78`；wrapper/rules 包实测 | 配置 public grant 可有意放行，需要部署审计 |
| gateway 入口与下游身份混淆 | HTTP Bearer 独立校验；CLI Call/Stream 启用 ServiceToken | Round 1 MCP 链路与 AI CLI 实测 | 入口用户身份不自动透传，下游使用 gateway 配置身份 |
| 浏览器跨域滥用 | 【源码确认】`service/api/server/http/cors.go:84` 白名单仅反射允许 origin 并允许 credentials；`:95` 未配置时 `*` 且不带 credentials | CORS 包本地实测 | `*` 是非凭证公开访问，不等于 API 授权 |
| MCP 工具滥用 | scope、rate limit、circuit breaker、audit、AllowedOrigins | MCP 包本地实测 | 工具自身权限与副作用仍由下游服务负责 |
| A2A push SSRF | 【源码确认】`internal/upstream/gmicro/gateway/a2a/pushsecurity.go:32` 默认 URL policy，`:214` 执行检查，自定义 policy 由 operator 接管信任决策 | A2A 包本地实测含 loopback 拒绝 | 自定义 allow policy 可放宽保护，必须最小化授权 |
| 默认账户 | 【源码确认】`service/auth/handler/auth.go:112` 对默认 admin 凭据输出告警并支持禁用 | 源码与既有安全修复记录 | 生产必须禁用或修改默认凭据 |
| 供应链/工具链 | 固定上游 SHA、go.mod/go.sum、生成器版本和 CI | Round 3 将复跑同步与模块检查 | 本机 Go 标准库扫描结果不能替代发布镜像扫描 |

## 关键边界设计

| 边界 | 所有者 | 跨边界契约 | 允许与禁止路径 | 执行点 | 失败表现与验证 |
|---|---|---|---|---|---|
| 公开 v6 ↔ legacy | `compat/v3` | client/server/registry 类型与显式 Register | 允许支持矩阵内适配；禁止核心散落转换和任意 streaming 假设 | Wrap/Register 函数 | 编译/协议错误；compat 实测 |
| MCP HTTP ↔ 下游 RPC | AI CLI + MCP Server | Bearer、JSON Frame、ServiceToken、JSON-RPC result | 入口认证不替代下游授权；必须检查 isError | `runMCP`、`invokeTool` | 401/工具错误；MCP 与 AI CLI 实测 |
| Registry ↔ MCP/A2A Projection | registry 为权威 | Service/Node/Endpoint metadata | 允许只读发现；禁止把 gateway 内存视图当权威 | WrapRegistry、schema/card discovery | 服务不可见或陈旧；发现测试 |
| Agent ↔ Tool | Agent runtime | ToolCall、审批、MaxSteps/LoopLimit/budget | 未批准/超限禁止执行；恢复不得重放已完成副作用 | toolHandler、Approval、checkpoint | PausedError/refused；Agent 实测 |
| Agent ↔ Session Store | Agent + Store | hashed session scope、history record、同 session 串行化 | session ID 不是授权凭证 | rpcSession、sessionStore | 存储错误/锁超时；Agent 测试 |
| A2A ↔ Push receiver | operator + dispatcher | URL policy、token、task snapshot | 默认拒绝私网/loopback；自定义 allowlist 是显式信任接管 | checkPushURL | invalid params/推送失败；A2A 实测 |
| 根模块 ↔ 嵌套模块 | 各 go.mod 所有者 | 独立依赖与生成器契约 | 禁止根测试通过外推插件通过 | 独立 CI/modfile | 旧插件失败已分类，Cells/dep-test 分开验收 |
| 研究/预览 ↔ 外部发布 | release owner | alpha 版本说明与证据标签 | 未授权不推送真实 Provider、tag 或生产部署 | CI/release workflow | 本研究只读远端，不执行发布 |

## Round 2 专题验证

安全预检后执行：

```sh
timeout 240 go test -count=1 ./agent ./gateway/a2a ./gateway/api ./web ./model ./service/api/server/http ./util/auth/rules ./util/wrapper
```

【本地实测】8 个包全部通过，命令 exit 0。model 的 live provider 用例因未设置 env 跳过，不计为真实 Provider 通过。

Round 2 门禁判断：覆盖矩阵每一行均有源码、测试或具体缺口；适用专题已覆盖，外部 Provider、生产部署、旧插件修复和统一备份恢复被列为未确认，不以局部结果外推。可进入 Round 3 聚合与扩大验证。

## 架构决策索引

| 决策 | 所属章节 | 价值与影响 | 源码/专题位置 |
|---|---|---|---|
| 固定 v6.18.0 上游快照，而非直接跟随上游模块 | 项目地图、运行时 | 升级可 diff、可审计、可回滚；承担同步与补丁治理成本 | `scripts/sync_gmicro_v6.py:23`、运行时与集成 |
| 公开 API 直接采用 v6 类型 | 项目地图、兼容边界 | 新代码不以长期双向转换为目标，降低最终契约分叉 | 根公开 facade、Round 1 项目地图 |
| `compat/v3` 作为唯一显式 legacy 入口 | 兼容与演进 | 兼容能力可测试、可审查，不通过 init 修改全局默认 | `compat/v3/doc.go`、关键边界设计 |
| AI gateway 复用当前 legacy registry/client | MCP 垂直链路、运行时 | 发现当前 micro server 服务，避免独立 mDNS 数据面 | `client/cli/ai/cli.go:37`、`compat/v3/registry.go:59` |
| CLI 边界统一 JSON Frame 与 ServiceToken | 安全控制 | 解决 raw JSON 编码和下游 401；明确入口/下游两层身份 | `client/cli/ai/cli.go:22`、`:27`、安全控制 |
| streaming 使用服务专用显式适配 | 兼容与演进 | 避免通用 wrapper 错配 Stream 接口；支持范围可枚举 | compat 测试、关键边界设计 |
| Registry 是服务发现权威，gateway 是 Projection | 数据与恢复 | 防止把进程内工具/Agent 视图误当共享数据权威 | 数据与恢复、Registry 边界 |
| Agent checkpoint 与 session history 分属不同生命周期 | 数据与恢复、AI | 支持运行恢复和会话隔离，避免 session ID 充当凭证 | `internal/upstream/gmicro/agent/run/run.go:77`、`internal/upstream/gmicro/agent/session.go:15` |
| 工具执行受审批、步数、循环和付费预算约束 | AI Capability | 限制主动执行与副作用；恢复时避免重放 | `internal/upstream/gmicro/agent/options.go:106`、审批专题 |
| A2A push 默认 SSRF 防护，自定义策略显式接管信任 | 安全控制 | 默认拒绝危险 callback，同时允许受控集群 receiver | `internal/upstream/gmicro/gateway/a2a/pushsecurity.go:32` |
| legacy 平台冻结，嵌套模块独立验收 | 运行时、覆盖矩阵 | 避免根模块迁移隐式承诺旧插件和 Cells 全部兼容 | Deprecated package docs、嵌套模块边界 |
| 版本为 alpha 预览，外部验收单独标记 | 产品能力、验证记录 | 防止把离线测试、mock provider 或 CI 成功写成稳定发布 | `cmd/version.go`、验证记录与未确认事项 |

## 验证记录

| 阶段 | 命令/检查 | 真实结果 | 证据标签与限制 |
|---|---|---|---|
| Round 1 | `go test -count=1 ./client/cli/ai ./gateway/mcp ./compat/v3` | 3 包通过 | 本地实测；本地 mock/httptest/子进程 |
| Round 2 | Agent/A2A/API/Web/model/CORS/auth rules/wrapper 8 包测试 | 8 包通过 | 本地实测；live provider 跳过 |
| Round 3 | `go build ./...` | 通过 | 本地实测，根模块 |
| Round 3 | `go vet ./...` | 通过 | 本地实测，根模块 |
| Round 3 | `go test -count=1 ./...` | 86 个测试包通过，exit 0 | 本地实测；不覆盖嵌套模块，不含真实 Provider |
| Round 3 | dep-test-service 独立 `go test -count=1 ./...` | 所有包编译通过，无测试文件 | 本地实测；编译证据，不冒充行为测试 |
| Round 3 | `go mod verify` | `all modules verified` | 本地实测 |
| Round 3 | 上游同步 `--check` | 272 文件、76 包一致 | 本地实测，固定 v6.18.0 zip |
| Round 3 | 根模块迁移 `--enforce-v6` | legacy import 0 | 本地实测，按脚本排除边界 |

本研究会话此前的多进程部署、旧插件 modfile 试验和远端 CI 只作为已有记录引用；它们不被计入上述 Round 3 新执行命令，也不替代当前固定提交的本地测试。

## 未确认事项、阻塞与下一步

- 真实 model Provider、支付、外部 MCP/A2A 客户端和生产服务未调用；需要单独外部验收方案与授权。
- 根测试通过不代表嵌套旧插件全部通过。旧插件的具体失败已分类，修复属于各插件独立范围。
- 默认 8081 proxy、全局 flags 转发、统一数据备份/事务/retention、A2A task 持久化仍是明确缺口，均已逐项列明，没有用笼统占位掩盖。
- 本研究未执行推送、部署、发布或公开文章写作；默认三轮在工程研究材料处结束。
- 若需追加，应先提交具体方案：新增目标、模块范围、命令、外部副作用和验收标准，经批准后执行。

## 研究完成状态

默认三轮完成。结论限定为固定提交 `378d8635cd22347a70ce6b84e30aa423ca34646b` 的全仓库源码研究、上述本地验证和明确列出的已有记录；未将部分/受阻项改写为全项目通过。
