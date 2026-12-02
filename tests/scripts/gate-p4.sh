#!/usr/bin/env bash
# gate-p4.sh - P4 aggregate gate (G0-G8). Report-only by default; --strict enforces P4 completion.
# Usage: bash tests/scripts/gate-p4.sh [--report-only] [--strict] [--with-race] [--dry-run] [--json] [--report-dir DIR]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"; REPORT_ONLY=1; STRICT=0; RACE=0; DRY=0; JSONOUT=0
while [ $# -gt 0 ]; do case "$1" in
  --report-only) REPORT_ONLY=1; STRICT=0; shift ;;
  --strict) STRICT=1; REPORT_ONLY=0; shift ;;
  --with-race) RACE=1; shift ;;
  --dry-run) DRY=1; shift ;;
  --json) JSONOUT=1; shift ;;
  --report-dir) REPORT_DIR="$2"; shift 2 ;;
  --quiet) shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/p4-gate.log"; JSON="$REPORT_DIR/p4-gate.json"; MD="$REPORT_DIR/p4-gate.md"
: > "$LOG"
say() { echo "$@" | tee -a "$LOG"; }
G_CLEAN=""; G1="skip"; G2="skip"; G3="skip"; G4="skip"; G5="skip"; G6="skip"; G7="skip"; G8="skip"
# G0 sync
say "[G0] clean-room sync/check"
MAIN_REPO="$HOME/Workspace/ats-co-driver"
if [ -n "$MAIN_REPO_OVERRIDE" ]; then MAIN_REPO="$MAIN_REPO_OVERRIDE"; fi
if [ -n "$GITHUB_WORKSPACE" ] && [ -f "$GITHUB_WORKSPACE/src/scripts/setup-cleanroom.mjs" ]; then MAIN_REPO="$GITHUB_WORKSPACE"; fi
G0="skip"
if [ "$DRY" = "1" ]; then say "  skipped (--dry-run)";
elif [ -f "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" ]; then
  if node "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" --check --dir "$ROOT" --quiet >>"$LOG" 2>&1; then G0="pass"; say "  PASS"; elif [ "$STRICT" = "1" ]; then G0="fail"; say "  FAIL"; else G0="warn"; say "  WARN drift (non-fatal in report mode)"; fi
else G0="warn"; say "  WARN setup-cleanroom.mjs not found"; fi

say "[G1] static/build/cl-verify"
if [ "$DRY" = "1" ]; then G1="skip"; say "  skipped"; elif bash tests/scripts/cl-verify.sh --quiet >>"$LOG" 2>&1; then G1="pass"; say "  PASS"; else G1="fail"; say "  FAIL"; fi

say "[G2] full test state (P4 gate: all green)"
if [ "$DRY" = "1" ]; then G2="skip"; say "  skipped"; else
  set +e; go test ./... -count=1 -json > "$REPORT_DIR/p4-test-run.json" 2>>"$LOG"; set -e
  python3 - "$ROOT" "$REPORT_DIR/p4-test-run.json" "$REPORT_DIR/p4-test-state.json" "$STRICT" <<'PY' >>"$LOG" 2>&1
import json, sys, os
root, runf, outf, strict = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4] == '1'
top_pass = top_fail = top_skip = sub_pass = sub_fail = sub_skip = 0
markers = 0; infra_pass = 0; product_tests = 0; failing = []; skip_names = []
ALLOWED_SKIPS = {'TestParserRealArchiveStreaming'}
for line in open(runf, encoding='utf-8', errors='ignore'):
    line = line.strip()
    if not line: continue
    try: ev = json.loads(line)
    except Exception: continue
    t = ev.get('Test'); a = ev.get('Action'); pkg = ev.get('Package') or ''
    if a == 'output' and 'P3-RED-' in ev.get('Output', ''): markers += 1
    if a not in ('pass', 'fail', 'skip') or not t: continue
    is_infra = '/tests/testutil/' in pkg or '/tests/trace/' in pkg
    if is_infra:
        if a == 'pass' and '/' not in t: infra_pass += 1
        continue
    product_tests += 1
    if '/' in t:
        sub_pass += a == 'pass'; sub_fail += a == 'fail'; sub_skip += a == 'skip'
    else:
        top_pass += a == 'pass'; top_fail += a == 'fail'; top_skip += a == 'skip'
        if a == 'skip' and '/' not in t: skip_names.append(t)
    if a == 'fail' and len(failing) < 20 and '/' not in t: failing.append(t)
