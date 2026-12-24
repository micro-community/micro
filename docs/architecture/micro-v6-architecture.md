# micro v6 架构图（ASCII 线框图）

> 适用范围：当前 `master`（迁移后架构，`09853249`）。
> 上游固定 `go-micro.dev/v6 v6.18.0`，直接模块依赖，无 replace、无内嵌快照。
> 配套契约：`docs/strategy/micro-community-distribution-contract.md`。
> 本文用五个视角描述同一系统：整体、产品、应用、数据、技术（含安全合规）。

## 总结与关键判断

- micro 是 **go-micro 的社区发行版**：上游提供框架与 AI 能力，micro 提供平台装配、CLI、部署、插件与安全基线。
- 迁移后只有一条权威实现路径：`go-micro.dev/v6` → `micro/v6` facade（薄别名）→ 兼容层 → 平台与 CLI。
- `compat/v3` / `compat/v5` 是**显式、有限**的 legacy 适配入口，不是通用透明互换层。
- 旧平台服务（`service/*`、runtime、network、proxy）已冻结新功能，仅保留兼容。

---

## 1. 整体架构图（分层视图）

从底到上是依赖方向；用户可在 L0 或 L1 进入，facade 不是强制网关。

```text
┌───────────────────────────────────────────────────────────────────┐
│ L4  用户业务微服务 / 社区应用                                       │
│     Go 服务 · 任意语言 gRPC SDK · HTTP 客户端                       │
├───────────────────────────────────────────────────────────────────┤
│ L3  micro 平台层：Server 装配 · 社区 CLI · 部署 · 插件扩展           │
│     api auth broker store config events network runtime proxy debug │
├───────────────────────────────────────────────────────────────────┤
│ L2  兼容与适配层：compat/v3 · compat/v5 · 平台 proto · AI CLI        │
│     （显式适配，legacy↔public 类型转换集中在这里）                    │
├───────────────────────────────────────────────────────────────────┤
│ L1  micro/v6 公开 facade（薄类型别名 / 函数转发，零隐藏行为）          │
│     client server registry codec transport agent model gateway web  │
├───────────────────────────────────────────────────────────────────┤
│ L0  go-micro.dev/v6 v6.18.0（上游能力，直接依赖，无 replace）         │
│     Service / Agent / Model / RPC / Gateway 的权威实现               │
└───────────────────────────────────────────────────────────────────┘
        用户可直接导入 L0（go-micro.dev/v6）或 L1（micro/v6 facade）
```

要点：

- L0 是类型与行为语义的权威；micro 不静默改变同名上游接口的含义。
- L1 只做别名/转发，不引入新的全局初始化，不改变上游默认。
- L2 是唯一的 legacy 转换边界；核心路径不散落 `toV6Xxx` 转换。
- 长期不得再保留第二份上游实现副本。

---

## 2. 产品架构（能力地图）

按"用户能用什么"组织，而不是按代码包组织。

```text
                          micro 社区发行版
                                  │
   ┌──────────────┬───────────────┼───────────────┬──────────────┐
   │              │               │               │              │
 开发框架         AI 能力          平台服务         CLI 工具       部署生态
   │              │               │               │              │
 Service        Agent           Registry        micro <cmd>    Docker
 Client/Server  Model(多Provider) Broker         mcp           Kubernetes
 Codec          MCP Gateway     Store           a2a           插件生态
 Transport      A2A Gateway     Config          api           (legacy 冻结)
 Registry       API Gateway     Auth            agent list
 Selector       Web / SSE       Events          agent ask
 Logger         Memory          Network         agent stream
 Errors         Checkpoint      Runtime
 Broker         Approval        Proxy
 Store          Session         Debug / Build
```

要点：

- AI 能力是一等产品面：MCP/A2A/API Gateway、Agent、Model、Web/SSE 都有公开包与 CLI 入口。
- Model 支持多 Provider：anthropic、openai、gemini、groq、mistral、ollama、openrouter、together、litellm、minimax、atlascloud。
- 平台服务对应分布式系统原语，作为独立服务进程运行（见应用架构）。

---

## 3. 应用架构（进程 / 运行时组成）

描述进程边界、入口与请求流向。

```text
   外部入口                       micro server 进程                     用户服务
┌────────────┐         ┌─────────────────────────────────┐         ┌──────────┐
│ micro CLI  │──HTTP──▶│ API Gateway (api)               │         │          │
└────────────┘         │   路径路由 ─▶ Registry 解析 ─▶RPC │         │  user    │
┌────────────┐         ├─────────────────────────────────┤   RPC   │  svc A   │
│ gRPC SDK   │──gRPC──▶│ gRPC Proxy (proxy)              │◀───────▶│  user    │
└────────────┘         ├─────────────────────────────────┤         │  svc B   │
┌────────────┐         │ Core Services（独立服务/进程）     │         └──────────┘
│ MCP/A2A/   │──HTTP──▶│  auth registry broker store      │                ▲
│ API GW     │  /WS   │  config events network runtime   │                │
└────────────┘         │  router transport build debug    │        Registry 注册
                       └─────────────────────────────────┘        /服务发现
                                  │
                       ┌──────────┴───────────┐
                       │ 底层 Runtime          │
                       │ local / k8s / 容器    │
                       └──────────────────────┘
```

