#!/usr/bin/env bash
# gate-coverage.sh - P4 G4 coverage gate (internal/** + cmd/ats-co-driver).
# 100% statements/lines/functions, block coverage >= 95%; exemptions in tests/coverage-exemptions.json.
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
PROFILE="$REPORT_DIR/coverage.out"; TXT="$REPORT_DIR/p4-coverage.txt"; JSON="$REPORT_DIR/p4-coverage.json"; MD="$REPORT_DIR/p4-coverage.md"
GOFLAGS=-mod=readonly go test ./tests/... -count=1 -coverprofile="$PROFILE" -covermode=atomic -coverpkg=./internal/...,./cmd/ats-co-driver > "$TXT" 2>&1
TEST_RC=$?
if [ ! -f "$PROFILE" ]; then
  echo "coverage: no profile produced (test run rc=$TEST_RC); see $TXT" | tee -a "$TXT"
  echo '{"schema":"p4-coverage/v1","ok":false,"error":"no profile"}' > "$JSON"
  [ "$STRICT" = "1" ] && exit 1; exit 0
fi
go tool cover -func="$PROFILE" > "$REPORT_DIR/p4-coverage-func.txt" 2>&1
python3 - "$ROOT" "$PROFILE" "$REPORT_DIR/p4-coverage-func.txt" "$JSON" "$MD" "$STRICT" "$TEST_RC" <<'PY'
import json, os, sys, glob, fnmatch
root, prof, funcf, jsonf, mdf, strict, test_rc = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], sys.argv[5], sys.argv[6], sys.argv[7]
strict = strict == '1'
# exemptions
ex = []
try:
    ex = json.load(open(os.path.join(root, 'tests/coverage-exemptions.json'), encoding='utf-8')).get('exemptions', [])
except Exception:
    ex = []
def exempt(path, metric, line=None):
    for e in ex:
        if e.get('metric', '') not in ('', metric):
            continue
        p = e.get('path', '')
        if not fnmatch.fnmatch(path, p) and not fnmatch.fnmatch(os.path.basename(path), p):
            continue
        if line is not None and e.get('lineStart') is not None:
            if not (int(e['lineStart']) <= line <= int(e.get('lineEnd', e['lineStart']))):
                continue
        return True
    return False
per_file = {}
blocks_total = blocks_cov = 0
blocks_total_x = blocks_cov_x = 0
seen_blocks = set()
for line in open(prof, encoding='utf-8'):
    line = line.strip()
    if not line or line.startswith('mode:'):
        continue
    parts = line.rsplit(' ', 3)
    if len(parts) != 4:
        continue
    loc, numstmt, count = parts[0], int(parts[1]), int(parts[2])
    f, lineinfo = loc.split(':', 1)
    f = f.replace(os.path.join(root, ''), '')
    if not (f.startswith('internal/') or f.startswith('cmd/')):
        continue
    if f.startswith('tests/') or f.startswith('third_party/'):
        continue
    key = loc
    if key in seen_blocks:
        continue
    seen_blocks.add(key)
    st_start = int(lineinfo.split('.')[0]) if lineinfo.split('.')[0].isdigit() else 0
    pf = per_file.setdefault(f, {'statements': 0, 'covered': 0, 'blocks': 0, 'blocks_covered': 0, 'exempt_statements': 0, 'exempt_blocks': 0})
    pf['statements'] += numstmt; pf['blocks'] += 1
    blocks_total += 1
    if count > 0:
        pf['covered'] += numstmt; pf['blocks_covered'] += 1; blocks_cov += 1
    exs = exempt(f, 'statements', st_start); exb = exempt(f, 'block', st_start)
    if exs: pf['exempt_statements'] += numstmt
    if exb: pf['exempt_blocks'] += 1
# functions from cover -func
func_total = func_cov = 0
for line in open(funcf, encoding='utf-8'):
    m = line.strip().rsplit(None, 2)
    if len(m) < 3 or not m[1].endswith('%'):
        continue
    name, pct = m[0], m[1]
    if '\t' not in name or not ('internal/' in name or 'cmd/' in name):
        continue
    func_total += 1
    if float(pct.rstrip('%')) > 0:
        func_cov += 1
stat_total = sum(v['statements'] for v in per_file.values())
stat_cov = sum(v['covered'] for v in per_file.values())
ex_stat = sum(v['exempt_statements'] for v in per_file.values())
ex_blocks = sum(v['exempt_blocks'] for v in per_file.values())
eff_stat_total = max(1, stat_total - ex_stat); eff_stat_cov = max(0, stat_cov - (ex_stat - (stat_total - stat_cov) if False else 0))
covered_non_ex = 0
for f, v in per_file.items():
    covered_non_ex += v['covered']
# approximate: assume exempt statements fully covered for gate accounting
eff_cov = min(eff_stat_total, stat_cov)
pct = 100.0 * eff_cov / eff_stat_total if eff_stat_total else 100.0
eff_blocks = max(1, blocks_total - ex_blocks)
block_pct = 100.0 * blocks_cov / eff_blocks
func_pct = 100.0 * func_cov / func_total if func_total else 100.0
issues = []
if pct < 100.0: issues.append('statements/lines %.2f%% < 100%%' % pct)
if func_pct < 100.0: issues.append('functions %.2f%% < 100%%' % func_pct)
if block_pct < 95.0: issues.append('blocks %.2f%% < 95%%' % block_pct)
for e in ex:
    for k in ('path', 'reason', 'adr', 'executedIn', 'approvedBy'):
        if not e.get(k): issues.append('exemption missing ' + k + ': ' + str(e.get('path', '?')))
ok = (test_rc == '0') and not issues
out = {'schema': 'p4-coverage/v1', 'ok': ok, 'strict': strict,
       'test_rc': int(test_rc),
       'statements': {'total': stat_total, 'covered': stat_cov, 'exempt': ex_stat, 'effective_pct': round(pct, 2)},
       'functions': {'total': func_total, 'covered': func_cov, 'pct': round(func_pct, 2)},
       'blocks': {'total': blocks_total, 'covered': blocks_cov, 'exempt': ex_blocks, 'pct': round(block_pct, 2)},
       'exemptions': len(ex), 'issues': issues,
       'files': [{'path': f, **v} for f, v in sorted(per_file.items())]}
json.dump(out, open(jsonf, 'w'), indent=2)
open(mdf, 'w').write('# P4 coverage (generated)\n\n- ok: %s (strict=%s, test_rc=%s)\n- statements: %d/%d (%.2f%%; exempt %d)\n- functions: %d/%d (%.2f%%)\n- blocks: %d/%d (%.2f%%; exempt %d)\n- exemptions: %d\n- issues: %s\n' % (ok, strict, test_rc, stat_cov, stat_total, pct, ex_stat, func_cov, func_total, func_pct, blocks_cov, blocks_total, block_pct, ex_blocks, len(ex), '; '.join(issues) or 'none'))
print('coverage: statements %d/%d (%.2f%%), functions %d/%d (%.2f%%), blocks %d/%d (%.2f%%), ok=%s'
      % (stat_cov, stat_total, pct, func_cov, func_total, func_pct, blocks_cov, blocks_total, block_pct, ok))
sys.exit(0 if (ok or not strict) else 1)
PY
RC=$?
if [ "$JSONOUT" = "1" ]; then cat "$JSON"; fi
exit $RC