unexpected_skips = [n for n in skip_names if n not in ALLOWED_SKIPS]
green = top_fail == 0 and sub_fail == 0 and not unexpected_skips
red = top_fail + sub_fail > 0
state = 'green' if green else ('red' if red else ('skip-only' if (top_skip+sub_skip)>0 else 'empty'))
out = {'schema': 'p4-test-state/v1','state': state, 'green': green,
       'top': {'pass': top_pass, 'fail': top_fail, 'skip': top_skip},
       'sub': {'pass': sub_pass, 'fail': sub_fail, 'skip': sub_skip},
       'product_tests': product_tests, 'p3_red_markers': markers, 'infra_selftest_pass': infra_pass,
       'failing_sample': failing, 'skips': sorted(skip_names), 'unexpected_skips': unexpected_skips}
json.dump(out, open(outf, 'w'), indent=2)
print(json.dumps(out, indent=2))
sys.exit(0 if (green or not strict) else 1)
PY
  if grep -q '"green": true' "$REPORT_DIR/p4-test-state.json"; then G2="pass"; say "  PASS (all green)"; elif [ "$STRICT" = "1" ]; then G2="fail"; say "  FAIL (not green in strict)"; else G2="partial"; say "  PARTIAL/WARN: not green yet (P4 in progress; strict will fail)"; fi
fi

say "[G3] race (--with-race; nightly/CI strict)"
if [ "$DRY" = "1" ] || [ "$RACE" = "0" ]; then G3="skip"; say "  skipped (use --with-race)"; else
  if go test ./... -count=1 -race >>"$LOG" 2>&1; then G3="pass"; say "  PASS"; else G3="fail"; say "  FAIL"; fi
fi

say "[G4] coverage (gate-coverage)"
if [ "$DRY" = "1" ]; then G4="skip"; say "  skipped"; else
  bash tests/scripts/gate-coverage.sh --report-only >>"$LOG" 2>&1
  COV_OK=$(python3 -c "import json;print('1' if json.load(open('$REPORT_DIR/p4-coverage.json')).get('ok') else '0')" 2>/dev/null || echo 0)
  if [ "$COV_OK" = "1" ]; then G4="pass"; elif [ "$STRICT" = "1" ]; then G4="fail"; else G4="partial"; fi
  python3 -c "import json;d=json.load(open('$REPORT_DIR/p4-coverage.json'));print('  coverage: ok=%s statements=%s/%s functions=%s%% blocks=%s%% issues=%s' % (d.get('ok'),d.get('statements',{}).get('covered'),d.get('statements',{}).get('total'),d.get('functions',{}).get('pct'),d.get('blocks',{}).get('pct'),len(d.get('issues',[]))))" >>"$LOG" 2>&1 || true
  say "  $(tail -1 "$LOG" | sed 's/^/  /')"
fi

say "[G5] assets manifest sha256"
if python3 - "$ROOT" "$REPORT_DIR/p4-golden-assets.json" <<'PY' >>"$LOG" 2>&1
import json, sys, os, hashlib
root, outf = sys.argv[1], sys.argv[2]
man = os.path.join(root, 'assets/asset-manifest.json'); files = []
try: files = json.load(open(man, encoding='utf-8')).get('files', [])
except Exception as e: print('asset manifest unreadable:', e); sys.exit(1)
bad = 0; missing = 0
for a in files:
    p = os.path.join(root, a['path'])
    if not os.path.isfile(p): missing += 1; continue
    if hashlib.sha256(open(p, 'rb').read()).hexdigest() != a['sha256']: bad += 1
json.dump({'assets': len(files), 'missing': missing, 'bad': bad, 'ok': missing == 0 and bad == 0}, open(outf, 'w'), indent=2)
print(json.dumps({'assets': len(files), 'missing': missing, 'bad': bad}))
sys.exit(0 if missing == 0 and bad == 0 else 1)
PY
then G5="pass"; say "  PASS"; else G5="fail"; say "  FAIL"; fi

say "[G6] interface map (05-interfaces -> Go exports)"
if [ "$DRY" = "1" ]; then G6="skip"; say "  skipped"; else
  python3 - "$ROOT" "$REPORT_DIR/p4-interface-map.json" "$REPORT_DIR/p4-interface-map.md" <<'PY' >>"$LOG" 2>&1
