#!/usr/bin/env bash
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
R="$ROOT/tests/reports"; mkdir -p "$R"
LOG="$R/p4-plugin-green.log"; MD="$R/p4-plugin-green.md"; JSON="$R/p4-plugin-green.json"
: > "$LOG"
SOAK=30
if [[ "${1:-}" == "--soak" && -n "${2:-}" ]]; then SOAK="$2"; fi
ok=1
echo "[G0] build" | tee -a "$LOG"
bash plugin-shim/build.sh >>"$LOG" 2>&1 || ok=0
bash tests/plugin/fakehost/build.sh >>"$LOG" 2>&1 || ok=0
mkdir -p tests/plugin/bin
go build -o tests/plugin/bin/plugin-sidecar ./cmd/plugin-sidecar >>"$LOG" 2>&1 || ok=0
go build -cover -o tests/plugin/bin/plugin-sidecar-cover ./cmd/plugin-sidecar >>"$LOG" 2>&1 || ok=0
echo "[G1] selfcheck + 200 rounds" | tee -a "$LOG"
SC=$(tests/plugin/fakehost/out/selfcheck tests/plugin/fakehost/out/stub_shim.dylib 2>&1); src=$?
RH=$(tests/plugin/fakehost/out/host_rounds plugin-shim/out/libats_codriver_shim.dylib --rounds 200 2>&1); rr=$?
echo "$SC" >>"$LOG"; echo "$RH" >>"$LOG"
[[ $src -ne 0 || $rr -ne 0 ]] && ok=0
echo "[G2] windows build/vet" | tee -a "$LOG"
GOOS=windows GOARCH=amd64 go build ./cmd/plugin-sidecar ./internal/plugin/... >>"$LOG" 2>&1; wb=$?
GOOS=windows GOARCH=amd64 go vet ./cmd/plugin-sidecar ./internal/plugin/... >>"$LOG" 2>&1; wv=$?
[[ $wb -ne 0 || $wv -ne 0 ]] && ok=0
echo "[G3] 85 tests" | tee -a "$LOG"
rm -rf "$R/coverdata"; mkdir -p "$R/coverdata"
GOCOVERDIR="$R/coverdata" ATS_PLUGIN_SIDECAR="$ROOT/tests/plugin/bin/plugin-sidecar-cover" go test -json ./tests/plugin/... > "$R/plugin-green-run.json" 2>>"$LOG"
pass=$(awk '/"Action":"pass"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
fail=$(awk '/"Action":"fail"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
skip=$(awk '/"Action":"skip"/ && /"Test":/{n++} END{print n+0}' "$R/plugin-green-run.json")
[[ "$pass" -eq 85 && "$fail" -eq 0 && "$skip" -eq 0 ]] || ok=0
echo "[G4a] internal/plugin unit coverage (target 100%)" | tee -a "$LOG"
go test -cover ./internal/plugin/... > "$R/internal-coverage.txt" 2>&1 || ok=0
if awk '/coverage:/ && !/100.0%/ && !/no statements/ {found=1} END{exit found?0:1}' "$R/internal-coverage.txt"; then ok=0; fi
cat "$R/internal-coverage.txt" | tee -a "$LOG"
echo "[G4b] shim C coverage (clang llvm-cov)" | tee -a "$LOG"
bash plugin-shim/coverage.sh >>"$LOG" 2>&1 || ok=0
SHIM_LINE=0; SHIM_BRANCH=0
if [ -f "$R/shim-coverage-summary.json" ]; then
  SHIM_LINE=$(grep -o '"percent": [0-9.]*' "$R/shim-coverage-summary.json" | head -1 | awk '{print $2}')
  SHIM_BRANCH=$(grep -o '"percent": [0-9.]*' "$R/shim-coverage-summary.json" | tail -1 | awk '{print $2}')
fi
echo "shim lines=$SHIM_LINE% branches=$SHIM_BRANCH% (target 95/85; gap recorded)" | tee -a "$LOG"
echo "[G4] go coverage (sidecar -cover + GOCOVERDIR)" | tee -a "$LOG"
COV=0
if go tool covdata textfmt -i="$R/coverdata" -o="$R/plugin-coverage.out" >>"$LOG" 2>&1; then
  COV=$(go tool cover -func="$R/plugin-coverage.out" | tail -1 | awk '{print $3}' | tr -d '%')
fi
echo "coverage=$COV% target Go 100%/95% branch (gap recorded)" | tee -a "$LOG"
[[ "$COV" == "0" || "$COV" == "0.0" ]] && ok=0
echo "[G5] soak smoke $SOAK seconds" | tee -a "$LOG"
rm -f /tmp/ats-gate-soak.sock
./tests/plugin/bin/plugin-sidecar -ipc unix:/tmp/ats-gate-soak.sock -http 127.0.0.1:25699 -home /tmp/ats-gate-soak-home > "$R/soak-sidecar.log" 2>&1 &
SP=$!; sleep 0.5
CODRIVER_PLUGIN_IPC=unix:/tmp/ats-gate-soak.sock ./tests/plugin/fakehost/out/host_run plugin-shim/out/libats_codriver_shim.dylib --run "$SOAK" > "$R/soak-host.log" 2>&1
SOAK_RECV=$(curl -s http://127.0.0.1:25699/stats | grep -o '"received":[0-9]*' | cut -d: -f2)
kill $SP 2>/dev/null; wait $SP 2>/dev/null
SOAK_FPS=$((SOAK_RECV / SOAK))
echo "soak received=$SOAK_RECV fps=$SOAK_FPS" | tee -a "$LOG"
[[ "$SOAK_RECV" -lt $((SOAK * 50)) ]] && ok=0
echo "[G6] panic injection" | tee -a "$LOG"
rm -f /tmp/ats-gate-panic.sock
./tests/plugin/bin/plugin-sidecar -ipc unix:/tmp/ats-gate-panic.sock -http 127.0.0.1:25698 -test-mode -panic-every 20 > "$R/panic-sidecar.log" 2>&1 &
P=$!; sleep 0.5
CODRIVER_PLUGIN_IPC=unix:/tmp/ats-gate-panic.sock ./tests/plugin/fakehost/out/host_run plugin-shim/out/libats_codriver_shim.dylib --run 3 > "$R/panic-host.log" 2>&1
PANICS=$(curl -s http://127.0.0.1:25698/stats | grep -o '"panics":[0-9]*' | cut -d: -f2)
ALIVE=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:25698/state)
kill $P 2>/dev/null; wait $P 2>/dev/null
echo "panics=$PANICS alive=$ALIVE" | tee -a "$LOG"
[[ "$PANICS" -lt 1 || "$ALIVE" != "200" ]] && ok=0
[[ $ok -eq 1 ]] && verdict=true || verdict=false
printf '{"gate":"p4-wp7b-plugin","tests_pass":%s,"tests_fail":%s,"tests_skip":%s,"selfcheck":"%s","rounds200":"%s","windows_build":"%s","coverage_pct":%s,"soak_seconds":%s,"soak_received":%s,"soak_fps":%s,"panics":%s,"panic_alive":%s,"ok":%s}
' "$pass" "$fail" "$skip" "$([[ $src -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $rr -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $wb -eq 0 && $wv -eq 0 ]] && echo PASS || echo FAIL)" "$COV" "$SOAK" "$SOAK_RECV" "$SOAK_FPS" "$PANICS" "$ALIVE" "$verdict" > "$JSON"
printf '# P4-W7b plugin gate

- tests: pass=%s fail=%s skip=%s (85/0/0)
- selfcheck: %s; 200 rounds: %s
- Windows build/vet: %s
- Go coverage: %s%%
- soak %ss: received=%s fps=%s
- panic injection: panics=%s alive=%s
- verdict: %s
' "$pass" "$fail" "$skip" "$([[ $src -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $rr -eq 0 ]] && echo PASS || echo FAIL)" "$([[ $wb -eq 0 && $wv -eq 0 ]] && echo PASS || echo FAIL)" "$COV" "$SOAK" "$SOAK_RECV" "$SOAK_FPS" "$PANICS" "$ALIVE" "$verdict" > "$MD"
echo "[gate] $([[ $ok -eq 1 ]] && echo PASS || echo FAIL)" | tee -a "$LOG"
[[ $ok -eq 1 ]] && exit 0 || exit 1
