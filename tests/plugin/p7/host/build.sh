#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/../../../.." && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
ARCH=""; [[ "$(uname -s)" == "Darwin" ]] && ARCH="-arch x86_64"
clang++ -std=c++17 -O1 $ARCH -I "$ROOT/assets/plugin-sdk/include" -o "$OUT/realplugin_host" "$HERE/realplugin_host.cpp"
echo "built $OUT/realplugin_host"
