#!/usr/bin/env bash
# P6 Linux .deb packaging (P6 target): builds a Debian tree from the tar.gz
# package layout; dpkg-deb build when available, otherwise --tree-only for CI
# cross-host validation. Control/postinst/prerm included.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
VERSION="1.0.4-dev"; OUT="$ROOT/dist/linux"; PKG=""; TREE_ONLY=0
while [ $# -gt 0 ]; do case "$1" in
  --version) VERSION="$2"; shift 2 ;;
  --out) OUT="$2"; shift 2 ;;
  --root) PKG="$2"; shift 2 ;;
  --tree-only) TREE_ONLY=1; shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
if [ -z "$PKG" ]; then
  PKG="$OUT/ats-co-driver-linux-amd64"
  if [ ! -d "$PKG" ]; then
    echo "[deb] package tree missing; building tar.gz layout"
    bash scripts/package-linux.sh --version "$VERSION" --out "$OUT" --allow-missing-shim
  fi
fi
[ -d "$PKG" ] || { echo "[deb] missing package dir: $PKG" >&2; exit 1; }
DEBROOT="$OUT/deb/ats-co-driver_"$VERSION"_amd64"
rm -rf "$DEBROOT"; mkdir -p "$DEBROOT/DEBIAN" "$DEBROOT/usr/lib/ats-co-driver" "$DEBROOT/usr/bin" "$DEBROOT/usr/share/applications"
cp -R "$PKG"/. "$DEBROOT/usr/lib/ats-co-driver/"
ln -sf /usr/lib/ats-co-driver/ats-co-driver "$DEBROOT/usr/bin/ats-co-driver"
if [ -f "$PKG/ats-co-driver.desktop" ]; then
  sed 's#^Exec=ats-co-driver#Exec=/usr/bin/ats-co-driver#' "$PKG/ats-co-driver.desktop" > "$DEBROOT/usr/share/applications/ats-co-driver.desktop"
fi
cat > "$DEBROOT/DEBIAN/control" <<EOF
Package: ats-co-driver
Version: $VERSION
Section: games
Priority: optional
Architecture: amd64
Maintainer: ATS Co-Driver <noreply@localhost>
Depends: libc6 (>= 2.35)
Description: Telemetry dashboard and co-driver for American Truck Simulator
 Free and open source Go build. First run builds the map from your own game
 files. Not affiliated with SCS Software.
EOF
cat > "$DEBROOT/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q || true; fi
echo "ATS Co-Driver installed. Run ats-co-driver to set up (the game plugin is installed by the launcher)."
EOF
cat > "$DEBROOT/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
pkill -f '/usr/lib/ats-co-driver/ats-co-driver' >/dev/null 2>&1 || true
exit 0
EOF
chmod 0755 "$DEBROOT/DEBIAN/postinst" "$DEBROOT/DEBIAN/prerm"
echo "[deb] tree: $DEBROOT"
if [ "$TREE_ONLY" = "1" ] || ! command -v dpkg-deb >/dev/null 2>&1; then
  echo "[deb] dpkg-deb unavailable or --tree-only: PENDING build on Linux CI/VM"
  mkdir -p "$OUT"
  printf 'deb tree ready: %s\nversion: %s\nbuild: run dpkg-deb --build on Linux CI\n' "$DEBROOT" "$VERSION" > "$OUT/ats-co-driver_"$VERSION"_amd64.deb.PENDING"
  exit 0
fi
dpkg-deb --build "$DEBROOT" "$OUT/ats-co-driver_"$VERSION"_amd64.deb"
echo "[deb] OK -> $OUT/ats-co-driver_"$VERSION"_amd64.deb"
