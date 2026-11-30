# 统一语言词汇表（Ubiquitous Language Glossary）

本文档定义业务术语与代码命名的一一映射，所有代码、SQL 表结构、API 契约与文档必须严格保持一致。

| 业务术语 | 英文 / 代码命名 | 所属模块 | 精确定义 |
|---|---|---|---|
| 空间 | `Workspace` | `workspace` | 按领域目标划定的知识编译边界。无整体版本号，当前状态由各产物已发布版本集合构成。 |
| 空间状态 | `Status` | `workspace` | `active` 表示可修改名称与画像，`archived` 表示只读，可恢复为 `active`。 |
| 空间画像 | `Profile` | `workspace` | 空间聚合内的值对象，包含目标、受众、范围与红线四个 Markdown 字段，创建时均为空，首次发生内容变化时才写入画像行。 |
| 领域边界 | `Boundary` | `workspace` | 空间的纳入范围、排除范围与红线规则定义。 |
| 样例问题 | `SampleQuestion` | `workspace` | 用户提供的典型业务问题，用于生成场景画像；预留升级为评测用例的能力。 |
| 场景画像 | `ScenarioProfile` | `workspace` | 基于目标、文档特征与样例问题编译生成的结构化画像，决定要产出哪些形态及策略。 |
| 影响策略 | `ImpactPolicy` | `workspace` | 上游产物发布后对受影响下游的处理策略：`auto_draft`、`mark_stale`、`human_review`。 |
| 受管产物 | `Artifact` | `asset` | 空间内按特定知识形态组织的逻辑知识单元（如某份事实集、实体表、SOP 卡）。 |
| 确认开关 | `ConfirmMode` | `asset` | 产物发布确认模式：`auto`（满足规则可自动发布）、`manual`（需人工确认）、`locked`（禁止发布）。 |
| 条目修订 | `ItemRevision` | `asset` | 不可变的最小内容单元，按标准化内容 SHA-256 哈希（`NormalizedHash`）寻址去重。 |
| 分层清单 | `Manifest` / `ManifestLayer` | `asset` | 描述一个产物版本包含哪些 `ItemRevision` 的结构化分层清单。 |
| 正式版本 | `ArtifactVersion` | `asset` | 仅在发布时生成的单调递增版本号，携带发布时间戳与状态（`published` / `retracted`）。 |
| 撤回标记 | `retracted` | `asset` | 回滚时打在问题版本上的不可变标记，防止相同输入重编译时把历史缺陷重新带回。 |
| 草稿覆盖层 | `Draft` | `asset` | 会话期间所有编辑写入的隔离层，记录 `BaseVersionID` 用于发布期并发冲突检测。 |
| 变更集 | `ChangeSet` | `asset` | 一次会话多产物协同变更的原子提交与原子回滚单元（单本地数据库事务）。 |
| 血缘边 | `LineageEdge` | `asset` | 指向固定 `ItemRevision` 哈希的上下游依赖关系，用于反向影响分析与溯源。 |
| 意图约束 | `IntentConstraint` | `asset` | 有版本的控制类资产，记录人让 Agent 修改产物的原因/约束；后续重编译必须遵守，冲突禁止自动发布。 |
| 形态适配器 | `TypeAdapter` | `asset` (接口) / `compile` (实现) | 负责特定知识形态的标准化哈希规范化、校验与结构化解析的插件接口。 |
| 物化器 | `Materializer` | `asset` (接口) / `infra` (实现) | 将当前已发布逻辑状态增量同步到物理检索引擎（`source` 或 `derived` 隔离通道）的接口。 |
| 发布门禁 | `PublishGate` | `asset` (预留接口) | 发布前检查链接口（规则检查、红线检测、二期评测回归）。 |
| 物理通道 | `IndexChannel` | `asset` / `infra` | 物理索引隔离通道：`source`（原文索引）与 `derived`（派生内容索引），严禁混库/混索引。 |
| 执行会话 | `Session` | `agent` | Agent 单次规划、编译或交互式编辑的执行上下文与生命周期。 |
| 事件日志 | `Event` / `EventLog` | `agent` | 会话内追加写的工具调用、模型响应与状态变更审计日志。 |
| 任务图 | `TaskDAG` | `agent` | 编排多步编译与影响跟随任务的有向无环图调度机制。 |
