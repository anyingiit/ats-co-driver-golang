#!/usr/bin/env bash
# Shim C/C++ coverage (macOS clang; Windows-only code must be measured by the CI lane that compiles it).
#
# Method: two instrumented builds of plugin-shim/shim.cpp are exercised and their profiles merged.
#   1. libshim-cov.dylib: the shipped artifact, dlopen'd by the regular fake SDK hosts
#      (host_rounds = init/shutdown rounds, host_run = telemetry callbacks + live sidecar).
#   2. host_cov: the fault-injection host. It compiles shim.cpp into its own translation unit with
#      -DSHIM_TEST_FAULTS and drives the static helpers directly, which is the only way to reach
#      short writes, EAGAIN/EINTR, closed/half-read peers, malformed or oversized frames, refused
#      connects, descriptor exhaustion, double init/shutdown, missing SDK registrations and the
#      full JSON value matrix deterministically. Both binaries run the same assertions in the
#      normal (non-coverage) build too; this script only adds the instrumentation flags.
#
# Gate: lines >= 95% and branches >= 85% after applying EXEMPT below, else exit 1.
# EXEMPT entries are "<line>:<reason>" pairs for code that cannot execute on the measuring
# platform. Every exemption is printed into the summary; the gate fails if the exemption list grows
# beyond EXEMPT_MAX, so exemptions cannot silently accumulate.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$(cd "$HERE/.." && pwd)"; cd "$ROOT"
R="$ROOT/tests/reports"; mkdir -p "$R"
PROF="$R/shim-profraw"; rm -rf "$PROF"; mkdir -p "$PROF"

MIN_LINES=95
MIN_BRANCHES=85

# Platform exemptions: lines that no host running on this platform can execute.
# Empty by default: after the shim was split into portable helpers and the fault seam was added,
# every remaining line is reachable on macOS x86_64 (including the TCP endpoint, which is compiled
# on POSIX for the Windows-compatible endpoint string). Add entries here only with a reason that
# names the platform and why the branch is unreachable, e.g.
#   EXEMPT=("249:Windows-only WSAStartup body (#if defined(_WIN32)); measured by the Windows CI lane")
EXEMPT=()
EXEMPT_MAX=0

ARCH=""; [[ "$(uname -s)" == "Darwin" ]] && ARCH="-arch x86_64"
cfail() { echo "coverage: $*" >&2; exit 1; }

# 1. Instrumented artifacts.
xcrun clang++ -std=c++17 -O1 -g -fPIC $ARCH -dynamiclib -pthread -I "$ROOT/assets/plugin-sdk/include" \
  -fprofile-instr-generate -fcoverage-mapping -o "$R/libshim-cov.dylib" "$HERE/shim.cpp" \
  >"$R/shim-cov-build.log" 2>&1 || { cat "$R/shim-cov-build.log" >&2; cfail "build cov dylib failed"; }
xcrun clang++ -std=c++17 -O1 -g $ARCH -DSHIM_TEST_FAULTS -I "$ROOT/assets/plugin-sdk/include" \
  -I "$ROOT/tests/plugin/fakehost" -I "$HERE" \
  -fprofile-instr-generate -fcoverage-mapping -o "$R/host_cov-cov" "$ROOT/tests/plugin/fakehost/host_cov.cpp" \
  >>"$R/shim-cov-build.log" 2>&1 || { cat "$R/shim-cov-build.log" >&2; cfail "build cov host_cov failed"; }

FH="$ROOT/tests/plugin/fakehost/out"
for bin in host_rounds host_run host_cov; do
  [[ -x "$FH/$bin" ]] || cfail "missing $FH/$bin (run bash tests/plugin/fakehost/build.sh)"
done

# 2. Exercise. Each driver gets its own profile prefix; the merge below is sparse.
export LLVM_PROFILE_FILE="$PROF/dll-%p.profraw"
"$FH/host_rounds" "$R/libshim-cov.dylib" --rounds 20 >/dev/null 2>&1 || cfail "host_rounds failed"
LLVM_PROFILE_FILE="$PROF/run-%p.profraw" "$FH/host_run" "$R/libshim-cov.dylib" --run 1 >/dev/null 2>&1 || cfail "host_run failed"

