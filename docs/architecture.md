# Knova 系统架构（Architecture）

## 1. 系统定位

Knova 是一个**场景驱动的知识编译系统（Scenario-Driven Knowledge Compilation System）**：把“理解文档”的算力从查询时前置到编译时。用户在按领域目标划定的空间（`Workspace`）内上传文档和样例问题，系统生成场景画像（`ScenarioProfile`），按画像将文档编译为多种受管知识产物（`Artifact`），支持 Agent 自动变更与人通过会话反复修改，确认后以 `ChangeSet` 原子发布并增量物化到检索引擎。

## 2. 总体架构图

```mermaid
flowchart TB
    FE["Frontend (TS + Vite)"] --> APP["backend/app (main.go + http/ + orchestrator/ + worker/)"]
    APP -->|"api/ only"| WS["modules/workspace (api/ + internal/{model,service,repo})"]
    APP -->|"api/ only"| ASSET["modules/asset (Version Kernel)"]
    APP -->|"api/ only"| COMPILE["modules/compile (Forms + Planner/Compiler/Editor)"]
    APP -->|"api/ only"| AGENT["modules/agent (Session + EventLog + Tools + DAG)"]
    APP --> INFRA["backend/infra (Config + Logging + PG + Redis)"]

    WS -->|"internal/repo only"| INFRA
    ASSET -->|"internal/repo only"| INFRA
    COMPILE --> WS
    COMPILE --> ASSET
    COMPILE --> AGENT

    INFRA --> PG[("PostgreSQL 16+ (Logical Source of Truth)")]
    INFRA --> REDIS[("Redis 7 (Shared Cache)")]
```

## 3. 后端 Go Module 依赖边界与模块内分层

- **默认单体运行，按需拆进程**：`backend/app/main.go` 为唯一程序入口，默认单体运行，后续可通过启动参数切分 `api` / `worker` 独立容器（同镜像部署）。
- **业务模块高内聚 + 物理封装**：每个业务模块仅通过 `api/` 对外暴露能力，`model/`（实体目录）、`service/`（领域逻辑）、`repo/`（模块内仓储层）全部封装在 `internal/` 下，由 Go 编译器与 `scripts/check-arch.sh` 双重强制隔离；严禁跨模块 SQL 直接 JOIN 其他模块的表。

| Go Module | 职责 | 允许依赖 | 禁止依赖 |
|---|---|---|---|
| `knova/backend/modules/agent` | Agent 底座（会话、事件日志、工具注册、模型路由、任务 DAG） | `infra` | `workspace`, `asset`, `compile`, `app` |
| `knova/backend/modules/workspace` | 空间与自生长场景画像（`api/` + `internal/{model,service,repo}`） | `infra` | `agent`, `asset`, `compile`, `app` |
| `knova/backend/modules/asset` | 资产内核（版本、清单、草稿、变更集、血缘、意图约束、插件接口） | `infra` | `agent`, `workspace`, `compile`, `app` |
| `knova/backend/modules/compile` | 编译/加工（8 种纵向形态插件 + 编排/影响跟随 + planner/compiler/editor） | `workspace`, `asset`, `agent`, `infra` | `app` |
| `knova/backend/infra` | 纯技术底座（Viper 配置、slog 日志、PostgreSQL、Redis、链路追踪） | `asset`（仅 `api/` 接口） | `compile`, `workspace`, `agent`, `app` |
| `knova/backend/app` | 单入口装配（`main.go`）+ 对外接口层（`http/`）+ 应用编排层（`orchestrator/`） | 全部模块（仅 `api/`）+ `infra` | `modules/*/internal` |
| `knova/backend/tests` | 跨模块集成测试（`//go:build integration`） | 全部模块（仅 `api/`）+ `infra` | `modules/*/internal` |

### API 治理

| 校验层 | 职责 |
|---|---|
| `backend/app/http` | 绑定 HTTP 请求 DTO，通过 Gin 内置的 `validator/v10` 校验输入语法与形状，包括必填字段、长度、枚举与数值范围。解析和校验失败统一返回 JSON `400`，请求体超限返回 `413`。 |
| `modules/*/internal/service` | 对所有调用方执行领域不变量，包括名称规范化后的合法性及归档状态下的编辑限制。 |

- **分页上限**：列表 API 的 `limit` 默认为 20，最大为 500。只有经人工明确批准并列入允许名单的端点才可超过 500。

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
