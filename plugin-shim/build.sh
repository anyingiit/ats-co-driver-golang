#!/usr/bin/env bash
# Build B2 shim with official SCS SDK ABI: macOS .dylib / Linux .so.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/.." && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
OS="$(uname -s)"
if [[ "$OS" == "Darwin" ]]; then
  clang++ -std=c++17 -O2 -fPIC -dynamiclib -arch x86_64 -pthread -I "$ROOT/assets/plugin-sdk/include" -o "$OUT/libats_codriver_shim.dylib" "$HERE/shim.cpp"
  echo "built $OUT/libats_codriver_shim.dylib"
elif [[ "$OS" == "Linux" ]]; then
  clang++ -std=c++17 -O2 -fPIC -shared -pthread -I "$ROOT/assets/plugin-sdk/include" -o "$OUT/libats_codriver_shim.so" "$HERE/shim.cpp"
  echo "built $OUT/libats_codriver_shim.so"
else
  echo "unsupported build host: $OS" >&2; exit 1
fi
