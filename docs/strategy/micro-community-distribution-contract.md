# micro 社区发行版：上游依赖、扩展边界与版本兼容契约

> 状态：目标契约与迁移基线；本机迁移后状态见文末验证记录，不代表已提交、推送或发布。
>
> 基线：`master`，`378d8635cd22347a70ce6b84e30aa423ca34646b`；当前迁移后工作树已移除 `internal/upstream/gmicro`，`go.mod` 直接依赖 `go-micro.dev/v6 v6.18.0`，无 replace。
>
> 上游基线：`go-micro.dev/v6 v6.18.0`。迁移第一步应保持该版本不变，先消除仓库结构分叉，再单独评估上游升级。

## 1. 定位

micro 社区版是 **go-micro 的社区发行版与扩展生态**：

- 完整开放上游 Service、Agent、Model、RPC、Gateway 等公开能力。
- 在平台装配、CLI、部署、插件、安全基线、验证和文档方面提供社区扩展。
- 持续跟踪上游正式发布版本，不维护第二个框架，不通过复制实现与上游竞争。
- 上游 go-micro 和 mu 均保持独立；本仓库不修改上游，也不把 mu 的产品行为并入框架层。

社区价值是帮助架构师、开发者、技术安全和运维角色在上游基础上完成工程落地，而不是重新定义上游核心抽象。

## 2. 所有权与非目标

### 2.1 上游拥有

- Service / Agent / App 抽象与生命周期。
- client/server、RPC、codec、transport、selector。
- registry、broker、store、config、cache、auth、events 接口与默认实现。
- model provider、Agent harness、memory、checkpoint、approval。
- API/MCP/A2A Gateway、上游 CLI 和代码生成器。

上游公开类型与行为语义以 `go-micro.dev/v6` 为权威。micro 不静默改变同名上游接口的含义。

### 2.2 micro 社区拥有

- 社区二进制、平台服务装配、部署与运维入口。
- 平台管理、诊断、安全和生态 CLI 扩展。
- 外部基础设施插件、参考架构、生产 profile 和一致性验证。
- 现有 `github.com/micro-community/micro/v6` facade 的源码兼容。
- `compat/v3` 中明确列出支持范围的 legacy 适配。
- 上游升级、插件兼容矩阵、发布说明和迁移指南。

### 2.3 非目标

- 不 fork 或复制整套 go-micro 后继续独立演进。
- 不另写一套 Agent、Model、MCP/A2A Gateway 来替代上游默认能力。
- 不依赖上游 `internal/` 包、未导出符号或私有执行顺序。
- 不承诺任意 v3/v6 类型自动互换，不承诺未测试的 legacy 行为。
- 不在本次结构调整中顺带重设计或删除全部旧平台服务。

## 3. 目标依赖结构

```text
go-micro.dev/v6（固定发布版本，无 replace、无本地修改）
        ↑
micro/v6 公开 facade（薄类型别名与函数转发）
        ↑
compat/v3、生成的平台 proto、legacy 服务客户端、AI CLI
        ↑
micro 平台服务、社区 CLI、部署与插件扩展
```

同时允许用户直接导入 `go-micro.dev/v6`。facade 是兼容入口，不应成为隐藏上游能力或迫使用户经过社区层的强制网关。

长期不得保留 `internal/upstream/gmicro` 作为第二份上游实现。

## 4. 扩展边界决策顺序

每项社区能力按以下顺序选择实现方式：

| 级别 | 方式 | 适用场景 | 契约要求 |
|---|---|---|---|
| E1 | options、interface、wrapper、middleware | 鉴权、审计、身份传递、配额、限流、观测 | 只依赖上游公开扩展点 |
| E2 | 实现公开接口并注入组件 | Registry、Store、Broker、Model、Memory、Checkpoint | 组件级替换，运行上游契约测试 |
| E3 | 独立服务、适配器或协议组合 | 平台控制面、新协议、部署与运维 | 进程/协议边界清晰，不进入上游内部 |
| E4 | 社区拥有的同契约替代组件 | 必须改变组件内部行为且公开接口可保持稳定 | 独立命名、独立维护、明确与上游的差异 |
| E5 | 最小范围复制上游实现 | 无公开扩展点且重新实现成本显著不合理 | 例外审批、许可证与来源清单、同步责任、退出条件 |

