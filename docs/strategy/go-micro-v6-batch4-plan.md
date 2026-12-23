> 当前补充：Batch 4 后续已将内嵌快照替换为直接模块依赖。本文中的同步快照步骤视为历史记录，不再适用。

# Batch 4：v6 主版本迁移与兼容收敛计划

> 本文是 Batch 4 启动评审底稿。历史决策见 `go-micro-v6-architecture-decisions.md`，当前状态见 `go-micro-v6-migration-status.md`。

## 1. 预检事实

Batch 3 后的机械扫描结果：

- 962 个 tracked 文件包含 `github.com/micro-community/micro/v3`，共 2861 处。
- 其中 903 个 Go 文件、22 个 proto 文件、16 个 go.mod。
- 仓库共有 18 个 go.mod：根模块 + 17 个嵌套模块。
- 发布配置还包括 Makefile `GIT_IMPORT`、goreleaser、生成脚本、同步脚本和文档。
- `spike/v6-slice` 是独立模块，包含一套早期复制代码；正式上游树和公开 API 已完成验收，spike 不再是对外兼容层。

因此不能对全仓库做一次不加区分的字符串替换后宣称完成。

## 2. 两个必须先确认的边界

### 2.1 compat/v3 的兼容承诺

当前 `compat/v3` 包装的是本仓库 `service/client`、`service/server`、`service/registry` 等 legacy 类型。根模块改成 `/v6` 后，这些类型的 import 路径也会变成 `/v6/service/...`。

这提供的是“仓内旧实现与新公开 API 的迁移适配”，不自动提供：

- 未修改的外部程序继续 import `github.com/micro-community/micro/v3/...`。
- 同一进程中直接混用真实 micro/v3 与 micro/v6 的所有 Go 类型。
- 旧生成 proto handler/client 的任意 Go 类型互换。

推荐先发布明确支持矩阵：

- v6 新代码可以使用 `compat/v3` 接入 legacy client/server/registry 基础设施。
- 旧 `/v3` 应用可以继续使用已发布 v3 版本。
- 迁到 `/v6` 的应用按支持矩阵使用 compat，不承诺任意内部/实验 API。
- 若后续确有“同一进程混用真实 micro/v3 与 micro/v6 对象”的需求，再评估在 compat 中显式依赖已发布 micro/v3，并增加外部兼容测试；不在本次原子重命名中隐式引入自依赖。

### 2.2 嵌套模块与旧插件