import json, sys, os, re, glob, fnmatch
root, outf, mdf = sys.argv[1], sys.argv[2], sys.argv[3]
export_re = re.compile(r'export\s+(?:declare\s+)?(?:abstract\s+)?(?:interface|type|enum|const|function|class)\s+([A-Za-z0-9_$]+)')
ts = []
for f in sorted(glob.glob(os.path.join(root, 'docs/05-interfaces/*.ts'))):
    base = os.path.basename(f)
    for line in open(f, encoding='utf-8', errors='ignore'):
        m = export_re.search(line)
        if m: ts.append({'file': base, 'name': m.group(1), 'key': base + '#' + m.group(1)})
gosyms = {}
for f in glob.glob(os.path.join(root, 'internal/**/*.go'), recursive=True) + glob.glob(os.path.join(root, 'cmd/**/*.go'), recursive=True):
    rel = os.path.relpath(f, root)
    if rel.endswith('_test.go') or '/testdata/' in rel: continue
    for line in open(f, encoding='utf-8', errors='ignore'):
        m = re.match(r'^(?:type|func|const|var)\s+([A-Z][A-Za-z0-9_]*)\b', line.strip())
        if m: gosyms.setdefault(m.group(1), []).append(rel)
        for m2 in re.finditer(r'\b([A-Z][A-Za-z0-9_]*)\s+(?:=|$)', line):
            pass
declared = {d['name'] for d in ts}
mapped = []; missing = []
for d in ts:
    if d['name'] in gosyms: mapped.append(d)
    else: missing.append(d)
by_file = {}
for d in ts: by_file.setdefault(d['file'], {'total': 0, 'mapped': 0})['total'] += 1
for d in mapped: by_file[d['file']]['mapped'] += 1
json.dump({'schema':'p4-interface-map/v1','total':len(ts),'mapped':len(mapped),'missing':len(missing),
           'missing_list':[d['key'] for d in missing], 'mapped_symbols':{d['key']:gosyms[d['name']][0] for d in mapped},
           'per_file':by_file}, open(outf,'w'), indent=2)
open(mdf,'w').write('# P4 interface map (generated)\n\n- declarations: %d, mapped: %d, missing: %d\n' % (len(ts), len(mapped), len(missing)))
print(json.dumps({'declarations':len(ts),'mapped':len(mapped),'missing':len(missing),'missing_sample':[d['key'] for d in missing[:10]]}))
sys.exit(0 if (not missing or True) else 1)
PY
  IF_MISS=$(python3 -c "import json;print(json.load(open('$REPORT_DIR/p4-interface-map.json')).get('missing',999))" 2>/dev/null || echo 999)
  if [ "$IF_MISS" = "0" ]; then G6="pass"; elif [ "$STRICT" = "1" ]; then G6="fail"; else G6="partial"; fi
  say "  $G6: mapping report (missing=$IF_MISS; strict requires 0)"; fi

say "[G7] P5 handoff smoke (W5/W6 dependent; partial at W0/W1)"
if [ "$DRY" = "1" ]; then G7="skip"; say "  skipped"; else
  BIN="$REPORT_DIR/ats-co-driver"; HOUT="$REPORT_DIR/p4-handoff.json"
  python3 - "$ROOT" "$BIN" "$HOUT" <<'PY' >>"$LOG" 2>&1
import json, os, subprocess, sys, tempfile
root, binp, outf = sys.argv[1], sys.argv[2], sys.argv[3]
res = {'binary': False, 'version': '', 'help_ok': False, 'cross_windows': False, 'server_smoke': 'skip', 'sigterm': 'skip'}
try:
    r = subprocess.run(['go','build','-o',binp,'./cmd/ats-co-driver'], cwd=root, capture_output=True, text=True, timeout=120)
    res['binary'] = r.returncode == 0
except Exception as e: res['build_error'] = str(e)
if res['binary']:
    try: res['version'] = subprocess.run([binp,'--version'], capture_output=True, text=True, timeout=10).stdout.strip()[:80]
    except Exception: pass
    try: res['help_ok'] = 'ats-co-driver' in subprocess.run([binp,'--help'], capture_output=True, text=True, timeout=10).stdout
    except Exception: pass
    env = dict(os.environ, GOOS='windows', GOARCH='amd64')
    try:
        b = subprocess.run(['go','build','-o',binp+'.exe','./cmd/ats-co-driver'], cwd=root, env=env, capture_output=True, text=True, timeout=120)
        res['cross_windows'] = b.returncode == 0
    except Exception: pass
    # W9c handoff smoke: server ready + /api/meta + WS hello + SIGTERM + port release
    smoke = outf.replace('.json', '-smoke.json')
    try:
        h = subprocess.run(['bash', os.path.join(root,'tests/scripts/handoff-smoke.sh'), '--no-build', '--bin', binp, '--json', smoke], cwd=root, capture_output=True, text=True, timeout=300)
        res['handoff'] = 'pass' if h.returncode == 0 else 'fail'
        sm = json.load(open(smoke))
        checks = {c['name']: c['status'] for c in sm.get('checks', [])}
        res['server_smoke'] = checks.get('server-ready', 'missing') + '/' + checks.get('api-meta', 'missing')
        res['sigterm'] = checks.get('sigterm', 'missing')
    except Exception as e:
        res['handoff'] = 'error: %s' % e
