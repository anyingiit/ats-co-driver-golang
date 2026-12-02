#!/usr/bin/env bash
# P3-WP8 build/CI red gate + trace/golden checks (clean-room repo).
# Usage: bash tests/scripts/gate-p3.sh [--allow-red] [--strict-sync] [--skip-sync] [--scope auto|all] [--all]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"
ALLOW_RED=0
SKIP_SYNC=0
STRICT_SYNC=0
SCOPE="auto"
while [ $# -gt 0 ]; do
  case "$1" in
    --allow-red) ALLOW_RED=1; shift ;;
    --skip-sync) SKIP_SYNC=1; shift ;;
    --strict-sync) STRICT_SYNC=1; shift ;;
    --scope) SCOPE="$2"; shift 2 ;;
    --all) SCOPE="all"; shift ;;
    --report-dir) REPORT_DIR="$2"; shift 2 ;;
    --quiet) shift ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done
mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/p3-gate.log"
: > "$LOG"
ok=1
sync_state="skip"
say() { echo "$@" | tee -a "$LOG"; }

MAIN_REPO="$HOME/Workspace/ats-co-driver"
if [ -n "$MAIN_REPO_OVERRIDE" ]; then MAIN_REPO="$MAIN_REPO_OVERRIDE"; fi
if [ -n "$GITHUB_WORKSPACE" ] && [ -f "$GITHUB_WORKSPACE/src/scripts/setup-cleanroom.mjs" ]; then MAIN_REPO="$GITHUB_WORKSPACE"; fi

say "[G0] clean-room sync/check (setup-cleanroom --check)"
if [ "$SKIP_SYNC" = "1" ]; then
  sync_state="skip"; say "  skipped by --skip-sync"
elif [ -f "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" ]; then
  if node "$MAIN_REPO/src/scripts/setup-cleanroom.mjs" --check --dir "$ROOT" --quiet >>"$LOG" 2>&1; then
    sync_state="pass"; say "  PASS"
  else
    if [ "$STRICT_SYNC" = "1" ]; then sync_state="fail"; ok=0; say "  FAIL (see log, --strict-sync)"; else sync_state="drift"; say "  WARN: clean-room docs/assets drift (non-fatal; use --strict-sync to fail)"; fi
  fi
else
  sync_state="unavailable"; say "  WARN: setup-cleanroom.mjs not found under MAIN_REPO=$MAIN_REPO"
fi

say "[G1] go build/vet"
if go build ./... >>"$LOG" 2>&1; then say "  build PASS"; else ok=0; say "  build FAIL"; fi
if go vet ./tests/... >>"$LOG" 2>&1; then say "  vet PASS"; else ok=0; say "  vet FAIL"; fi

say "[G2] red baseline (mapped WP tests must fail; scope=$SCOPE)"
if [ "$SCOPE" = "all" ]; then
  TEST_ARGS="./tests/..."
else
  TEST_ARGS=$(python3 - "$ROOT" <<'PY2'
import glob, os, sys
root = sys.argv[1]
dirs = set()
for mf in glob.glob(os.path.join(root, 'tests/*/testdata/test-id-map.json')):
    dirs.add(os.path.basename(os.path.dirname(os.path.dirname(mf))))
print(' '.join('./tests/' + d + '/...' for d in sorted(dirs)))
PY2
)
fi
say "  packages: $TEST_ARGS"
go test $TEST_ARGS -json > "$REPORT_DIR/red-run.json" 2>>"$LOG"
python3 - "$ROOT" "$REPORT_DIR/red-run.json" "$REPORT_DIR/red-baseline.json" "$REPORT_DIR/red-baseline.md" <<'PY'
import json, sys, glob, os
root, runf, outf, mdf = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
maps = sorted(glob.glob(os.path.join(root, 'tests/*/testdata/test-id-map.json')))
expected = {}; groups = {}
for mf in maps:
    j = json.load(open(mf)); pkg = j.get('pkg', os.path.dirname(mf))
    for t in j.get('tests', []):
        expected[t['go_test']] = t['id']; groups[pkg] = groups.get(pkg, 0) + 1
results = {}
for line in open(runf):
    line = line.strip()
    if not line: continue
    try: ev = json.loads(line)
    except Exception: continue
    a = ev.get('Action'); name = ev.get('Test', '')
    if a in ('pass', 'fail', 'skip') and name:
        results[name] = a
