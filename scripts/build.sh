#!/usr/bin/env bash
# P4 build: host + cross binaries, embedded asset verification and build-manifest.json.
# Usage: bash scripts/build.sh [--targets host|all] [--out DIR] [--version V] [--commit SHA]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
TARGETS="host"; OUT="$ROOT/bin"; P4_VERSION=""; P4_COMMIT=""
while [ $# -gt 0 ]; do case "$1" in
  --targets) TARGETS="$2"; shift 2 ;;
  --out) OUT="$2"; shift 2 ;;
  --version) P4_VERSION="$2"; shift 2 ;;
  --commit) P4_COMMIT="$2"; shift 2 ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
if [ -z "$P4_VERSION" ]; then P4_VERSION="1.0.4-dev"; fi
if [ -z "$P4_COMMIT" ]; then P4_COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"; fi
BUILT_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
mkdir -p "$OUT"
echo "[build] build-domain tests (56) + embedded assets"
go test ./tests/build -count=1 || exit 1
go run ./scripts/verify_assets.go || exit 1
# Reproducible builds: no timestamps embedded; builtAt is manifest-only.
LDFLAGS="-s -w -X main.version=$P4_VERSION -X main.commit=$P4_COMMIT"
build_one() {
  goos="$1"; goarch="$2"; name="$3"
  echo "[build] $goos/$goarch -> $name"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -buildvcs=false -ldflags "$LDFLAGS" -o "$OUT/$name" ./cmd/ats-co-driver || exit 1
}
build_one "$(go env GOOS)" "$(go env GOARCH)" "ats-co-driver"
if [ "$TARGETS" = "all" ]; then
  build_one linux amd64 "ats-co-driver-linux-amd64"
  build_one darwin arm64 "ats-co-driver-darwin-arm64"
  build_one windows amd64 "ats-co-driver-windows-amd64.exe"
fi
echo "[build] verify output layout/forbidden entries"
go run ./scripts/verify_assets.go --out "$OUT" || exit 1
echo "[build] generate build-manifest.json"
python3 scripts/gen_manifest.py --out "$OUT" --version "$P4_VERSION" --commit "$P4_COMMIT" --built-at "$BUILT_AT" "$TARGETS" || exit 1
echo "[build] OK -> $OUT"
