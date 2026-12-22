---
title: Micro v3 到 v6 重构系列
publish: draft
---

# Micro v3 到 v6 重构系列

本系列面向框架维护者、架构师和高级 Go 开发者，讨论一次从 Micro v3 公开契约到 go-micro v6 的选择性重构。文章不把迁移简化成模块路径替换，也不把本地测试写成生产验收。

## 阅读顺序

1. [从 v3 到 v6：为什么不能只做模块路径替换](01-v3-to-v6-migration.md)
2. [`compat/v3`：显式兼容层、streaming 与支持矩阵](02-compat-v3-design.md)
3. [MCP/A2A 接入现有 micro server：Registry 与身份边界](03-ai-gateway-registry-identity.md)
4. [Agent checkpoint/审批：恢复时如何避免重放副作用](04-agent-checkpoint-approval.md)
5. [AI gateway 的共享 ServiceToken 与委托身份取舍](05-gateway-identity-tradeoffs.md)

## 统一证据基线

- 源码固定提交：[`378d8635cd22347a70ce6b84e30aa423ca34646b`](https://github.com/micro-community/micro/tree/378d8635cd22347a70ce6b84e30aa423ca34646b)。
- 工程研究：[`../architecture-research.md`](../architecture-research.md)。
- 版本状态：`v6.0.0-alpha.1` 预览准备，不代表稳定版发布。
- 所有文章均为草稿，未进入公开发布流程。

## 证据标签

| 标签 | 含义 |
|---|---|
| 源码确认 | 固定提交中的实现 |
| 测试设计 | 测试期望固定的行为，不等于已执行 |
| 本地实测 | 当前研究和迁移过程中实际执行的本地测试 |
| 外部验收 | 真实 Provider、客户端、部署或生产验证；未完成时明确标注 |

系列不引用虚构业务指标，不将 mock Provider 结果写成真实模型结果，也不将根模块测试通过外推为所有嵌套插件通过。
