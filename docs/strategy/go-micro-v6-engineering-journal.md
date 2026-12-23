# go-micro v6 核心迁移技术纪实

> 记录生成器、streaming、codec、legacy registry、CLI 接线、测试证据和工程问题。架构决策见 `go-micro-v6-architecture-decisions.md`；AI 协议专题见 `go-micro-v6-ai-capabilities.md`。

## 1. 公开 API 与生成器迁移

### 1.1 facade 不是另一套运行时

> **更新（2026-12）**：facade 已从"指向上游固定快照树"改为"直接别名 `go-micro.dev/v6` 公开类型"。生成器通过 `go list -m` 从模块缓存读取上游源码，不再以 `internal/upstream/gmicro` 快照为输入。

`scripts/gen_v6_public_api.go` 为公开包生成 type alias、常量和函数变量。公开包指向上游 `go-micro.dev/v6` 模块，避免复制第二套核心逻辑。

已建立核心、AI 和支撑 facade，包括 client/server/registry/codec/transport/broker、agent/model/store、gateway/api/mcp/a2a、web 等。

### 1.2 protoc-gen-micro 是关键路径

生成器已改为生成公开：

- `github.com/micro-community/micro/v3/client`
- `github.com/micro-community/micro/v3/server`
- `github.com/micro-community/micro/v3/api`

`proto/` 下 15 个正式服务包已重新生成公开绑定。迁移时每个服务同时检查：

1. 生成 client 的调用方。
2. 生成 handler 的注册点。
3. streaming 方法。
4. ServiceToken/AuthToken 与 metadata。
5. 对应端到端测试。

### 1.3 CloseSend 与流式语义

client-streaming 的 `CloseAndRecv` 不能直接用完整 `Close()`：完整关闭会破坏后续接收响应。实现改为底层 stream 的 `CloseSend()`，legacy mucp stream 增加 half-close：

- 发送 EOS。
- 不关闭接收侧。
- 不立即释放整个连接。

这是 Store Blob Write、Runtime Source Upload 等 client-streaming 能经兼容层工作的前提。

server-streaming 和 bidi 则采用显式适配，而不是通用反射。Registry Watch、Router Watch、Broker Subscribe、Events Consume、Store List/Blob、Runtime Logs/Build/Source、Build 双向流都分别有测试。Agent.StreamChat 也有独立适配；通用 WrapServer 看到 public server.Stream 签名时会产生注册错误日志，不能用来证明流式端点可用。

## 2. codec 与 proto 模型唯一化

### 2.1 errors/protorpc 重复注册问题

同一个 protobuf 模型被复制到两个 Go 包后，进程初始化可能出现重复注册。解决方向不是关闭检查，而是让 canonical 模型只有一个：

- errors 复用根模型并补齐 v6 reason/domain/MultiError 能力。
- protorpc canonical proto 与实现迁到公开 `codec/protorpc`。
- 旧 `util/codec/protorpc` 保留兼容 wrapper。
- 上游树通过同步脚本补丁复用公开/根模型。

### 2.2 公开 codec 是最终交接点

上游 client/server/AI 路径通过 `--use-public-codec` 接到公开 codec。这样最终 module 主版本迁移时，不需要再维护一套上游私有 codec 与公开 codec 的映射。

## 3. MCP/A2A 接入 CLI 的关键发现

这是后续文章最值得单独展开的一节。

### 3.1 不能只使用上游默认 mDNS

MCP/A2A 要暴露的是“当前 micro server 中已注册的服务和 agent”，不是另一套独立网络里的服务。若直接使用上游默认 registry，gateway 可能正常启动，却看不到当前平台服务。

实现选择：

```text
micro mcp / micro a2a
  ↓
compatv3.WrapRegistry(legacy registry.DefaultRegistry)
compatv3.WrapClient(legacy client.DefaultClient)
  ↓
公开 gateway/mcp、gateway/a2a
```

这样 CLI 复用现有 profile、registry、proxy 和认证配置，公开 AI API 不需要知道 legacy 平台细节。