禁止以 `replace` 指向长期 fork、`go:linkname`、反射修改私有状态或复制整个上游目录来绕过该顺序。

新增代码默认只能选择 E1–E3；E4/E5 必须在设计文档中记录原因、维护责任和兼容验证。

## 5. 上游版本与兼容契约

### 5.1 版本策略

- `go.mod` 固定上游精确版本；首次迁移使用 `v6.18.0`。
- 不使用 `replace go-micro.dev/v6 => ...` 作为长期方案。
- 跟踪正式发布版本和安全补丁，不自动跟随上游 `master`。
- 上游升级通过独立变更完成：更新版本、整理 API/行为差异、运行验证、记录结果。
- micro 版本与上游版本分别编号；每次发布明确声明实际验证的上游版本。

### 5.2 兼容承诺

- micro/v6 facade 在同一主版本内保持源码兼容，除非上游主版本本身发生不兼容变化。
- facade 只做别名和转发，不增加隐藏初始化、不改全局默认、不改变上游行为。
- 用户直接导入上游包与通过 facade 使用相同类型时，类型身份必须一致。
- 社区扩展放入自己的包，不占用上游未提供的同名 API 来暗示上游支持。
- `compat/v3` 只保证其包文档和测试列出的适配范围，不扩张为通用兼容层。
- 嵌套模块独立声明依赖和验证结果；根模块通过不代表插件全部通过。

### 5.3 发布兼容矩阵

每次发布至少记录：

| 字段 | 内容 |
|---|---|
| micro 版本 | 社区发行版版本与提交 |
| go-micro 版本 | 精确上游版本，不使用模糊分支名 |
| Go 工具链 | 构建与测试使用的版本 |
| facade 范围 | 已验证的公开包和行为 |
| legacy 范围 | `compat/v3` 与旧平台服务支持级别 |
| 插件范围 | 各嵌套模块独立结果 |
| 验证边界 | 本地、集成、真实外部服务和未执行项目 |
| 升级事项 | 行为变化、迁移步骤、已知限制和回滚方式 |

## 6. 当前 `gmicro` 依赖清点

### 6.1 总量与直接引用

当前快照包含：

- 76 个 package。
- 270 个非测试 Go 文件。
- 约 47,578 行，来源和转换记录见 `internal/upstream/gmicro/PROVENANCE.md`。
- 声明无功能性补丁，但包含 import 重写、errors/protorpc 复用和 codec 路由等结构性转换。

快照外的根模块 Go 代码中，只有 **37 个文件**直接出现 `internal/upstream/gmicro`：

| 类别 | 数量 | 文件/范围 | 迁移分类 |
|---|---:|---|---|
| 生成的公开 facade | 36 | 各目录 `api_alias.go` | 直接改为上游公开包别名 |
| facade 生成器 | 1 | `scripts/gen_v6_public_api.go` | 改为从上游模块源码生成，版本来自明确输入 |
| 其他业务 Go 文件 | 0 | 无 | 不需要大规模业务代码 import 替换 |

36 个 facade 包为：

- 核心：`client`、`server`、`registry`、`broker`、`codec`、`transport`、`transport/headers`、`selector`、`metadata`、`logger`、`errors`、`auth`、`config`、`cache`、`store`、`events`。
- AI：`agent`、`agent/proto`、`model` 及 anthropic、atlascloud、gemini、groq、litellm、minimax、mistral、ollama、openai、openrouter、together。
- 协议与界面：`gateway/api`、`gateway/mcp`、`gateway/a2a`、`web`。
- 调试：`debug/log`、`debug/trace`。

文档和旧战略材料还包含快照路径；它们不是编译依赖，但删除快照后必须更新为历史记录或新架构说明。

### 6.2 通过 facade 的间接依赖

按 `go list ./...` 的非测试直接 import 统计，主要间接消费者为：

| facade | 主要消费者 | 迁移影响 |
|---|---|---|
| `client` | 34 个包：`compat/v3`、AI/Auth/Config/Run/User CLI、生成的平台 proto、legacy 服务 client、util | 应保持源码兼容；重点验证 RPC、metadata、ServiceToken 与 streaming |
| `server` | 18 个包：公开 API、`compat/v3`、生成的平台 proto、示例 | 重点验证 handler 注册、codec 和 endpoint 行为 |
| `codec` | 8 个包：本仓库各 codec、`compat/v3`、protorpc util | 不能假设与上游默认 codec 完全等价 |
| `metadata` | `util/cache`、`util/ctx`、`util/helper`、`util/namespace` | 验证 context 与 metadata 类型身份 |
| `registry` | `compat/v3`、AI CLI | 验证 registry adapter 与服务发现 |
| `agent/proto` | `compat/v3`、AI CLI | 验证生成代码与上游 Agent 类型一致 |
| `gateway/api`、`gateway/mcp`、`gateway/a2a` | AI CLI | 验证真实 gateway 启动、认证和工具调用，不只编译 |

