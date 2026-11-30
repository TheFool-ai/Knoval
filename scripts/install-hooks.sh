#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

chmod +x .githooks/pre-push scripts/check-arch.sh scripts/check-capabilities.py
git config core.hooksPath .githooks
echo "[HOOKS-OK] Git hooks enabled (core.hooksPath=.githooks). Every 'git push' will run scripts/check-arch.sh."
