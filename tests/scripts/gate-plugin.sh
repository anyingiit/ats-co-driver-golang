#!/usr/bin/env bash
# P3-WP7 plugin red-gate: G0 build, G1 selfcheck, G2 compile, G3 red baseline, TBD coverage.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"; mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/p3-plugin-red.log"; JSON="$REPORT_DIR/p3-plugin-red.json"; MD="$REPORT_DIR/p3-plugin-red.md"
: > "$LOG"
ok=1
echo "[G0] build fakehost assets" | tee -a "$LOG"
bash tests/plugin/fakehost/build.sh >>"$LOG" 2>&1 || ok=0
echo "[G1] selfcheck stub shim" | tee -a "$LOG"
OUT=$(tests/plugin/fakehost/out/selfcheck tests/plugin/fakehost/out/stub_shim.dylib 2>&1); rc=$?
echo "$OUT" >>"$LOG"; echo "$OUT"
[[ $rc -ne 0 ]] && ok=0
echo "[G2] go build/vet" | tee -a "$LOG"
go build ./tests/plugin/... >>"$LOG" 2>&1 || ok=0
go vet ./tests/plugin/... >>"$LOG" 2>&1 || ok=0
echo "[G3] red run (expect 85 fail, 0 pass/skip)" | tee -a "$LOG"
go test ./tests/plugin/integration/ ./tests/plugin/contracts/ -json > "$REPORT_DIR/red-run.json" 2>>"$LOG"
python3 - "$REPORT_DIR/red-run.json" "$JSON" "$REPORT_DIR/p3-plugin-red.md" "$ROOT/tests/plugin/testdata/test-id-map.json" <<'PY'
import json,sys
run,out,md,idmap=sys.argv[1],sys.argv[2],sys.argv[3],sys.argv[4]
idmap=json.load(open(idmap)); tests={}; fails=[]; passes=[]; skips=[]
for line in open(run):
    line=line.strip()
    if not line: continue
    try: ev=json.loads(line)
    except: continue
    a=ev.get('Action'); name=ev.get('Test','')
    if a in ('pass','fail','skip') and name:
        tests[name]=a
        (fails if a=='fail' else passes if a=='pass' else skips).append(name)
expected=idmap['count']
missing=[t['go_test'] for t in idmap['tests'] if tests.get(t['go_test'])!='fail']
red_ok=(len(tests)==expected and len(fails)==expected and len(passes)==0 and len(skips)==0 and not missing)
rep={'gate':'p3-wp7-plugin-red','expected_tests':expected,'ran':len(tests),'fail':len(fails),'pass':len(passes),'skip':len(skips),'missing_or_unexpected':missing,'red_ok':red_ok}
json.dump(rep,open(out,'w'),indent=2); print(json.dumps(rep,indent=2))
open(md,'w').write('# P3-WP7 plugin red baseline (generated)'+chr(10)+chr(10)+'- expected tests: %d'%expected+chr(10)+'- ran: %d, fail: %d, pass: %d, skip: %d'%(rep['ran'],rep['fail'],rep['pass'],rep['skip'])+chr(10)+'- red_ok: %s'%red_ok+chr(10)+'- artifacts: red-run.json, p3-plugin-red.json, p3-plugin-red.log'+chr(10))
sys.exit(0 if red_ok else 1)
PY
rc=$?; [[ $rc -ne 0 ]] && ok=0
echo "[G4] coverage placeholders:" | tee -a "$LOG"
echo "shim C target: line>=95% branch>=85% (P4 fills llvm-cov)" | tee -a "$LOG"
echo "go sidecar target: statements/lines/functions 100% branch>=95% (P4 fills go test -cover)" | tee -a "$LOG"
echo "[gate] $([[ $ok -eq 1 ]] && echo PASS || echo FAIL)" | tee -a "$LOG"
[[ $ok -eq 1 ]] && exit 0 || exit 1
