# 可观测性规范（Observability Specification）

## 1. `TraceContext` 必带字段

所有跨模块调用、异步编译任务、Agent 事件日志与物化任务必须透传以下上下文结构（实现见 `backend/infra/telemetry`）：

| 字段名 | 类型 | 必填场景 | 说明 |
|---|---|---|---|
| `trace_id` | `string` | 全局必填 | 端到端分布式追踪 ID |
| `span_id` | `string` | 全局必填 | 当前调用跨度 ID |
| `workspace_id` | `string` | 所有业务请求必填 | 所属知识空间 ID |
| `session_id` | `string` | 会话/编译/编辑必填 | Agent 执行会话 ID |
| `changeset_id` | `string` | 发布/回滚/物化必填 | 关联原子变更集 ID |
| `artifact_id` | `string` | 单产物操作必填 | 目标受管产物 ID |
| `index_channel` | `string` | 物化与检索必填 | 物理通道标识（`source` 或 `derived`） |

## 2. 5 个核心指标（Core Metrics）

| # | 指标名 | 类型 | 标签（Labels） | 告警阈值建议 | 含义 |
|---|---|---|---|---|---|
| 1 | `knova_compile_duration_seconds` | Histogram | `workspace_id`, `form_type`, `status` | P95 > 120s | 单形态编译任务端到端耗时 |
| 2 | `knova_changeset_publish_total` | Counter | `workspace_id`, `actor_type`, `result` (`committed`/`conflict`/`gate_blocked`/`constraint_blocked`) | 冲突/阻断率 > 15% | 变更集发布结果分布（监控并发冲突与约束阻断） |
| 3 | `knova_materialization_lag_seconds` | Gauge / Histogram | `index_channel` (`source`/`derived`) | P99 > 30s 或连续失败 > 3 次 | 逻辑发布 `published_at` 到物理物化完成的延迟 |
| 4 | `knova_materialization_failures_total` | Counter | `index_channel`, `form_type`, `error_kind` | 5m 内 > 0 触发预警 | 物化同步失败次数（触发排障手册） |
| 5 | `knova_lineage_impact_fanout` | Histogram | `workspace_id`, `impact_policy` | P95 > 50 产物 | 单次上游发布沿血缘反向命中的下游产物扇出规模 |
