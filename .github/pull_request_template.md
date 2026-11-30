## 变更摘要 (Summary)
- 关联 Spec：`specs/<feature>/spec.md`
- 关联能力节点：`CAP-...`

## 架构防腐 5 问自检（必填）
- [ ] **归属唯一**：新增概念与数据库表唯一归属单一业务模块，无跨模块重复建模或跨表 SQL JOIN。
- [ ] **门面纯净**：模块对外仅通过 `api/` 暴露最小稳定契约，未泄漏数据库自增 `id`、PO 结构或第三方底层驱动（`pgx`/`gin`/`go-redis`）。
- [ ] **层内解耦**：`internal/model/` 无第三方依赖与序列化/DB 标签；`internal/service/` 不直接引入 DB/Redis/HTTP 驱动。
- [ ] **编排归位**：跨模块协同逻辑位于 `backend/app/orchestrator/`（或 `compile`），平级基础模块零耦合。
- [ ] **能力树同步**：已更新 `docs/domain/capabilities.yaml` 并运行 `make sync-capabilities`，本地 `bash scripts/check-arch.sh` 全部通过。
- [ ] **API 流程图**：每个新增/变更的对外 HTTP 接口均已在 `docs/api/<domain>.md` 补充或更新 Mermaid 流程图。

## 验证记录 (Verification)
- [ ] `bash scripts/check-arch.sh`
- [ ] `make test`
- [ ] `make test-integration`（如涉及 DB / 跨模块联调）
