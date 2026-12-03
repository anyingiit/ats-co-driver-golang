#!/usr/bin/env bash
# Build fake SDK host assets (macOS dylib or Linux .so; Windows uses mingw in CI).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; OUT="$HERE/out"; mkdir -p "$OUT"
OS="$(uname -s)"
if [[ "$OS" == "Darwin" ]]; then
  ARCH="-arch x86_64"
  clang++ -std=c++17 -O1 $ARCH -fvisibility=hidden -dynamiclib -o "$OUT/stub_shim.dylib" "$HERE/stub_shim.cpp"
elif [[ "$OS" == "Linux" ]]; then
  ARCH=""
  clang++ -std=c++17 -O1 -fPIC -shared -o "$OUT/stub_shim.so" "$HERE/stub_shim.cpp"
else
  echo "unsupported build host: $OS" >&2; exit 1
fi
clang++ -std=c++17 -O1 $ARCH -o "$OUT/selfcheck" "$HERE/selfcheck.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/fakehost" "$HERE/fakehost.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/host_rounds" "$HERE/host_rounds.cpp"
clang++ -std=c++17 -O1 $ARCH -o "$OUT/host_run" "$HERE/host_run.cpp"
echo built
