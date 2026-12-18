# 参考 go-micro v6 正式重构方案（阶段二）

## 1. 状态与结论

- 切片验证阶段已完成：`spike/v6-slice/` 现有 76 个包、271 个非测试 Go 文件、47,959 行上游代码（v6.18.0），8 个端到端测试全部通过（core RPC、gateway/api、gateway/mcp、gateway/a2a、web/SSE、agent mock provider、A2A Gateway 注册发现）。
- 自动化搬运已验证：`scripts/sync_gmicro_v6.py` 可按固定 zip + 包闭包重现全部文件；`--check` 校验 `273 files match (76 packages)`。
- 正式阶段原则：**不直接依赖 `go-micro.dev/v6`；不整体 fork v6；不整体拷贝 CLI/TUI；公开契约由本仓库定义；上游代码作为隔离的实现细节，按批次适配、可回滚。**

## 2. 目标与非目标

### 目标

1. 保留本仓库现有 `service/*` 对外契约，将上游实现放到隔离的 internal 子树，通过适配层逐步接入。
2. 把 AI 能力层（HTTP gateway、MCP、A2A、Web/SSE、Agent runtime）作为可插拔能力纳入目标架构。
3. 建立可重复的同步、来源清单、许可证合规与补丁登记机制。
4. 每个批次都能独立编译、测试、回滚；默认行为在验证完成前不变。

### 非目标

- 不迁移 `cmd/micro` 全量 CLI/TUI（依赖闭包约 119 包 / 71k 行、34 个外部模块根，含 TUI/消息队列/存储重依赖）。
- 不在本阶段引入真实模型 provider 的在线调用测试（需要 API Key；用 mock provider / 可选环境变量门控）。
- 不做一次性大爆炸替换；默认 client/server 的切换放到 Batch 2 并通过开关控制。
- `v6.18.0` 没有顶层 `app` 包；`app` 能力随上游后续版本单独评估。

## 3. 目标目录边界（建议）

```text
service/...                         # 本仓库公开契约层，保持稳定；业务只依赖这一层
internal/upstream/gmicro/           # 由 sync 脚本生成的固定快照（仅允许 import 改写；禁止手改业务逻辑）
  LICENSE / PROVENANCE.md
internal/adapters/gmicro/           # 新增：把上游实现适配到现有 service/* 契约的适配器
internal/ai/                        # 新增：AI 能力层的自有适配（gateway API/MCP/A2A、web、agent）
scripts/sync_gmicro_v6.py           # 固定版本同步/来源清单/一致性校验工具
spike/v6-slice/                     # 正式验收前保留作对照；验收后删除
```

- 目录名推荐 `internal/upstream/gmicro`（内部实现，不构成公共 API），import 前缀为 `github.com/micro-community/micro/v3/internal/upstream/gmicro`。
- 生成树只允许两类改动：import 路径改写（脚本自动完成）、登记在 `PROVENANCE.md` 的极少功能性补丁。

## 4. 首批迁移目标（Batch 1，建议先做）

**目标**：把同步树纳入根模块并完成核心契约适配验证，不切换默认实现、不改变现有行为。

任务清单：

1. **落地正式上游子树**
   - 使用脚本生成到 `internal/upstream/gmicro`：`scripts/sync_gmicro_v6.py --zip <v6.18.0.zip> --dest internal/upstream/gmicro --module-path github.com/micro-community/micro/v3/internal/upstream/gmicro`
   - 保留 `LICENSE` / `PROVENANCE.md`，并把 `--check` 校验纳入本地验收命令（CI 可按缓存的 zip 执行）。
2. **根模块依赖变更（仅批准的两组）**
   - `go.mod` 增加 `dario.cat/mergo` 与 `go.opentelemetry.io/otel` 系列（与 v6.18.0 对齐，建议 `otel v1.44.0`）；不引入模型 SDK、消息队列、存储客户端等新依赖。
   - 验收：根模块 `go build ./...`、`go vet ./...`、`govulncheck ./...` 通过，依赖 diff 仅包含批准模块。
3. **核心契约适配层 `internal/adapters/gmicro/`**
   - 先做 `client` / `server` / `transport` / `codec` / `registry` 适配：把现有 `service/client`、`service/server`、`service/registry`、`util/codec` 的请求/选项/类型转换为上游 v6 实现所需的类型。
   - 重点差异：本仓库 codec 在 `util/codec`，上游在 `codec`；本仓库 `service/registry.Service/Node/Endpoint` 与上游类型需显式转换；options 结构不同。适配器必须完整封装这些差异，不把上游类型泄漏进公开契约。
   - 仅提供显式构造函数（opt-in），不修改 `client.DefaultClient`、`server.DefaultServer` 等默认值。
4. **一致性与对比测试**
   - 用本仓库公开 `service/client` / `service/server` 接口 + 新适配器跑与 spike 相同的 Greeter 端到端 RPC（memory registry + HTTP transport）。
   - 对关键行为做新旧实现对比测试（请求/响应、错误、超时、流基线）；测试必须离线可跑。
5. **验收标准**
   - 根模块与新增适配测试全绿；`go vet ./...` 零告警；`govulncheck` 模块漏洞仍为 0。
   - `scripts/sync_gmicro_v6.py --check` 通过；无未登记的上游修改；LICENSE/Required Notice 保留。
   - 回滚方式：删除新增 internal 目录与依赖改动即可，不影响现有服务。
   - 规模建议控制在：新增目录 + `go.mod/go.sum` + 少量适配/测试文件；不改公开 API。

