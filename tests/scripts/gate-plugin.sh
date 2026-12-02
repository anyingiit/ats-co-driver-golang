#!/usr/bin/env bash
# P4-W7 plugin gate: build shim/sidecar/fakehost, selfcheck, run 85 TBD-PLUG tests (green).
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
R="$ROOT/tests/reports"; mkdir -p "$R"
LOG="$R/p4-plugin-green.log"; MD="$R/p4-plugin-green.md"; JSON="$R/p4-plugin-green.json"
: > "$LOG"
ok=1
echo "[G0] build shim + fakehost + sidecar" | tee -a "$LOG"
bash plugin-shim/build.sh >>"$LOG" 2>&1 || ok=0
bash tests/plugin/fakehost/build.sh >>"$LOG" 2>&1 || ok=0
mkdir -p tests/plugin/bin
go build -o tests/plugin/bin/plugin-sidecar ./cmd/plugin-sidecar >>"$LOG" 2>&1 || ok=0
echo "[G1] fakehost selfcheck" | tee -a "$LOG"
SC=$(tests/plugin/fakehost/out/selfcheck tests/plugin/fakehost/out/stub_shim.dylib 2>&1); src=$?
echo "$SC" >>"$LOG"; echo "$SC" | tail -2
[[ $src -ne 0 ]] && ok=0
echo "[G1b] unload 200 rounds" | tee -a "$LOG"
RH=$(tests/plugin/fakehost/out/host_rounds plugin-shim/out/libats_codriver_shim.dylib --rounds 200 2>&1); rr=$?
echo "$RH" >>"$LOG"; echo "$RH"
[[ $rr -ne 0 ]] && ok=0
echo "[G2] vet/build" | tee -a "$LOG"
go vet ./cmd/plugin-sidecar ./internal/plugin/... ./tests/plugin/... >>"$LOG" 2>&1 || ok=0
echo "[G3] tests (expect 85 pass / 0 fail)" | tee -a "$LOG"
ATS_PLUGIN_SIDECAR="$ROOT/tests/plugin/bin/plugin-sidecar" go test -json ./tests/plugin/... > "$R/plugin-green-run.json" 2>>"$LOG"
pass=$(awk '/"Action":"pass"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
fail=$(awk '/"Action":"fail"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
skip=$(awk '/"Action":"skip"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
[[ "$pass" -eq 85 && "$fail" -eq 0 && "$skip" -eq 0 ]] || ok=0
[[ $ok -eq 1 ]] && verdict=true || verdict=false
printf '{"gate":"p4-wp7-plugin","tests_pass":%s,"tests_fail":%s,"tests_skip":%s,"selfcheck":"%s","rounds200":"%s","ok":%s}\n' "$pass" "$fail" "$skip" "$([[ $src -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $rr -eq 0 ]] && echo PASS || echo FAIL)" "$verdict" > "$JSON"
printf '# P4-WP7 plugin gate\n\n- tests: pass=%s fail=%s skip=%s (target 85/0/0)\n- fakehost selfcheck: %s\n- unload 200 rounds: %s\n- verdict: %s\n' "$pass" "$fail" "$skip" "$([[ $src -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $rr -eq 0 ]] && echo PASS || echo FAIL)" "$verdict" > "$MD"
echo "[gate] $([[ $ok -eq 1 ]] && echo PASS || echo FAIL)" | tee -a "$LOG"
[[ $ok -eq 1 ]] && exit 0 || exit 1
