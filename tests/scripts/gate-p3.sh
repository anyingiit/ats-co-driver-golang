#!/usr/bin/env bash
# P3 aggregate gate. Usage: bash tests/scripts/gate-p3.sh [--close] [--strict-sync] [--skip-sync] [--json] [--report-dir DIR]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"; STRICT_SYNC=0; SKIP_SYNC=0; CLOSE=0; JSONOUT=0
while [ $# -gt 0 ]; do case "$1" in
  --report-only) shift ;;
  --close) CLOSE=1; shift ;;
  --strict-sync) STRICT_SYNC=1; shift ;;
  --skip-sync) SKIP_SYNC=1; shift ;;
  --json) JSONOUT=1; shift ;;
  --report-dir) REPORT_DIR="$2"; shift 2 ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
mkdir -p "$REPORT_DIR"; LOG="$REPORT_DIR/p3-gate.log"; : > "$LOG"
say() { echo "$@" | tee -a "$LOG"; }
sync="skip"
MAIN_REPO="$HOME/Workspace/ats-co-driver"
if [ -n "$MAIN_REPO_OVERRIDE" ]; then MAIN_REPO="$MAIN_REPO_OVERRIDE"; fi
if [ -n "$GITHUB_WORKSPACE" ] && [ -f "$GITHUB_WORKSPACE/src/scripts/setup-cleanroom.mjs" ]; then MAIN_REPO="$GITHUB_WORKSPACE"; fi
say "[G0] sync"
if [ "$SKIP_SYNC" = "1" ]; then sync="skip"; say "  skipped"
elif [ -f "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" ]; then
  if node "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" --check --dir "$ROOT" --quiet >>"$LOG" 2>&1; then sync="pass"; say "  PASS"; elif [ "$STRICT_SYNC" = "1" ]; then sync="fail"; say "  FAIL"; else sync="drift"; say "  WARN drift (non-fatal)"; fi
else sync="unavailable"; say "  WARN setup-cleanroom not found"; fi
say "[G1] build/vet/gofmt"
g=1
go build ./... >>"$LOG" 2>&1 || g=0
go vet ./tests/... >>"$LOG" 2>&1 || g=0
[ -z "$(gofmt -l tests)" ] || g=0
say "[G2] trace"
go run ./tests/trace -root . -out "$REPORT_DIR" >>"$LOG" 2>&1; TR=$?
say "[G3] red baseline"
go test ./tests/... -json > "$REPORT_DIR/red-run-all.json" 2>>"$LOG"
python3 - "$REPORT_DIR" <<'PY' >>"$LOG" 2>&1
import json,sys,os
rep=sys.argv[1]; exp=set()
m=json.load(open(os.path.join(rep,'test-id-map-summary.json'),encoding='utf-8'))
for mf in m.get('maps',[]):
    for e in mf.get('Entries',[]):
        if e.get('Test'): exp.add(e['Test'])
res={}
for line in open(os.path.join(rep,'red-run-all.json'),encoding='utf-8'):
    try: ev=json.loads(line)
    except: continue
    if ev.get('Action') in ('pass','fail','skip') and ev.get('Test'): res[ev['Test']]=ev['Action']
fails=sum(1 for t in exp if res.get(t)=='fail'); passes=sum(1 for t in exp if res.get(t)=='pass'); skips=sum(1 for t in exp if res.get(t)=='skip'); missing=[t for t in exp if t not in res]
ok=len(exp)>0 and not passes and not skips and len(missing)<=3 and fails==len(exp)-len(missing)
json.dump({'expected_tests':len(exp),'fail':fails,'pass':passes,'skip':skips,'missing':len(missing),'missing_tests':missing,'red_ok':ok},open(os.path.join(rep,'red-baseline-all.json'),'w'),indent=2)
print(json.dumps({'expected':len(exp),'fail':fails,'pass':passes,'skip':skips,'missing':len(missing),'red_ok':ok}))
sys.exit(0 if ok else 1)
PY
RED=$?
say "[G4] golden/assets"
python3 - "$ROOT" "$REPORT_DIR/golden-integrity.json" <<'PY' >>"$LOG" 2>&1
import json,sys,os,hashlib
root,outf=sys.argv[1],sys.argv[2]; man=json.load(open(os.path.join(root,'assets/asset-manifest.json'),encoding='utf-8')); files=man.get('files',[]); bad=0
for a in files:
    p=os.path.join(root,a['path'])
    if not os.path.isfile(p) or hashlib.sha256(open(p,'rb').read()).hexdigest()!=a['sha256']: bad+=1
json.dump({'assets':len(files),'bad':bad,'ok':bad==0},open(outf,'w'),indent=2)
sys.exit(0 if bad==0 else 1)
PY
GOLD=$?
say "[G5] summary"
python3 - "$ROOT" "$REPORT_DIR" "$sync" "$TR" "$g" "$RED" "$GOLD" "$CLOSE" "$JSONOUT" <<'PY'
import json,sys,os
root,rep,sync,tr,g,red,gold,close,js=sys.argv[1],sys.argv[2],sys.argv[3],sys.argv[4],sys.argv[5],sys.argv[6],sys.argv[7],sys.argv[8],sys.argv[9]
def load(n):
    try: return json.load(open(os.path.join(rep,n),encoding='utf-8'))
    except: return {}
