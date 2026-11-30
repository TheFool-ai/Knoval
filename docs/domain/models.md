# 领域核心不变量与状态机（Domain Models & Invariants）

## 1. 核心不变量（Core Invariants）

1. **空间无整体版本**：`Workspace` 不维护全局自增版本号；任意时刻 `T` 的空间视图等价于 `published_at <= T` 且未被覆盖的各产物最新 `ArtifactVersion` 集合。
2. **条目修订不可变（Immutable `ItemRevision`）**：所有内容经 `TypeAdapter.Canonicalize` 标准化后计算 SHA-256 哈希寻址；任何内容修改必然产生新 `ItemRevision`，绝不原地覆盖。
3. **草稿不产生正式版本**：会话内的所有编辑操作（无论人或 Agent）仅写入 `Draft` 覆盖层，并绑定 `BaseVersionID`。只有 `ChangeSet` 成功提交时才分配正式 `ArtifactVersion.VersionNumber`。
4. **发布期乐观并发校验**：提交 `Draft` 时，要求 `Draft.BaseVersionID == Artifact.CurrentVersionID`（首次发布均为空）。不一致即返回 `ErrVersionConflict` 并中止整个 `ChangeSet` 事务。
5. **变更集原子性**：一个 `ChangeSet` 内包含的所有产物版本发布、当前指针切换、血缘写入与草稿关闭必须在同一个本地数据库事务中原子生效或原子回滚。
6. **回滚不改历史 + `retracted` 防回潮**：回滚不会删除或修改已有 `ArtifactVersion`，而是生成一个新的更高版本号指向目标历史 `Manifest`，同时将出问题的中间版本标记为 `retracted`。重编译时若产物内容哈希命中曾被 `retracted` 的版本且无新意图授权，必须阻断自动发布。
7. **意图约束强制执行**：当 `IntentConstraint` 为激活状态且与待发布草稿冲突时，严禁自动发布（无论 `ConfirmMode` 是否为 `auto`），必须交由人工裁决或更新约束。
8. **确认开关与一期默认值**：
   - `locked`：任何自动或人工发布均被阻止，需先解锁。
   - `manual`：Agent 不可自动发布，必须显式人工确认。
   - `auto`：仅在满足「规则检查通过 + 无意图约束冲突 + 不触碰红线 + `PublishGate` 通过」时允许自动发布。
   - **一期默认**：仅 `fact` 为 `auto`，其余形态（`anchor`、`entity`、`tree`、`graph`、`timeline`、`wiki`、`sop`）均为 `manual`。
9. **逻辑与物理分离 + 双通道隔离**：物理检索引擎不存历史版本，只存当前已发布态的增量物化副本；`source` 通道（原文）与 `derived` 通道（派生知识）物理隔离，禁止跨通道写入或混排。

## 2. `ChangeSet` 状态机

```mermaid
stateDiagram-v2
    [*] --> open: CreateChangeSet()
    open --> committed: Commit() [DB Tx Success]
    open --> aborted: Abort() / Validation or Conflict Failure
    committed --> rolled_back: Rollback() [New Version + Retract Faulty]
    aborted --> [*]
    rolled_back --> [*]
```

| 状态 | 含义 | 允许迁移 |
|---|---|---|
| `open` | 会话收集草稿变更中，尚未生效 | `committed`、`aborted` |
| `committed` | 已在本地事务中原子发布，所有产物指针已切换 | `rolled_back` |
| `aborted` | 因冲突、门禁失败或人工取消而作废 | 终态 |
| `rolled_back` | 已通过补偿提交生成新版本并标记原版本 `retracted` | 终态 |

## 3. `ArtifactVersion` 状态机

```mermaid
stateDiagram-v2
    [*] --> published: ChangeSet Committed
    published --> retracted: Rollback(Artifact or ChangeSet)
    retracted --> [*]
```

| 状态 | 含义 | 说明 |
|---|---|---|
| `published` | 正式已发布版本，可作为当前指针或时间点视图成员 | 发布时间戳 `PublishedAt` 不可变 |
| `retracted` | 已撤回的问题版本 | 保留历史用于审计，并在重编译时用于防回潮校验 |

## 4. `Draft` 生命周期

```mermaid
stateDiagram-v2
    [*] --> active: SaveDraft(BaseVersionID)
    active --> active: EditDraft()
    active --> published: Included in Committed ChangeSet
    active --> discarded: Discard() / BaseVersion Superseded
```


## 空间生命周期

- 创建 `Workspace` 时仅写入状态为 `active` 的主表行，返回空 `Profile`。读取时缺少画像行也返回空 `Profile`。
- 归档将 `active` 转为 `archived`，恢复将 `archived` 转为 `active`。重复归档或恢复为幂等操作。
- `archived` 空间仍可查询。改名和画像修改必须在同一事务内读取并校验当前状态。
- `Profile` 的局部更新只修改显式传入的字段，空字符串用于清空字段。首次发生内容变化时创建画像行，与主表时间戳在同一事务内写入。
