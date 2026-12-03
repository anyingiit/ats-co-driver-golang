#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/../../.." && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
OS="$(uname -s)"
if [[ "$OS" == "Darwin" ]]; then ARCH="-arch x86_64"; STUB="-fvisibility=hidden -dynamiclib"; STUBEXT="dylib";
elif [[ "$OS" == "Linux" ]]; then ARCH=""; STUB="-fPIC -shared"; STUBEXT="so";
else echo "unsupported host $OS" >&2; exit 1; fi
clang++ -std=c++17 -O1 $ARCH $STUB -o "$OUT/stub_shim.$STUBEXT" "$HERE/stub_shim.cpp"
SDK="$ROOT/assets/plugin-sdk/include"
for src in selfcheck fakehost; do clang++ -std=c++17 -O1 $ARCH -I "$HERE" -o "$OUT/$src" "$HERE/$src.cpp"; done
clang++ -std=c++17 -O1 $ARCH -I "$SDK" -I "$ROOT/plugin-shim" -o "$OUT/host_rounds" "$HERE/host_rounds.cpp"
clang++ -std=c++17 -O1 $ARCH -I "$SDK" -I "$ROOT/plugin-shim" -o "$OUT/host_run" "$HERE/host_run.cpp"
echo built
