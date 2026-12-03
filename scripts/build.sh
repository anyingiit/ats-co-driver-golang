#!/usr/bin/env bash
# P4 build: host + cross binaries, embedded asset verification and build-manifest.json.
# Usage: bash scripts/build.sh [--targets host|all] [--out DIR] [--version V] [--commit SHA]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
TARGETS="host"; OUT="$ROOT/bin"; P4_VERSION=""; P4_COMMIT=""; PACKAGE_MACOS=1
while [ $# -gt 0 ]; do case "$1" in
  --targets) TARGETS="$2"; shift 2 ;;
  --out) OUT="$2"; shift 2 ;;
  --version) P4_VERSION="$2"; shift 2 ;;
  --commit) P4_COMMIT="$2"; shift 2 ;;
  --no-package-macos) PACKAGE_MACOS=0; shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
if [ -z "$P4_VERSION" ]; then P4_VERSION="1.0.4-dev"; fi
if [ "$TARGETS" = "windows" ] || [ "$TARGETS" = "windows-iss" ] || [ "$TARGETS" = "windows-portable" ] || [ "$TARGETS" = "linux-tar" ]; then PACKAGE_MACOS=0; fi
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
if [ "$TARGETS" = "all" ] || [ "$TARGETS" = "windows" ] || [ "$TARGETS" = "windows-iss" ] || [ "$TARGETS" = "windows-portable" ]; then
  build_one windows amd64 "ats-co-driver-windows-amd64.exe"
  echo "[build] windows plugin sidecar"
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "$LDFLAGS" -o "$OUT/plugin-sidecar-windows-amd64.exe" ./cmd/plugin-sidecar || exit 1
  if [ "$TARGETS" = "windows-portable" ]; then
    echo "[build] Windows portable ZIP (primary, user-level; no admin)"
    SHIM_ARG=""; if [ -f plugin-shim/out/ats_codriver_shim.dll ]; then SHIM_ARG="--shim plugin-shim/out/ats_codriver_shim.dll"; fi
    go run ./cmd/codriver-build win-portable --out "$OUT/windows-portable" --binary "$OUT/ats-co-driver-windows-amd64.exe" --sidecar "$OUT/plugin-sidecar-windows-amd64.exe" --version "$P4_VERSION" --commit "$P4_COMMIT" --assets-dir assets $SHIM_ARG || exit 1
  fi
  if [ "$TARGETS" = "windows-iss" ]; then
    echo "[build] Windows Inno .iss generator (ISCC compile requires Windows/VM)"
    go run ./cmd/codriver-build windows-iss --out "$OUT/windows-installer" --version "$P4_VERSION" --dist '..\dist\ATS Co-Driver' || exit 1
  fi
fi
if [ "$TARGETS" = "all" ]; then
  build_one linux amd64 "ats-co-driver-linux-amd64"
  build_one darwin arm64 "ats-co-driver-darwin-arm64"
fi
echo "[build] verify output layout/forbidden entries"
go run ./scripts/verify_assets.go --out "$OUT" || exit 1
echo "[build] generate build-manifest.json"
python3 scripts/gen_manifest.py --out "$OUT" --version "$P4_VERSION" --commit "$P4_COMMIT" --built-at "$BUILT_AT" "$TARGETS" || exit 1
if [ "$(go env GOOS)" = "darwin" ] && [ "$PACKAGE_MACOS" = "1" ]; then
  echo "[build] codriver-build macOS package"
  PKG_OUT="$OUT/package"; rm -rf "$PKG_OUT"
  go build -o "$OUT/plugin-sidecar" ./cmd/plugin-sidecar || exit 1
  SHIM_ARG=""; if [ -f plugin-shim/out/libats_codriver_shim.dylib ]; then SHIM_ARG="--plugin-shim plugin-shim/out/libats_codriver_shim.dylib"; fi
  go run ./cmd/codriver-build build --out "$PKG_OUT" --binary "$OUT/ats-co-driver" --version "$P4_VERSION" --commit "$P4_COMMIT" --assets-dir assets $SHIM_ARG --plugin-sidecar "$OUT/plugin-sidecar" || exit 1
  cp -R "$PKG_OUT"/. "$OUT"/ 2>/dev/null || true
  rm -rf "$PKG_OUT"
fi
if [ "$TARGETS" = "linux-tar" ]; then
  echo "[build] Linux tar.gz + deb tree (P6 target)"
  bash scripts/package-linux.sh --version "$P4_VERSION" --out "$OUT/linux" --allow-missing-shim || exit 1
  bash scripts/package-linux-deb.sh --root "$OUT/linux/ats-co-driver-linux-amd64" --version "$P4_VERSION" --out "$OUT/linux" --tree-only || exit 1
fi
if [ "$TARGETS" = "macos-pkg" ] && [ "$(go env GOOS)" = "darwin" ] && [ -d "$OUT/ATS Co-Driver.app" ] && [ -n "$P5_DMG" ]; then
  echo "[build] macOS DMG (optional)"
  bash scripts/package-macos-dmg.sh --version "$P4_VERSION" --pkg "$OUT" --out "$OUT" || exit 1
fi
echo "[build] OK -> $OUT"
