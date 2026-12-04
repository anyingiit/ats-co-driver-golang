#!/usr/bin/env bash
# coverage-p6.sh - P6 G4 cross-platform coverage collection/merge gate.
# Thin wrapper: the implementation lives in cmd/codriver-ci (Go).
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Walk up to the module root so wrappers work from any nesting depth.
while [ ! -f "$ROOT/go.mod" ] && [ "$ROOT" != "/" ]; do ROOT="$(dirname "$ROOT")"; done
cd "$ROOT"
exec "$(go env GOROOT)/bin/go" run ./cmd/codriver-ci coverage-p6 "$@"
