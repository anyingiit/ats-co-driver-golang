#!/usr/bin/env bash
# gate-p6.sh - P6 aggregate gate G1-G9. Report-only by default; --strict enforces P6 completion.
# Usage: bash tests/scripts/gate-p6.sh [--report-only] [--strict] [--with-race] [--with-coverage]
#         [--skip-tests] [--dry-run] [--json] [--report-dir DIR]
# Background friendly: all output is also written to tests/reports/p6-gate.log.
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"; STRICT=0; RACE=0; COV=0; SKIP_TESTS=0; DRY=0; JSONOUT=0
while [ $# -gt 0 ]; do case "$1" in
  --report-only) STRICT=0; shift ;;
  --strict) STRICT=1; shift ;;
  --with-race) RACE=1; shift ;;
  --with-coverage) COV=1; shift ;;
  --skip-tests) SKIP_TESTS=1; shift ;;
  --dry-run) DRY=1; shift ;;
  --json) JSONOUT=1; shift ;;
  --report-dir) REPORT_DIR="$2"; shift 2 ;;
  --quiet) shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/p6-gate.log"; JSON="$REPORT_DIR/p6-gate.json"; MD="$REPORT_DIR/p6-gate.md"
: > "$LOG"
say() { echo "$@" | tee -a "$LOG"; }
MAIN_REPO="${MAIN_REPO:-$HOME/Workspace/ats-co-driver}"
if [ -n "${GITHUB_WORKSPACE:-}" ] && [ -f "$GITHUB_WORKSPACE/docs/refactor/evidence/p5/diff-ledger-final.json" ]; then MAIN_REPO="$GITHUB_WORKSPACE"; fi
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin"
G=(); for i in 1 2 3 4 5 6 7 8 9; do G[$i]="skip"; done
# G1 three-platform build
say "[G1] three-platform build (native + GOOS=windows/linux amd64)"
if [ "$DRY" = "1" ]; then say "  skipped (dry-run)"; else
  ok=1
  go build -o "$TMP/bin/ats-co-driver" ./cmd/ats-co-driver >>"$LOG" 2>&1 || ok=0
  go build -o "$TMP/bin/codriver-build" ./cmd/codriver-build >>"$LOG" 2>&1 || ok=0
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$TMP/bin/ats-co-driver-windows-amd64.exe" ./cmd/ats-co-driver >>"$LOG" 2>&1 || ok=0
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$TMP/bin/ats-co-driver-linux-amd64" ./cmd/ats-co-driver >>"$LOG" 2>&1 || ok=0
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$TMP/bin/codriver-build-windows-amd64.exe" ./cmd/codriver-build >>"$LOG" 2>&1 || ok=0
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$TMP/bin/codriver-build-linux-amd64" ./cmd/codriver-build >>"$LOG" 2>&1 || ok=0
  if [ "$ok" = "1" ]; then G[1]="pass"; say "  PASS"; else G[1]="fail"; say "  FAIL (see log)"; fi
fi
# G2 full tests
say "[G2] full test suite"
if [ "$DRY" = "1" ] || [ "$SKIP_TESTS" = "1" ]; then say "  skipped"; else
  if go test -p 1 ./... -count=1 -timeout 900s >>"$LOG" 2>&1; then G[2]="pass"; say "  PASS"; else G[2]="fail"; say "  FAIL (see log)"; fi
fi
# G3 race + perf
say "[G3] race + performance"
if [ "$DRY" = "1" ]; then say "  skipped"; elif [ "$RACE" = "1" ]; then
  if go test -p 1 ./tests/... ./cmd/... -count=1 -race -short >>"$LOG" 2>&1; then G[3]="pass"; say "  race PASS"; else G[3]="fail"; say "  race FAIL"; fi
else G[3]="skip"; say "  skipped (use --with-race)"; fi
if [ "$DRY" != "1" ] && [ -x "$TMP/bin/ats-co-driver" ]; then
  START=$(python3 -c 'import time;print(time.time())')
  "$TMP/bin/ats-co-driver" --version >>"$LOG" 2>&1
  END=$(python3 -c 'import time;print(time.time())')
  python3 - "$START" "$END" "$REPORT_DIR/p6-perf.json" <<'PY' >>"$LOG" 2>&1
