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
# host_cov compiles plugin-shim/shim.cpp into its own translation unit with the fault-injection seam
# enabled (see the file header). -DSHIM_TEST_FAULTS only exists in this test binary; the product
# dylib/so never defines it. Used by the plugin suite and by plugin-shim/coverage.sh.
clang++ -std=c++17 -O1 $ARCH -DSHIM_TEST_FAULTS -I "$SDK" -I "$HERE" -I "$ROOT/plugin-shim" -o "$OUT/host_cov" "$HERE/host_cov.cpp"
echo built
