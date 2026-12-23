# go-micro v6 架构决策与迁移边界

> **架构更新（2026-12）**：本文记录的"固定上游快照"方案已废止。当前架构采用直接模块依赖 `go-micro.dev/v6 v6.18.0`，façade 为上游类型的薄别名。以 `micro-community-distribution-contract.md` 为权威。保留本文作为决策演变的历史记录。
>
> 记录战略选择、目标架构、上游治理、兼容边界和批次划分。状态见 `go-micro-v6-migration-status.md`；核心实现细节见 `go-micro-v6-engineering-journal.md`；AI 专题见 `go-micro-v6-ai-capabilities.md`。

## 1. 项目背景与核心判断

### 1.1 为什么参考 v6，而不是直接依赖 v6

> ⚠️ 本节为历史记录。最初选择固定上游快照以避免将契约绑定到上游；经过切片验证和迁移实践后，最终改为直接依赖 go-micro.dev/v6，以 facade 薄别名保持独立演进能力。

本仓库需要保持独立演进能力，同时吸收 go-micro v6 的公开 API、核心运行时和 AI 能力。

最初采用固定上游快照方案（现已废止）：

- 固定上游快照，选择性复制到本仓库。
- 公开 API 逐步对齐 v6，而不是长期维护一套自有 API 再加转换层。
- 迁移期保留旧实现，通过显式适配让新旧路径同时运行。
- AI 能力不是附加演示，而是一等目标：MCP、A2A、Agent、Web、Gateway/API 都需要公开包、行为测试和 CLI 入口。

这不是“把 `/v3` 字符串替换成 `/v6`”的工作。真正困难的是契约、生成代码、流式语义、服务发现和兼容边界。

### 1.2 平台服务的范围依据

已确认没有线上服务使用本仓库的 runtime/network/proxy/多租户 CLI 平台能力。因此可以为这些旧平台服务安排冻结和清理，但清理仍放在 Batch 4，不能在核心契约迁移期间混入大规模删除。

### 1.3 最终目标与当前事实

最终目标：

- 公开包结构与类型采用 go-micro v6。
- Go module 路径从 `github.com/micro-community/micro/v3` 迁到 `/v6`。
- 核心路径删除迁移期 `toV6Xxx` 转换与重复实现。
- 旧 API 的选择性兼容集中到独立 `compat/v3` 入口包。

当前事实：

- 根 module 路径已切换为 `/v6`；冻结的嵌套 legacy 模块仍可使用 `/v3`。
- 公开 v6 facade 已可用，但旧 `service/*` 实现仍存在。
- `compat/v3` 当前提供显式 `WrapClient/WrapServer/WrapRegistry` 与各服务注册函数；“仅 import 一个包即自动补全全部兼容能力”仍是 Batch 4 目标，不能当作已实现能力。
- 所有提交目前只在本地，未推送。

## 2. 总体架构：从适配旧契约到公开 v6 契约

### 2.1 迁移初期结构

```text
旧调用方
  ↓
service/client、service/server、service/registry
  ↕
internal/adapters/gmicro（迁移期适配）
  ↕
go-micro.dev/v6（固定 v6.18.0 模块依赖）
```

这一阶段用于证明上游实现可以在本仓库运行，但不切换默认实现。适配器只回答“行为是否等价”，不作为最终公开架构。

### 2.2 当前结构

```text
新调用方
  ↓
client / server / registry / codec / agent / gateway/* / web
  ↓
go-micro.dev/v6

旧调用方或旧平台服务
  ↓
compat/v3
  ↓
公开 v6 契约 ↔ legacy service/*
```

关键变化是公开包直接暴露 v6 类型。新代码不再以 `internal/adapters/gmicro` 为长期扩展点；新增兼容能力优先进入 `compat/v3`，并通过迁移调用方减少双向转换。

### 2.3 为什么不能一次性全局替换 import

以下问题都不能靠文本替换解决：

- 旧 `server.Stream` 与 v6 `server.Stream` 接口不同。
- 旧 client 的 `AuthToken` 与公开 client 的 `ServiceToken` 需要映射。
- proto 生成代码同时包含 client、server 和 endpoint metadata，重新生成 client 而不处理 server 会破坏注册点。
- 旧 registry 的列表结果、节点 metadata 和 endpoint 命名与新实现并不完全一致。
- codec proto 模型重复注册会在进程初始化时冲突。

因此采用“proto 与所属服务成对迁移、调用方自底向上迁移、每片全量测试”的顺序。

## 3. 上游代码治理与 Apache-2.0 合规

### 3.1 固定快照

- 来源：`go-micro.dev/v6@v6.18.0`。
- 位置：`go-micro.dev/v6`。
- 工具：`scripts/sync_gmicro_v6.py`。
- zip SHA-256：`c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45`。
- `--check` 用于校验工作树与同步清单一致。

固定快照的意义不是拒绝升级，而是让升级成为一次可审查、可 diff、可回滚的操作。

### 3.2 合规要求

- 随上游树保留 LICENSE。
- `PROVENANCE.md` 记录来源、版本、哈希、包清单和本地补丁。
- 直接依赖上游模块，不再保留内嵌上游实现；公开 facade 只做薄别名与转发。
- 根 LICENSE 的 Required Notice 继续保留。

### 3.3 依赖版本不能只照抄上游 go.mod

