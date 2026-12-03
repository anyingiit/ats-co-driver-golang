#!/usr/bin/env bash
# gate-coverage.sh - P4 G4 coverage gate (ADR-022 D-P4-05).
# Union profiles: core tests (./tests/...) + cmd package tests, -coverpkg union.
# 100% statements/lines/functions, blocks >=95%; exemptions tests/coverage-exemptions.json.
# Usage: bash tests/scripts/gate-coverage.sh [--strict|--report-only] [--json]
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"; STRICT=0; JSONOUT=0
while [ $# -gt 0 ]; do case "$1" in
  --strict) STRICT=1; shift ;;
  --report-only) STRICT=0; shift ;;
  --json) JSONOUT=1; shift ;;
  --report-dir) REPORT_DIR="$2"; shift 2 ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
mkdir -p "$REPORT_DIR"
MERGED="$REPORT_DIR/coverage.out"; TXT="$REPORT_DIR/p4-coverage.txt"; JSON="$REPORT_DIR/p4-coverage.json"; MD="$REPORT_DIR/p4-coverage.md"; GAPS="$REPORT_DIR/p4-coverage-gaps.json"; GAPSMD="$REPORT_DIR/p4-coverage-gaps.md"
PARTS="${P4_COV_PARTS_DIR:-/tmp/p4cov-parts-$}" ; rm -rf "$PARTS"; mkdir -p "$PARTS"; echo "[coverage] parts=$PARTS"
COVER="./internal/...,./cmd/..."
TEST_RC=0
run_group() {
  name="$1"; pkgs="$2"
  GOFLAGS=-mod=readonly go test -p 1 $pkgs -count=1 -coverpkg="$COVER" -coverprofile="$PARTS/$name.out" > "$PARTS/$name.log" 2>&1
  rc=$?
  echo "  group $name rc=$rc"
  if [ "$rc" != "0" ]; then TEST_RC=1; fi
}
echo "[coverage] per-group union: tests/libs, navigation, parser, generator, app, plugin, web, map, build, integration, cmd"
run_group libs "./tests/libs/..."
run_group navigation "./tests/navigation/..."
run_group parser "./tests/go/parser"
run_group generator "./tests/go/generator/..."
run_group app "./tests/app/..."
run_group plugin "./tests/plugin/..."
run_group web "./tests/web"
run_group map "./tests/map"
run_group build "./tests/build"
run_group integration "./tests/integration/..."
run_group internal "./internal/..."
run_group cmd "./cmd/ats-co-driver"
python3 - "$PARTS" "$MERGED" <<'PY'
import os, sys
parts, out = sys.argv[1], sys.argv[2]
blocks = {}
for fn in sorted(os.listdir(parts)):
    if not fn.endswith('.out'):
        continue
    path = os.path.join(parts, fn)
    for line in open(path, encoding='utf-8', errors='ignore'):
        line = line.strip()
        if not line or line.startswith('mode:'):
            continue
        parts2 = line.rsplit(' ', 2)
        if len(parts2) != 3:
            continue
        loc, nstmt, count = parts2[0], int(parts2[1]), int(parts2[2])
        cur = blocks.get(loc)
        if cur is None or count > cur[1]:
            blocks[loc] = (nstmt, count)
with open(out, 'w', encoding='utf-8') as f:
    f.write('mode: atomic' + chr(10))
    for loc, (nstmt, count) in sorted(blocks.items()):
        f.write('%s %d %d' % (loc, nstmt, count) + chr(10))
print('merged blocks:', len(blocks))
PY
go list ./internal/... ./cmd/... > "$REPORT_DIR/p4-coverage-packages.txt" 2>/dev/null
CORE_RC=$TEST_RC; CMD_RC=0
go tool cover -func="$MERGED" > "$REPORT_DIR/p4-coverage-func.txt" 2>&1
python3 - "$ROOT" "$MERGED" "$REPORT_DIR/p4-coverage-func.txt" "$REPORT_DIR/p4-coverage-packages.txt" "$JSON" "$MD" "$GAPS" "$GAPSMD" "$STRICT" "$CORE_RC" "$CMD_RC" <<'PY'
import json, os, sys, fnmatch, re
root, prof, funcf, pkgsf, jsonf, mdf, gapsf, gapsmd, strict, core_rc, cmd_rc = sys.argv[1:12]
strict = strict == '1'; core_rc = int(core_rc); cmd_rc = int(cmd_rc)
ex = []
try:
    ex = json.load(open(os.path.join(root, 'tests/coverage-exemptions.json'), encoding='utf-8')).get('exemptions', [])
except Exception:
    ex = []