import json,sys
s,e,out=float(sys.argv[1]),float(sys.argv[2]),sys.argv[3]
d={'schema':'p6/perf/v1','version_wall_ms':round((e-s)*1000,2),'budget_ms':2000}
d['ok']=d['version_wall_ms']<=d['budget_ms']
json.dump(d,open(out,'w'),indent=2);print(json.dumps(d))
PY
fi
# G4 coverage
say "[G4] coverage (cross-platform merge / host baseline)"
if [ "$DRY" = "1" ]; then say "  skipped"; elif [ "$COV" = "1" ]; then
  if bash tests/scripts/coverage-p6.sh --collect-host --strict --json "$REPORT_DIR/p6-coverage.json" --out-dir "$REPORT_DIR/p6-coverage" >>"$LOG" 2>&1; then G[4]="pass"; say "  PASS"; else G[4]="fail"; say "  FAIL"; fi
elif [ -f "$REPORT_DIR/p6-coverage.json" ]; then
  if python3 -c "import json,sys;sys.exit(0 if json.load(open('$REPORT_DIR/p6-coverage.json')).get('ok') else 1)" 2>/dev/null; then G[4]="pass"; say "  PASS (existing p6-coverage.json)"; else G[4]="partial"; say "  PARTIAL (existing coverage below target)"; fi
else G[4]="skip"; say "  skipped (use --with-coverage)"; fi
# G5 architecture audit
say "[G5] architecture audit"
if [ "$DRY" = "1" ]; then say "  skipped"; else
  if python3 tests/scripts/audit-architecture.py --json "$REPORT_DIR/p6-arch-audit.json" >>"$LOG" 2>&1; then G[5]="pass"; say "  PASS"; else G[5]="fail"; say "  FAIL"; fi
fi
# G6 P5 ledger behavior
say "[G6] P5 final ledger/approvals (G6 behavior handoff)"
if [ "$DRY" = "1" ]; then say "  skipped"; else
  if python3 tests/scripts/check-p5-ledger.py --repo "$MAIN_REPO" --json "$REPORT_DIR/p6-p5-ledger-check.json" >>"$LOG" 2>&1; then G[6]="pass"; say "  PASS"; else G[6]="fail"; say "  FAIL"; fi
fi
# G7 plugin + installer
say "[G7] plugin + installer"
if [ "$DRY" = "1" ] || [ "$SKIP_TESTS" = "1" ]; then say "  skipped"; else
  ok=1
  go build -o "$TMP/bin/plugin-sidecar" ./cmd/plugin-sidecar >>"$LOG" 2>&1 || ok=0
  go test ./tests/plugin/contracts ./tests/build -count=1 >>"$LOG" 2>&1 || ok=0
  if [ "$ok" = "1" ]; then G[7]="pass"; say "  PASS"; else G[7]="fail"; say "  FAIL"; fi
fi
# G8 docs
say "[G8] docs/evidence"
if [ "$DRY" = "1" ]; then say "  skipped"; else
  python3 - "$MAIN_REPO" "$ROOT" <<'PY' >>"$LOG" 2>&1
import os,sys,json
main,clean=sys.argv[1],sys.argv[2]
need=[os.path.join(main,'docs/refactor/reports/p5-final-summary.md'),os.path.join(main,'docs/refactor/reports/p5-t5-summary.md'),os.path.join(main,'docs/refactor/evidence/p5/INDEX.md'),os.path.join(main,'docs/refactor/evidence/p5/diff-ledger-final.json'),os.path.join(main,'docs/refactor/reports/p6-w4a-gate-ci.md')]
miss=[p for p in need if not os.path.isfile(p)]
json.dump({'schema':'p6/docs-check/v1','required':len(need),'missing':miss,'ok':not miss},open(os.path.join(clean,'tests/reports/p6-docs-check.json'),'w'),indent=2)
print(json.dumps({'required':len(need),'missing':miss}))
sys.exit(0 if not miss else 1)
PY
  if [ "$?" = "0" ]; then G[8]="pass"; say "  PASS"; else G[8]="fail"; say "  FAIL"; fi
