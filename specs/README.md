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

> **核心对齐原则：自上而下 + 多图少字（Top-Down & Diagram-First）**
> 所有技术方案必须按 **「产品能力树 → 对外 API 流程图 → 领域模型与状态机 → 数据表与模块落点」** 自上而下对齐，优先用 **Mermaid 图（流程图、时序图、状态图、ER 图）+ 精炼表格** 表达，避免大段纯文字堆砌。

1. **`spec.md`（What & Why）**：
   - 先用图表明确关联的能力树节点、核心业务流程与边界条件。
   - 明确关联的 `Workspace` / `Artifact` / `ChangeSet` 不变量及验收标准。
2. **`plan.md`（How）**：
   - 先给分层交互图与每个对外 API 的 Mermaid 流程图（同步落盘到 `docs/api/`）。
   - 显式声明依赖边界是否符合 `AGENTS.md` 模块红线，列出 DDL/索引与指标变更。
3. **`tasks.md`（Execution）**：
   - 每个任务应能独立提交并通过 `make check-arch && make test`。
   - 跨模块集成场景必须明确列出 `backend/tests` 集成测试用例。