### 3.2 AI gateway 的 RPC 内容格式

MCP/A2A 通过 `bytes.Frame` 传 JSON。legacy gRPC client 的默认 content-type 面向 protobuf，如果直接包装默认 client，请求可能使用错误格式。

CLI 边界增加很薄的 `jsonGatewayClient` 装饰器，只在 `NewRequest` 上追加 `WithContentType("application/json")`，其余调用仍委托原 client。没有修改全局默认 client，也没有把 JSON 假设扩散到生成的 protobuf client。

### 3.3 ListServices 不足以识别 agent

实际集成测试发现：legacy registry 的 `ListServices` 返回摘要，识别 agent 必须再次 `GetService` 获取完整记录。

此外，legacy server 的 `type=agent`、`services=...` 可能位于 Node metadata，而公开实现可能放在 Service metadata。`micro agent list` 因此与 A2A gateway 使用同一发现语义：

- 先 ListServices，再 GetService。
- 同时检查 Service 与 Node metadata。
- 支持 `type=agent` 和 `agent=v1`。

如果只验证公开 memory registry，这个问题不会暴露；必须使用 legacy registry 做集成测试。

### 3.4 raw Frame 必须跨兼容层转换

公开 MCP/A2A/API 使用 `codec/bytes.Frame` 传原始 JSON，legacy mucp 只对 `util/codec/bytes.Frame` 特判为 raw body。两种 Frame 类型名称相同但 Go 类型不同，直接传公开 Frame 会被 JSON codec 编码成 `{"Data":...}`，后端因此报未知字段。

`WrapClient` 现已在 NewRequest、Call response、stream Send/Recv 中做双向转换，并有真实 legacy Alert RPC 测试。这个问题也暴露了测试断言原则：MCP 后端 RPC 失败可能仍返回 HTTP 200 和 JSON-RPC result，只是 `result.isError=true`；测试必须检查业务结果，不能只检查外层传输成功。

### 3.5 CallOptions 零值不能覆盖 legacy 默认值

公开 CallOptions 未设置字段时都是零值。兼容层原先把 `RequestTimeout=0` 等值无条件写入 legacy CallOptions，导致没有 context deadline 的调用立即 `context deadline exceeded`。

现在只有非零/非空选项才覆盖 legacy 默认值；ServiceToken 只有启用时才映射 AuthToken。无 context deadline 的 raw Frame 调用已纳入测试。语义边界是：兼容层零值表示继承 legacy 默认，不用于显式禁用超时或重试。

### 3.6 legacy endpoint 命名规范化

legacy registry 常见 endpoint 名为 `Alert_ReportEvent`，公开 RPC NewRequest 需要 `Alert.ReportEvent`。`WrapRegistry` 在公开 Service 转换中把 legacy `<Handler>_<Method>` 规范为 `<Handler>.<Method>`，使 MCP schema resolver 和 model.Tools 发现和调用使用同一 canonical 名称。该规则针对 legacy 生成绑定格式，不能当作任意下划线名称的通用转换。

### 3.7 gateway/api 的自有最小扩展

上游 `gateway/api` 只提供 HTTP Server/Mux 生命周期，没有动态 HTTP→RPC 路由。为避免复制旧 API 平台，新增公开 `NewRPCHandler` 作为本仓库自有扩展：

```json
POST /rpc
{"service":"greeter","endpoint":"Greeter.Hello","request":{"name":"micro"}}
```

它只做 JSON body 到 RPC raw Frame 的转换、4 MiB body 限制、可选超时和 RPC 错误响应；路由、鉴权、CORS 和更复杂 REST 映射仍由调用方负责。`micro api` 在此之上只增加 `/health`、可选 Bearer token 和 CLI 配置。

### 3.8 当前 CLI

```sh
micro mcp --address :3000
micro mcp --auth-token <token> --allowed-origin https://example.com --tool <name>
micro a2a --address :4000 --base-url https://agents.example.com
micro agent list
micro agent ask assistant "hello"
micro agent ask --output raw assistant "hello"
micro agent stream assistant "hello"
```

