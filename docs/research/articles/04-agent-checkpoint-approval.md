---
title: Agent checkpoint/审批：恢复时如何避免重放副作用
publish: draft
series: Micro v3 到 v6 重构系列
order: 4
---

> **架构更新**：本文引用的 `internal/upstream/gmicro` 快照路径已迁移至直接依赖 `go-micro.dev/v6 v6.18.0`。对应源码在 `go-micro.dev/v6` 模块中。

# Agent checkpoint/审批：恢复时如何避免重放副作用

## 核心判断

Agent 的持久化目标不是“保存一段聊天记录”，而是保存执行状态，使进程恢复后能够继续正确工作，并且不重复已经完成的模型调用、工具副作用或人工审批。

## 三种状态不能混在一起

| 状态 | 权威与键 | 生命周期 |
|---|---|---|
| 会话 history | Agent session Store，history record | 随会话增长，可被检索和压缩 |
| 运行 checkpoint | `flow/<scope>`，key 为 run ID | 从 running 到 done、失败、暂停或恢复 |
| 审批决定 | run 内的 approval step/record | pending → approved/denied → resolved |

Checkpoint 接口在 [`agent/run/run.go:77`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/run/run.go#L77) 定义 Save/Load/Delete/List，Store 实现在 [`:96`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/run/run.go#L96) 设置 scope，并在 [`:111`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/run/run.go#L111) 按 run ID 写入。

会话则使用 [`agent/session.go:97`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/session.go#L97) 的 `[agentName,sessionID]` 哈希 scope。`session.go:15` 还明确指出：session ID 不是访问凭证，host 必须负责授权。

## 已完成运行的恢复不应再次调用模型

正确路径是：

```text
Ask → 持久化 done response → 进程重启
                              ↓
                    Resume(runID)
                              ↓
                 读取 response，不重新 Generate
```

本地测试通过新的 Agent 实例恢复同一 RunID，并断言模型调用次数保持为 1。这比只比较两次回复文本更重要：相同回答并不能证明没有副作用重放。

## 审批是一个持久状态机

以敏感工具为例：

1. 模型提出 ToolCall。
2. ApprovalFunc 返回 pending 和 approval ID。
3. Agent 保存 paused run，返回 PausedError。
4. 此时工具执行次数必须为 0。
5. 人工批准后，ResumeApproval 先保存决定，再执行精确保存的 ToolCall。
6. Agent 继续模型回合并完成 run。
7. 再次 Resume 已完成 run，不得再次执行工具。

公开入口见 [`agent/approval.go:55`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/approval.go#L55)。“先持久化决定，再产生副作用”是恢复安全的关键顺序。

## 约束主动执行的四种方式

[`agent/options.go`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/agent/options.go) 提供不同层面的约束：

- `MaxSteps`：一次 Ask 的工具执行总量。
- `LoopLimit`：同一工具与参数的重复次数。
- `Approval`：上下文感知、可持久恢复的审批。
- `MaxSpend`/`Budget`：付费工具与 x402 自动支付预算。

最后一组不是 LLM token 成本预算。真实模型 token、价格和延迟仍需 Provider 侧观测，不能从 mock 测试推断。

## 流式输出不改变恢复要求

Agent StreamAsk 可以发出 tool_start、tool_end、token、done；A2A 还需要用 `final:true` 的 status-update 告诉严格客户端何时终止读取。

流式协议改善的是交互体验，不替代 checkpoint。若客户端在工具完成后断线，恢复逻辑仍必须识别哪些步骤已完成。

## 还有哪些恢复问题没有自动解决

- Store 的备份与持久性决定 checkpoint 能否真正跨故障存活。
- 同一 session 的进程内串行化不等于跨实例分布式锁。
- checkpoint List 对损坏记录的可见性需要运维监控。
- 工具自身仍需幂等键或去重设计；框架不能为任意外部副作用提供事务保证。

## 结语

可靠 Agent 的基本单位是“可恢复执行”，不是“多轮聊天”。判断实现是否可靠，应检查副作用次数和持久化顺序，而不仅是最终文本是否一致。

上一篇：[Registry 与身份边界](03-ai-gateway-registry-identity.md)。
下一篇：[共享 ServiceToken 与委托身份取舍](05-gateway-identity-tradeoffs.md)。
