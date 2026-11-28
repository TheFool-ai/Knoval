# Knova — AI Engineering Control Plane

Knova is a **scenario-driven knowledge compilation system** (Go 1.23+ modular monolith + Vite/TS frontend).
This file is the single entry point for AI coding agents. Keep it concise (<= 100 lines).

## 1. Repository Map
- `docs/architecture.md` — System architecture, module boundaries, Phase 2 reserved hooks
- `docs/domain/` — `glossary.md` (ubiquitous language), `capabilities.md`, `models.md` (invariants & state machines)
- `docs/adr/` — Architecture Decision Records (`001`, `002`)
- `specs/README.md` — Spec-Driven Development (`spec.md` + `plan.md` + `tasks.md`)
- `contracts/sql/` — PostgreSQL DDL schema migrations (added via SDD specs)
- `ops/` — `catalog.yaml`, `observability.md`, `runbooks/materialization-failure.md`
- `backend/` — Go multi-module workspace (`modules/`, `infra/`, `apps/`, `tests/`)
- `frontend/` — TypeScript + Vite skeleton (UI framework TBD)

## 2. Hard Module Dependency Redlines (Enforced by `scripts/check-arch.sh`)
Every business module puts public contracts at module root and hides implementations in `internal/`. No `src/` directory in Go modules.

| Go Module | Allowed Internal Deps | Forbidden Internal Deps |
|---|---|---|
| `knova/backend/modules/agent` | none | `workspace`, `asset`, `compile`, `infra` |
| `knova/backend/modules/workspace` | none | `agent`, `asset`, `compile`, `infra` |
| `knova/backend/modules/asset` | none | `agent`, `workspace`, `compile`, `infra` |
| `knova/backend/modules/compile` | `workspace`, `asset`, `agent` | `infra` |
| `knova/backend/infra` | `asset` (interfaces only) | `compile`, `workspace` |
| `knova/backend/apps/api` | all modules + `infra` | — |
| `knova/backend/apps/worker` | all modules + `infra` | — |
| `knova/backend/tests` | all modules + `infra` | — |

## 3. Core Domain Invariants (Never Violate)
1. **Immutable `ItemRevision`**: Addressed by normalized content hash; never mutated in place.
2. **Draft-Only Edits**: Session edits write to `Draft` overlay with `BaseVersionID`; formal `ArtifactVersion` is created only on publish.
3. **Atomic `ChangeSet`**: Multi-artifact publishes and rollbacks execute in one local DB transaction.
4. **Non-Destructive Rollback**: Rollback creates a new `ArtifactVersion` and marks faulty versions `retracted`.
5. **Intent Constraints**: Human edit rationales are versioned control assets; conflicts block auto-publish.
6. **ConfirmMode Defaults**: Phase 1 defaults `fact` to `auto`, all other forms to `manual` (`locked` always blocks publish).
7. **Dual-Channel Isolation**: Logical versions live in RDBMS; physical search indexes store only current published state with `source` and `derived` channels physically isolated.
8. **Version Kernel Neutrality**: `modules/asset` never branches on specific form types; new forms plug in via `TypeAdapter` + `Materializer` under `modules/compile/forms/`.

## 4. Change Discipline
- New features or schema/contract changes MUST start with a spec under `specs/<feature>/` (`spec.md`, `plan.md`, `tasks.md`).
- Update `docs/domain/glossary.md` and `docs/domain/models.md` whenever introducing or changing domain terms or state transitions.
- Cross-module tests go exclusively in `backend/tests` with `//go:build integration`.
- Never bypass `scripts/check-arch.sh` or move internal packages to root just to satisfy an import.

## 5. Verification Commands
```bash
make check-arch        # Mechanical verification of go.mod & Go imports against dependency matrix
make fmt               # Format all Go modules
make test              # Run unit tests across all backend modules
make test-integration  # Run cross-module integration tests (//go:build integration)
make build             # Compile api and worker binaries
```