验证不仅是 `--help`：测试实际启动 legacy 服务，经兼容 registry/client 完成 MCP 服务发现与 tools/call，以及 Agent.Chat RPC。

## 4. 测试基线与问题修复

迁移前先把不稳定的基线变成可判断的基线：

- 修复动态 CLI flag 按 schema 路径映射的问题。
- 修复 converter 过时 OpenAPI 快照。
- 文件存储测试使用 `t.TempDir()` 隔离。
- mdns 等网络测试显式标记 integration。
- map 遍历相关输出排序，避免非确定性。
- `go vet` 问题清零后作为持续检查。

全量测试中曾出现既有 `TestStoreRegex` 偶发 nil pointer；单包与全量重跑通过。此类现象应记录为 flake，不能包装成“首次即全部稳定”，也不能在未定位时顺手修改无关代码。

## 5. 验证证据索引

| 能力 | 主要测试位置 |
|---|---|
| 公开 core RPC | `client/public_api_test.go` |
| 生成代码 streaming | `cmd/protoc-gen-micro/examples/greeter` |
| compat client/server/registry | `compat/v3/*_test.go` |
| MCP 基础协议 | `gateway/mcp/public_api_test.go` |
| MCP 传输与治理 | `gateway/mcp/transports_public_api_test.go` |
| MCP stdio | `gateway/mcp/stdio_public_api_test.go` |
| A2A 基础协议 | `gateway/a2a/public_api_test.go` |
| A2A stream/task/push | `gateway/a2a/stream_public_api_test.go` |
| Web 基础与 SSE | `web/public_api_test.go` |
| Web 静态目录与 TLS | `web/static_tls_public_api_test.go` |
| Agent 基础工具 | `agent/public_api_test.go` |
| Provider 注册与 live 门控 | `agent/provider_registration_test.go`、`model/provider_public_api_test.go`、`model/live_provider_test.go` |
| Agent checkpoint/审批/会话 | `agent/lifecycle_public_api_test.go` |
| CLI legacy 服务集成 | `client/cli/ai/*_test.go` |

标准验收：

```sh
go build ./...
go vet ./...
go test -count=1 ./...
```

Batch 3 最近一次全量结果为 87 个测试包通过；上游固定快照 `--check` 为 272 文件、76 包一致。真实 provider、完整 `micro server` 多进程部署和发布流程仍需单独验证。

同期 `govulncheck ./...` 报告本机 Go 1.27.4 标准库 6 条已知漏洞，修复版本均为 Go 1.27.5；扫描未发现代码实际调用的模块漏洞。这个结果属于本机工具链状态，不应写成模块漏洞清零或 govulncheck 全绿。

## 6. 代表性提交索引

| 主题 | 提交 |
|---|---|
| 构建链与依赖现代化 | `6f3dda7d`、`d8122509` |
| v6 边界与切片验证 | `ffea6c4f`、`c41a655c` |
| 固定上游同步与合规 | `a9ad00de`、`6feb0758` |
| 公开 v6 目标与 compat 决策 | `df55bd0a` |
| 公开核心 facade | `29244ab1` |
| 公开 AI facade | `f69fabfb` |
| 生成器切公开 API | `0aaff275` |
| 公开 codec 交接 | `e05845aa`、`182b5162` |
| proto 服务迁移完成 | `f73f10a5` |
| MCP/A2A/Web/Agent 行为验证 | `9d962289`、`20dc0dd8`、`54185926`、`6d332df9` |
| CLI registry 兼容与 MCP/A2A 命令 | `cbc2efd2`、`65fad71b` |

## 7. Batch 4 预检：全仓库替换与根模块替换不同

初次全仓库扫描为 962 文件、2861 处 `/v3`，其中包含 spike 和多个嵌套模块。`scripts/check_v6_module_migration.py` 以 tracked go.mod 识别嵌套模块边界，只对根模块做迁移检查，并排除 go.sum、历史技术文档和脚本自身；得到的实际根模块迁移面为 733 文件、2290 处。

