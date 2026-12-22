---
title: AI gateway 的共享 ServiceToken 与委托身份取舍
publish: draft
series: Micro v3 到 v6 重构系列
order: 5
---

# AI gateway 的共享 ServiceToken 与委托身份取舍

## 核心判断

共享 ServiceToken 可以让 AI gateway 快速接入现有服务，但它建立的是“可信内部出口”，不是多用户身份隔离。是否支持用户身份委托，应由部署信任域决定，而不是把入口 Bearer 误当成下游用户凭证。

## 当前身份链路

```text
调用者
  │ 入口 Bearer
  ▼
MCP / API gateway
  │ gateway 进程配置的 ServiceToken
  ▼
legacy AuthClient → 下游服务 AuthHandler
```

入口 Bearer 在 [`client/cli/ai/cli.go:41`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L41) 校验；下游 ServiceToken 在 [`:27`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/client/cli/ai/cli.go#L27) 启用。

这意味着不同入口用户可能共享同一个下游账号和权限。审计若只记录 ServiceToken，就无法回答“哪个入口用户触发了这次副作用”。

## 方案 A：可信内部共享身份

适用条件：

- gateway 部署在受控网络；
- 调用者属于同一信任域；
- 工具权限按 gateway 统一授予；
- 可以接受所有下游调用共享一个服务身份。

需要补齐的控制：

- 最小化 ServiceToken scope，而不是默认 admin；
- 入口 Bearer 安全存储与轮换；
- 审计同时记录入口身份、gateway 身份、工具、RunID 和结果；
- 对写操作使用工具白名单、scope、限流和审批；
- 明确文档：入口用户身份不会自动透传。

优点是实现简单、与现有 Auth 体系兼容，适合 alpha 和内部自动化。代价是不能提供按入口用户隔离的下游权限。

## 方案 B：用户身份委托

委托不是简单复制 Authorization header。一个可审查的设计至少需要：

| 问题 | 必要控制 |
|---|---|
| token 能在哪个服务使用 | audience 与目标服务约束 |
| 能执行哪些工具 | scope 交集与工具白名单 |
| 委托有效多久 | 短期 expiry、刷新与撤销 |
| 谁批准这次委托 | 用户同意或服务策略 |
| 如何防止重放 | nonce、绑定请求/会话或一次性交换 |
| 如何审计 | 入口 subject、委托 subject、gateway、下游资源和 RunID |

实现路径可以是受控 token exchange，也可以是可验证的委托凭证。两者都属于独立安全设计，不能作为发布前的小修补。

## 混淆代理风险

如果高权限 gateway 接受低权限用户的任意工具请求，并以共享 ServiceToken 执行，它就成为混淆代理：下游看到的是合法高权限账号，却无法区分原始调用者。

缓解方式不是只增加日志，而是：

1. 限制 gateway 的下游权限；
2. 按入口身份计算允许的工具集合；
3. 对敏感工具要求人工审批；
4. 必要时实施真正的用户委托；
5. 对跨信任域调用默认拒绝。

## 推荐的演进顺序

```text
Alpha：可信内部 gateway + 共享 ServiceToken
  ↓
补全入口/下游双身份审计与最小 scope
  ↓
真实 MCP/A2A 客户端和负向权限测试
  ↓
确有多用户需求时，专项设计委托 token
```

这个顺序避免在 alpha 中仓促实现委托认证，同时不牺牲未来演进空间。

## 发布前应该写清楚什么

- 当前定位是可信内部共享身份，不是多用户隔离。
- 入口 Bearer 与下游 ServiceToken 分别属于哪个信任域。
- 哪些工具只读，哪些可能产生外部副作用。
- 审计如何关联入口用户与下游调用。
- 公开部署前必须完成哪些额外安全设计。

## 结语

身份模型的选择不是“共享”与“委托”谁更先进，而是权限、信任和审计是否一致。对于当前 alpha，明确共享身份的适用边界，比隐含地承诺多用户安全更重要。

上一篇：[Agent checkpoint 与审批](04-agent-checkpoint-approval.md)。
返回：[系列导航](README.md)。
