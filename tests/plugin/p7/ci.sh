#!/usr/bin/env bash
# P7-E CI: build SDK host, run real-plugin host/replay (if game data present),
# B2 shim host, trace replay. Target: GitHub macos-13 (x86_64) runner.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"; cd "$ROOT"
go build -o tests/plugin/bin/plugin-sidecar ./cmd/plugin-sidecar
bash plugin-shim/build.sh >/dev/null
echo "[p7] host build"
bash tests/plugin/p7/host/build.sh
echo "[p7] go tests (real-plugin tests skip if game not installed; P7_REAL_PLUGIN overrides)"
go test -v ./tests/plugin/p7/
echo "[p7] OK"