fails = [n for n in expected if results.get(n) == 'fail']
passes = [n for n in expected if results.get(n) == 'pass']
skips = [n for n in expected if results.get(n) == 'skip']
missing = [n for n in expected if n not in results]
unexpected = [n for n in results if n not in expected]
red_ok = (len(expected) > 0 and len(fails) == len(expected) and not passes and not skips and not missing)
rep = {'gate': 'p3-gate', 'expected_tests': len(expected), 'ran': len(results), 'fail': len(fails),
       'pass': len(passes), 'skip': len(skips), 'missing_or_unexpected': missing + unexpected,
       'unmapped_tests': len(unexpected), 'groups': groups, 'red_ok': red_ok}
json.dump(rep, open(outf, 'w'), indent=2)
open(mdf, 'w').write('# P3 red baseline (generated)\n\n- expected: %d\n- fail: %d, pass: %d, skip: %d\n- red_ok: %s\n' % (len(expected), len(fails), len(passes), len(skips), red_ok))
print(json.dumps(rep, indent=2))
sys.exit(0 if red_ok else 1)
PY
G2=$?
if [ $G2 -ne 0 ]; then ok=0; say "  FAIL (see red-baseline.json)"; else say "  PASS (all expected tests red)"; fi

say "[G3] trace matrix (// REQ markers valid; build tests need REQ-id context)"
python3 - "$ROOT" "$REPORT_DIR/trace-matrix.json" "$REPORT_DIR/trace-matrix.md" <<'PY'
import json, sys, os, re, glob
root, outf, mdf = sys.argv[1], sys.argv[2], sys.argv[3]
reqs = set()
for f in glob.glob(os.path.join(root, 'docs/04-requirements/REQ-*.md')):
    reqs.update(re.findall(r'REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\d{3}', open(f, encoding='utf-8', errors='ignore').read()))
unknown = set(); covered = {}; files = 0; funcs = 0; missing_ctx = []; informational_ctx = []
for f in glob.glob(os.path.join(root, 'tests/**/*_test.go'), recursive=True):
    files += 1
    relp = os.path.relpath(f, root)
    lines = open(f, encoding='utf-8', errors='ignore').read().split('\n')
    for i, ln in enumerate(lines):
        for m in re.finditer(r'//\s*REQ:\s*(.+)', ln):
            for rid in re.findall(r'REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\d{3}', m.group(1)):
                if rid not in reqs: unknown.add(rid)
                covered.setdefault(rid, []).append(relp)
        mm = re.match(r'func (Test\w+)\(', ln)
        if mm:
            funcs += 1
            ctx = '\n'.join(lines[:30]) + '\n' + '\n'.join(lines[max(0, i - 8):i])
            if not re.search(r'REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\d{3}', ctx):
                (missing_ctx if relp.startswith('tests/build/') else informational_ctx).append(mm.group(1))
domains = {}
for rid in covered:
    parts = rid.split('-'); dom = 'OTHER'
    if len(parts) > 3: dom = parts[2] if re.match(r'^[A-Z]+$', parts[2]) else parts[1]
    domains[dom] = domains.get(dom, 0) + 1
ok = (len(unknown) == 0 and len(missing_ctx) == 0 and len(covered) > 0)
rep = {'gate': 'p3-trace', 'test_files': files, 'test_funcs': funcs, 'req_covered': len(covered),
       'domains': domains, 'unknown_req_ids': sorted(unknown), 'tests_without_req_ctx': missing_ctx,
       'tests_without_req_ctx_informational': len(informational_ctx), 'ok': ok}
json.dump(rep, open(outf, 'w'), indent=2)
open(mdf, 'w').write('# P3 trace matrix (generated)\n\n- test files: %d, funcs: %d\n- REQ covered: %d (%s)\n- unknown IDs: %d\n- build tests without REQ ctx: %d; other informational: %d\n- ok: %s\n' % (files, funcs, len(covered), json.dumps(domains, ensure_ascii=False), len(unknown), len(missing_ctx), len(informational_ctx), ok))
print(json.dumps(rep, indent=2))
sys.exit(0 if ok else 1)
PY
G3=$?
if [ $G3 -ne 0 ]; then ok=0; say "  FAIL (see trace-matrix.json)"; else say "  PASS"; fi

