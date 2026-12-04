#!/usr/bin/env bash
# tests/plugin/fakehost/build.sh - build the fake SDK hosts.
# Thin wrapper: the implementation lives in cmd/codriver-ci (Go).
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Walk up to the module root so wrappers work from any nesting depth.
while [ ! -f "$ROOT/go.mod" ] && [ "$ROOT" != "/" ]; do ROOT="$(dirname "$ROOT")"; done
cd "$ROOT"
exec "$(go env GOROOT)/bin/go" run ./cmd/codriver-ci fakehost-build "$@"
