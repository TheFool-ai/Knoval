# 领域能力地图（Domain Capabilities Map）

## 1. 一期核心能力域

### A. 空间域（`modules/workspace`）
- **空间定义**：管理领域目标（Goal）、边界（Boundary）与红线声明（Redlines）。
- **样例问题管理**：维护空间样例问题集，为场景画像提供意图锚点（预留评测升级钩子）。
- **场景画像生成与版本化**：管理 `ScenarioProfile`，指导编译器启用哪些基础/组合知识形态。
- **空间策略配置**：配置上游发布后的影响跟随策略（`auto_draft` / `mark_stale` / `human_review`）与默认确认策略。

### B. 资产内核域（`modules/asset`）
- **通用不可变版本内核**：管理 `ItemRevision`（内容寻址去重）、分层 `Manifest` 与单调 `ArtifactVersion`。
- **草稿隔离与并发控制**：所有会话修改落 `Draft` 覆盖层，发布期校验 `BaseVersionID` 防止覆盖冲突。
- **原子变更集（`ChangeSet`）**：支持跨产物原子发布、原子回滚；回滚生成新版本号并将旧问题版本标为 `retracted`。
- **血缘追踪与影响分析**：基于固定 `ItemRevision` 建立引用边，支持上游发布后的反向受影响产物定位。
- **意图约束控制**：存储并校验版本化的 `IntentConstraint`，约束冲突时阻断自动发布。
- **自动发布门控**：校验 `ConfirmMode`（`auto`/`manual`/`locked`）+ 规则检查 + 意图约束 + 红线条件。
- **插件注册表**：按形态注册 `TypeAdapter`、`Materializer` 与 `PublishGate` 检查链。

### C. 编译与加工域（`modules/compile`）
- **纵向形态插件**：
  - 基础形态：`anchor`、`fact`、`entity`
  - 组合形态：`tree`、`graph`、`timeline`、`wiki`、`sop`
- **编译编排与影响跟随**：依据 `ScenarioProfile` 生成编译 DAG，上游发布后沿血缘执行空间影响策略。
- **专用 Agent 定义**：定义 `planner`（画像与编译计划）、`compiler`（文档编译与派生生成）、`editor`（人机交互修改与意图约束提炼）。

### D. Agent 执行底座域（`modules/agent`）
- **会话与事件日志**：纯机制化的 `Session` 生命周期与不可变追加 `EventLog`。
- **工具注册中心**：强类型 `Tool` 注册与分发机制。
- **模型路由**：按任务级别与成本策略抽象 LLM 调用路由。
- **任务 DAG 引擎**：依赖拓扑排序、并行执行与失败传播。

### E. 基础设施域（`infra`）
- **对象存储**：原始文档与大体积二进制载荷存储。
- **关系库事务层**：承接逻辑版本、清单、草稿、变更集与血缘的 ACID 事务。
- **双通道检索引擎与物化调度**：物理隔离 `source` 原文索引与 `derived` 派生索引，异步增量物化已发布版本。
- **可观测性**：全链路 `TraceContext` 与 5 项核心运行指标采集。

## 2. 二期预留能力域（已预留契约，一期不实现业务流）
- **评测与质量门禁**：`PublishGate` 自动化评测链 + `SampleQuestion` 升级为回归评测集。
- **消费出口**：基于 `PointInTimeReader` 的只读已发布物化态检索与会话时间点绑定。
- **消费回流**：通过 `FeedbackSink` 将线上问答日志与纠错反馈汇聚至待处理区。
