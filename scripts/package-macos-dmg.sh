#!/usr/bin/env bash
# P6 macOS DMG packaging (optional; zip is the primary artifact). Ad-hoc signing
# by default; Developer ID is optional via P6_CODESIGN_ID (no notarization in P6).
set -eo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
VERSION="1.0.4-dev"; PKG=""; OUT="$ROOT/dist"
while [ $# -gt 0 ]; do case "$1" in
  --version) VERSION="$2"; shift 2 ;;
  --pkg) PKG="$2"; shift 2 ;;
  --out) OUT="$2"; shift 2 ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
if [ -z "$PKG" ]; then PKG="$OUT"; fi
APP="$PKG/ATS Co-Driver.app"
[ -d "$APP" ] || { echo "[dmg] missing $APP (run build.sh --targets macos-pkg first)" >&2; exit 1; }
if [ -n "$P6_CODESIGN_ID" ]; then
  echo "[dmg] Developer ID signing: $P6_CODESIGN_ID"
  codesign --force --deep --options runtime --sign "$P6_CODESIGN_ID" "$APP"
else
  echo "[dmg] ad-hoc codesign (P6 no notarization)"
  codesign --force --deep --sign - "$APP"
fi
codesign --verify --deep --strict "$APP"
STAGE="$(mktemp -d)"; trap 'rm -rf "$STAGE"' EXIT
cp -R "$APP" "$STAGE/"
[ -f "$PKG/Uninstall ATS Co-Driver.command" ] && cp "$PKG/Uninstall ATS Co-Driver.command" "$STAGE/"
[ -f "$PKG/README-macOS.txt" ] && cp "$PKG/README-macOS.txt" "$STAGE/"
ln -s /Applications "$STAGE/Applications"
mkdir -p "$OUT"
DMG="$OUT/ATS-Co-Driver-"$VERSION".dmg"
rm -f "$DMG"
hdiutil create -volname "ATS Co-Driver $VERSION" -srcfolder "$STAGE" -ov -format UDZO "$DMG" >/dev/null
shasum -a 256 "$DMG" > "$DMG.sha256"
echo "[dmg] OK -> $DMG"
