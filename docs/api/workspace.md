# 对外 API 流程图手册：Workspace（空间管理）

> 本文件覆盖 `backend/app/http/router.go` 中已注册的全部对外 HTTP 接口。每个接口均展示从 `app/http` → `app/orchestrator` → `modules/workspace/api` → `internal/service` → `internal/repo` → `PostgreSQL / Redis` 的完整链路、错误分支与事务/缓存边界，便于每次变更 Review。

---

## 0. 全局 HTTP 中间件链路（所有接口前置）

```mermaid
flowchart TD
    REQ["HTTP 请求进入 Gin Router"] --> RID["requestID 中间件: 校验或生成 X-Request-ID"]
    RID --> TRACE["traceContext 中间件: 解析 Traceparent 注入 Context"]
    TRACE --> LOG["requestLogging 中间件: 记录耗时与状态码"]
    LOG --> REC["recovery 中间件: 捕获 panic 返回 500"]
    REC --> ROUTE["分发到具体 Handler"]
```

请求 DTO 的解析与 `validator/v10` 标签校验由 `app/http` 的绑定助手处理。输入无效时统一返回 `400` 和 `{"error":"..."}`，JSON 请求体超过 1 MiB 时返回 `413`。领域服务继续执行名称规范化、归档编辑限制等业务规则。

---

## 1. `GET /healthz`（健康检查）

- **能力节点**：`CAP-INFRA-RUNTIME`
- **代码入口**：`backend/app/http/router.go`
- **响应**：`200 OK` (`{"status": "ok"}`)

```mermaid
flowchart TD
    A["GET /healthz"] --> B["router.go 匿名 Handler"]
    B --> C["返回 200 OK: status=ok"]
```

---

## 2. `POST /api/v1/workspaces`（创建空间）

- **能力节点**：`CAP-WS-01`
- **代码入口**：`backend/app/http/workspace_handler.go` → `modules/workspace`
- **关键不变量**：只需传 `name`；仅向 `workspaces` 插入一行，返回含空 `Profile` 的聚合实体。

```mermaid
flowchart TD
    A["POST /api/v1/workspaces"] --> B["bindJSON: 限制 1 MiB, 读取单个 JSON 对象"]
    B -->|"超限"| E413["413 Request Entity Too Large"]
    B -->|"JSON 非法或有尾随内容"| E400["400 JSON 错误响应"]
    B -->|"解析成功"| V["validator/v10 校验 nameRequest: name 必填且为 1..128 字符"]
    V -->|"校验失败"| E400
    V -->|"通过"| C["orchestrator.Workspace -> api.Service.Create"]
    C --> D["service.Create: trim 名称, 校验 1..128 字符且无 NUL"]
    D -->|"名称不满足领域规则"| E400
    D -->|"通过"| E["TimeOrderedIDs.NewID 生成 ws_ 前缀唯一 ID"]
    E --> F["repo.Create: TxManager.WithinTx 开启本地事务"]
    F --> G["INSERT workspaces (status=active)"]
    G -->|"写入失败"| E500["事务回滚 -> 500 Internal Server Error"]
    G -->|"写入成功"| CM["事务提交 -> 返回聚合根 model.Workspace (空 Profile)"]
    CM --> OK["写 Location Header, 返回 201 Created + workspaceResponse"]
```

---

## 3. `GET /api/v1/workspaces`（空间列表）

- **能力节点**：`CAP-WS-02`
- **关键规则**：
  - `status` 省略或为空默认 `active`；支持 `active` / `archived` / `all`（其余 `400`）。
  - `limit` 省略默认 `20`，允许 `1..500`（`<=0`、空值或 `>500` 返回 `400`）。
  - `offset` 省略默认 `0`，须为非负 int32（空值、负数或格式错误返回 `400`）。
  - 列表直连 PostgreSQL（不走详情缓存），使用 `LEFT JOIN`，缺少画像行时返回空 `Profile`。

