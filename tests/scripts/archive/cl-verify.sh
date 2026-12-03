#!/usr/bin/env bash
# cl-verify.sh - P4 G1 static checks (P4-W0 skeleton).
# Usage: bash tests/scripts/cl-verify.sh [--quiet]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
QUIET=0
if [ "$#" -gt 0 ] && [ "$1" = "--quiet" ]; then QUIET=1; fi
log() { if [ "$QUIET" = "0" ]; then echo "[cl-verify] $*"; fi; }
fail() { echo "[cl-verify] FAIL: $*" >&2; exit 1; }

log "repo: $ROOT"
log "go version: $(go version)"
GO_VER="$(go version | awk '{print $3}' | sed 's/^go//')"
MAJOR="$(echo "$GO_VER" | cut -d. -f1)"
MINOR="$(echo "$GO_VER" | cut -d. -f2)"
if [ "$MAJOR" -lt 1 ]; then fail "Go >=1.27 required, got $GO_VER"; fi
if [ "$MAJOR" -eq 1 ] && [ "$MINOR" -lt 27 ]; then fail "Go >=1.27 required, got $GO_VER (ADR-018/ADR-022)"; fi

log "gofmt"
BAD="$(gofmt -l cmd internal tests 2>/dev/null | grep -v '^$' || true)"
if [ -n "$BAD" ]; then fail "gofmt diff in: $BAD"; fi

log "dependency allowlist (ADR-022 D-P4-04)"
ALLOW_FILE="tests/scripts/deps-allowlist.txt"
if [ ! -f "$ALLOW_FILE" ]; then fail "missing $ALLOW_FILE"; fi
ALLOWED="$(grep -v '^[[:space:]]*#' "$ALLOW_FILE" | grep -v '^[[:space:]]*$' | awk '{print $1}' || true)"
MODS="$(awk '
  /^require[[:space:]]*\(/ { inreq=1; next }
  inreq && /^\)/ { inreq=0; next }
  inreq { print $1 }
  /^require[[:space:]]+[^(]/ { print $2 }
' go.mod | grep -v '^$' || true)"
for m in $MODS; do
  echo "$ALLOWED" | grep -qx "$m" || fail "go.mod module '$m' is not in $ALLOW_FILE (add with ADR/lead approval)"
done
NMOD=$(echo $MODS | wc -w | tr -d ' ')
log "  go.mod third-party modules: $NMOD (stdlib implicit)"

log "go vet ./..."
go vet ./... || fail "go vet"

log "go build ./..."
go build ./... || fail "go build"

log "test compile check (go test -run '^$' ./...)"
go test -run '^$' ./... >/dev/null || fail "test compile"

log "PASS"
