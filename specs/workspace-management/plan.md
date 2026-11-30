# Plan: Workspace Management 分层实现方案（最终定稿）

## 1. 最终目录与分层结构

```text
backend/
├── app/                         # 1. 应用层（单入口单体，默认 mode=all，后续可按 mode=api|worker 拆容器）
│   ├── go.mod
│   ├── main.go                  # 唯一启动入口、配置加载、依赖装配与优雅关停
│   ├── http/                    # 对外 HTTP 接口层（Gin 路由、中间件、独立 DTO 与 validator/v10 绑定校验、Handler、错误码映射）
│   └── orchestrator/            # 应用编排层（编排各 modules/*/api，承接单模块与跨模块业务流程）
│
├── modules/
│   └── workspace/               # 2. 空间业务模块（高内聚 + Go internal 编译器物理封装）
│       ├── go.mod
│       ├── api/                 # 唯一对外能力出口（Service 接口、公开视图模型、错误、工厂入口）
│       └── internal/            # 外部绝对禁止 import
│           ├── model/           # 领域实体文件夹（workspace.go, profile.go, status.go, errors.go）
│           ├── service/         # 领域服务层（纯业务规则、ID 生成、缓存编排；禁止引 DB/Redis/HTTP 驱动）
│           └── repo/            # 模块内独立仓储层（PG 事务/LEFT JOIN <-> model.Workspace + sqlcgen/ + Redis 缓存适配）
│
├── infra/                       # 3. 纯技术底座层（无业务概念）
│   ├── go.mod
│   ├── config/                  # Viper（config.yaml + Docker 环境变量）
│   ├── logging/                 # Go 标准库 slog + TraceContext
│   ├── db/postgres/             # pgx/v5 连接池 + TxManager（ctx 透传事务）+ goose 迁移
│   └── cache/                   # 通用 Cache 接口 + redis (go-redis/v9) + memory 适配器
│
└── tests/                       # 4. 跨模块集成测试（//go:build integration）
```

## 2. 分层硬约束（`scripts/check-arch.sh` 校验）
1. **三类模型隔离**：HTTP DTO（`app/http`）≠ 领域实体（`internal/model`）≠ 数据库行对象 PO（`internal/repo/sqlcgen`）；数据库自增主键 `id` 严禁离开 `internal/repo`。
2. **模块门面隔离**：`app` 与其他模块只能 `import knova/backend/modules/workspace/api`，严禁触碰 `internal/`。
3. **服务与驱动解耦**：`modules/*/internal/service/` 严禁 `import pgx/go-redis/gin/infra/db/infra/cache`，仅依赖仓储抽象接口。
4. **未来可拆原则**：禁止跨模块直接 SQL JOIN 其他模块的表；`app/main.go` 预留 `mode` 启动开关，默认单体运行，后续按需拆分进程。

## 3. 数据库契约（`contracts/sql/` + 模块内 `queries.sql` + `sqlc`）
- `contracts/sql/001_create_workspaces.sql`（`goose` Up/Down）：`workspaces` + `workspace_profiles`（每个空间至多一条画像行，由唯一外键约束）。
- `backend/modules/workspace/internal/repo/queries.sql` + `sqlc.yaml`：模块内 SQL 查询文件，输出至 `backend/modules/workspace/internal/repo/sqlcgen`。
- 创建空间只写入 `workspaces`。列表和详情使用 `LEFT JOIN` 与 `COALESCE` 组装聚合。
- 画像首次发生内容变化时使用 `UPSERT` 创建 `workspace_profiles` 行。冲突更新保留未变更字段，并在同一事务更新 `workspaces.updated_at`。
