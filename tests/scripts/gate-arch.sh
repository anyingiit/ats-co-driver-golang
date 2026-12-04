#!/usr/bin/env bash
# gate-arch.sh - P6 gate G5 architecture audit.
# Thin wrapper: the implementation lives in cmd/codriver-ci (Go).
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Walk up to the module root so wrappers work from any nesting depth.
while [ ! -f "$ROOT/go.mod" ] && [ "$ROOT" != "/" ]; do ROOT="$(dirname "$ROOT")"; done
cd "$ROOT"
exec "$(go env GOROOT)/bin/go" run ./cmd/codriver-ci gate-arch "$@"
