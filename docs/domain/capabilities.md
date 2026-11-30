<!-- AUTO-GENERATED from docs/domain/capabilities.yaml by scripts/check-capabilities.py --render. DO NOT EDIT MANUALLY. -->

# Knova 产品能力树（Living Capability Tree）

> 唯一事实源：`docs/domain/capabilities.yaml`。每次代码变更或新增接口必须同步更新能力树并通过 `scripts/check-arch.sh` 校验。

## 进度总览

- **总能力数**：`25`（已实现：`7`｜一期规划中：`15`｜二期预留：`3`）
- **已纳管 HTTP 路由**：`8`｜**已归属数据表**：`2`

## 能力域与模块归属全景

### 空间域 (Workspace) (`backend/modules/workspace`)
- **阶段**：`phase-1` ｜ **独占数据表**：`workspaces`, `workspace_profiles`

#### 空间生命周期管理

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-WS-01` | 创建空间（仅写入主表，画像按需懒创建） | 🟢 implemented | `POST /api/v1/workspaces`<br>`api.Service.Create` | `CAP-INFRA-DB` |
| `CAP-WS-02` | 查询空间详情与列表（默认过滤 active、支持 status=all/archived） | 🟢 implemented | `GET /api/v1/workspaces`<br>`GET /api/v1/workspaces/:workspace_id`<br>`api.Service.List`<br>`api.Service.Get` | `CAP-WS-01`, `CAP-INFRA-CACHE` |
| `CAP-WS-03` | 空间重命名、归档只读保护与取消归档恢复 | 🟢 implemented | `PATCH /api/v1/workspaces/:workspace_id`<br>`POST /api/v1/workspaces/:workspace_id/archive`<br>`POST /api/v1/workspaces/:workspace_id/restore`<br>`api.Service.Rename`<br>`api.Service.Archive`<br>`api.Service.Restore` | `CAP-WS-01`, `CAP-INFRA-CACHE` |

#### 自生长场景画像与样例问题

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-WS-04` | 场景画像四槽位局部增量生长（Objective/Audience/Scope/Redlines） | 🟢 implemented | `PATCH /api/v1/workspaces/:workspace_id/profile`<br>`api.Service.UpdateProfile` | `CAP-WS-01`, `CAP-INFRA-CACHE` |
| `CAP-WS-05` | 样例问题管理（驱动画像生成，预留评测升级钩子） | ⬜ planned | — | `CAP-WS-01` |
| `CAP-WS-06` | 空间治理策略（下游影响策略与默认确认开关配置） | ⬜ planned | — | `CAP-WS-01` |

### 资产内核域 (Asset Version Kernel) (`backend/modules/asset`)
- **阶段**：`phase-1` ｜ **独占数据表**：—

#### 通用不可变版本内核

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-ASSET-01` | 不可变 ItemRevision 内容寻址与分层 Manifest | ⬜ planned | — | `CAP-INFRA-DB` |
| `CAP-ASSET-02` | Draft 草稿覆盖层与 BaseVersionID 并发冲突检测 | ⬜ planned | — | `CAP-ASSET-01` |
| `CAP-ASSET-03` | 原子 ChangeSet 发布与非破坏性回滚（retracted 防回潮） | ⬜ planned | — | `CAP-ASSET-02` |
| `CAP-ASSET-04` | 固定条目血缘追踪与反向影响分析 | ⬜ planned | — | `CAP-ASSET-01` |
| `CAP-ASSET-05` | 版本化意图约束（IntentConstraint）与确认开关门控 | ⬜ planned | — | `CAP-ASSET-03` |
| `CAP-ASSET-06` | 形态插件注册表（TypeAdapter / Materializer / PublishGate 契约） | ⬜ planned | — | `CAP-ASSET-01` |

### 编译与加工域 (Compile & Forms) (`backend/modules/compile`)
- **阶段**：`phase-1` ｜ **独占数据表**：—

#### 纵向知识形态插件

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-COMPILE-01` | 基础形态插件（anchor / fact / entity） | ⬜ planned | — | `CAP-ASSET-06` |
| `CAP-COMPILE-02` | 组合形态插件（tree / graph / timeline / wiki / sop） | ⬜ planned | — | `CAP-COMPILE-01` |