其他 facade 即使当前没有非测试生产消费者，也属于公开兼容面，必须保留公开 API 测试或明确 deprecate，不能静默删除。

### 6.3 结构性转换与高风险点

#### P0：errors 的 Go 类型与 proto 描述符唯一性

当前 `internal/upstream/gmicro/errors/alias.go` 将上游 `Error`、`MultiError` 别名到根 `proto/errors`，以避免重复全局 proto 注册。

直接指回上游后，必须保证：

- 上游 RPC 错误类型与 facade 类型身份一致。
- legacy gRPC 路径使用的根 `proto/errors` 不与上游描述符发生冲突。
- 序列化、errors.As/Is、状态码和 wire behavior 不回归。
- 不在未经验证时同时保留两套同名 proto message 的注册。

可选方案包括反向让根 `proto/errors` 复用上游类型，或在 legacy 边界显式转换。实施前必须先用最小测试确定描述符和类型约束，再选择方案。

#### P0：protorpc envelope 唯一性

当前 `internal/upstream/gmicro/codec/protorpc/alias.go` 复用根 `codec/protorpc` 的 Request/Response，避免重复注册。

切换后需要保证 protorpc envelope 只有一个权威 proto 模型；legacy `util/codec/protorpc` 的兼容行为必须单独验证。

#### P0：codec 行为差异

快照中的 RPC client 通过转换复用了本仓库 `codec/bytes`、`grpc`、`json`、`jsonrpc`、`proto`、`protorpc`。直接依赖上游后，上游默认会使用自己的 codec 实现。

因此不能把“编译通过”视为迁移完成。需要明确：

- 新公开 v6 路径默认采用上游 codec，还是由 micro 显式注入兼容实现。
- legacy 路径只通过 `compat/v3` 使用旧实现，避免新旧全局默认互相覆盖。
- JSON、bytes、proto、protorpc、streaming 和错误帧均有行为测试。

#### P1：生成器与来源治理

- `scripts/gen_v6_public_api.go` 当前从快照 AST 生成别名，需改为从指定上游模块版本生成。
- `scripts/sync_gmicro_v6.py` 和快照 `PROVENANCE.md` 在快照删除后不再是上游同步机制。
- 应增加轻量检查，阻止根模块重新引入 `internal/upstream/gmicro` 或上游 fork replace。
- 上游源码只作为生成输入，不再成为仓库内长期维护的实现副本。

## 7. 迁移分类结论

| 分类 | 当前范围 | 目标处理 |
|---|---|---|
| A. 可直接直通上游 | 绝大多数 facade；Agent、Model、Gateway、核心 RPC 接口 | 固定上游版本，改别名并运行公开 API 测试 |
| B. 通过公开边界保留社区适配 | `compat/v3`、AI CLI、生成的平台 proto、legacy 服务 client | 不直接依赖快照；以 facade/上游公开类型为边界 |
| C. 需要组件级契约决策 | errors、protorpc、codec | 先确定唯一类型/描述符和 codec 责任，再迁移 |
| D. 工程治理改造 | facade 生成器、同步脚本、迁移检查、文档 | 从“同步快照”改为“固定模块版本 + 升级验证” |
| E. 本次不扩张 | 旧平台服务保留/删除、mu 集成、新插件、新 Agent 能力 | 单独提案，不混入去快照工作 |

当前清点没有发现必须保留整份快照的业务依赖，也没有发现快照外代码直接调用上游 `internal/` 实现。主要工作量集中在公开类型身份、proto 注册和运行时兼容验证，而不是大规模重写业务代码。

## 8. 迁移顺序与门禁

### 阶段 0：建立可比较基线

- 确认工作区和基线提交，记录现有失败，不把历史失败算成本次回归。
- 运行根模块构建、vet、测试以及 compat/AI 定向测试。
- 保存 facade 列表、公开 API 测试和依赖清单。

