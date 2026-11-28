# Knova 系统架构（Architecture）

## 1. 系统定位

Knova 是一个**场景驱动的知识编译系统（Scenario-Driven Knowledge Compilation System）**：把“理解文档”的算力从查询时前置到编译时。用户在按领域目标划定的空间（`Workspace`）内上传文档和样例问题，系统生成场景画像（`ScenarioProfile`），按画像将文档编译为多种受管知识产物（`Artifact`），支持 Agent 自动变更与人通过会话反复修改，确认后以 `ChangeSet` 原子发布并增量物化到检索引擎。

## 2. 总体架构图

```mermaid
flowchart TB
    FE["Frontend (TS + Vite)"] --> API["apps/api (Sync API Assembly)"]
    API --> WS["modules/workspace"]
    API --> ASSET["modules/asset (Version Kernel)"]
    API --> COMPILE["modules/compile (Forms + Planner/Compiler/Editor)"]
    API --> AGENT["modules/agent (Session + EventLog + Tools + DAG)"]
    API --> INFRA["infra (DB + ObjectStore + Dual Search + Telemetry)"]

    WORKER["apps/worker (Async Compile & Materialize)"] --> WS
    WORKER --> ASSET
    WORKER --> COMPILE
    WORKER --> AGENT
    WORKER --> INFRA

    COMPILE --> WS
    COMPILE --> ASSET
    COMPILE --> AGENT
    INFRA -.->|"asset interfaces only"| ASSET

    INFRA --> PG[("PostgreSQL (Logical Versions)")]
    INFRA --> OBJ[("Object Storage (Source Docs)")]
    INFRA --> SRCIDX[("Source Index (Verbatim Channel)")]
    INFRA --> DERIDX[("Derived Index (Compiled Channel)")]
```

## 3. 后端 Go Module 依赖边界

每个业务模块遵循标准 Go 布局：模块根目录暴露契约与接口，实现封装于 `internal/`，由 Go 编译器与 `scripts/check-arch.sh` 双重强制隔离。

| Go Module | 职责 | 允许依赖 | 禁止依赖 |
|---|---|---|---|
| `knova/backend/modules/agent` | Agent 底座（会话、事件日志、工具注册、模型路由、任务 DAG） | 无 | `workspace`, `asset`, `compile`, `infra` |
| `knova/backend/modules/workspace` | 空间（领域目标、边界、样例问题、场景画像、影响跟随策略） | 无 | `agent`, `asset`, `compile`, `infra` |
| `knova/backend/modules/asset` | 资产内核（版本、清单、草稿、变更集、血缘、意图约束、注册表与插件接口） | 无 | `agent`, `workspace`, `compile`, `infra` |
| `knova/backend/modules/compile` | 编译/加工（8 种纵向形态插件 + 编排/影响跟随 + planner/compiler/editor） | `workspace`, `asset`, `agent` | `infra` |
| `knova/backend/infra` | 关系库、对象存储、双通道索引、物化调度、链路追踪 | `asset`（仅公开接口） | `compile`, `workspace`, `agent` |
| `knova/backend/apps/api` | 同步 HTTP API 装配入口 | 全部模块 + `infra` | — |
| `knova/backend/apps/worker` | 异步编译与物化 Worker 装配入口 | 全部模块 + `infra` | — |
| `knova/backend/tests` | 跨模块集成测试（`//go:build integration`） | 全部模块 + `infra` | — |

## 4. 知识形态插件体系（`modules/compile/forms/`）

版本内核不理解具体形态，仅管理不可变 `ItemRevision` 与分层 `Manifest`。新增形态只需注册 `TypeAdapter` 与 `Materializer`：

- **基础形态（`forms/base/`）**：
  - `anchor`：文档阅读顺序锚点与原文切片定位
  - `fact`：原子事实 + 逐字引用（一期默认 `ConfirmMode = auto`）
  - `entity`：标准实体对齐，为下游组合形态提供稳定实体 ID
- **组合形态（`forms/composite/`）**：
  - `tree`：层级主题导航
  - `graph`：实体-关系知识图谱
  - `timeline`：主体状态演进双时间轴（事件时间 × 生效/认知时间）
  - `wiki`：专题综述与横向对比表
  - `sop`：可执行规程与决策卡

## 5. 一期范围与预留扩展点

### 一期实现范围
- `workspace`、`asset`、`compile`、`agent`、`infra`、`apps/api`、`apps/worker`

### 二期预留接口（已定义于 `modules/asset` / `modules/workspace`）
1. **评测与发布门禁（`PublishGate` 检查链 + 样例问题升级）**：
   - `asset.PublishGate` 接口允许在发布前串联规则检查、红线检测、回归评测。
   - `workspace.SampleQuestion` 预留 `PromotedToEval` 与 `EvalCaseID` 字段，支持将高频样例问题升级为回归评测用例。
2. **消费出口（只读物化态 + 时间点绑定）**：
   - `asset.PointInTimeReader` 预留按 `WorkspaceID + AsOf` 解析时间点版本视图的只读契约。
   - 外部检索/问答消费端只读取已发布的双通道物理物化副本，不穿透草稿层。
3. **回流（出口日志 → 待处理区）**：
   - `asset.FeedbackSink` 预留消费端失败/纠错信号上报接口，未来用于写入待处理队列触发增量重编译。