#### 规划、编排与影响跟随

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-COMPILE-03` | 场景画像自动生长与编译 DAG 编排 | ⬜ planned | — | `CAP-WS-04`, `CAP-AGENT-01`, `CAP-COMPILE-01` |
| `CAP-COMPILE-04` | 上游发布后沿血缘执行下游影响策略 | ⬜ planned | — | `CAP-ASSET-04`, `CAP-WS-06` |

### Agent 执行底座域 (Agent Runtime) (`backend/modules/agent`)
- **阶段**：`phase-1` ｜ **独占数据表**：—

#### 纯机制 Agent 运行时

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-AGENT-01` | 会话生命周期、事件日志、工具注册、模型路由与任务 DAG | ⬜ planned | — | `CAP-INFRA-DB` |

### 基础设施底座域 (Infra & Platform) (`backend/infra`)
- **阶段**：`phase-1` ｜ **独占数据表**：—

#### 运行时、数据与缓存底座

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-INFRA-RUNTIME` | Viper 配置加载、slog 结构化日志、TraceContext 与健康检查 | 🟢 implemented | `GET /healthz` | — |
| `CAP-INFRA-DB` | PostgreSQL 16 连接池、嵌套 Savepoint TxManager 与 goose 迁移 | 🟢 implemented | — | — |
| `CAP-INFRA-CACHE` | 统一 Cache 适配器接口（Redis 7 / Memory 单测实现） | 🟢 implemented | — | — |
| `CAP-INFRA-STORAGE` | 对象存储适配器（S3 / MinIO，文档入库阶段启用） | ⬜ planned | — | — |
| `CAP-INFRA-SEARCH` | 双通道隔离检索引擎与增量物化调度（source / derived） | ⬜ planned | — | `CAP-ASSET-06` |

### 评测与质量门禁域 (Phase 2 Reserved) (`reserved`)
- **阶段**：`phase-2` ｜ **独占数据表**：—

#### 发布前回归评测

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-EVAL-01` | PublishGate 检查链与样例问题升级回归评测集 | 🔒 phase-2 | — | `CAP-WS-05`, `CAP-ASSET-06` |

### 消费出口域 (Phase 2 Reserved) (`reserved`)
- **阶段**：`phase-2` ｜ **独占数据表**：—

