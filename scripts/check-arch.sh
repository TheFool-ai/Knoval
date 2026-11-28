#!/usr/bin/env bash
set -euo pipefail

# Knova Mechanical Architecture Boundary Gate
# Verifies:
# 1. go.mod require dependencies stay within allowed module boundaries
# 2. Go source imports stay within allowed module boundaries
# 3. Business modules do not use a `src/` directory
# 4. `backend/infra` only imports `knova/backend/modules/asset` root package (not internal)
# 5. AGENTS.md stays within the 100-line ceiling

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
for mod in backend/modules/agent backend/modules/workspace backend/modules/asset backend/modules/compile backend/infra; do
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

  if [ ! -d "$mod_path" ]; then
    pass "$mod_path (not yet initialized — skipped)"
    return
  fi

  if [ ! -f "$mod_path/go.mod" ]; then
    fail "Missing $mod_path/go.mod"
    return
  fi

  for dep in "${forbidden[@]}"; do
    # Check go.mod
    if grep -Eq "(^|[[:space:]])${dep}([[:space:]]|/|$)" "$mod_path/go.mod"; then
      fail "$mod_path/go.mod depends on forbidden module: $dep"
    fi

    # Check all .go files (string literals inside import blocks or single-line imports)
    while IFS= read -r gofile; do
      [ -z "$gofile" ] && continue
      if grep -Eq "\"${dep}(/[^\"]*)?\"" "$gofile"; then
        fail "$gofile imports forbidden module: $dep"
      fi
    done < <(find "$mod_path" -type f -name '*.go')
  done
}

# 3. Enforce dependency matrix
# agent: forbidden workspace, asset, compile, infra
check_module_bounds "backend/modules/agent" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/asset" \
  "knova/backend/modules/compile" \
  "knova/backend/infra"

# workspace: forbidden agent, asset, compile, infra
check_module_bounds "backend/modules/workspace" \
  "knova/backend/modules/agent" \
  "knova/backend/modules/asset" \
  "knova/backend/modules/compile" \
  "knova/backend/infra"

# asset: forbidden agent, workspace, compile, infra
check_module_bounds "backend/modules/asset" \
  "knova/backend/modules/agent" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/compile" \
  "knova/backend/infra"

# compile: allowed workspace, asset, agent; forbidden infra
check_module_bounds "backend/modules/compile" \
  "knova/backend/infra"

# infra: allowed asset (interfaces only); forbidden compile, workspace, agent
check_module_bounds "backend/infra" \
  "knova/backend/modules/compile" \
  "knova/backend/modules/workspace" \
  "knova/backend/modules/agent"

# 4. Verify infra does not import asset/internal
while IFS= read -r gofile; do
  [ -z "$gofile" ] && continue
  if grep -Eq "\"knova/backend/modules/asset/internal" "$gofile"; then
    fail "$gofile must not import asset internal packages"
  fi
done < <(find "backend/infra" -type f -name '*.go' 2>/dev/null)

# 5. Verify all backend/tests files have //go:build integration
if [ -d "backend/tests" ]; then
  while IFS= read -r gofile; do
    [ -z "$gofile" ] && continue
    if ! head -n 5 "$gofile" | grep -q "//go:build integration"; then
      fail "$gofile in backend/tests must declare //go:build integration"
    fi
  done < <(find "backend/tests" -type f -name '*_test.go')
fi

# 6. Verify go.work references all 8 modules
for mod in \
  "./backend/modules/agent" \
  "./backend/modules/workspace" \
  "./backend/modules/asset" \
  "./backend/modules/compile" \
  "./backend/infra" \
  "./backend/apps/api" \
  "./backend/apps/worker" \
  "./backend/tests"; do
  if ! grep -Fq "$mod" "go.work"; then
    fail "go.work is missing module entry: $mod"
  fi
done

if [ "$ERRORS" -gt 0 ]; then
  echo "Architecture check FAILED with ${ERRORS} violation(s)." >&2
  exit 1
fi

pass "All module dependency boundaries and structural gates passed"
