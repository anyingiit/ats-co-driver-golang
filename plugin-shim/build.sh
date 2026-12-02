#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
ARCH=""; [[ "$(uname -s)" == "Darwin" ]] && ARCH="-arch x86_64"
clang++ -std=c++17 -O2 -fPIC -dynamiclib $ARCH -pthread -o "$OUT/libats_codriver_shim.dylib" "$HERE/shim.cpp" "$HERE/event_encode.cpp"
echo "built $OUT/libats_codriver_shim.dylib"