根模块已有 grpc 等依赖约束，Go Minimal Version Selection 会决定最终版本。本次根模块新增 `dario.cat/mergo` 与 OpenTelemetry 系列后，实际选中的 otel 版本为 `v1.47.0`，不能简单写成“完全等于上游声明版本”。技术文章应区分“上游声明”与“根模块 MVS 结果”。

## 4. compat/v3：兼容是有边界的产品能力

### 4.1 设计原则

兼容层类似“旧程序兼容模式”，目标是让明确支持的旧用法继续工作，而不是承诺所有内部实现永久兼容。

原则：

- 公开新代码只依赖 v6 类型。
- 旧 client/server/registry 通过显式 wrapper 接入。
- 通用 unary 与显式 streaming 分开处理。
- 每项兼容能力都有行为测试。
- Batch 4 已收敛为独立入口；wrapper 不修改全局状态，重复调用不覆盖用户显式配置。

### 4.2 当前支持范围

- `WrapClient`：请求、响应、stream、codec、CallOptions、ServiceToken。
- `WrapServer`：公开 unary handler 注册到 legacy server。
- `WrapRegistry`：Service/Node/Endpoint/Value 双向转换及 Watch。
- 各平台服务的显式流式注册适配，包括 Agent.StreamChat。

不承诺：旧内部结构、实验 API、任意自定义 wrapper 的完全等价，以及未测试的 streaming 组合。

### 4.3 单一入口与支持矩阵

唯一入口为 `github.com/micro-community/micro/v6/compat/v3`。package doc 汇总用法和支持范围；不增加 init/Enable 全局副作用。

| 类别 | 支持内容 |
|---|---|
| Unary | WrapClient、WrapServer、公开生成绑定、metadata、ServiceToken |
| Server streaming | Registry.Watch、Router.Watch、Broker.Subscribe、Events.Consume、Store.List、BlobStore.Read、Runtime.Logs、Runtime Build.Read、Agent.StreamChat |
| Client streaming | BlobStore.Write、Runtime Source.Upload |
| Bidirectional | proto/build Build |
| Registry | Service/Node/Endpoint/Value、Watch、legacy endpoint canonicalization |
| Raw JSON | codec/bytes Frame 的 request/response/stream 转换 |
| CallOptions | 非零 address/retries/timeouts 覆盖；零值继承 legacy 默认 |

不支持任意旧内部/实验 API、未显式适配的 streaming，以及与独立发布 micro/v3 模块的透明 Go 类型互换。

## 5. 后续批次与文章边界

Batch 3 已完成公开 AI facade、provider、MCP/A2A/API/Agent CLI、协议与 legacy 集成测试。真实 provider 仅提供门控测试且未执行；完整 micro server 多进程场景留作独立部署验收，不阻碍进入 Batch 4 设计评审，但不得作为已验证能力发布。

Batch 4 已按独立提交完成根模块工程迁移；发布前仍需处理旧插件补验、部署验收和版本决策。原计划中的关键边界：

- module `/v3` → `/v6`，包括 go.mod、所有 import、proto `go_package`、生成代码、发布配置与 tag。
- 核心删除迁移期 `toV6Xxx` 和重复旧实现。
- `compat/v3` 独立入口、幂等、不覆盖显式配置及兼容测试。
- 旧平台服务冻结/清理与构建发布回归；legacy service/runtime/network/proxy 已冻结，删除需独立引用与外部兼容证据。

这些内容不能混进一个“大爆炸重命名”提交。

### 4.4 原始上游 v5 兼容边界

原始 fork 上游是 `github.com/micro/micro`，与 `go-micro.dev` 框架线不同。原始上游 v5 已确认存在且源码可获取；v4 暂不做实现承诺。

当前 fork v3 与原始 v5 的证据对比：

- `service/registry/registry.go` 无差异，可复用 Registry 转换思路。
- `service/client/client.go` 主体接近，但 `DefaultRequestTimeout` 从 10 秒变为 1 分钟。
- v5 使用 `Network` 替代 `Proxy`，并移除 `Transport`、`DialTimeout` 等配置，不能盲目 alias client。

因此新增独立嵌套模块 `compat/v5`，使用真实 `github.com/micro/micro/v5@v5.0.0` 做互操作测试，不增加根 go.mod 依赖。当前支持 Registry、unary client/server/raw Frame 与 Registry.Watch server streaming；原始 v5 发布模块不含 mucp/http，实测使用其 grpc 实现。Router/Broker/Events/Store/Runtime/Build/Agent 的计划内 streaming 与 Network 映射已补齐，逐项证据见 `compat/v5/README.md`。其他 streaming 与无对应项的公共选项不作承诺。

## 6. 去快照后的 P0 处理结果

- errors：根 `proto/errors` 使用上游类型与描述符别名，复用上游方法，消除 `errors.MultiError` 重复注册。
- protorpc：根 `codec/protorpc` envelope 使用上游 Request/Response，legacy 使用旧 proto API，避免第二套注册和 wire 分叉。
- codec：新路径采用上游默认实现；`codec/bytes` 薄别名上游 Frame/Codec。公开与上游同名但不同包的 Frame 在 compat 显式转换，解决 `Data` 字段误编码。
- `scripts/check_v6_module_migration.py` 负责阻止快照恢复、上游 replace 和版本漂移。
