# go-micro v6 AI 能力与协议实践

> 记录 MCP、A2A、Agent、Web 的协议语义、安全边界、验证证据与未验证范围。CLI legacy 服务发现的完整技术背景见 `go-micro-v6-engineering-journal.md`。

## 1. AI 协议实现与验证要点

MCP、A2A 已通过 legacy registry/client 的真实后端 RPC 集成测试；测试会检查 MCP `isError`，避免把协议层成功误判为工具调用成功。

### 1.1 MCP

除基础 tools/list、tools/call 外，公开 API 已验证：

- Streamable HTTP：initialize、`Mcp-Session-Id`、notification 202、DELETE 会话。
- WebSocket `/mcp/ws`。
- Bearer/Auth provider、Scope、Audit。
- 每工具限流与熔断。
- stdio transport：通过 helper 子进程连接真实 stdin/stdout，完成 initialize、tools/list 和真实后端 tools/call。

stdio 仍直接绑定 `os.Stdin/os.Stdout`；当前使用子进程验证，没有为测试修改上游 transport 或宣称支持可注入 IO。

### 1.2 A2A

流式响应不是简单把完整 Task 重复发送。已验证事件序列：

1. working Task 快照，提供 task/context id。
2. 多个 `artifact-update`，使用 `append:true` 传增量文本。
3. `status-update`，使用 `final:true` 表示结束。

严格客户端依赖 `final:true` 终止读取。还验证了 tasks/get、tasks/resubscribe、`ErrStreamingUnsupported` 降级和推送通知。

Push URL 默认执行 SSRF 防护，loopback/private/link-local 等目标会被拒绝；测试通过显式策略放行受信任的 httptest receiver。不能为了让测试通过而默认放开 loopback。

### 1.3 Agent

已验证的不是单一 mock Ask，而是生命周期：

- checkpoint 跨实例 Resume 不重复调用模型。
- 审批暂停时工具执行次数为 0；批准恢复后只执行一次。
- 已完成运行再次 Resume 不重放副作用。
- StreamAsk 发出 tool_start/tool_end/token/done。
- Session 历史、搜索与列表。
- legacy server 上的显式 Agent.StreamChat 适配，以及 `micro agent stream` 的实际流式输出。

常规测试使用 mock provider，无外部模型请求。公开 agent 会通过 blank imports 注册全部内置 provider；直接使用 model.New 的用户也可以显式 blank import 公开 model/openai、model/anthropic 等子包，已验证 11 个 provider 的公开注册。

`model/live_provider_test.go` 提供真实 provider 门控：只有同时设置 `MICRO_TEST_LIVE_PROVIDER` 和 `MICRO_TEST_LIVE_MODEL` 才启用，可选 `MICRO_TEST_LIVE_API_KEY` 与 `MICRO_TEST_LIVE_BASE_URL`。默认全量测试跳过该用例；目前没有执行外部模型请求，不能用 mock 或 skip 结果替代真实网络验证。

### 1.4 Web

公开 Web 已验证 HTTP handler、SSE、静态目录和自签名 TLS。

需要保留的事实：当前上游 Web Options 仍保留对 upstream `micro.Service` 的依赖。通过显式 Registry 注入可以满足当前使用，但不能据此宣称“Web 已完全去除 root micro.Service 耦合”。该耦合仍是后续裁剪项。

## 2. 多进程部署验证

使用独立 micro server、MCP/A2A/API gateway 和临时 Agent 服务完成验证：

- MCP tools/list 发现 50 个工具，tools/call 调用 Registry.ListServices 成功。
- API /rpc 无 Bearer 返回 401，带 Bearer 和进程 ServiceToken 后 RPC 成功。
- A2A Agent Card 和 message/send 返回临时 Agent 的真实回复。
- `micro agent list` 与 `micro agent stream` 成功。

入口 Bearer 与下游身份是两层：CLI gateway client 对 Call/Stream 启用 ServiceToken，使用 gateway 进程配置的登录身份；不会把入口 Bearer 自动透传为下游用户身份。

已知旧平台限制：全局 CLI flags 的子命令转发问题和默认 8081 proxy 未监听问题仍存在；本次使用基线 server 与 network proxy 8443 验证。
