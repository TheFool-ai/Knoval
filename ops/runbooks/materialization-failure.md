# 排障手册：物理物化失败与变更集回滚（Materialization Failure & Rollback Runbook）

## 适用告警
- `knova_materialization_failures_total > 0`
- `knova_materialization_lag_seconds > 30s` 持续 5 分钟
- `materialization_jobs` 出现 `status = 'dead_letter'`

## 核心原则
1. **逻辑层是唯一事实来源**：PostgreSQL 中已提交的 `ArtifactVersion` 与 `ChangeSet` 始终可信，物理检索引擎只是可重建投影。
2. **双通道严禁串写**：`source` 通道与 `derived` 通道必须独立排查与重建，禁止将派生产物写入原文索引。
3. **回滚不删历史**：业务内容有误时，必须通过 `ChangeSet` 回滚生成新版本号并标 `retracted`，严禁手工 `DELETE` 数据库记录。

## 1. 快速分诊（Triage）

1. 查询失败或死信物化任务：
   ```sql
   SELECT id, workspace_id, changeset_id, artifact_id, artifact_version_id,
          index_channel, status, attempt_count, last_error, scheduled_at
   FROM materialization_jobs
   WHERE status IN ('failed', 'dead_letter')
   ORDER BY scheduled_at DESC
   LIMIT 50;
   ```
2. 按 `trace_id` / `changeset_id` 检索 `knova-worker` 日志，区分错误类型：
   - **A 类（物理索引瞬时故障）**：连接超时、限流、磁盘满。
   - **B 类（通道隔离违例）**：形态通道配置与目标索引不匹配（如 `fact` 误投 `source`）。
   - **C 类（数据契约/内容缺陷）**：某 `ArtifactVersion` 的 `Manifest` 或 `ItemRevision` 包含下游索引无法解析的异常载荷。

## 2. 处置步骤

### 场景 A：物理索引瞬时故障
1. 确认目标索引集群（`search-source-index` 或 `search-derived-index`）恢复健康。
2. 将受影响任务重置为 `pending` 重试（保持幂等，以当前 `artifacts.current_version_id` 为准）：
   ```sql
   UPDATE materialization_jobs
   SET status = 'pending', attempt_count = 0, last_error = NULL
   WHERE id = '<job_id>' AND status IN ('failed', 'dead_letter');
   ```
3. 观察 `knova_materialization_lag_seconds` 回落至正常阈值。

### 场景 B：物理索引与逻辑态漂移（需全量/单产物重建）
1. 暂停对应 `index_channel` 的异常消费（不影响另一通道在线检索）。
2. 从逻辑层读取 `artifacts.current_version_id` 对应的最新 `published` `Manifest`，按通道触发 Worker 全量重放（Reindex）。
3. 核对物理索引文档数与 `artifacts` 活跃产物条目数一致。

### 场景 C：已发布版本存在内容或结构缺陷（执行变更集回滚）
1. 通过 `knova-api` 调用变更集回滚接口（或按单产物回滚），**不要手动改表**：
   - 系统将在单事务内生成新的递增 `ArtifactVersion`（指向回滚目标的历史 `Manifest`）。
   - 问题版本会被标记为 `retracted`（防止相同输入重编译时将缺陷重新带回）。
   - 自动产生新的 `materialization_jobs` 将物理索引同步回安全版本。
2. 验证 `materialization_jobs` 新任务变为 `succeeded`，并确认旧问题版本在 `artifact_versions` 中 `status = 'retracted'`。

## 3. 事后复盘（Post-Incident）
- 若属于 C 类缺陷，补充对应形态 `TypeAdapter.Validate` 校验规则，并在 `specs/` 中登记回归用例。
- 若由高扇出血缘触发物化积压，核查 `knova_lineage_impact_fanout` 并调整对应空间的 `impact_policy`。