### 阶段 1：接入上游并迁移普通 facade

- 添加 `go-micro.dev/v6 v6.18.0`，不添加 replace。
- 改造生成器，普通 facade 直接指向上游。
- 保持 micro/v6 import 路径和公开符号兼容。
- 每次只处理可独立验证的包组，不在一开始删除快照。

### 阶段 2：解决 P0 契约

- 为 errors/protorpc 建立重复注册、类型身份和序列化测试。
- 为 codec 建立新旧路径的 wire 与 streaming 行为测试。
- 如必须形成 E4/E5 社区组件，暂停并记录方案，不静默复制上游实现。

### 阶段 3：删除快照与旧同步机制

只有满足以下条件才可删除：

- 快照外 Go 文件对 `internal/upstream/gmicro` 的引用为零。
- 根模块不再通过任何公开或测试路径需要快照实现。
- P0 测试全部通过，公开 facade 与 compat 测试通过。
- 生成器不再以快照为输入，文档不再把快照描述为当前架构。

### 阶段 4：完整验收与后续升级分离

- 完成根模块和嵌套模块适用验证。
- 更新架构研究、战略文档和发布说明。
- 本次只迁移到 `v6.18.0`；升级到更新上游版本另开变更，避免同时引入两类差异。

## 9. 最低验证门禁

根模块至少执行并记录真实结果：

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go mod verify
```

重点定向验证：

```sh
go test -count=1 ./agent ./client ./codec/... ./gateway/... ./model/...
go test -count=1 ./compat/v3 ./client/cli/ai ./service/server/grpc
go test -count=1 ./proto/errors ./proto/client
```

同时检查：

- `go.mod`/`go.sum` 变化与传递依赖升级可解释。
- 无上游 `replace`，无 `internal/upstream/gmicro` 残留引用。
- facade 公开符号未意外减少；类型别名与上游类型一致。
- 根测试通过不被写成嵌套插件、真实 Provider、支付或生产部署通过。
- 既有失败、环境网络失败和本次回归分开报告。

## 10. 尚待实施决策

1. 根 `proto/errors` 是反向复用上游类型，还是保留 legacy 类型并显式转换。
2. protorpc envelope 的唯一权威模型及 legacy 适配位置。
3. micro/v6 默认 codec 是否完全采用上游实现；旧 codec 如何限制在 legacy 边界。
4. facade 生成器使用模块缓存、模块 zip 或显式源码目录作为输入。
5. 上游升级检查采用本地脚本还是 CI PR；自动化启用需要单独授权。

这些决策应以最小实验和测试证据确定，不应在迁移中用整仓 fork 或隐式行为变化绕过。

## 11. 本机迁移后验证记录（未提交）

- `go.mod` 直接依赖 `go-micro.dev/v6 v6.18.0`，无 replace；旧 `scripts/sync_gmicro_v6.py` 已删除。
- `scripts/gen_v6_public_api.go` 从模块缓存读取指定版本源码，不再以快照为输入。
- errors：根 `proto/errors` 改为上游类型别名，复用上游 `Error`、`MultiError` 及文件描述符，保留上游已有的 Error/Is/Append/HasErrors 方法。
- protorpc：根 `codec/protorpc` envelope 改为上游 Request/Response 别名，legacy 使用 `github.com/golang/protobuf/proto`；描述符从全局注册表读取，不再生成第二套模型。
- codec：新公开路径采用上游默认实现；`codec/bytes` 直接别名上游 Frame/Codec，compat 对公开与上游同名但不同包的 Frame 显式转换，避免 raw JSON 被编码为 `Data` 字段。
- `scripts/check_v6_module_migration.py --enforce-v6` 同时检查 legacy import、快照存在、上游精确版本和 replace。
- 本机修改未提交、未推送、未发布；最终命令结果以交付报告为准。

## 12. 最终验收与依赖差异

- 根构建、vet、86 个测试包、AI/compat/proto 指定测试全部通过。
- `go mod verify` 与 `go mod tidy -diff` 均通过。
- 快照 Go 引用为零，目录不存在；无上游 replace，无遗留临时 workaround。
- 公开符号无缺失，新增上游 `File_errors_proto`。
- `go.mod` 新增直接上游依赖；MVS 同时调整若干传递依赖，已逐项审查，不改变固定上游版本。
- 本机修改未提交、未推送、未发布。