def ex_match(path, metric, line=None, funcname=''):
    for e in ex:
        if e.get('metric', '') not in ('', metric): continue
        p = e.get('path', '')
        if not fnmatch.fnmatch(path, p) and not fnmatch.fnmatch(os.path.basename(path), p): continue
        if e.get('func') and funcname != e.get('func'): continue
        if line is not None and e.get('lineStart') is not None:
            if not (int(e['lineStart']) <= line <= int(e.get('lineEnd', e['lineStart']))): continue
        return True
    return False
per_file = {}; blocks = []; total_blocks = 0
for line in open(prof, encoding='utf-8'):
    line = line.strip()
    if not line or line.startswith('mode:'): continue
    parts2 = line.rsplit(' ', 2)
    loc, nstmt, count = parts2[0], int(parts2[1]), int(parts2[2])
    f, info = loc.split(':', 1)
    if f.startswith('ats-co-driver/'): f = f[len('ats-co-driver/'):]
    if not (f.startswith('internal/') or f.startswith('cmd/')): continue
    start = int(re.split('[.,]', info)[0]) if re.split('[.,]', info)[0].isdigit() else 0
    pf = per_file.setdefault(f, {'statements': 0, 'covered': 0, 'blocks': 0, 'blocks_covered': 0, 'exempt_statements': 0, 'exempt_blocks': 0})
    pf['statements'] += nstmt; pf['blocks'] += 1; total_blocks += 1
    if count > 0: pf['covered'] += nstmt; pf['blocks_covered'] += 1
    if ex_match(f, 'statements', start): pf['exempt_statements'] += nstmt
    if ex_match(f, 'blocks', start): pf['exempt_blocks'] += 1
# funcs
pkg_funcs = {}
func_total = func_cov = 0
func_uncovered = []
for line in open(funcf, encoding='utf-8'):
    line = line.rstrip('\n')
    m = re.match(r'^(.*):(\d+):\s+(\S+)\s+([0-9.]+)%$', line)
    if not m: continue
    f = m.group(1)
    if f.startswith('ats-co-driver/'): f = f[len('ats-co-driver/'):]
    if not (f.startswith('internal/') or f.startswith('cmd/')): continue
    name, pct = m.group(3), float(m.group(4))
    pkg = os.path.dirname(f)
    st = pkg_funcs.setdefault(pkg, {'total': 0, 'covered': 0, 'uncovered': []})
    st['total'] += 1; func_total += 1
    if pct > 0 and not ex_match(f, 'functions', int(m.group(2)), name):
        st['covered'] += 1; func_cov += 1
    else:
        st['uncovered'].append(f + ':' + name)
        if not ex_match(f, 'functions', int(m.group(2)), name):
            func_uncovered.append(f + ':' + name)
# packages from go list (module prefix strip)
declared = []
if os.path.exists(pkgsf):
    for line in open(pkgsf, encoding='utf-8'):
        p = line.strip()
        if not p: continue
        if p.startswith('ats-co-driver/'): p = p[len('ats-co-driver/'):]
        if p.startswith('internal/') or p.startswith('cmd/'):
            declared.append(p)
allpkgs = sorted(set(declared) | set(os.path.dirname(f) for f in per_file))
PKG = {}
for p in allpkgs:
    PKG[p] = {'statements': 0, 'covered': 0, 'blocks': 0, 'blocks_covered': 0, 'exempt_statements': 0, 'exempt_blocks': 0, 'functions': 0, 'functions_covered': 0, 'files': 0, 'profile': False}
for f, v in per_file.items():
    p = os.path.dirname(f); d = PKG.setdefault(p, {'statements':0,'covered':0,'blocks':0,'blocks_covered':0,'exempt_statements':0,'exempt_blocks':0,'functions':0,'functions_covered':0,'files':0,'profile':False})
    d['profile'] = True; d['files'] += 1
    for k in ('statements','covered','blocks','blocks_covered','exempt_statements','exempt_blocks'): d[k] += v[k]
for p, st in pkg_funcs.items():
    d = PKG.setdefault(p, {'statements':0,'covered':0,'blocks':0,'blocks_covered':0,'exempt_statements':0,'exempt_blocks':0,'functions':0,'functions_covered':0,'files':0,'profile':False})
    d['functions'] += st['total']; d['functions_covered'] += st['covered']