## 5. Web 与 AI 能力层的解耦设计

- 问题：上游 `web` 的 `options.go`、`service.go` 直接 import 根包 `go-micro.dev/v6`（默认 `micro.NewService`），导致 web 闭包连带 root micro + agent + 12 个 model provider。
- 正式方案：**不让 web 依赖上游根包**。
  - 方案 A（推荐）：以 v6 的 service/SSE 设计为参考，在本仓库 `internal/ai/web` 或公开 `service/web` 内实现自有 web 服务层，只依赖本仓库 registry/logger/context 契约；保留 SSEBroadcaster 行为兼容测试。
  - 方案 B（备选）：局部修改上游 web 使其接受最小 `Runtime` 接口而非 `micro.Service`，修改必须登记补丁点并降低后续同步成本。
- AI 能力适配（后续 Batch 3）：
  - `gateway/api`、`gateway/mcp`、`gateway/a2a`：保留上游协议实现（MCP/A2A handler/resolver），通过自有适配器接入本仓库 registry/client；上游 `cmd/micro` 的模板/鉴权/CLI 接线不复用，自研薄层。
  - `agent`：复用上游 runtime（会话/工具/审批/checkpoint 等），模型 provider 通过本仓库注册/插件边界接入；真实 provider 调用用环境变量门控，CI 用 mock provider。
  - 优先补齐未验证能力：MCP 的 SSE/Streamable HTTP/WebSocket/stdio、鉴权/Scope/限流/熔断、A2A message/stream 与 push、web TLS/静态目录等，逐项测试后再切换默认路径。

## 6. 后续批次概览

| 批次 | 内容 | 切换方式 | 主要验收 |
|---|---|---|---|
| Batch 1 | 正式上游子树 + 核心契约适配（opt-in）+ 对比测试 | 不切换默认 | 根构建/vet/vuln 干净；适配测试通过；可一键回滚 |
| Batch 2 | 默认实现切换（client/server/registry/transport/codec） | 环境变量/开关灰度，可回退旧实现 | 对比矩阵全绿、并发/超时/错误路径、集成测试 |
| Batch 3 | AI 能力层适配（MCP/A2A/API gateway、web 解耦、agent provider 插件）+ CLI 薄封装设计 | 新包/显式启用 | 各协议端到端与安全测试、mock/真实 provider 门控 |
| Batch 4 | 旧的未使用平台服务冻结/移除与依赖清理 | 删除/归档前先确认无调用 | 代码面减少、go.mod 精简、构建/测试稳定 |

## 7. 同步、许可证与补丁治理

- **固定来源**：`go-micro.dev/v6@v6.18.0`，zip SHA-256 `c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45`；脚本默认校验该哈希。
- **同步命令**：见 `scripts/sync_gmicro_v6.py --help`；`--check` 用于确认工作树与清单一致。
- **许可证合规（Apache-2.0）**：必须随生成树保留上游 `LICENSE`、保留版权与许可声明、在 `PROVENANCE.md` 记录版本/哈希/包清单/修改说明；上游未来出现 `NOTICE` 时需一并保留；根 `LICENSE` 的 Required Notice 继续保留。
- **功能补丁**：上游生成树默认禁止功能修改；确需修改时逐文件记录到 `PROVENANCE.md` 的补丁清单并最小化，便于下次升级对比。
- **升级流程**：更新脚本中的 VERSION/SHA/RELEASE_DATE → 生成到临时目录 → diff 与测试 → 评审后替换 → 跑 `--check` 与根测试。
- **频率**：按上游 release 或每季度评估；优先 cherry-pick 安全修复与 Go 兼容性更新。

## 8. 依赖与风险

| 风险 | 影响 | 缓解 |
|---|---|---|
| 适配层类型/语义转换遗漏 | 公开契约行为不一致 | Batch 1 只做 opt-in；对比测试覆盖；Batch 2 开关灰度 |
| `internal/upstream/gmicro` 纳入根模块带来编译面扩大 | 根构建时间/依赖增加 | 仅批准模块；`go list`/govulncheck 检查；必要时保留独立子模块过渡 |
| 上游快速演进导致同步冲突 | 维护成本上升 | 固定快照 + 最小改动登记 + 定期升级评审；高 churn 的 AI 协议层只保留最小实现 |
| Web 强耦合 root micro | 依赖闭包膨胀（agent + providers） | 按第 5 节自研/最小接口解耦，不整体引入 root 依赖 |
| Apache-2.0 合规遗漏 | 法务/分发风险 | 生成器强制带 LICENSE/PROVENANCE；PR 检查清单 |
| 旧平台服务长期保留 | 维护面大、依赖重 | Batch 4 在确认无生产使用后冻结/移除 |

## 9. 需要确认的决策点（进入 Batch 1 前）

1. 目录边界是否采用 `internal/upstream/gmicro`（生成树）+ `internal/adapters/gmicro`（适配层）？
2. 是否批准根 `go.mod` 新增 `dario.cat/mergo` 与 `go.opentelemetry.io/otel` 系列依赖（用于正式纳入上游子树）？
3. Batch 1 范围是否按第 4 节执行：只做 opt-in 核心适配与离线对比测试，不切换默认实现？

确认后即可开始 Batch 1 代码改造；未确认前不改动根模块依赖与公开接口。
