# Spec: Workspace Management（空间管理一期）

## 1. 背景与目标

落地 Knova 的第一个业务模块——**空间管理（Workspace Management）**，并同步建立清晰的分层架构与最小可运行基础设施底座（Docker Compose + PostgreSQL 16 + Redis 7 + Gin HTTP 入口）。

### 核心设计原则
- **领域实体与底层存储分离**：业务视角只有一个完整聚合实体 `Workspace`（内嵌自生长场景画像 `Profile`）；底层 PostgreSQL 物理拆分为 `workspaces` 与 `workspace_profiles` 两张 1:1 表，并持有仅内部使用的自增主键 `id`（不向业务层和 API 泄漏）。
- **零表单门槛、画像自生长**：创建空间时仅需提供 `name`；系统在同事务中自动初始化一条空的 `workspace_profiles`（`objective`/`audience`/`scope`/`redlines` 均默认 `""`），后续由人或 Agent 局部更新逐步生长。
- **空间无整体版本**：`Workspace` 不维护全局版本号；允许重名与重命名。

### 非目标（本期不做）
- `sample_questions` 表、编译策略 `compile_spec`、Agent 自动生成画像触发器。
- 对象存储（S3/MinIO）、双通道检索引擎、多级缓存（L1+L2）。
- 登录鉴权与复杂 RBAC 权限模型。

## 2. 领域模型（Domain Aggregate）

```text
Workspace (Aggregate Root)
├── WorkspaceID : string    (对外唯一业务 ID，格式 ws_<26位时间有序ID>)
├── Name        : string    (非空，trim 后 1..128 字符，允许重名/重命名)
├── Status      : Status    ("active" | "archived")
├── Profile     : Profile   (内嵌值对象，1:1 属于同一个实体)
│   ├── Objective : string  (Markdown，核心目标，默认 "")
│   ├── Audience  : string  (Markdown，消费主体/面向客户，默认 "")
│   ├── Scope     : string  (Markdown，范围边界，默认 "")
│   └── Redlines  : string  (Markdown，硬红线与禁止项，默认 "")
├── CreatedAt   : time.Time
└── UpdatedAt   : time.Time
```

## 3. 业务规则与不变量
1. 创建空间只需 `name`（必填，去首尾空白后不能为空且不超过 128 字符），默认 `status = active`，同事务创建空的 `workspace_profiles`。
2. 允许空间重名与重命名。
3. 归档（`archive`）为幂等或明确状态流转（`active` → `archived`）；**已归档空间为只读**，禁止修改名称或修改画像（返回 `ErrWorkspaceArchived` → HTTP 409）。
4. 支持取消归档恢复（`restore`：`archived` → `active`）。
5. 局部更新画像（`PATCH /profile`）支持只传 4 个字段的任意子集（指针/Optional 语义），未传字段保持原值不变。
6. 详情查询支持单级 Redis 缓存（Key: `workspace:{workspace_id}`）；所有写操作（改名、改画像、归档、恢复）成功后失效对应缓存 Key；列表查询直连 DB 不缓存。

## 4. 对外 HTTP API（v1）

| 方法与路径 | 说明 | 请求体 / 查询参数 | 响应状态 |
|---|---|---|---|
| `GET /healthz` | 健康检查 | — | `200 OK` |
| `POST /api/v1/workspaces` | 创建空间 | `{"name": "..."}` | `201 Created` |
| `GET /api/v1/workspaces` | 空间列表 | `?status=active&limit=20&offset=0` | `200 OK` / `400` |
| `GET /api/v1/workspaces/:workspace_id` | 空间详情（含 Profile） | — | `200 OK` / `404` |
| `PATCH /api/v1/workspaces/:workspace_id` | 更新空间（改名） | `{"name": "..."}` | `200 OK` / `400` / `404` / `409` |
| `PATCH /api/v1/workspaces/:workspace_id/profile` | 局部更新画像 | `{"objective"?: "...", "audience"?: "...", "scope"?: "...", "redlines"?: "..."}` | `200 OK` / `400` / `404` / `409` |
| `POST /api/v1/workspaces/:workspace_id/archive` | 归档空间 | — | `200 OK` / `404` |
| `POST /api/v1/workspaces/:workspace_id/restore` | 恢复归档空间 | — | `200 OK` / `404` |

空间列表的 `status` 查询参数省略或为空时默认为 `active`，仅返回活跃空间。`status=archived` 仅返回归档空间，`status=all` 返回所有状态的空间。其他值返回 `400 Bad Request`。

空间列表的 `limit` 查询参数省略时默认为 20，允许的整数范围为 1 到 500（含）。超出范围（包括大于 500）或无效的值返回 `400 Bad Request`。

## 5. 验收标准
- 通过 `bash scripts/check-arch.sh` 全部模块红线校验。
- `modules/workspace` 单元测试覆盖：创建、重命名、归档后禁止修改、恢复后可修改、画像局部更新不覆盖未传字段、缓存命中与写后失效。
- `repo` 仓储层清晰封装 `workspaces` + `workspace_profiles` 双表事务与映射，不向领域层暴露自增 `id` 和 SQL/DB 标签。
- `apps/api` 对外接口层独立管理 Gin 路由、HTTP DTO 和错误码映射，不向业务层传递 `*gin.Context`。