脚本默认只读盘点，`--enforce-v6` 在原子重命名后用于阻断残留。早期 spike 已删除，避免把独立对照模块的 `/v3` 误认为根模块遗漏。

旧插件不能跟随根目录 replace 隐式进入 v6。cockroach、etcd、minio、NATS、Postgres、Prometheus、Redis、S3 等 11 个插件模块已移除指向根目录的 micro/v3 local replace，继续 require 各自原有的已发布 v3 版本。这使它们成为独立 legacy 发布面；插件构建结果逐个记录，不把 go.mod 配置修改当作插件已完成 v6 迁移。

本机验证时外网代理、direct GitHub 和 sumdb 均不可用，插件未进入有效编译，micro/v3 go.sum 项也未能从可信来源取得。因此当前只能认定“local replace 移除完成”，不能认定插件构建验收完成；网络恢复后需补校验项并重跑。

## 8. 根模块原子重命名的范围控制

根模块 `/v3 → /v6` 采用同长度机械替换，一次覆盖 Go imports、proto/go_package、生成器、公开 facade、上游同步脚本和发布配置。冻结的嵌套插件与 runtime cells 不做全仓库替换，历史技术文档保留当时事实。

验证包括根构建/vet/87 包测试、预检 `/v3` 残留 0、上游 `/v6` 同步 check 和二进制 module path。dep-test 直接升级时出现旧 genproto 与现代 googleapis 拆分模块歧义，因此恢复为独立 legacy 夹具，不将依赖修复混入原子提交。

模块路径迁移与发布版本号分开决策：根迁移时暂保留 v3.10.0，随后经确认将本地预览版本设置为 v6.0.0-alpha.1，未执行远端发布。

## 9. 核心旧适配的删除条件

`internal/adapters/gmicro` 删除前通过引用搜索确认：生产代码已不 import 该目录，剩余引用只有其自身测试；toV6Xxx/fromV6Xxx 也只存在该目录。因此整目录删除，而不是保留空壳。删除后根构建/vet/86 包测试通过，compat/v3 与 AI gateway legacy 集成继续作为兼容边界。

测试包从 87 变为 86 的原因是被删除的迁移期适配测试包，不是跳过或禁用其他测试。

## 10. compat 单一入口不等于全局自动改写

`compat/v3` 已通过 doc.go 汇总唯一入口和支持矩阵。选择显式 WrapClient/WrapServer/WrapRegistry 与 Register 函数，不增加 init/Enable：这样 import 不替换默认实现、不启动服务，也不覆盖显式配置。重复 wrapper 调用没有全局注册状态，所谓幂等体现在行为与配置隔离，而不是指针单例。

支持矩阵明确区分 unary、server streaming、client streaming、bidi、raw Frame 和 registry 转换；不支持项同时公开，避免“单一入口”被解释为任意旧 API 全自动兼容。

## 11. 旧平台服务冻结不等于仓内零引用即可删除

反向依赖分析结果：legacy service 根包有 13 个直接调用方，runtime 12 个，network 5 个，proxy 11 个。它们仍支撑 micro server CLI 和旧平台服务，因此只添加 Deprecated 与冻结说明，不直接删除。

`service/build/client` 没有仓内直接调用方，但它是公开库包。仓内零引用不能证明外部零使用，也不能替代支持矩阵和发布决策，因此同样保留。本批的最小清理结论是“不做无证据删除”，这比为了完成清理指标而破坏公开契约更可维护。

## 12. 最终生成与模块元数据验收

全量 proto 使用 protoc 3.21.12、protoc-gen-go 1.36.12、protoc-gen-go-grpc 1.2.0 和当前仓库 protoc-gen-micro 重生成。只有 15 个 pb.go 因 Go protobuf 生成器版本产生差异，micro/grpc 绑定无额外变化；构建/vet/86 包测试通过。

