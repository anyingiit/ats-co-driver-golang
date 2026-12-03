#!/usr/bin/env bash
# Build B2 shim: macOS .dylib / Linux .so. Windows uses build-windows.sh (mingw).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
OS="$(uname -s)"
if [[ "$OS" == "Darwin" ]]; then
  clang++ -std=c++17 -O2 -fPIC -dynamiclib -arch x86_64 -pthread -o "$OUT/libats_codriver_shim.dylib" "$HERE/shim.cpp" "$HERE/event_encode.cpp"
  echo "built $OUT/libats_codriver_shim.dylib"
elif [[ "$OS" == "Linux" ]]; then
  clang++ -std=c++17 -O2 -fPIC -shared -pthread -o "$OUT/libats_codriver_shim.so" "$HERE/shim.cpp" "$HERE/event_encode.cpp"
  echo "built $OUT/libats_codriver_shim.so"
else
  echo "unsupported build host: $OS (use build-windows.sh on Windows)" >&2; exit 1
fi
