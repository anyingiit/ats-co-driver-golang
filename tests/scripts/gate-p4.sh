#!/usr/bin/env bash
# gate-p4.sh - P4 aggregate gate skeleton (P4-W0). G1-G8 placeholders; report-only by default.
# Usage: bash tests/scripts/gate-p4.sh [--report-only|--strict] [--dry-run] [--with-race] [--quiet]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
REPORT_DIR="$ROOT/tests/reports"
STRICT=0; DRY=0; RACE=0; QUIET=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --strict) STRICT=1; shift ;;
    --report-only) STRICT=0; shift ;;
    --dry-run) DRY=1; shift ;;
    --with-race) RACE=1; shift ;;
    --quiet) QUIET=1; shift ;;
    --report-dir) REPORT_DIR="$2"; shift 2 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done
mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/p4-gate.log"
: > "$LOG"
MD="$REPORT_DIR/p4-gate.md"
JSON="$REPORT_DIR/p4-gate.json"
ok=1
SUMMARY=""
say() { if [ "$QUIET" = "0" ]; then echo "$@" | tee -a "$LOG"; else echo "$@" >> "$LOG"; fi; }
append() { SUMMARY="$SUMMARY $1"; }
record_fail() { ok=0; say "  FAIL: $*"; }

say "[G1] build/static (cl-verify)"
if [ "$DRY" = "1" ]; then say "  skipped (--dry-run)"; append "G1:skip"; else
  if bash tests/scripts/cl-verify.sh --quiet >>"$LOG" 2>&1; then say "  PASS"; append "G1:pass"; else record_fail "cl-verify"; append "G1:fail"; fi
fi

say "[G2] full green (P3 tests expected RED during P3/W0)"
if [ "$DRY" = "1" ]; then say "  skipped (--dry-run)"; append "G2:skip"; else
  TMP="$REPORT_DIR/p4-test-run.json"
  set +e
  go test ./... -count=1 -json > "$TMP" 2>&1
  GO_EXIT=$?
  set -e
  python3 - "$TMP" "$GO_EXIT" <<'PY'
import json, sys, collections
p, go_exit = sys.argv[1], int(sys.argv[2])
top = collections.Counter(); sub = collections.Counter(); markers = 0; infra_pass = 0
for line in open(p):
    try: ev = json.loads(line)
    except Exception: continue
    t = ev.get('Test'); a = ev.get('Action')
    if t is None: continue
    if a == 'output' and 'P3-RED-' in ev.get('Output',''): markers += 1
    if a in ('pass','fail','skip'):
        is_infra = '/tests/testutil/' in (ev.get('Package') or '')
        if is_infra and a == 'pass' and '/' not in t: infra_pass += 1
        elif not is_infra: (sub if '/' in t else top)[a] += 1
red = top['pass'] == 0 and sub['pass'] == 0 and (top['fail'] + sub['fail']) > 0
print('  product top: pass=%d fail=%d skip=%d | sub: pass=%d fail=%d skip=%d | markers=%d | infra_selftest_pass=%d'
      % (top['pass'],top['fail'],top['skip'],sub['pass'],sub['fail'],sub['skip'],markers,infra_pass))
print('  state: %s' % ('expected-red (P3/W0)' if red else ('green' if top['fail']==0 and sub['fail']==0 else 'mixed')))
sys.exit(0 if red or (top['fail']==0 and sub['fail']==0) else 3)
PY
  RC=$?
  if [ "$RC" = "0" ]; then append "G2:red-or-green"; else record_fail "test state (mixed/compile)"; append "G2:fail"; fi
fi

say "[G3] race (P4 completion; --with-race)"
if [ "$DRY" = "1" ] || [ "$RACE" = "0" ]; then say "  skipped (W0 placeholder; use --with-race)"; append "G3:skip"; else
  if go test ./... -count=1 -race >>"$LOG" 2>&1; then say "  PASS"; append "G3:pass"; else record_fail "race"; append "G3:fail"; fi
fi

say "[G4] coverage (W9 gate-coverage placeholder)"
say "  SKIP: 100%/block>=95% gate implemented in later WP"
append "G4:skip"

say "[G5] golden/assets manifest (W0 partial)"
if [ -f assets/asset-manifest.json ]; then
  N=$(python3 -c "import json;print(len(json.load(open('assets/asset-manifest.json')).get('files',[])))" 2>/dev/null || echo 0)
  say "  PASS(partial): assets/asset-manifest.json present, files=$N; full sha gate is later WP"
  append "G5:partial"
else record_fail "missing assets/asset-manifest.json"; append "G5:fail"; fi

say "[G6] interface completeness (W9 placeholder)"
if [ -f tests/contract/map.json ]; then say "  PASS(partial): tests/contract/map.json present"; append "G6:partial"; else say "  SKIP: tests/contract/map.json not created yet"; append "G6:skip"; fi

say "[G7] P5 handoff smoke (W0 partial)"
if [ "$DRY" = "1" ]; then say "  skipped (--dry-run)"; append "G7:skip"; else
  V="$(go run ./cmd/ats-co-driver --version 2>/dev/null || true)"
  H="$(go run ./cmd/ats-co-driver --help 2>/dev/null | head -1 || true)"
  if [ -n "$V" ] && echo "$H" | grep -q "ats-co-driver"; then say "  PASS(partial): version=$V help=$H"; append "G7:partial"; else record_fail "binary smoke"; append "G7:fail"; fi
fi

say "[G8] report"
{
  echo "# P4 gate report (W0 skeleton)"
  echo ""
  echo "- generated: $(date -u '+%Y-%m-%dT%H:%M:%SZ')"
  echo "- mode: $(if [ "$STRICT" = "1" ]; then echo strict; else echo report-only; fi)"
  echo "- gates:$SUMMARY"
  echo "- go: $(go version)"
  echo "- note: G1-G8 skeleton; full green/coverage/handoff gates are filled by later WPs (phase-4-plan §2)."
} > "$MD"
python3 - "$MD" "$JSON" "$STRICT" <<'PY'
import json, sys, re
md, out, strict = sys.argv[1], sys.argv[2], sys.argv[3] == '1'
text = open(md).read()
gates = re.search(r'- gates:(.*)', text).group(1).split()
data = {"schema": "p4-gate/v0", "phase": "P4-W0", "gates": gates, "strict": strict, "status": "report-only"}
open(out, 'w').write(json.dumps(data, indent=1) + '\n')
PY
say "  wrote $MD, $JSON, $LOG"
if [ "$STRICT" = "1" ] && [ "$ok" = "0" ]; then say "[gate-p4] STRICT FAIL"; exit 1; fi
say "[gate-p4] report-only OK (see $MD)"