#### 只读物化检索出口

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-CONSUME-01` | 只读已发布物化态检索与时间点视图绑定 | 🔒 phase-2 | — | `CAP-INFRA-SEARCH`, `CAP-ASSET-03` |

### 消费回流域 (Phase 2 Reserved) (`reserved`)
- **阶段**：`phase-2` ｜ **独占数据表**：—

#### 出口反馈闭环

| 能力 ID | 能力名称 | 状态 | 对外路由 / 门面 | 依赖能力 |
|---|---|---|---|---|
| `CAP-REFLOW-01` | 消费出口日志与纠错回流至待处理区 | 🔒 phase-2 | — | `CAP-CONSUME-01` |

## 能力依赖图（自动生成）

```mermaid
flowchart LR
    CAP_WS_01["CAP-WS-01: 创建空间（仅写入主表，画像按需懒创建）"]
    CAP_WS_01 --> CAP_INFRA_DB
    CAP_WS_02["CAP-WS-02: 查询空间详情与列表（默认过滤 active、支持 status=all/archived）"]
    CAP_WS_02 --> CAP_WS_01
    CAP_WS_02 --> CAP_INFRA_CACHE
    CAP_WS_03["CAP-WS-03: 空间重命名、归档只读保护与取消归档恢复"]
    CAP_WS_03 --> CAP_WS_01
    CAP_WS_03 --> CAP_INFRA_CACHE
    CAP_WS_04["CAP-WS-04: 场景画像四槽位局部增量生长（Objective/Audience/Scope/Redlines）"]
    CAP_WS_04 --> CAP_WS_01
    CAP_WS_04 --> CAP_INFRA_CACHE
    CAP_WS_05["CAP-WS-05: 样例问题管理（驱动画像生成，预留评测升级钩子）"]
    CAP_WS_05 --> CAP_WS_01
    CAP_WS_06["CAP-WS-06: 空间治理策略（下游影响策略与默认确认开关配置）"]
    CAP_WS_06 --> CAP_WS_01
    CAP_ASSET_01["CAP-ASSET-01: 不可变 ItemRevision 内容寻址与分层 Manifest"]
    CAP_ASSET_01 --> CAP_INFRA_DB
    CAP_ASSET_02["CAP-ASSET-02: Draft 草稿覆盖层与 BaseVersionID 并发冲突检测"]
    CAP_ASSET_02 --> CAP_ASSET_01
    CAP_ASSET_03["CAP-ASSET-03: 原子 ChangeSet 发布与非破坏性回滚（retracted 防回潮）"]
    CAP_ASSET_03 --> CAP_ASSET_02
    CAP_ASSET_04["CAP-ASSET-04: 固定条目血缘追踪与反向影响分析"]
    CAP_ASSET_04 --> CAP_ASSET_01
    CAP_ASSET_05["CAP-ASSET-05: 版本化意图约束（IntentConstraint）与确认开关门控"]
    CAP_ASSET_05 --> CAP_ASSET_03
    CAP_ASSET_06["CAP-ASSET-06: 形态插件注册表（TypeAdapter / Materializer / PublishGate 契约）"]
    CAP_ASSET_06 --> CAP_ASSET_01
    CAP_COMPILE_01["CAP-COMPILE-01: 基础形态插件（anchor / fact / entity）"]
    CAP_COMPILE_01 --> CAP_ASSET_06
    CAP_COMPILE_02["CAP-COMPILE-02: 组合形态插件（tree / graph / timeline / wiki / sop）"]
    CAP_COMPILE_02 --> CAP_COMPILE_01
    CAP_COMPILE_03["CAP-COMPILE-03: 场景画像自动生长与编译 DAG 编排"]
    CAP_COMPILE_03 --> CAP_WS_04
    CAP_COMPILE_03 --> CAP_AGENT_01
    CAP_COMPILE_03 --> CAP_COMPILE_01
    CAP_COMPILE_04["CAP-COMPILE-04: 上游发布后沿血缘执行下游影响策略"]
    CAP_COMPILE_04 --> CAP_ASSET_04
    CAP_COMPILE_04 --> CAP_WS_06
    CAP_AGENT_01["CAP-AGENT-01: 会话生命周期、事件日志、工具注册、模型路由与任务 DAG"]
    CAP_AGENT_01 --> CAP_INFRA_DB
    CAP_INFRA_RUNTIME["CAP-INFRA-RUNTIME: Viper 配置加载、slog 结构化日志、TraceContext 与健康检查"]
    CAP_INFRA_DB["CAP-INFRA-DB: PostgreSQL 16 连接池、嵌套 Savepoint TxManager 与 goose 迁移"]
    CAP_INFRA_CACHE["CAP-INFRA-CACHE: 统一 Cache 适配器接口（Redis 7 / Memory 单测实现）"]
    CAP_INFRA_STORAGE["CAP-INFRA-STORAGE: 对象存储适配器（S3 / MinIO，文档入库阶段启用）"]
    CAP_INFRA_SEARCH["CAP-INFRA-SEARCH: 双通道隔离检索引擎与增量物化调度（source / derived）"]
    CAP_INFRA_SEARCH --> CAP_ASSET_06
    CAP_EVAL_01["CAP-EVAL-01: PublishGate 检查链与样例问题升级回归评测集"]
    CAP_EVAL_01 --> CAP_WS_05
    CAP_EVAL_01 --> CAP_ASSET_06
    CAP_CONSUME_01["CAP-CONSUME-01: 只读已发布物化态检索与时间点视图绑定"]
    CAP_CONSUME_01 --> CAP_INFRA_SEARCH
    CAP_CONSUME_01 --> CAP_ASSET_03
    CAP_REFLOW_01["CAP-REFLOW-01: 消费出口日志与纠错回流至待处理区"]
    CAP_REFLOW_01 --> CAP_CONSUME_01
```
