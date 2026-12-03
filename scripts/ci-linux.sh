#!/usr/bin/env bash
# P6-Linux CI job body (GitHub Actions ubuntu-latest or equivalent).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
echo "[ci] go version: $(go version)"
echo "[ci] build (GOOS=linux GOARCH=amd64)"
GOOS=linux GOARCH=amd64 go build ./...
echo "[ci] vet"
GOOS=linux GOARCH=amd64 go vet ./...
echo "[ci] unit tests"
go test ./...
echo "[ci] plugin sidecar + shim .so + fakehost"
go build -o tests/plugin/bin/plugin-sidecar ./cmd/plugin-sidecar
bash plugin-shim/build.sh
bash tests/plugin/fakehost/build.sh
echo "[ci] plugin 85 tests (Linux)"
ATS_PLUGIN_SIDECAR="$ROOT/tests/plugin/bin/plugin-sidecar" go test -race ./tests/plugin/... -count=1
echo "[ci] packaging tar.gz"
bash scripts/package-linux.sh --version "$(git rev-parse --short HEAD 2>/dev/null || echo dev)"
echo "[ci] OK"