旧插件模块（plugin/etcd、plugin/nats/*、plugin/redis/* 等）声明自己的 `/v3` module path，并通过 local replace 指向根 `/v3`。根模块改成 `/v6` 后继续保留这些 replace，会产生混合模块路径和类型不一致风险。

推荐策略：

- 根模块与正式发布面迁移到 `/v6`。
- 旧插件作为独立 legacy 模块暂时冻结在已发布 micro/v3 上，单独提交移除指向根目录的 local replace；不假装它们已完成 v6 迁移。
- 旧插件是否升级到 `/v6`、何时升级，按插件逐个验证，不纳入根模块原子重命名。
- runtime cells loader 等明确依赖已发布 v3 的嵌套模块保留其旧依赖，并记录用途。
- dep-test 与 spike 不属于旧插件发布面，分别迁移或删除，不与插件策略混在一起。

备选方案是一次性迁移所有插件到 `/v6`，但这会显著扩大依赖升级、Go 版本和测试范围，不建议与根模块切换捆绑。

## 3. 推荐实施顺序

### 4.1 迁移保护脚本与清理对照物

- 新增预检脚本，检查根模块中是否还残留 `/v3` import、proto go_package、发布路径和生成器路径。
- 脚本支持明确排除：历史文档、冻结的嵌套 legacy 模块、compat 注释中的 v3 名称。
- 删除已完成使命的 `spike/v6-slice`，正式上游树和测试是唯一对照。
- 单独提交，便于回滚。

实际落地：`scripts/check_v6_module_migration.py` 默认只读盘点，`--enforce-v6` 在重命名后强制检查。排除嵌套模块、spike 和历史文档后，迁移前根模块盘点为 733 文件、2290 处；spike 独立模块已删除。

验收：预检能准确区分根模块与嵌套模块；根测试保持通过。

### 4.2 冻结旧嵌套插件的依赖边界

- 逐个识别含 local replace 的 legacy 插件。
- 将其 replace 移除，继续 require 已发布 micro/v3 版本。
- 不修改插件业务代码，不在本批升级其依赖。
- 记录哪些插件做了构建验证、哪些只做了配置检查。

实际落地：已移除 11 个插件模块中指向根目录的 micro/v3 local replace：cockroach、etcd、minio、nats/broker、nats/stream、postgres、prometheus、redis/blocklist、redis/broker、redis/stream、s3。require 的已发布 v3 版本和插件代码保持不变。

验证状态：配置修改完成，插件编译验证仍未完成。初次外网代理、direct GitHub 和 sumdb 均不可用；重试时阿里云镜像可用，但 v3.2.1 当前 tag 的 go.mod/zip 与 sum.golang.org 原始校验不一致，Go 拒绝下载。v3.3.1 可验证下载，但旧插件还需要补间接依赖校验和 tidy，且 sonic 历史版本无法解析。没有关闭 sumdb、手写校验项或采用未通过验证的模块内容。cockroach 目录只有 go.mod、没有 Go package，其余模块未完成有效编译。插件依赖修复与升级需单独评审。

验收：根目录不再承担旧插件的隐式本地替换目标；插件保持独立 legacy 状态。

### 4.3 根模块原子切换 `/v3` → `/v6`

一次原子提交处理：

- 根 go.mod module path。
- 根模块所有 Go imports。
- 根模块 proto `go_package` 与生成代码。
- `protoc-gen-micro`、公开 facade 生成器、上游同步脚本。
- Makefile、goreleaser、CI 与当前使用文档中的发布路径。
- `internal/upstream/gmicro` 的 import rewrite 与 PROVENANCE 说明。

历史技术纪实保留 `/v3` 事实描述，并新增“路径已切换”的当前说明，不能篡改历史记录。

实际落地：根模块及当前发布面完成原子替换；dep-test 恢复为独立 legacy 夹具并移除根目录 replace，未把旧 genproto 依赖问题混入根迁移。根构建/vet/87 包测试通过、预检 `/v3` 残留 0、上游 `/v6` 同步 check 通过。发布版本号 `cmd/version.go` 暂未改动，需发布前单独决策。

验收：

```sh
go build ./...
go vet ./...
go test -count=1 ./...
python3 scripts/sync_gmicro_v6.py ... --check
```

再检查根模块无遗漏 `/v3` import。

### 4.4 删除核心迁移期适配

- 删除 `internal/adapters/gmicro` 及核心 `toV6Xxx` 转换。
- 新代码只依赖公开 v6 类型。
- `compat/v3` 保留明确的 legacy 适配与支持矩阵。
- 对仍调用旧适配的位置先迁移，不通过保留空壳让检查假绿。

实际落地：删除 `internal/adapters/gmicro` 整目录及其迁移期测试；生产引用已提前清零，Go 代码中不再存在 toV6Xxx/fromV6Xxx 或该 internal adapter import。根构建/vet/86 包测试通过。

验收：核心无 toV6Xxx；compat 测试与 AI gateway legacy 集成测试继续通过。

### 4.5 compat/v3 单一入口与支持矩阵

- 汇总 WrapClient/WrapServer/WrapRegistry 和各流式 Register 函数。
- 明确 unary、server-streaming、client-streaming、bidi、metadata、auth、raw Frame 的支持范围。
- 如增加 Enable/init 自动行为，必须幂等、不覆盖显式配置并有独立测试；不能用全局副作用替代显式 wrapper 的清晰边界。
- 旧内部实现和实验 API 不进入承诺范围。

实际落地：新增 `compat/v3/doc.go` 作为唯一 package 入口说明，并删除 server.go 中重复 package comment。选择显式 wrapper，不增加 init/Enable 全局副作用；架构文档提供 unary、server/client/bidi streaming、registry、raw Frame 和 CallOptions 支持矩阵。

### 4.6 旧平台服务冻结与最小清理

- 先标记冻结和 Deprecated，整理仍被 CLI/compat 使用的依赖图。
- 只删除经引用分析确认无调用方且不属于 compat 承诺的重复实现。
- runtime/network/proxy 等没有线上使用的平台服务可以优先评估，但不能在 CLI 仍依赖时直接删除。
- 冻结与删除分开提交。

实际落地：legacy `service`、runtime、network、proxy 已加 Go Deprecated package 文档并冻结新功能。反向依赖分析显示直接调用方数量分别为 13、12、5、11，不能删除。`service/build/client` 虽无仓内直接调用方，但属于公开库包，也未删除。本批没有为制造“清理完成”而删除公开契约；后续删除需逐个通过引用和外部兼容评审。

### 4.7 最终验收与发布准备

- 根构建、vet、全量测试、上游同步 check、预检脚本。
- AI 协议与 legacy 集成回归。
- govulncheck 区分模块与 Go 工具链结果。
- 真实 provider 和完整 micro server 多进程场景仍按实际执行结果记录。
- 发布 v6 tag、goreleaser 和远端推送属于单独授权事项。

实际落地：全量 proto 重生成、公开 facade 幂等校验、go.mod/go.sum tidy、go mod verify、预检、上游同步 check、构建/vet/86 包测试均完成。govulncheck 仍报告 Go 1.27.4 标准库 6 条已知问题。Batch 4 根模块工程迁移完成；旧插件/dep-test 独立构建、真实 provider、多进程部署和发布版本号保留为发布前事项，未执行远端操作。

## 4. 提交边界

1. 预检脚本 + spike 清理。
2. 嵌套 legacy 插件依赖冻结。
3. 根模块原子重命名。
4. 核心适配删除。
5. compat 入口与支持矩阵。
6. 旧平台服务冻结/最小删除。
7. 文档与最终验收。

每批提交前继续提供文件清单、diff 摘要和验证结果。

## 5. 回滚原则

- 根模块重命名保持单一原子提交，避免半 `/v3`、半 `/v6` 状态。
- 插件冻结、spike 删除、核心适配删除和平台服务删除均可独立 revert。
- 不在迁移提交中混入无关依赖升级或功能修改。

## 6. 发布前补验结果

- redis/blocklist 在临时 Micro v3.10.13 modfile 下通过；cockroach 无 Go package。
- nats/redis/etcd/postgres 等插件存在未使用 encoding/json import；s3/minio 测试缺少 io；minio 未实现新版 BlobStore.List；prometheus 遇到 sonic/Go relocation 错误。这些是各 legacy 插件自身修复项，不属于根模块原子迁移。
- dep-test 已完成独立现代化修复并全部编译通过。
- 多进程 AI gateway 验证通过；ServiceToken 下游认证修复已加入回归测试。旧平台 8081 proxy 和全局 flags 转发问题保持开放。