trs=load('trace-summary.json'); redb=load('red-baseline-all.json'); goldd=load('golden-integrity.json'); mat=load('req-test-matrix.json'); tb=load('tbd-registry.json')
p3miss=mat.get('P3Missing',0); unclass=len(tb.get('unclassified',[]) or [])
hard = sync!='fail' and g=='1' and tr=='0' and red=='0' and gold=='0'
map_missing = (mat.get('Domains',{}) or {}).get('MAP',{}).get('P3Missing',0)
other_missing = max(0, p3miss - map_missing)
issues=[]
if sync!='pass': issues.append('sync '+sync)
if other_missing: issues.append('P3-test-missing (non-MAP) REQ %d' % other_missing)
if unclass: issues.append('TBD unclassified %d' % unclass)
if tb.get('by_phase',{}).get('blocked'): issues.append('TBD blocked %d' % tb['by_phase']['blocked'])
waiting=[]
if map_missing: waiting.append('MAP P3-test-missing REQ %d (WP10 skeleton pending; lead approved waiting)' % map_missing)
if mat.get('P5'): waiting.append('P5-classified REQ %d; P6 %d; NA %d' % (mat.get('P5'), mat.get('P6'), mat.get('NA')))
if trs.get('DecisionTBDs'): waiting.append('TBD decision: ' + ', '.join(trs.get('DecisionTBDs')))
if trs.get('UnmappedTests'): waiting.append('unmapped tests %d: %s' % (trs.get('UnmappedTests'), ', '.join((trs.get('UnmappedDetails') or [])[:10])))
if trs.get('IfacesMissing'): waiting.append('info: interface annotations missing %d/%d (not a close condition)' % (trs.get('IfacesMissing'), trs.get('IfacesTotal')))
dec_path=os.path.join(root,'tests/trace/tbd-decisions.json')
wl_path=os.path.join(root,'tests/trace/unmapped-whitelist.json')
decisions_resolved=False; decision_ids=[]
try:
    dj=json.load(open(dec_path,encoding='utf-8')); dl={d['id']:d for d in dj.get('decisions',[])}
    decision_ids=sorted([e['ID'] for e in tb.get('entries',[]) if e.get('Phase')=='decision'])
    decisions_resolved=bool(decision_ids) and all(dl.get(x,{}).get('status')=='RESOLVED' for x in decision_ids)
except Exception: decisions_resolved=False
whitelist_ok=False; whitelist_count=0
try:
    wj=json.load(open(wl_path,encoding='utf-8')); whitelist_count=sum(int(r.get('count',0)) for r in wj.get('rules',[]))
    whitelist_ok=(whitelist_count==trs.get('UnmappedTests',-1))
except Exception: whitelist_ok=False
if not decisions_resolved: issues.append('TBD decision unresolved (%d)' % len(decision_ids))
if not whitelist_ok: issues.append('unmapped tests not fully whitelisted (%d/%d)' % (trs.get('UnmappedTests',0),whitelist_count))
close_ok=hard and (sync=='pass') and other_missing==0 and unclass==0 and not tb.get('by_phase',{}).get('blocked') and decisions_resolved and whitelist_ok
out={'gate':'p3-aggregate','hard_ok':hard,'close_ok':close_ok,'sync':sync,'trace_ok':tr=='0','red_ok':redb.get('red_ok'),'golden_ok':goldd.get('ok'),
 'req':{'total':trs.get('ReqTotal'),'covered':trs.get('ReqCovered'),'p3_missing':p3miss,'p5':trs.get('ReqP5'),'p6':trs.get('ReqP6'),'na':trs.get('ReqNA'),'missing':trs.get('ReqMissing')},
 'tbd':tb.get('by_phase'),'interfaces':{'covered':trs.get('IfacesCovered'),'total':trs.get('IfacesTotal')},
 'maps':{'expected':trs.get('ExpectedMapTests'),'scanned':trs.get('ScannedTests'),'unmapped':trs.get('UnmappedTests'),'derived':trs.get('DerivedMaps'),'missing_map_dirs':trs.get('MissingMapDirs')},
 'decision_tbds':trs.get('DecisionTBDs',[]),'unmapped_details':trs.get('UnmappedDetails',[]),'issues':issues,'waiting':waiting,'map_p3_missing':map_missing,'other_p3_missing':other_missing,'decisions_resolved':decisions_resolved,'decision_ids':decision_ids,'unmapped_whitelist_ok':whitelist_ok,'unmapped_whitelist_count':whitelist_count}
json.dump(out,open(os.path.join(rep,'p3-gate.json'),'w'),indent=2)
print(json.dumps({'hard_ok':hard,'close_ok':close_ok,'req_p3_missing':p3miss,'tbd_by_phase':out['tbd'],'red_ok':out['red_ok'],'unmapped':out['maps']['unmapped'],'derived':out['maps']['derived'],'issues':issues},indent=2))
sys.exit(0 if hard else 1)
PY
RC=$?; say "P3 gate exit $RC"; exit $RC