fi
# G9 reproducibility + P7 handoff
say "[G9] reproducible build + handoff"
if [ "$DRY" = "1" ]; then say "  skipped"; else
  ARGS='-trimpath -buildvcs=false -ldflags=-s -ldflags=-w'
  go build $ARGS -o "$TMP/bin/repro1" ./cmd/ats-co-driver >>"$LOG" 2>&1
  go build $ARGS -o "$TMP/bin/repro2" ./cmd/ats-co-driver >>"$LOG" 2>&1
  S1=$(shasum -a 256 "$TMP/bin/repro1" 2>/dev/null | awk '{print $1}')
  S2=$(shasum -a 256 "$TMP/bin/repro2" 2>/dev/null | awk '{print $1}')
  V="$("$TMP/bin/repro1" --version 2>&1 || true)"; H="$("$TMP/bin/repro1" --help 2>&1 || true)"
  python3 - "$TMP/bin/repro1" "$S1" "$S2" "$V" "$H" "$REPORT_DIR/p6-handoff.json" <<'PY' >>"$LOG" 2>&1
import json,sys,os
binp,s1,s2,v,h,out=sys.argv[1:7]
d={'schema':'p6/handoff/v1','binary':os.path.basename(binp),'repro_sha':s1,'repro_sha2':s2,'repro_equal':bool(s1 and s1==s2),'version':v.strip(),'help_ok':'Usage:' in h,'p7_handoff':['go1.27.4','three-platform build target','coverage artifact merge','P5 ledger gate']}
d['ok']=d['repro_equal'] and d['help_ok']
json.dump(d,open(out,'w'),indent=2);print(json.dumps(d))
PY
  if python3 -c "import json,sys;sys.exit(0 if json.load(open('$REPORT_DIR/p6-handoff.json')).get('ok') else 1)" 2>/dev/null; then G[9]="pass"; say "  PASS"; else G[9]="fail"; say "  FAIL"; fi
fi
# report
say "[G10] report"
STATUS="report-only"; [ "$STRICT" = "1" ] && STATUS="strict"
python3 - "$REPORT_DIR" "$JSON" "$MD" "$STATUS" "$RACE" "$COV" "$SKIP_TESTS" "$MAIN_REPO" "${G[1]}" "${G[2]}" "${G[3]}" "${G[4]}" "${G[5]}" "${G[6]}" "${G[7]}" "${G[8]}" "${G[9]}" <<'PY' >>"$LOG" 2>&1
import json,sys,os,datetime
rep,jf,mf,status,race,cov,skip,main,*gates=sys.argv[1:]
names=['G1','G2','G3','G4','G5','G6','G7','G8','G9']
g=dict(zip(names,gates))
def load(n):
 try:return json.load(open(os.path.join(rep,n)))
 except Exception:return {}
required=['G1','G2','G5','G6','G7','G8','G9']
if race=='1': required.append('G3')
if cov=='1': required.append('G4')
strict_ok=all(g.get(k) in ('pass','skip') for k in required)
out={'schema':'p6-gate/v1','generated':datetime.datetime.now(datetime.timezone.utc).isoformat(),'mode':status,'with_race':race=='1','with_coverage':cov=='1','skip_tests':skip=='1','gates':g,'strict_ok':strict_ok,'main_repo':main,'perf':load('p6-perf.json'),'coverage':load('p6-coverage.json'),'arch':load('p6-arch-audit.json'),'p5_ledger':load('p6-p5-ledger-check.json'),'docs':load('p6-docs-check.json'),'handoff':load('p6-handoff.json')}
json.dump(out,open(jf,'w'),indent=2)
lines=['# P6 gate report (generated)','', '- generated: '+out['generated'],'- mode: '+status,'- gates: '+', '.join('%s=%s'%(k,v) for k,v in g.items()),'- strict_ok: '+str(strict_ok),'']
for k in ('perf','coverage','arch','p5_ledger','docs','handoff'):
 d=out[k]
 if d: lines.append('- %s: %s'%(k,json.dumps(d,ensure_ascii=False)[:500]))
open(mf,'w').write('\n'.join(lines)+'\n')
print(json.dumps({'gates':g,'strict_ok':strict_ok},indent=2))
PY
say "  wrote $JSON, $MD, $LOG"
if [ "$JSONOUT" = "1" ]; then cat "$JSON"; fi
if [ "$STRICT" = "1" ]; then python3 -c "import json,sys;sys.exit(0 if json.load(open('$JSON')).get('strict_ok') else 1)"; exit $?; fi
say "[gate-p6] report-only OK"
exit 0
