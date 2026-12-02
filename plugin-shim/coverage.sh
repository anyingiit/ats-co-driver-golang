#!/usr/bin/env bash
# Shim C/C++ coverage (macOS clang; Windows lines must be counted in Windows CI).
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/.." && pwd)"; cd "$ROOT"
R="$ROOT/tests/reports"; mkdir -p "$R"
PROF="$R/shim-profraw"; rm -rf "$PROF"; mkdir -p "$PROF"
ARCH=""; [[ "$(uname -s)" == "Darwin" ]] && ARCH="-arch x86_64"
clang++ -std=c++17 -O1 -g -fPIC $ARCH -dynamiclib -pthread -fprofile-instr-generate -fcoverage-mapping -o "$R/libshim-cov.dylib" "$HERE/shim.cpp" "$HERE/event_encode.cpp" >/dev/null 2>&1 || { echo "build cov failed"; exit 1; }
export LLVM_PROFILE_FILE="$PROF/shim-%p.profraw"
# rounds (dlopen/init/shutdown), callbacks/config/events/input via host_run
"$ROOT/tests/plugin/fakehost/out/host_rounds" "$R/libshim-cov.dylib" --rounds 20 >/dev/null 2>&1 || true
"$ROOT/tests/plugin/fakehost/out/host_run" "$R/libshim-cov.dylib" --run 1 >/dev/null 2>&1 || true
# connected path: sidecar + host_run (sender/reader/events/config/press/ready)
rm -f /tmp/ats-shimcov.sock
"$ROOT/tests/plugin/bin/plugin-sidecar" -ipc unix:/tmp/ats-shimcov.sock -http 127.0.0.1:25693 >/dev/null 2>&1 &
SP=$!; sleep 0.4
CODRIVER_PLUGIN_IPC=unix:/tmp/ats-shimcov.sock "$ROOT/tests/plugin/fakehost/out/host_run" "$R/libshim-cov.dylib" --run 2 >/dev/null 2>&1 || true
kill $SP 2>/dev/null; wait $SP 2>/dev/null
PROFDATA="$R/shim.profdata"
xcrun llvm-profdata merge -sparse "$PROF"/*.profraw -o "$PROFDATA" >/dev/null 2>&1 || { echo "profdata merge failed"; exit 1; }
xcrun llvm-cov report "$R/libshim-cov.dylib" -instr-profile="$PROFDATA" "$HERE/shim.cpp" "$HERE/event_encode.cpp" > "$R/shim-coverage.txt" 2>&1
xcrun llvm-cov export -summary-only "$R/libshim-cov.dylib" -instr-profile="$PROFDATA" "$HERE/shim.cpp" "$HERE/event_encode.cpp" > "$R/shim-coverage.json" 2>/dev/null
python3 - "$R/shim-coverage.json" "$R/shim-coverage-summary.json" <<'PY'
import json,sys
d=json.load(open(sys.argv[1])); t=d['data'][0]['totals']
out={'lines':{'covered':t['lines']['covered'],'count':t['lines']['count'],'percent':t['lines']['percent']},
     'branches':{'covered':t['branches']['covered'],'count':t['branches']['count'],'percent':t['branches']['percent']}}
json.dump(out,open(sys.argv[2],'w'),indent=2); print(json.dumps(out))
PY
