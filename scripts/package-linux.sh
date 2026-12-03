#!/usr/bin/env bash
# P6-Linux tar.gz packaging (binary + plugin sidecar + shim .so + assets).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"; cd "$ROOT"
VERSION=""; OUTDIR="$ROOT/dist"; SHIM=""; ALLOW=""
while [ $# -gt 0 ]; do case "$1" in
  --version) VERSION="$2"; shift 2 ;;
  --out) OUTDIR="$2"; shift 2 ;;
  --shim) SHIM="$2"; shift 2 ;;
  --allow-missing-shim) ALLOW=1; shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
if [ -z "$VERSION" ]; then VERSION="1.0.4-dev"; fi
TARGET="ats-co-driver-linux-amd64"
PKG="$OUTDIR/$TARGET"; rm -rf "$PKG"; mkdir -p "$PKG/assets" "$PKG/licenses"
LDFLAGS="-s -w -X main.version=$VERSION"
echo "[linux-pkg] build binary + sidecar"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "$LDFLAGS" -o "$PKG/ats-co-driver" ./cmd/ats-co-driver
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "$LDFLAGS" -o "$PKG/plugin-sidecar" ./cmd/plugin-sidecar
echo "[linux-pkg] shim"
if [ -z "$SHIM" ] && [ -f plugin-shim/out/libats_codriver_shim.so ]; then SHIM="plugin-shim/out/libats_codriver_shim.so"; fi
if [ -n "$SHIM" ] && [ -f "$SHIM" ]; then
  cp "$SHIM" "$PKG/ats_codriver.so"
elif [ -n "$ALLOW" ]; then
  echo "[linux-pkg] WARN: shim .so missing (build on Linux CI with bash plugin-shim/build.sh)" >&2
else
  echo "[linux-pkg] ERROR: shim .so missing; run plugin-shim/build.sh on Linux or pass --shim/--allow-missing-shim" >&2; exit 1
fi
echo "[linux-pkg] assets"
for d in web maplibre generator-resources icons plugin-sdk; do
  if [ -d "assets/$d" ]; then cp -R "assets/$d" "$PKG/assets/"; fi
done
cp assets/asset-manifest.json "$PKG/assets/"
if [ -f README.md ]; then cp README.md "$PKG/README.md"; else
  echo "ATS Co-Driver (Linux)" > "$PKG/README.md"
  echo "" >> "$PKG/README.md"
  echo "Run ./ats-co-driver for first-run setup, then ./ats-co-driver server." >> "$PKG/README.md"
fi
if [ -f LICENSE ]; then cp LICENSE "$PKG/LICENSE"; else
  echo "ATS Co-Driver is distributed under GPL-3.0-or-later (project repository license)." > "$PKG/LICENSE"
  echo "Third-party licenses: see licenses/NOTICE and assets/asset-manifest.json." >> "$PKG/LICENSE"
fi
python3 - "$PKG/licenses/NOTICE" <<'PY'
import json,sys
m=json.load(open('assets/asset-manifest.json'))
lines=['ATS Co-Driver third-party notices (P6 Linux package)','']
for e in m.get('files',[]):
    lines.append('%-70s %s' % (e.get('path',''), e.get('license','')))
lines.append('')
lines.append('Go dependencies: github.com/Microsoft/go-winio v0.6.2 (MIT), golang.org/x/sys v0.10.0 (BSD-3-Clause)')
open(sys.argv[1],'w').write(chr(10).join(lines)+chr(10))
PY
cat > "$PKG/ats-co-driver.desktop" <<'DESK'
[Desktop Entry]
Type=Application
Name=ATS Co-Driver
Comment=Telemetry dashboard and co-driver for American Truck Simulator
Exec=ats-co-driver
Terminal=false
Categories=Game;Utility;
DESK
cat > "$PKG/install.sh" <<'INSTALL'
#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
DEST="$HOME/.local/opt/ats-co-driver"
mkdir -p "$DEST"
cp -R "$HERE"/. "$DEST"/
mkdir -p "$HOME/.local/share/applications"
sed "s#^Exec=ats-co-driver#Exec=$DEST/ats-co-driver#" "$HERE/ats-co-driver.desktop" > "$HOME/.local/share/applications/ats-co-driver.desktop"
echo "installed to $DEST (plugin .so: $DEST/ats_codriver.so)"
INSTALL
chmod +x "$PKG/install.sh" "$PKG/ats-co-driver"
echo "[linux-pkg] tar.gz + checksums"
(cd "$OUTDIR" && tar -czf "$TARGET.tar.gz" "$TARGET")
if command -v sha256sum >/dev/null 2>&1; then (cd "$OUTDIR" && sha256sum "$TARGET.tar.gz" > "$TARGET.tar.gz.sha256"); else (cd "$OUTDIR" && shasum -a 256 "$TARGET.tar.gz" > "$TARGET.tar.gz.sha256"); fi
echo "[linux-pkg] OK -> $OUTDIR/$TARGET.tar.gz"
