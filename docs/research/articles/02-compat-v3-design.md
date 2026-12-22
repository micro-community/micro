---
title: compat/v3：显式兼容层、streaming 与支持矩阵
publish: draft
series: Micro v3 到 v6 重构系列
order: 2
---

# `compat/v3`：显式兼容层、streaming 与支持矩阵

## 核心判断

兼容层不应承诺“所有旧代码自动继续工作”。更可持续的目标，是把明确支持的旧基础设施通过单一入口接入公开 v6 API，并把不支持的组合写成边界，而不是留给使用者在生产中发现。

## 为什么选择显式 wrapper

`compat/v3` 提供 `WrapClient`、`WrapServer`、`WrapRegistry` 和服务专用 Register 函数。它没有 init-time 全局改写：import 不替换默认实现、不启动服务，也不覆盖用户配置。

这带来两个直接收益：

1. 兼容能力只在组合边界生效，核心代码不依赖迁移期全局状态。
2. 每项能力都能独立测试和回滚，支持矩阵可以转化为发布契约。

```go
cli := compatv3.WrapClient(legacyclient.DefaultClient)
reg := compatv3.WrapRegistry(legacyregistry.DefaultRegistry)
```

实现入口见 [`compat/v3/client.go:15`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/compat/v3/client.go#L15) 和 [`compat/v3/registry.go:59`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/compat/v3/registry.go#L59)。

## Unary 与 streaming 必须分开

Unary 调用通常只需要请求、响应、metadata 和错误映射。Streaming 还包含：

- 初始请求由谁读取；
- Send/Recv 的具体消息类型；
- client 与 server stream 接口差异；
- half-close 和连接释放时机；
- EOS、错误和接收侧关闭顺序。

因此通用 `WrapServer` 只承担明确的 unary 路径，streaming 使用服务专用适配。

| 类型 | 已覆盖示例 |
|---|---|
| Server streaming | Registry.Watch、Router.Watch、Broker.Subscribe、Events.Consume、Store.List、Runtime.Logs、Agent.StreamChat |
| Client streaming | BlobStore.Write、Runtime Source.Upload |
| Bidirectional | proto/build Build |

## CloseSend 是恢复语义，不是细节优化

client-streaming 的 `CloseAndRecv` 表示“发送完成，但还要接收响应”。直接调用完整 `Close()` 可能连接收侧一起关闭。

legacy mucp 的 half-close 实现在 [`service/client/mucp/stream.go`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/service/client/mucp/stream.go) 中发送 EOS，同时保留接收侧。这个行为使 Store Blob Write、Runtime Source Upload 等调用能够通过兼容层完成。

```go
// 语义，不是完整实现
sendEOS()
// 不关闭 receive side，不立即释放连接
```

测试如果只验证“流建立成功”，无法证明 CloseAndRecv 正确；必须实际发送多帧、half-close，再读取最终响应。

## 三个容易漏掉的兼容缺陷

### Raw Frame 双向转换

兼容 client 需要在 NewRequest、Call response、stream Send/Recv 中转换公开与 legacy Frame。否则请求被编码为 `{"Data":...}`，响应也无法按原始 JSON 返回。

### 零值继承默认值

[`compat/v3/client.go:73`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/compat/v3/client.go#L73) 的选项转换只在非零/非空时覆盖 legacy 配置。兼容层因此不会把“未设置”解释为“禁用超时”。

### Endpoint 名称规范化

legacy registry 常见 `Alert_ReportEvent`，公开 RPC 需要 `Alert.ReportEvent`。`WrapRegistry` 将 legacy 生成绑定格式转换为公开 canonical 名称，保证 MCP 发现和 RPC 调用使用同一契约。

## 为什么测试必须检查业务结果

MCP 后端 RPC 失败时，HTTP 和 JSON-RPC 外层仍可能成功，只是 `result.isError=true`。因此以下断言不够：

```text
HTTP 200
JSON-RPC error == nil
content 非空
```

还必须检查 `isError` 和后端返回内容。否则“协议成功返回错误”会被误记成集成测试通过。

## 支持矩阵就是发布边界

`compat/v3` 不承诺：

- 任意旧内部或实验 API；
- 未显式适配的 streaming；
- 与独立发布 micro/v3 模块的透明 Go 类型互换；
- 任意自定义 wrapper 的完全行为等价。

这些限制不是兼容层的缺陷，而是避免维护成本无限扩张的必要设计。新增兼容能力应遵循“明确用例 → 显式适配 → 正负向测试 → 更新矩阵”，而不是把旧实现重新散布到核心路径。

上一篇：[为什么不能只做模块路径替换](01-v3-to-v6-migration.md)。
下一篇：[Registry 与身份边界](03-ai-gateway-registry-identity.md)。