# Connected path: sidecar + host_run (sender/reader/events/config/press/ready).
SOCK=/tmp/ats-shimcov.sock
rm -f "$SOCK"
"$ROOT/tests/plugin/bin/plugin-sidecar" -ipc "unix:$SOCK" -http 127.0.0.1:25693 >/dev/null 2>&1 &
SP=$!; sleep 0.4
LLVM_PROFILE_FILE="$PROF/live-%p.profraw" CODRIVER_PLUGIN_IPC="unix:$SOCK" \
  "$FH/host_run" "$R/libshim-cov.dylib" --run 2 >/dev/null 2>&1 || cfail "host_run (connected) failed"
kill $SP 2>/dev/null; wait $SP 2>/dev/null

# Fault-injection host: deterministic coverage of the defensive paths.
LLVM_PROFILE_FILE="$PROF/hostcov-%p.profraw" "$R/host_cov-cov" >"$R/shim-cov-hostcov.log" 2>&1 \
  || { tail -20 "$R/shim-cov-hostcov.log" >&2; cfail "host_cov failed"; }

# 3. Merge and report.
PROFDATA="$R/shim.profdata"
shopt -s nullglob
RAWS=("$PROF"/*.profraw)
shopt -u nullglob
(( ${#RAWS[@]} > 0 )) || cfail "no profile data collected"
xcrun llvm-profdata merge -sparse "${RAWS[@]}" -o "$PROFDATA" >/dev/null 2>&1 || cfail "profdata merge failed"
xcrun llvm-cov report "$R/host_cov-cov" -instr-profile="$PROFDATA" "$HERE/shim.cpp" > "$R/shim-coverage.txt" 2>&1
xcrun llvm-cov export -summary-only "$R/host_cov-cov" -instr-profile="$PROFDATA" "$HERE/shim.cpp" > "$R/shim-coverage.json" 2>/dev/null \
  || cfail "llvm-cov export failed"
# Line detail is the artifact reviewers read for the line-by-line before/after comparison.
xcrun llvm-cov show "$R/host_cov-cov" -instr-profile="$PROFDATA" -show-branches=count -show-line-counts-or-regions \
  "$HERE/shim.cpp" --format=text > "$R/shim-coverage-lines.txt" 2>&1

# 4. Strict gate: recompute the totals, then fail unless lines/branches clear their minimum.
python3 - "$R/shim-coverage.json" "$R/shim-coverage-summary.json" "$MIN_LINES" "$MIN_BRANCHES" "$EXEMPT_MAX" "${EXEMPT[@]-}" <<'PY'
import json, sys

cov_path, sum_path, min_lines, min_branches, exempt_max = sys.argv[1:6]
raw_exempt = [a for a in sys.argv[6:] if a]

totals = json.load(open(cov_path))["data"][0]["totals"]
lines, branches = totals["lines"], totals["branches"]

exempt = []
for entry in raw_exempt:
    line, _, reason = entry.partition(":")
    if not line.isdigit() or not reason:
        sys.exit("coverage: bad EXEMPT entry %r (want \"<line>:<reason>\")" % entry)
    exempt.append((int(line), reason))

summary = {
    "lines": {"covered": lines["covered"], "count": lines["count"], "percent": lines["percent"]},
    "branches": {"covered": branches["covered"], "count": branches["count"], "percent": branches["percent"]},
    "exempt": [{"line": ln, "reason": r} for ln, r in exempt],
}
json.dump(summary, open(sum_path, "w"), indent=2)
print(json.dumps({"lines": summary["lines"], "branches": summary["branches"]}))

ok = True
if len(exempt) > int(exempt_max):
    print("GATE FAIL: %d exemptions listed, at most %s allowed" % (len(exempt), exempt_max))
    ok = False
for sec, minimum in (("lines", float(min_lines)), ("branches", float(min_branches))):
    percent = summary[sec]["percent"]
    print("GATE %s: %.2f%% (min %.0f%%) %s" % (sec, percent, minimum, "ok" if percent >= minimum else "FAIL"))
    if percent < minimum:
        ok = False
summary["gate"] = {"ok": ok, "min_lines": float(min_lines), "min_branches": float(min_branches)}
json.dump(summary, open(sum_path, "w"), indent=2)
sys.exit(0 if ok else 1)
PY
rc=$?
if (( rc != 0 )); then
  echo "coverage: gate failed (lines >= ${MIN_LINES}%, branches >= ${MIN_BRANCHES}% required)" >&2
  exit 1
fi
echo "coverage: gate passed"