say "[G4] golden/assets integrity"
python3 - "$ROOT" "$REPORT_DIR/golden-integrity.json" <<'PY'
import json, sys, os, hashlib
root, outf = sys.argv[1], sys.argv[2]
problems = []
man = os.path.join(root, 'assets/asset-manifest.json'); assets = []
try:
    j = json.load(open(man, encoding='utf-8'))
    assets = j.get('files', []) if isinstance(j, dict) else j
except Exception as e:
    problems.append('asset manifest unreadable: %s' % e)
missing = []; bad = []
for a in assets:
    p = os.path.join(root, a.get('path', ''))
    if not os.path.isfile(p): missing.append(a.get('path')); continue
    if hashlib.sha256(open(p, 'rb').read()).hexdigest() != a.get('sha256'): bad.append(a.get('path'))
for rel in ['docs/04-requirements/REQ-BUILD.md', 'docs/04-requirements/TRACEABILITY-BUILD.md',
            'docs/05-interfaces/build.ts', 'docs/06-go-design/build-system.md',
            'docs/evidence/p1-test-map.json', 'tests/build/testdata/test-id-map.json']:
    if not os.path.isfile(os.path.join(root, rel)): problems.append('missing required file: ' + rel)
try: json.load(open(os.path.join(root, 'docs/evidence/p1-test-map.json')))
except Exception as e: problems.append('p1-test-map unreadable: %s' % e)
ok = (not problems and not missing and not bad and len(assets) > 0)
json.dump({'gate': 'p3-golden', 'assets': len(assets), 'missing': missing, 'sha_mismatch': bad,
           'problems': problems, 'ok': ok}, open(outf, 'w'), indent=2)
print(json.dumps({'assets': len(assets), 'missing': len(missing), 'sha_mismatch': len(bad), 'problems': problems, 'ok': ok}, indent=2))
sys.exit(0 if ok else 1)
PY
G4=$?
if [ $G4 -ne 0 ]; then ok=0; say "  FAIL (see golden-integrity.json)"; else say "  PASS (assets sha256 + required docs)"; fi

say "[G5] summary"
python3 - "$ROOT" "$REPORT_DIR" "$sync_state" "$ok" "$ALLOW_RED" "$SCOPE" <<'PY'
import json, sys, os, datetime
root, repdir, sync_state, ok, allow_red, scope = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], sys.argv[5], sys.argv[6]
def load(name):
    try: return json.load(open(os.path.join(repdir, name)))
    except Exception: return {'ok': False, 'missing': True}
red = load('red-baseline.json'); trace = load('trace-matrix.json'); golden = load('golden-integrity.json')
out = {'gate': 'p3-all', 'generated': datetime.datetime.now(datetime.timezone.utc).isoformat(),
       'cleanroom_sync': sync_state, 'scope': scope, 'red_baseline': red, 'trace': trace, 'golden': golden,
       'allow_red': bool(int(allow_red)), 'ok': bool(int(ok))}
json.dump(out, open(os.path.join(repdir, 'p3-gate.json'), 'w'), indent=2)
md = ['# P3 gate summary (generated)', '', '- cleanroom sync: ' + sync_state,
      '- scope: ' + scope,
      '- red baseline: ' + str(red.get('red_ok')) + ' (expected ' + str(red.get('expected_tests')) + ', fail ' + str(red.get('fail')) + ')',
      '- trace matrix: ' + str(trace.get('ok')) + ' (REQ covered ' + str(trace.get('req_covered')) + ')',
      '- golden/assets: ' + str(golden.get('ok')),
      '- overall: ' + ('PASS' if out['ok'] else 'FAIL'), '']
open(os.path.join(repdir, 'p3-gate.md'), 'w').write('\n'.join(md))
print(json.dumps({'p3_gate_ok': out['ok'], 'sync': sync_state, 'red_ok': red.get('red_ok'),
                  'trace_ok': trace.get('ok'), 'golden_ok': golden.get('ok')}, indent=2))
sys.exit(0)
PY
if [ $ok -eq 1 ]; then say "P3 gate: PASS (red baseline expected)"; exit 0; fi
say "P3 gate: FAIL"; exit 1
