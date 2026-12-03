#!/usr/bin/env bash
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
R="$ROOT/tests/reports"; mkdir -p "$R"
LOG="$R/p3-wp9-web.log"; MD="$R/p3-wp9-web.md"; JSON="$R/p3-wp9-web.json"
: > "$LOG"
ok=1
redf=$(grep -h -E '^func TestGoTestWEB' tests/web/static_*.go tests/web/page_*.go tests/web/pwa_test.go | wc -l | tr -d ' ')
fixf=$(grep -h -E '^func TestGoTestWEB' tests/web/fixture_*.go | wc -l | tr -d ' ')
echo "[G0] vet red=$redf fixture=$fixf" | tee -a "$LOG"
go vet ./tests/web/ >>"$LOG" 2>&1 || ok=0
[[ "$redf" -eq 20 && "$fixf" -eq 21 ]] || ok=0
echo "[G1] red baseline" | tee -a "$LOG"
go test -json ./tests/web/ > "$R/web-red-run.json" 2>>"$LOG"
redrun=$(awk '/"Action":"run"/ && /"Test":/{n++} END{print n+0}' "$R/web-red-run.json")
redfail=$(awk '/"Action":"fail"/ && /"Test":/{n++} END{print n+0}' "$R/web-red-run.json")
redpass=$(awk '/"Action":"pass"/ && /"Test":/{n++} END{print n+0}' "$R/web-red-run.json")
[[ "$redrun" -eq 20 && "$redfail" -eq 20 && "$redpass" -eq 0 ]] || ok=0
echo "[G2] fixture precheck" | tee -a "$LOG"
FIXRUN='TestGoTestWEB(Asset_|Protocol_|Page_(DomIdsFixture|ScriptsFixture|PwaFixture|StringsFixture))'
go test -tags fixture -run "$FIXRUN" -json ./tests/web/ > "$R/web-fixture-run.json" 2>>"$LOG"
fixpass=$(awk '/"Action":"pass"/ && /"Test":/{n++} END{print n+0}' "$R/web-fixture-run.json")
fixfail=$(awk '/"Action":"fail"/ && /"Test":/{n++} END{print n+0}' "$R/web-fixture-run.json")
[[ "$fixpass" -eq 21 && "$fixfail" -eq 0 ]] || ok=0
echo "[G4] report" | tee -a "$LOG"
[[ $ok -eq 1 ]] && verdict=true || verdict=false
printf '{"gate":"p3-wp9-web","red_functions":%s,"red_run":%s,"red_fail":%s,"red_pass":%s,"fixture_functions":%s,"fixture_pass":%s,"fixture_fail":%s,"ok":%s}\n' "$redf" "$redrun" "$redfail" "$redpass" "$fixf" "$fixpass" "$fixfail" "$verdict" > "$JSON"
printf '# P3-WP9 web red baseline\n\n- red functions: %s (run=%s fail=%s pass=%s)\n- fixture functions: %s (pass=%s fail=%s)\n- verdict: %s\n' "$redf" "$redrun" "$redfail" "$redpass" "$fixf" "$fixpass" "$fixfail" "$verdict" > "$MD"
echo "[gate] $([[ $ok -eq 1 ]] && echo PASS || echo FAIL)" | tee -a "$LOG"
[[ $ok -eq 1 ]] && exit 0 || exit 1
