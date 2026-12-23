---
title: 从 v3 到 v6：为什么不能只做模块路径替换
publish: draft
series: Micro v3 到 v6 重构系列
order: 1
---

> **架构更新**：本文引用的 `internal/upstream/gmicro` 快照路径已迁移至直接依赖 `go-micro.dev/v6 v6.18.0`。对应源码在 `go-micro.dev/v6` 模块中。

# 从 v3 到 v6：为什么不能只做模块路径替换

## 核心判断

把 `go.mod` 中的 `/v3` 改成 `/v6` 只需要一行；把公开契约、生成代码、运行时实现、兼容边界和 AI 能力迁到 v6，则是一项所有权重构。真正需要控制的不是字符串数量，而是不同模块、不同协议和不同数据生命周期之间的隐式假设。

固定源码基线为 [`378d8635`](https://github.com/micro-community/micro/tree/378d8635cd22347a70ce6b84e30aa423ca34646b)。

## 一行替换掩盖了五类问题

### 1. 同名类型不等于同一 Go 类型

`micro/v3/client.Client` 与 `micro/v6/client.Client` 即使方法完全相同，也属于不同包路径。旧 server stream 与公开 v6 stream 的接口还存在真实差异，不能通过 import 替换获得二进制或源码兼容。

生成代码进一步放大问题：proto 重新生成 client 后，旧 server 注册点也必须同步迁移，否则项目会在 handler 类型、endpoint metadata 或 streaming 方法上断裂。

### 2. protobuf 模型需要唯一所有者

复制 errors/protorpc 后，同一 proto 模型若由两个 Go 包分别注册，进程初始化可能发生重复注册。解决方式不是关闭检查，而是确定 canonical 模型：公开 `codec/protorpc` 持有实现，旧路径保留兼容 wrapper，上游树通过同步补丁复用同一模型。

### 3. raw JSON 不是普通结构体

公开 AI gateway 使用 `codec/bytes.Frame` 传原始 JSON，legacy mucp 只对 legacy `util/codec/bytes.Frame` 做 raw body 特判。两种 Frame 名称相同，但直接跨层传递会被 JSON codec 编码成带 `Data` 字段的对象，后端自然无法识别。

### 4. 默认选项也有语义

公开 CallOptions 的零值通常表示“未设置”。如果兼容层把它无条件覆盖到 legacy client，`RequestTimeout=0` 会让没有 context deadline 的调用立即超时。因此零值必须继承 legacy 默认，非零选项才执行覆盖。

### 5. 根模块不是整个仓库

根模块迁移不能自动覆盖插件、Cells 和 dep-test 等嵌套模块。它们拥有独立 `go.mod`、依赖版本和生成器契约。一次全仓库文本替换只会把这些差异隐藏到发布之后。

## 迁移架构经历了三次变化

```text
阶段一：证明行为
legacy 调用方 ↔ 迁移期适配器 ↔ 固定上游实现

阶段二：建立公开契约
新调用方 → 公开 v6 facade → 固定上游实现
旧调用方 → compat/v3 → legacy 基础设施

阶段三：收敛所有权
公开 v6 API + compat/v3 支持矩阵
核心删除迁移期 toV6Xxx，旧平台独立冻结
```

上游实现固定在 [`internal/upstream/gmicro`](https://github.com/micro-community/micro/tree/378d8635cd22347a70ce6b84e30aa423ca34646b/internal/upstream/gmicro)，同步脚本在 [`scripts/sync_gmicro_v6.py:23`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/scripts/sync_gmicro_v6.py#L23) 固定 v6.18.0，并在 [`:27`](https://github.com/micro-community/micro/blob/378d8635cd22347a70ce6b84e30aa423ca34646b/scripts/sync_gmicro_v6.py#L27) 固定 zip SHA-256。这让升级成为一次可 diff 的审查，而不是隐式跟随上游。

## 为什么按批次推进

| 批次 | 解决的问题 | 不能混入的内容 |
|---|---|---|
| 固定快照与切片 | 上游闭包能否在本仓库运行，行为是否可比 | 默认实现全量切换 |
| 公开 facade 与 proto | 新代码能否直接使用 v6 类型 | 大爆炸删除 legacy |
| AI 能力与 CLI | MCP/A2A/API/Agent 是否能接入当前 registry/client | 真实 Provider 未验证却宣称可用 |
| 主版本与兼容收敛 | `/v6`、生成器、发布配置、核心旧适配删除 | 旧插件无差别升级 |

这种拆分的价值在于每次失败都能定位到一个契约层，而不是在数千处替换之后同时面对编译、协议和数据问题。

## 验证应该证明什么

本地验收覆盖根构建、vet、86 个测试包、模块校验，以及上游 272 文件、76 包一致性检查。这些结果证明固定提交中的根模块和已测兼容路径可用。

它们不证明：

- 所有旧插件已经 v6-ready；
- 真实模型 Provider、支付和生产服务已验收；
- 默认 8081 proxy 和全局 flags 转发问题已经修复；
- 数据备份与跨记录事务自动成立。

## 结语

模块主版本迁移的完成线不是“代码里搜不到 `/v3`”，而是公开契约、数据所有者、兼容承诺和发布证据都能独立解释。字符串替换只是最后一个机械步骤。

下一篇：[显式兼容层、streaming 与支持矩阵](02-compat-v3-design.md)。
