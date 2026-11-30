# Tasks: Workspace Management

- [ ] **T1. 运行环境与 SQL 契约**
  - `docker-compose.yml`（PostgreSQL 16 + Redis 7）与 `configs/config.example.yaml`
  - `contracts/sql/001_create_workspaces.sql`（goose Up/Down）
  - `backend/modules/workspace/internal/repo/queries.sql` 与 `sqlc.yaml`

- [x] **T2. 纯技术底座 (`backend/infra`)**
  - 初始化 `go.mod`（`pgx/v5`、`go-redis/v9`、`viper`、`goose/v3`）
  - 实现 `config/`、`logging/`、`db/postgres/`、`cache/{cache.go,memory,redis}` 及内存缓存单测

- [x] **T3. 空间业务模块 (`backend/modules/workspace`)**
  - `internal/model/`：`workspace.go`、`profile.go`、`status.go`、`errors.go`
  - `internal/service/`：`ports.go`、`id.go`、`service.go`、`service_test.go`
  - `internal/repo/`：`sqlcgen/`、`repo.go`（主表创建 + 画像 UPSERT 事务 + LEFT JOIN 拼装单实体）、`cache.go`
  - `api/`：对外公开能力接口、视图类型、错误与工厂入口

- [x] **T4. 应用层 (`backend/app`) 与集成测试 (`backend/tests`)**
  - `backend/app/orchestrator/`：应用编排层
  - `backend/app/http/`：对外 Gin 路由、中间件、独立 DTO、Handler、错误码映射及单测
  - `backend/app/main.go`：单入口启动装配（默认单体运行，预留 `mode=all|api|worker`）与优雅关停
  - `backend/tests/workspace_integration_test.go`（`//go:build integration`）

- [x] **T5. 门禁校验**
  - 清理 `.gitkeep`，运行 `bash scripts/check-arch.sh` 全部通过
