# Knova — AI Engineering Control Plane

Knova is a **scenario-driven knowledge compilation system** (Go 1.23+ modular monolith + Vite/TS frontend).
This file is the single entry point for AI coding agents. Keep it concise (<= 100 lines).

## 1. Repository Map
- `docs/architecture.md` — System architecture, module boundaries, Phase 2 reserved hooks
- `docs/domain/` — `glossary.md` (ubiquitous language), `capabilities.yaml` + auto-rendered `capabilities.md` (living capability tree), `models.md` (invariants & state machines)
- `docs/api/` — Per-endpoint Mermaid flowcharts for every external HTTP API (enforced by `check-arch.sh`)
- `docs/adr/` — Architecture Decision Records (`001`, `002`)
- `specs/README.md` — Spec-Driven Development (`spec.md` + `plan.md` + `tasks.md`)
- `contracts/sql/` — PostgreSQL DDL schema migrations (added via SDD specs)
- `ops/` — `catalog.yaml`, `observability.md`, `runbooks/materialization-failure.md`
- `backend/` — Go multi-module workspace (`app/`, `modules/`, `infra/`, `tests/`)
- `frontend/` — TypeScript + Vite skeleton (UI framework TBD)

## 2. Hard Module Dependency Redlines (Enforced by `scripts/check-arch.sh`)
Every business module exposes its public facade under `api/` and hides `model/`, `service/`, and `repo/` under `internal/`. No `src/` directory in Go modules. Cross-module SQL joins across another module's tables are forbidden.

| Go Module | Allowed Internal Deps | Forbidden Internal Deps |
|---|---|---|
| `knova/backend/modules/agent` | `infra` | `workspace`, `asset`, `compile`, `app` |
| `knova/backend/modules/workspace` | `infra` | `agent`, `asset`, `compile`, `app` |
| `knova/backend/modules/asset` | `infra` | `agent`, `workspace`, `compile`, `app` |
| `knova/backend/modules/compile` | `workspace`, `asset`, `agent`, `infra` | `app` |
| `knova/backend/infra` | `asset` (`api/` only) | `compile`, `workspace`, `agent`, `app` |
| `knova/backend/app` | all modules (`api/` only) + `infra` | `modules/*/internal` |
| `knova/backend/tests` | all modules (`api/` only) + `infra` | `modules/*/internal` |

## 3. Core Domain Invariants (Never Violate)
1. **Immutable `ItemRevision`**: Addressed by normalized content hash; never mutated in place.
2. **Draft-Only Edits**: Session edits write to `Draft` overlay with `BaseVersionID`; formal `ArtifactVersion` is created only on publish.
3. **Atomic `ChangeSet`**: Multi-artifact publishes and rollbacks execute in one local DB transaction.
4. **Non-Destructive Rollback**: Rollback creates a new `ArtifactVersion` and marks faulty versions `retracted`.
5. **Intent Constraints**: Human edit rationales are versioned control assets; conflicts block auto-publish.
6. **ConfirmMode Defaults**: Phase 1 defaults `fact` to `auto`, all other forms to `manual` (`locked` always blocks publish).
7. **Dual-Channel Isolation**: Logical versions live in RDBMS; physical search indexes store only current published state with `source` and `derived` channels physically isolated.
8. **Version Kernel Neutrality**: `modules/asset` never branches on specific form types; new forms plug in via `TypeAdapter` + `Materializer` under `modules/compile/forms/`.

## 4. Change Discipline & Post-Change Architecture Review
- New features or schema/contract changes MUST start with a spec under `specs/<feature>/` (`spec.md`, `plan.md`, `tasks.md`).
- **Top-Down & Diagram-First Design**: Align technical designs top-down (Capability Tree -> API Flow -> Domain Model -> Storage/Code) and communicate primarily with Mermaid diagrams & tables instead of walls of prose.
- Update `docs/domain/glossary.md`, `docs/domain/models.md`, and `docs/domain/capabilities.yaml` (then run `make sync-capabilities`) on any domain, route, or table change.
- **Mandatory Post-Change Architecture Review**: Before every push/PR, verify: (1) single-module ownership of concepts & tables, (2) clean `api/` facade with zero leaked DB IDs or third-party drivers, (3) cross-module orchestration lives in `app/orchestrator` or `compile`, (4) cache invalidation aligns with transaction commit, (5) `bash scripts/check-arch.sh` passes.
- Cross-module tests go exclusively in `backend/tests` with `//go:build integration`.
- Never bypass `scripts/check-arch.sh`, `.githooks/pre-push`, or move internal packages to root just to satisfy an import.

## 5. Verification Commands
```bash
make install-hooks     # Enable mandatory pre-push architecture & capability gate
make sync-capabilities # Re-render docs/domain/capabilities.md from capabilities.yaml
make check-arch        # Verify module matrix, layer purity, SQL isolation & capability tree
make fmt               # Format all Go modules
make test              # Run unit tests across all backend modules
make test-integration  # Run cross-module integration tests (//go:build integration)
make build             # Compile single-binary knova entrypoint
```