```mermaid
flowchart TD
    A["GET /api/v1/workspaces"] --> B["bindQuery: 将查询参数绑定到 listWorkspacesQuery"]
    B -->|"解析失败或分页参数为空"| E400["400 JSON 错误响应"]
    B -->|"绑定成功"| V["validator/v10 校验 status 枚举, limit 1..500, offset ≥ 0"]
    V -->|"校验失败"| E400
    V -->|"通过"| D["应用分页默认值, 空 status 取 active, all 禁用过滤"]
    D --> F["orchestrator -> api.Service.List -> service.List"]
    F --> G["service 二次兜底校验 limit <= 500 与 status 合法性"]
    G --> H["repo.List: workspaces LEFT JOIN workspace_profiles (ORDER BY created_at DESC)"]
    H --> OK["转 []workspaceResponse, 返回 200 OK"]
```

---

## 4. `GET /api/v1/workspaces/:workspace_id`（空间详情）

- **能力节点**：`CAP-WS-02`
- **关键规则**：详情走 Cache-Aside（Key: `workspace:{workspace_id}`）；未命中时使用 `LEFT JOIN` 组装聚合实体并回填缓存，缺少画像行时返回空 `Profile`。

```mermaid
flowchart TD
    A["GET /api/v1/workspaces/:workspace_id"] --> B["orchestrator -> api.Service.Get -> service.Get"]
    B --> C["repo.Cache.Get: 查询 workspace:{id} (事务内跳过缓存)"]
    C -->|"命中且 JSON 合法"| HIT["直接返回 model.Workspace"]
    C -->|"未命中或缓存异常"| D["repo.Load: 开启短事务 + SELECT FOR SHARE"]
    D -->|"pgx.ErrNoRows"| E404["404 ErrNotFound"]
    D -->|"存在"| E["workspaces LEFT JOIN workspace_profiles 还原聚合根"]
    E --> F["onRead 回调: Redis SetNX 回填缓存 (1s 超时, 失败仅告警)"]
    F --> OK["转 workspaceResponse, 返回 200 OK"]
    HIT --> OK
```

---

## 5. `PATCH /api/v1/workspaces/:workspace_id`（空间重命名）

- **能力节点**：`CAP-WS-03`
- **关键规则**：允许重名/重命名；**已归档空间禁止修改（`409`）**；事务提交后通过 `AfterCommit` 异步安全失效缓存。

```mermaid
flowchart TD
    A["PATCH /api/v1/workspaces/:workspace_id"] --> B["bindJSON: 限制 1 MiB, 读取单个 JSON 对象"]
    B -->|"超限"| E413["413 Request Entity Too Large"]
    B -->|"JSON 非法或有尾随内容"| E400["400 JSON 错误响应"]
    B -->|"解析成功"| V["validator/v10 校验 nameRequest: name 必填且为 1..128 字符"]
    V -->|"校验失败"| E400
    V -->|"通过"| C["orchestrator -> api.Service.Rename -> service.Rename"]
    C --> D["normalizeName: 校验 1..128 字符且非空/无 NUL"]
    D -->|"名称不满足领域规则"| E400
    D -->|"通过"| E["repo.Update: WithinTx + SELECT FOR UPDATE 锁聚合根"]
    E -->|"不存在"| E404["404 ErrNotFound"]
    E -->|"存在"| F{"当前 status == archived?"}
    F -->|"是"| E409["回滚 -> 409 ErrWorkspaceArchived"]
    F -->|"否"| G["UPDATE workspaces SET name, updated_at"]
    G --> H["事务提交 Commit"]
    H --> I["AfterCommit: Delete 缓存 workspace:{id}"]
    I --> OK["返回 200 OK + 最新 workspaceResponse"]
```

---

## 6. `PATCH /api/v1/workspaces/:workspace_id/profile`（自生长场景画像局部更新）

