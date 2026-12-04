#!/usr/bin/env bash
# tests/plugin/p7/host/build.sh - build the P7 real-plugin host.
# Thin wrapper: the implementation lives in cmd/codriver-ci (Go).
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Walk up to the module root so wrappers work from any nesting depth.
while [ ! -f "$ROOT/go.mod" ] && [ "$ROOT" != "/" ]; do ROOT="$(dirname "$ROOT")"; done
cd "$ROOT"
exec "$(go env GOROOT)/bin/go" run ./cmd/codriver-ci p7-host-build "$@"
