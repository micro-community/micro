---
title: MCP/A2A 接入现有 micro server：Registry 与身份边界
publish: draft
series: Micro v3 到 v6 重构系列
order: 3
---

> **架构更新**：本文引用的 `internal/upstream/gmicro` 快照路径已迁移至直接依赖 `go-micro.dev/v6 v6.18.0`。对应源码在 `go-micro.dev/v6` 模块中。

# MCP/A2A 接入现有 micro server：Registry 与身份边界

## 核心判断

AI gateway 能否启动，不等于它接入了当前微服务体系。真正需要回答的是：它从哪个 Registry 发现服务、以什么身份调用下游、入口认证与下游授权是否被错误地当成同一件事。

## 为什么不能只用默认 mDNS

MCP 要暴露的是当前 `micro server` 中的服务，A2A 要发现的是同一 Registry 中的 Agent。如果 gateway 使用另一套默认 mDNS，它可能正常监听端口，却得到一份空目录。

当前接线是：

```text
micro mcp / micro a2a / micro api
              ↓
compat.WrapRegistry(legacy registry)
compat.WrapClient(legacy client)
              ↓
公开 MCP / A2A / API gateway
              ↓
当前 micro server 的服务与认证体系
```

CLI 装配位于 [`client/cli/ai/cli.go:55`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L55)。Registry 的权威没有转移到 gateway；MCP 工具目录和 A2A Agent Card 都只是 Projection。

## 服务发现还有三个细节

### ListServices 不够

legacy Registry 的列表结果可能只有摘要。识别 Agent 需要再调用 GetService 获取完整记录。

### metadata 可能在 Node 上

公开实现常把 `type=agent` 放在 Service metadata，legacy server 则可能写在 Node metadata。发现逻辑需要同时检查两者，并兼容 `agent=v1`。

### Endpoint 名称需要规范化

发现结果中的 `Alert_ReportEvent` 必须转换成公开 RPC 使用的 `Alert.ReportEvent`。只验证公开 memory Registry 无法暴露这些 legacy 差异，因此集成测试必须覆盖真实 legacy 服务。

## JSON 与 ServiceToken 是两条独立边界

[`client/cli/ai/cli.go:22`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L22) 在 NewRequest 上强制 JSON content-type，避免 raw Frame 被错误编码。

同一文件在 [`:27`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L27) 和 [`:32`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L32) 为 Call/Stream 启用 ServiceToken。

```go
// 简化后的 CLI client 语义
NewRequest: 强制 application/json
Call:       启用 ServiceToken
Stream:     启用 ServiceToken
```

legacy AuthClient 只有在 AuthToken 选项启用时才注入 Authorization，见 [`util/wrapper/wrapper.go:41`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/util/wrapper/wrapper.go#L41)。服务端 AuthHandler 在 [`:75`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/util/wrapper/wrapper.go#L75) inspect token、构造资源并验证权限。

因此：

> HTTP Bearer 只证明调用者可以进入 gateway；ServiceToken 决定 gateway 以什么身份访问下游。

## MCP 的错误返回需要业务断言

MCP 工具调用失败可能仍是 HTTP 200 和 JSON-RPC result，只是 `isError=true`。测试若只检查外层 error，会漏掉下游 401、超时和工具执行失败。

多进程验证中，入口 Bearer 已通过但下游返回 401，正是因为最初缺少 ServiceToken。修复后，MCP 能发现 50 个工具并真实调用 Registry.ListServices；API 也能在 Bearer 校验后完成 RPC。

这里的“50”是该次本地部署的目录规模，不是性能或容量指标。

## A2A 的信任边界不止发现

A2A push notification 会请求外部 callback URL。默认策略在 [`gateway/a2a/pushsecurity.go:32`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/gateway/a2a/pushsecurity.go#L32) 执行 SSRF 防护，并在 [`:214`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro/gateway/a2a/pushsecurity.go#L214) 检查 callback。

自定义 `AllowPushURL` 是 operator 显式接管信任决策，不应被当成“关闭安全检查”的便捷参数。测试需要同时证明：默认拒绝 loopback，受控 allowlist 能放行测试 receiver。

## 部署证据也有边界

本地多进程已验证 MCP、API、A2A 和 Agent RPC，但使用 8443 network proxy。默认 8081 proxy 未监听、全局 flags 转发问题仍存在，不能写成完整平台问题全部清零。

## 结语

AI gateway 的核心不是多监听几个端口，而是把发现、身份和副作用接回正确的权威系统。Registry 决定“能调用什么”，下游 Auth 决定“是否有权调用”，gateway 入口只决定“谁可以使用这个出口”。

上一篇：[`compat/v3` 设计](02-compat-v3-design.md)。
下一篇：[Agent checkpoint 与审批](04-agent-checkpoint-approval.md)。
