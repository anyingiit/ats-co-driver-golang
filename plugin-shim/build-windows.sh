#!/usr/bin/env bash
# P4-W7c / P7: Windows shim build (mingw-w64; run on Windows CI or cross-compile).
# Links ws2_32 explicitly: mingw-w64 ignores MSVC's #pragma comment(lib).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/.." && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
x86_64-w64-mingw32-g++ -std=c++17 -O2 -shared -static-libgcc -static-libstdc++ \
  -I "$ROOT/assets/plugin-sdk/include" \
  -o "$OUT/ats_codriver_shim.dll" "$HERE/shim.cpp" -lws2_32
echo "built $OUT/ats_codriver_shim.dll"
