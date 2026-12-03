#!/usr/bin/env bash
# P6 gate G5 architecture audit (ADR-026): business packages must depend on
# internal/sys ports instead of direct os/exec, syscall, os/signal, net or
# Windows registry primitives.
# Usage: bash tests/scripts/gate-arch.sh [--strict]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
STRICT=0
[ "${1:-}" = "--strict" ] && STRICT=1
go list -f '{{.ImportPath}}|{{join .Imports ","}}' ./internal/... 2>/dev/null | python3 "$ROOT/tests/scripts/arch-audit.py" "$ROOT/tests/scripts/arch-allowlist.txt" "$STRICT"
