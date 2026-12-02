#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
ARCH=""; [[ "$(uname -s)" == "Darwin" ]] && ARCH="-arch x86_64"
clang++ -std=c++17 -O1 $ARCH -fvisibility=hidden -dynamiclib -o "$OUT/stub_shim.dylib" "$HERE/stub_shim.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/selfcheck" "$HERE/selfcheck.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/fakehost" "$HERE/fakehost.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/host_rounds" "$HERE/host_rounds.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/host_run" "$HERE/host_run.cpp"
echo built
