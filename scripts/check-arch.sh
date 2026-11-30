#!/usr/bin/env bash
set -euo pipefail

# Knova Mechanical Architecture & Capability Anti-Drift Gate
# Verifies:
# 1. AGENTS.md stays within the 100-line ceiling
# 2. No src/ directory inside backend modules
# 3. go.mod require dependencies and Go imports stay within allowed module boundaries
# 4. Business modules' internal/model/ stays pure (no third-party/infra imports, no DB/HTTP struct tags)
# 5. Business modules' internal/service/ does not import low-level DB/Redis/HTTP drivers
# 6. Business modules' api/ facades do not leak raw third-party drivers (pgxpool/gin/go-redis)
# 7. External modules (infra/app/tests) never import modules/*/internal
# 8. backend/tests files declare //go:build integration
# 9. go.work lists all 7 backend Go modules
# 10. Living Capability Tree (capabilities.yaml <-> capabilities.md <-> router routes <-> SQL table isolation)

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

ERRORS=0

fail() {
  echo "[ARCH-FAIL] $1" >&2
  ERRORS=$((ERRORS + 1))
}

pass() {
  echo "[ARCH-OK]   $1"
}

# 1. Verify AGENTS.md line count <= 100
if [ -f "AGENTS.md" ]; then
  AGENTS_LINES=$(wc -l < "AGENTS.md")
  if [ "$AGENTS_LINES" -gt 100 ]; then
    fail "AGENTS.md has ${AGENTS_LINES} lines (max allowed: 100)"
  else
    pass "AGENTS.md line count (${AGENTS_LINES} <= 100)"
  fi
else
  fail "AGENTS.md is missing"
fi

# 2. Verify no src/ directory inside backend modules
for mod in backend/modules/agent backend/modules/workspace backend/modules/asset backend/modules/compile backend/infra backend/app; do
  if [ -d "$mod/src" ]; then
    fail "$mod must not contain a src/ directory (follow Go module convention)"
  fi
done
pass "No forbidden src/ directories in backend modules"

# Helper: check forbidden knova/backend/... references in go.mod and *.go
check_module_bounds() {
  local mod_path="$1"
  shift
  local forbidden=("$@")

  if [ ! -d "$mod_path" ] || { [ ! -f "$mod_path/go.mod" ] && [ -z "$(find "$mod_path" -type f -name '*.go' 2>/dev/null)" ]; }; then
    pass "$mod_path (not yet initialized — skipped)"
    return
  fi

  if [ ! -f "$mod_path/go.mod" ]; then
    fail "Missing $mod_path/go.mod"
    return
  fi

  for dep in "${forbidden[@]}"; do
    if grep -Eq "(^|[[:space:]])${dep}([[:space:]]|/|$)" "$mod_path/go.mod"; then
      fail "$mod_path/go.mod depends on forbidden module: $dep"
    fi

    while IFS= read -r gofile; do
      [ -z "$gofile" ] && continue
      if grep -Eq "\"${dep}(/[^\"]*)?\"" "$gofile"; then
        fail "$gofile imports forbidden module: $dep"
      fi
    done < <(find "$mod_path" -type f -name '*.go')
  done
}

# 3. Enforce dependency matrix
check_module_bounds "backend/modules/agent" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/asset" \
  "knova/backend/modules/compile" \
  "knova/backend/app"

check_module_bounds "backend/modules/workspace" \
  "knova/backend/modules/agent" \
  "knova/backend/modules/asset" \
  "knova/backend/modules/compile" \
  "knova/backend/app"

check_module_bounds "backend/modules/asset" \
  "knova/backend/modules/agent" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/compile" \
  "knova/backend/app"

check_module_bounds "backend/modules/compile" \
  "knova/backend/app"

check_module_bounds "backend/infra" \
  "knova/backend/modules/compile" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/agent" \
  "knova/backend/app"

# 4. Verify internal/model/ stays pure domain (no third-party/infra imports, no DB/HTTP struct tags)
for model_dir in backend/modules/*/internal/model; do
  [ -d "$model_dir" ] || continue
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if grep -Eq "\"(github\.com/|knova/backend/infra)" "$gofile"; then
      fail "$gofile in internal/model must not import third-party or infra packages"
    fi
    if grep -Eq '`[^`]*(json|db|gorm|binding):"' "$gofile"; then
      fail "$gofile in internal/model must not carry serialization/DB/HTTP struct tags"
    fi
  done < <(find "$model_dir" -type f -name '*.go')
done

# 5. Verify internal/service/ inside modules does not import DB/Redis/Gin drivers
for svc_dir in backend/modules/*/internal/service; do
  [ -d "$svc_dir" ] || continue
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if grep -Eq "\"(github\.com/jackc/pgx|github\.com/redis/go-redis|github\.com/gin-gonic/gin|knova/backend/infra/db|knova/backend/infra/cache)" "$gofile"; then
      fail "$gofile in internal/service must not import DB/Redis/HTTP drivers directly (use repo interfaces)"
    fi
  done < <(find "$svc_dir" -type f -name '*.go')
done

# 6. Verify modules/*/api/ facades do not leak raw third-party drivers
for api_dir in backend/modules/*/api; do
  [ -d "$api_dir" ] || continue
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if grep -Eq "\"(github\.com/jackc/pgx|github\.com/redis/go-redis|github\.com/gin-gonic/gin)" "$gofile"; then
      fail "$gofile in module api/ facade must not import raw third-party DB/Redis/HTTP drivers"
    fi
  done < <(find "$api_dir" -type f -name '*.go')
done

# 7. Verify infra/app/tests never import modules/*/internal
for dir in backend/infra backend/app backend/tests; do
  [ -d "$dir" ] || continue
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if grep -Eq "\"knova/backend/modules/[^\"/]+/internal" "$gofile"; then
      fail "$gofile must not import module internal packages"
    fi
  done < <(find "$dir" -type f -name '*.go')
done

# 8. Verify all backend/tests files have //go:build integration
if [ -d "backend/tests" ]; then
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if ! head -n 5 "$gofile" | grep -q "//go:build integration"; then
      fail "$gofile in backend/tests must declare //go:build integration"
    fi
  done < <(find "backend/tests" -type f -name '*_test.go')
fi

# 9. Verify go.work references all 7 modules
for mod in \
  "./backend/modules/agent" \
  "./backend/modules/workspace" \
  "./backend/modules/asset" \
  "./backend/modules/compile" \
  "./backend/infra" \
  "./backend/app" \
  "./backend/tests"; do
  if ! grep -Fq "$mod" "go.work"; then
    fail "go.work is missing module entry: $mod"
  fi
done

# 10. Verify Living Product Capability Tree & cross-module SQL table isolation
if [ -f "scripts/check-capabilities.py" ] && [ -f "docs/domain/capabilities.yaml" ]; then
  if command -v python3 >/dev/null 2>&1; then
    if ! python3 scripts/check-capabilities.py --check-rendered; then
      ERRORS=$((ERRORS + 1))
    fi
  else
    fail "python3 is required to validate docs/domain/capabilities.yaml"
  fi
fi

if [ "$ERRORS" -gt 0 ]; then
  echo "Architecture check FAILED with ${ERRORS} violation(s)." >&2
  exit 1
fi

pass "All module dependency boundaries, layer purity, and capability tree gates passed"
