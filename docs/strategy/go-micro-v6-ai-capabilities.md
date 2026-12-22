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

所有测试使用 mock provider，无外部模型请求。真实 provider 仍需环境变量门控验证，不能用 mock 结果替代真实网络验证。

### 1.4 Web

公开 Web 已验证 HTTP handler、SSE、静态目录和自签名 TLS。

需要保留的事实：当前上游 Web Options 仍保留对 upstream `micro.Service` 的依赖。通过显式 Registry 注入可以满足当前使用，但不能据此宣称“Web 已完全去除 root micro.Service 耦合”。该耦合仍是后续裁剪项。