- **能力节点**：`CAP-WS-04`
- **关键规则**：4 个槽位（`objective`/`audience`/`scope`/`redlines`）均为指针字段，首次发生内容变化时使用 `UPSERT` 创建画像行，未传字段默认为空字符串。后续更新保留未传字段的原值。已归档空间返回 `409`。画像写入与 `workspaces.updated_at` 更新在同一事务提交。

```mermaid
flowchart TD
    A["PATCH /api/v1/workspaces/:workspace_id/profile"] --> B["bindJSON: 限制 1 MiB, 绑定单个 JSON 对象至 profilePatchRequest"]
    B -->|"超限"| E413["413 Request Entity Too Large"]
    B -->|"JSON 非法、字段类型不符或有尾随内容"| E400["400 JSON 错误响应"]
    B -->|"绑定成功（4 个可选字符串槽位）"| C["orchestrator -> api.Service.UpdateProfile -> service.UpdateProfile"]
    C --> D["repo.Update: WithinTx + SELECT FOR UPDATE 锁聚合根"]
    D -->|"不存在"| E404["404 ErrNotFound"]
    D -->|"存在"| E{"当前 status == archived?"}
    E -->|"是"| E409["回滚 -> 409 ErrWorkspaceArchived"]
    E -->|"否"| F["model.Profile.Apply(patch): 仅覆写非 nil 槽位"]
    F --> G{"内容有实质变化?"}
    G -->|"无变化"| NOOP["直接提交返回当前聚合根"]
    G -->|"有变化"| H["TouchWorkspaceUpdatedAt 更新主表 updated_at"]
    H -->|"成功"| I["UPSERT workspace_profiles (COALESCE 局部更新)"]
    H -->|"失败"| RB["事务回滚 -> 500 Internal Server Error"]
    I -->|"失败"| RB
    I -->|"成功"| J["事务提交 Commit"]
    J --> K["AfterCommit: Delete 缓存 workspace:{id}"]
    K --> OK["返回 200 OK + 最新 workspaceResponse"]
    NOOP --> K
```

---

## 7. `POST /api/v1/workspaces/:workspace_id/archive`（空间归档）

- **能力节点**：`CAP-WS-03`
- **关键规则**：软删除语义（`status` 置为 `archived`，保留全部历史与画像）；幂等操作；提交后失效缓存。

```mermaid
flowchart TD
    A["POST /api/v1/workspaces/:workspace_id/archive"] --> B["orchestrator -> api.Service.Archive -> service.Archive"]
    B --> C["repo.Update: WithinTx + SELECT FOR UPDATE"]
    C -->|"不存在"| E404["404 ErrNotFound"]
    C -->|"存在"| D{"已是 archived?"}
    D -->|"是 (幂等)"| CM["跳过写表, 直接提交"]
    D -->|"否"| E["UPDATE workspaces SET status='archived', updated_at"]
    E --> CM
    CM --> F["AfterCommit: Delete 缓存 workspace:{id}"]
    F --> OK["返回 200 OK (status=archived)"]
```

---

## 8. `POST /api/v1/workspaces/:workspace_id/restore`（恢复归档空间）

- **能力节点**：`CAP-WS-03`
- **关键规则**：将 `status` 恢复为 `active`，重新开放名称和画像修改；幂等操作；提交后失效缓存。

```mermaid
flowchart TD
    A["POST /api/v1/workspaces/:workspace_id/restore"] --> B["orchestrator -> api.Service.Restore -> service.Restore"]
    B --> C["repo.Update: WithinTx + SELECT FOR UPDATE"]
    C -->|"不存在"| E404["404 ErrNotFound"]
    C -->|"存在"| D{"已是 active?"}
    D -->|"是 (幂等)"| CM["跳过写表, 直接提交"]
    D -->|"否"| E["UPDATE workspaces SET status='active', updated_at"]
    E --> CM
    CM --> F["AfterCommit: Delete 缓存 workspace:{id}"]
    F --> OK["返回 200 OK (status=active)"]
```
