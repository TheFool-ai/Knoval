# 对外 API 流程图手册：System（全局中间件与系统接口）

> 本文件描述 `backend/app/http/router.go` 的全局 HTTP 切面中间件、通用请求绑定校验规则以及平台级系统接口（不属于任何业务领域模块）。

---

## 1. 全局 HTTP 中间件与校验链路（所有接口前置）

```mermaid
flowchart TD
    REQ["HTTP 请求进入 Gin Router"] --> RID["requestID 中间件: 校验或生成 X-Request-ID"]
    RID --> TRACE["traceContext 中间件: 解析 Traceparent 注入 Context"]
    TRACE --> LOG["requestLogging 中间件: 记录耗时与状态码"]
    LOG --> REC["recovery 中间件: 捕获 panic 返回 500"]
    REC --> ROUTE["分发到具体业务 Handler"]
```

- 请求 DTO 解析与 `validator/v10` 标签校验由 `app/http/binding.go` 统一处理：输入无效返回 `400` + `{"error":"..."}`，JSON 请求体超过 1 MiB 返回 `413`。
- 领域服务层（`modules/*/internal/service`）继续独立守护领域不变量（如名称规范化、归档态只读等）。

---

## 2. `GET /healthz`（健康检查）

- **能力节点**：`CAP-INFRA-RUNTIME`
- **代码入口**：`backend/app/http/router.go`
- **响应**：`200 OK` (`{"status": "ok"}`)

```mermaid
flowchart TD
    A["GET /healthz"] --> B["router.go 匿名 Handler"]
    B --> C["返回 200 OK: status=ok"]
```