公开 facade 全量重生成无 diff，证明机械路径迁移与生成器输出一致。`go mod tidy` 清理旧间接依赖和过期 sum 后，`go mod tidy -diff` 为 0，`go mod verify` 通过。预检脚本将 compat/v3 中的历史模块名称注释纳入排除边界，最终根模块 `/v3` 残留为 0。

## 13. 发布前多进程验证发现的认证边界

真实 micro server 多进程验证中，MCP/API 的 HTTP Bearer 校验成功并不代表下游 RPC 已认证。公开 gateway 原始调用未启用 ServiceToken 时，registry 返回 401 An account is required。CLI `jsonGatewayClient` 现对 Call 和 Stream 显式追加 WithServiceToken，使用 gateway 进程配置的登录身份访问下游；HTTP Bearer 是 gateway 入口认证，不会自动透传为下游用户身份。

验证结果：MCP 发现 50 个工具并成功调用 Registry.ListServices；API 无 token 返回 401、带 token 成功 RPC；A2A Agent Card/message/send 和 agent list/stream 成功。

旧平台还存在两个部署限制：设置全局 CLI flags 时 server 的子命令参数转发会失败；默认 proxy 进程未监听 8081。本次通过未设置全局 flags 的基线 server 和 network proxy 8443 完成验证，参数顺序实验未保留，不能写成这些问题已修复。

旧插件验证不是全绿：redis/blocklist 通过，cockroach 无 Go package；其他插件暴露未使用 import、测试缺少 io、minio BlobStore.List 接口漂移和 sonic/Go 兼容问题。补验记录事实，不扩大为整个旧插件生态修复。dep-test 通过 proto 重生成、go_package、Go 1.26、v3.10.13 和 import alias 修复后全部编译通过。

## 14. 持续记录规范

每个后续切片至少记录：

```text
问题/背景：
决策与备选方案：
实际实现：
关键代码路径：
验证命令与结果：
未验证范围/限制：
对应提交：
可衍生文章主题：
```

原则：先记录事实，再提炼经验；模拟数据与真实网络验证分开；发现偏差时更新本文，不只更新完成状态。

## 15. 可衍生系列文章主题

1. 为什么我们选择“参考 v6 重构”，而不是直接依赖或全局重命名。
2. 固定上游快照 + Apache-2.0 PROVENANCE 的可维护复制模式。
3. 从双向适配器到公开 v6 facade：如何逐步淘汰转换层。
4. protoc-gen-micro 迁移中的 streaming、CloseSend 与 half-close。
5. proto 模型唯一化：errors/protorpc 重复注册的真正解法。
6. 设计一个类似 Windows 兼容模式的 Go `compat/v3` 包。
7. MCP/A2A 接入现有 micro server：为什么不能只用 mDNS。
8. legacy registry 的摘要、完整记录与 Node metadata 陷阱。
9. A2A SSE 的 `final:true`、任务恢复和推送 SSRF 防护。
10. Agent checkpoint 与人工审批：如何保证恢复时不重放副作用。
11. mock provider 能证明什么，真实 provider 还必须验证什么。
12. 从 `/v3` 到 `/v6`：Go module 主版本迁移的发布前检查清单。

## 15. 从内嵌快照到直接上游依赖

快照与上游公开类型混用会产生三类失败：Go `internal` 包访问限制、proto 重复注册，以及同名但不同包的 codec Frame 类型不兼容。最终结构是固定 `go-micro.dev/v6 v6.18.0`，facade 只做薄别名，compat 只做显式有限适配。

- errors：上游类型与描述符唯一化，复用上游 Error/Is/Append/HasErrors 方法。
- protorpc：上游 envelope 唯一化，legacy 使用旧 proto API，保留 wire 行为。
- codec：上游默认实现作为新路径默认；`codec/bytes` 直接别名上游，公开 Frame 显式转换，解决 raw JSON 的 `Data` 误编码。

`gen_v6_public_api.go` 通过 `go list -m` 从模块缓存获取源码。旧同步脚本已删除，迁移检查脚本额外阻止快照恢复和上游 replace。
