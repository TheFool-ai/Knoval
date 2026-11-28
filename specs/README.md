# Knova Spec-Driven Development (SDD) 规范

所有非琐碎的功能开发、核心模型变更、新知识形态插件接入或契约修改，都必须先在本目录下建立规格包（Spec Pack），评审通过后再进入编码。

## 目录结构

```text
specs/
├── README.md
└── <YYYYMMDD-feature-slug>/
    ├── spec.md    # 需求规格：问题背景、目标/非目标、领域模型与边界条件、验收标准
    ├── plan.md    # 技术方案：涉及的 Go Module、接口契约、DDL/索引变更、测试策略、回滚预案
    └── tasks.md   # 可执行任务清单：按模块拆分的原子开发项与验证命令
```

## 编写要求

1. **`spec.md`（What & Why）**：
   - 明确关联的 `Workspace` / `Artifact` / `ChangeSet` 不变量。
   - 列出涉及的红线、意图约束及 `ConfirmMode` 影响。
   - 给出可量化的验收标准（Acceptance Criteria）。
2. **`plan.md`（How）**：
   - 显式声明依赖边界是否符合 `AGENTS.md` 中的模块红线。
   - 若涉及数据库表结构变更，需同步规划 `contracts/sql/` 迁移脚本。
   - 若涉及物化或指标变化，需同步更新 `ops/observability.md` 与相关 Runbook。
3. **`tasks.md`（Execution）**：
   - 每个任务应能独立提交并通过 `make check-arch && make test`。
   - 跨模块集成场景必须明确列出 `backend/tests` 集成测试用例。