要点：

- 入口：CLI、HTTP API Gateway、gRPC Proxy、AI Gateway（MCP/A2A/API）。
- Core Services 作为独立服务运行，彼此通过 RPC 协作，Registry 负责发现。
- 用户服务注册到 Registry，由网关代理解析并路由。
- AI Gateway 的 Registry/Client 通过 `compat/v3.GatewayRegistry/GatewayClient` 自适应接入（检测到上游默认时直连，避免双重包装）。

---

## 4. 数据架构（数据流 / 存储）

描述每类数据的所有权、读写路径与隔离维度。

```text
              写路径                                   读路径
  服务注册 ──▶ Registry(服务/节点/端点元数据) ──────────▶ 服务发现
  配置变更 ──▶ Config(KV / Secrets / Watch) ───────────▶ 配置读取
  状态读写 ──▶ Store(KV + TTL + CRUD) ─────────────────▶ 状态查询
  消息发布 ──▶ Broker(临时 pubsub) ────────────────────▶ 订阅通知
  事件写入 ──▶ Events(有序流 / offset 重放) ────────────▶ 事件消费
  账号/Token─▶ Auth(账号 / JWT / 访问规则) ─────────────▶ 鉴权校验
  Agent 运行▶ Checkpoint(run 执行状态) ────────────────▶ 恢复执行
              Session(会话历史, 与 checkpoint 分离)

  存储后端：memory / file / 外部插件(redis·postgres·etcd·mongo…)
  隔离维度：namespace(多租户) / account / scope
  生命周期：session 与 checkpoint 分属不同生命周期；损坏记录不直接暴露于 List
```

要点：

- 每类数据有唯一权威服务，不跨服务复制语义。
- Agent 的 session history 与 checkpoint 分开拥有，避免 session ID 充当凭证。
- 存储后端可插拔；外部插件当前为 legacy，需逐个独立验证后才能宣称 v6 兼容。

---

## 5. 技术架构（技术栈 + 安全合规）

```text
技术栈                       安全控制                            合规
┌───────────────────┐  ┌────────────────────────────┐  ┌─────────────────────┐
│ 语言   Go 1.27     │  │ 认证  JWT / Bearer token    │  │ 许可   Apache-2.0    │
│ 契约   Protobuf    │  │       ServiceToken 透传     │  │ 上游   go-micro.dev  │
│ 传输   gRPC/HTTP   │  │ 授权  rules/scope/namespace │  │        /v6 v6.18.0   │
│        WebSocket   │  │ 审计  MCP audit / 调用日志  │  │ 版本   固定精确版本   │
│        SSE         │  │ 防护  A2A SSRF URL policy   │  │        无 replace    │
│ 发现   mDNS/Registry│ │       Origin 白名单         │  │        无长期 fork   │
│ 编解码 JSON/bytes/ │  │       限流 / 熔断           │  │ 手段   无 go:linkname│
│        proto/      │  │ 预算  Agent MaxSpend/Budget │  │        无反射改私有  │
│        protorpc    │  │ 审批  Agent 人工审批门       │  │        不复制上游快照│
│ 可观测 OpenTelemetry│ │ 传输  TLS / 本地自签名       │  │ facade 薄别名/转发   │
│        Jaeger/trace│  │                            │  │ 模块   嵌套独立声明   │
│ 存储   memory/file │  │                            │  │        独立验证       │
│        外部插件     │  │                            │  │                     │
└───────────────────┘  └────────────────────────────┘  └─────────────────────┘
```

要点：

- **认证**：入口 Bearer token；下游 RPC 通过 ServiceToken/AuthToken 透传身份。入口 Bearer ≠ 下游身份透传，需显式启用。
- **授权**：auth rules 按 public/account/scope 优先级匹配，无匹配默认 forbidden。
- **防护**：A2A push 默认 SSRF URL policy；MCP 支持 Origin 白名单、限流、熔断、audit。
- **Agent 约束**：步数/循环上限、付费预算、人工审批门，恢复时避免重放副作用。
- **合规红线**：不依赖上游 `internal/`、不使用 `go:linkname`、不反射改私有状态、不复制上游快照、不用 replace 指向长期 fork。

---

## 相关文档

- 依赖/扩展/版本契约：`docs/strategy/micro-community-distribution-contract.md`
- 架构决策与边界：`docs/strategy/go-micro-v6-architecture-decisions.md`
- 迁移状态：`docs/strategy/go-micro-v6-migration-status.md`
- 源码级研究：`docs/research/architecture-research.md`
- 升级指南：`docs/upgrade-guide/v3-to-v6.md`
