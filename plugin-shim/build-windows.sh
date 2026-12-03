#!/usr/bin/env bash
# P4-W7c Windows shim build (run on Windows CI with mingw-w64; not executed on macOS).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/.." && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
x86_64-w64-mingw32-g++ -std=c++17 -O2 -shared -static-libgcc -static-libstdc++ -I "$ROOT/assets/plugin-sdk/include" -o "$OUT/ats_codriver_shim.dll" "$HERE/shim.cpp"
echo "built $OUT/ats_codriver_shim.dll"
