# 参考 go-micro v6 重构：边界方案与小切片验证

## 1. 结论摘要

- 方向：以 `go-micro.dev/v6` 为参考做选择性重构，不直接依赖该模块，也不整体 fork。
- 首个切片（`spike/v6-slice/`）已经验证：从 v6.18.0 搬运最小 RPC 闭环（32 个包、119 个非测试 Go 文件、约 1.7 万行）到独立嵌套模块，仅机械改写 import 路径，即可跑通真实 HTTP RPC；**未新增任何外部依赖模块**。
- 建议进入下一阶段前先冻结边界：只搬运明确列入清单的包；不引入 v6 的 agent/app/gateway/web/MCP 及 CLI 生态。

## 2. 上游来源与许可证

- 上游仓库：<https://github.com/micro/go-micro>，模块 `go-micro.dev/v6`。
- 固定版本：`v6.18.0`（2026-11-23 发布）；模块 zip SHA-256：`c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45`。
- 许可证：Apache License 2.0；上游无 `NOTICE` 文件。本仓库根 `LICENSE` 含 `Required Notice: Copyright Micro Community Team.`。
- 合规要求（开源要求按 Apache-2.0 执行）：
  1. 保留并附带上游 LICENSE 副本（`spike/v6-slice/upstream/LICENSE`）。
  2. 保留上游版权/许可声明，并在 `PROVENANCE.md` 中记录来源仓库、版本、制品哈希、搬运包清单。
  3. 对修改文件作显著标记：当前仅改写 import 路径并排除测试文件，已在 `PROVENANCE.md` 中声明；后续任何本地改动必须持续登记。
  4. 若上游未来新增 `NOTICE`，同步搬运时必须一并保留；分发时继续保留本仓库既有 Required Notice。

## 3. 目标架构与边界

### 3.1 我们拥有的部分（稳定契约层）

- 对外 API 与包结构、`client`/`server`/`registry`/`store`/`events`/`broker`/`config`/`auth` 的接口契约由本仓库定义。
- 具体传输/编解码/注册发现实现可替换；上游搬运代码只作为实现细节，不直接暴露给业务方。
- 自定义与创新优先放在契约层与本仓库自研组件中；上游代码默认少改、可追踪。

### 3.2 明确不搬运（本仓库也不需要）

- v6 的 `agent`、`app`、`gateway`、`web`、MCP/CLI 相关生态及其重依赖。
- 上游 `cmd`、`client/grpc`、`server/grpc` 当前切片未搬运：`client/grpc` 会引入 `cmd` 包，依赖面会显著扩大；如果后续要支持 gRPC 传输，需单独评估依赖与裁剪方案。

### 3.3 搬运边界约定

- 上游代码放在隔离目录（切片阶段：`spike/v6-slice/upstream/`；正式阶段建议统一在独立子树并由适配层接入），避免与自研代码混写。
- 默认只允许“import 路径改写 + 最少适配”；每次功能性修改都记录到来源清单，降低后续同步成本。

## 4. 切片内容与依赖影响

- 切片：32 个包（broker、client、codec 系、debug/log、debug/trace、errors、internal 工具、logger、metadata、registry、registry/cache、selector、server、transport、transport/headers）。
- 规模：119 个非测试 Go 文件、约 1.7 万行（v6 全仓为 769 个 Go 文件、约 13.4 万行）。
- 外部依赖：仅使用 11 个模块（9 个直接 + 2 个间接），全部已在本仓库根 `go.mod` 中，**新增模块数为 0**。
- 风险提示：v6 全量 `go.mod` 有约 123 个直接依赖（含 sqlite3/CGO、etcd、nats、consul、rabbitmq 等）；扩大搬运范围时必须逐包核算依赖增量，禁止整体引入。

## 5. 验证记录

命令与结果：

```sh
cd spike/v6-slice
GOPROXY=off go test -v ./
```

结果：`TestVerticalSlice` 通过。验证链路：

1. 使用搬运后的 `server` 包启动服务（memory registry、memory broker、HTTP transport），注册 `Greeter.Hello` handler；
2. 使用搬运后的 `client` 包（JSON codec、memory registry、selector）发起真实 unary RPC；
3. 返回 `hello v6`，且注册中心中存在服务及 `Greeter.Hello` endpoint。

尚未验证：gRPC transport、流式 RPC、protobuf 代码生成链路、TLS、mdns 发现、高并发/长稳、与根模块现有 `service/client` 等接口的并存或迁移方式。

## 6. 同步与演进策略

- 固定基线：任何搬运以指定上游 tag + 制品哈希为准（当前 `v6.18.0` + 上述 SHA-256），先记录再搬运。
- 来源清单：持续维护 `PROVENANCE.md`（包清单、文件数、修改说明、版本与哈希）。
- 同步节奏：定期（建议按上游 release 或季度）对比上游改动，按需 cherry-pick；每次同步跑切片测试和 `go vet`/`govulncheck`。
- 禁止无记录改动：上游子树内的功能性改动必须登记原因与补丁点，便于下次合并。
- 退出条件：若维护成本持续高于收益（同步冲突多、依赖膨胀、无业务增量），重新评估改回锁定版本直接依赖或缩减到更小自研实现。

## 7. 下一步

1. 评审本边界方案与切片结果，确认正式重构的目录边界和首批迁移目标（建议从 codec/client/server 契约适配开始）。
2. 为正式搬运建立自动化脚本：按清单复制、改 import、生成来源清单、跑编译与测试。
3. 在正式阶段先做影子验证（新旧实现并行 + 对比测试），再逐步替换根模块实现。