stat_total = sum(v['statements'] for v in per_file.values()); stat_cov = sum(v['covered'] for v in per_file.values())
ex_stat = sum(v['exempt_statements'] for v in per_file.values()); ex_blocks = sum(v['exempt_blocks'] for v in per_file.values())
cov_stat = sum(min(v['covered'] + v['exempt_statements'], v['statements']) for v in per_file.values())
pct = 100.0 * cov_stat / stat_total if stat_total else 0.0
cov_blocks = sum(min(v['blocks_covered'] + v['exempt_blocks'], v['blocks']) for v in per_file.values())
block_pct = 100.0 * cov_blocks / total_blocks if total_blocks else 0.0
func_pct = 100.0 * func_cov / func_total if func_total else 0.0
gaps = []
for p, d in PKG.items():
    unc = d['statements'] - min(d['covered'] + d['exempt_statements'], d['statements'])
    uncb = d['blocks'] - min(d['blocks_covered'] + d['exempt_blocks'], d['blocks'])
    uncf = d['functions'] - d['functions_covered']
    if unc > 0 or uncf > 0:
        gaps.append({'package': p, 'statements': d['statements'], 'covered': d['covered'], 'uncovered': unc,
                     'blocks': d['blocks'], 'blocks_covered': d['blocks_covered'], 'blocks_uncovered': uncb,
                     'functions': d['functions'], 'functions_covered': d['functions_covered'], 'functions_uncovered': uncf,
                     'profile': d['profile']})
gaps.sort(key=lambda g: (-g['uncovered'], -g['blocks_uncovered'], g['package']))
issues = []
if core_rc != 0: issues.append('core tests rc=%d (see p4-coverage.txt)' % core_rc)
if cmd_rc != 0: issues.append('cmd tests rc=%d' % cmd_rc)
if pct < 100.0: issues.append('statements/lines %.2f%% < 100%%' % pct)
if func_pct < 100.0: issues.append('functions %.2f%% < 100%% (uncovered %d)' % (func_pct, len(func_uncovered)))
if block_pct < 95.0: issues.append('blocks %.2f%% < 95%%' % block_pct)
if gaps: issues.append('packages with gaps: %d' % len(gaps))
for e in ex:
    for k in ('path','reason','adr','executedIn','approvedBy'):
        if not e.get(k): issues.append('exemption missing ' + k + ': ' + str(e.get('path','?')))
ok = not issues
out = {'schema':'p4-coverage/v2','ok':ok,'strict':strict,'core_rc':core_rc,'cmd_rc':cmd_rc,
       'statements':{'total':stat_total,'covered':stat_cov,'exempt':ex_stat,'effective_pct':round(pct,2)},
       'functions':{'total':func_total,'covered':func_cov,'pct':round(func_pct,2),'uncovered':func_uncovered},
       'blocks':{'total':total_blocks,'covered':sum(v['blocks_covered'] for v in per_file.values()),'exempt':ex_blocks,'effective_pct':round(block_pct,2)},
       'exemptions':len(ex),'issues':issues,'packages':PKG,
       'files':[{'path':f, **v} for f,v in sorted(per_file.items())]}
json.dump(out, open(jsonf,'w'), indent=2)
json.dump({'schema':'p4-coverage-gaps/v1','gaps':gaps,'block_only_gaps':[g for g in gaps if False],'packages':len(PKG)}, open(gapsf,'w'), indent=2)
lines = ['# P4 coverage (generated)','', '- ok: %s (strict=%s)' % (ok, strict),
         '- statements: %d/%d (%.2f%%, exempt %d)' % (stat_cov, stat_total, pct, ex_stat),
         '- functions: %d/%d (%.2f%%, uncovered %d)' % (func_cov, func_total, func_pct, len(func_uncovered)),
         '- blocks: %d/%d (%.2f%%, exempt %d)' % (sum(v['blocks_covered'] for v in per_file.values()), total_blocks, block_pct, ex_blocks),
         '- gaps: %d packages' % len(gaps), '', '## Package gaps', '', '| package | statements | blocks | functions |', '|---|---:|---:|---:|']
for g in gaps[:80]:
    if g['statements']:
        sp = '%.1f%% (%d/%d)' % (100.0*g['covered']/g['statements'], g['covered'], g['statements'])
    else:
        sp = 'no profile'
    lines.append('| %s | %s | %d/%d | %d/%d |' % (g['package'], sp, g['blocks_covered'], g['blocks'], g['functions_covered'], g['functions']))
lines += ['', '## Issues', ''] + (['- ' + x for x in issues] or ['- none'])
open(mdf,'w').write('\n'.join(lines)+'\n')
print('coverage: statements %d/%d (%.2f%%), functions %d/%d (%.2f%%), blocks %d/%d (%.2f%%), gaps %d, ok=%s'
      % (stat_cov, stat_total, pct, func_cov, func_total, func_pct, sum(v['blocks_covered'] for v in per_file.values()), total_blocks, block_pct, len(gaps), ok))
sys.exit(0 if (ok or not strict) else 1)
PY
RC=$?
if [ "$JSONOUT" = "1" ]; then cat "$JSON"; fi
exit $RC