res['ok'] = res['binary'] and res['help_ok'] and res['version'] != '' and res['cross_windows'] and res.get('handoff') == 'pass'
json.dump(res, open(outf,'w'), indent=2)
print(json.dumps(res))
sys.exit(0 if res['ok'] else 1)
PY
  if [ $? -eq 0 ]; then G7="pass"; say "  PASS: handoff-smoke (server ready+/api/meta+WS+SIGTERM+port)"; else G7="fail"; say "  FAIL: handoff (see $HOUT)"; fi
fi

say "[G8] report"
STATUS="report-only"; [ "$STRICT" = "1" ] && STATUS="strict"
python3 - "$REPORT_DIR" "$JSON" "$MD" "$G0" "$G1" "$G2" "$G3" "$G4" "$G5" "$G6" "$G7" "$STATUS" "$RACE" <<'PY' >>"$LOG" 2>&1
import json, sys, datetime, os
rep, jsonf, mdf, g0,g1,g2,g3,g4,g5,g6,g7,status,race = sys.argv[1:14]
def load(name):
    try: return json.load(open(os.path.join(rep,name),encoding='utf-8'))
    except Exception: return {}
gates = {'G0':g0,'G1':g1,'G2':g2,'G3':g3,'G4':g4,'G5':g5,'G6':g6,'G7':g7}
out = {'schema':'p4-gate/v1','generated':datetime.datetime.now(datetime.timezone.utc).isoformat(),
       'mode':status,'with_race':race=='1','gates':gates,
       'test_state':load('p4-test-state.json'),'coverage':load('p4-coverage.json'),
       'golden':load('p4-golden-assets.json'),'interface':load('p4-interface-map.json'),'handoff':load('p4-handoff.json')}
required = ['G1','G2','G4','G5','G6','G7']
if race == '1': required.append('G3')
strict_ok = all(gates.get(k) in ('pass','partial') for k in required) and gates.get('G2') == 'pass' and gates.get('G7') == 'partial'
out['strict_ok'] = strict_ok
json.dump(out, open(jsonf,'w'), indent=2)
lines = ['# P4 gate report (generated)','', '- generated: ' + out['generated'], '- mode: ' + status + (' (race)' if race=='1' else ''),
         '- gates: ' + ', '.join('%s=%s' % (k,v) for k,v in gates.items()), '- strict_ok: ' + str(strict_ok), '']
ts = out['test_state']; cov = out['coverage']; it = out['interface']; ho = out['handoff']
lines.append('- tests: state=%s top(fail=%s) sub(fail=%s) p3_markers=%s' % (ts.get('state'), ts.get('top',{}).get('fail'), ts.get('sub',{}).get('fail'), ts.get('p3_red_markers')))
lines.append('- coverage: statements %s/%s functions %s%% blocks %s%% exemptions=%s' % (cov.get('statements',{}).get('covered'), cov.get('statements',{}).get('total'), cov.get('functions',{}).get('pct'), cov.get('blocks',{}).get('pct'), cov.get('exemptions')))
lines.append('- interface: %s/%s mapped, missing %s' % (it.get('mapped'), it.get('total'), it.get('missing')))
lines.append('- handoff: binary=%s version=%s help=%s cross_windows=%s server=%s' % (ho.get('binary'), ho.get('version'), ho.get('help_ok'), ho.get('cross_windows'), ho.get('server_smoke')))
open(mdf,'w').write('\n'.join(lines)+'\n')
print(json.dumps({'gates':gates,'strict_ok':strict_ok}, indent=2))
PY
say "  wrote $JSON, $MD, $LOG"
if [ "$JSONOUT" = "1" ]; then cat "$JSON"; fi
if [ "$STRICT" = "1" ]; then python3 -c "import json,sys;d=json.load(open('$JSON'));sys.exit(0 if d.get('strict_ok') else 1)"; exit $?; fi
say "[gate-p4] report-only OK"
exit 0
