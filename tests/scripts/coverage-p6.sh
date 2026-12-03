#!/usr/bin/env bash
# coverage-p6.sh - P6 G4 cross-platform coverage collection/merge gate.
# Usage:
#   bash tests/scripts/coverage-p6.sh --collect-host [--strict|--report-only] [--json FILE]
#   bash tests/scripts/coverage-p6.sh --merge --inputs DIR1,DIR2,DIR3 [--strict] [--json FILE]
# Inputs may be Go cover profiles (*.out), dirs of profiles, or GOCOVERDIR covdata
# dirs (covcounters files) produced on macOS/Windows/Linux.
set -o pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
MODE=""; STRICT=0; JSON="tests/reports/p6-coverage.json"; OUT="tests/reports/p6-coverage"; INPUTS=""
while [ $# -gt 0 ]; do case "$1" in
  --collect-host) MODE="collect"; shift ;;
  --merge) MODE="merge"; shift ;;
  --strict) STRICT=1; shift ;;
  --report-only) STRICT=0; shift ;;
  --inputs) INPUTS="$2"; shift 2 ;;
  --json) JSON="$2"; shift 2 ;;
  --report-dir) OUT="$2"; shift 2 ;;
  --out-dir) OUT="$2"; shift 2 ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
mkdir -p "$OUT"
LOG="$OUT/coverage-p6.log"; : > "$LOG"
if [ "$MODE" = "collect" ]; then
  echo "[coverage-p6] collecting host coverage (GOOS/GOARCH=$(go env GOOS)/$(go env GOARCH))" | tee -a "$LOG"
  rm -rf "$OUT/host"; mkdir -p "$OUT/host"
  COVER="./internal/...,./cmd/..."
  RC=0
  GROUPFILE="$OUT/host/groups.txt"; : > "$GROUPFILE"
  run_group() {
    name="$1"; pkgs="$2"
    echo "[coverage-p6] group $name" | tee -a "$LOG"
    go test -p 1 $pkgs -count=1 -coverpkg="$COVER" -coverprofile="$OUT/host/$name.out" >>"$LOG" 2>&1; grc=$?
    echo "$name $grc" >> "$GROUPFILE"
    [ "$grc" = "0" ] || RC=1
  }
  run_group libs "./tests/libs/..."
  run_group navigation "./tests/navigation/..."
  run_group parser "./tests/go/parser"
  run_group generator "./tests/go/generator/..."
  run_group app "./tests/app/..."
  run_group suggest "./tests/app/suggest"
  run_group plugin "./tests/plugin/..."
  run_group web "./tests/web"
  run_group map "./tests/map"
  run_group build "./tests/build"
  run_group integration "./tests/integration/..."
  run_group internal "./internal/..."
  run_group cmd "./cmd/ats-co-driver"
  INPUTS="$OUT/host"
  [ "$RC" = "0" ] || echo "[coverage-p6] WARN one or more collection groups failed (see $LOG)" | tee -a "$LOG"
  if [ "$RC" != "0" ] && [ "$STRICT" = "1" ]; then echo "[coverage-p6] FAIL collection groups failed in strict mode" | tee -a "$LOG"; exit 1; fi
elif [ "$MODE" = "merge" ]; then
  [ -n "$INPUTS" ] || { echo "--merge requires --inputs" >&2; exit 2; }
else
  echo "usage: $0 --collect-host|--merge [--inputs DIRS] [--strict|--report-only] [--json FILE]" >&2; exit 2
fi
ARGS=(--inputs "$INPUTS" --out-dir "$OUT" --json "$JSON" --root "$ROOT" --md "$OUT/p6-coverage-gaps.md" --groups "$OUT/host/groups.txt")
[ "$STRICT" = "1" ] && ARGS+=(--strict)
python3 tests/scripts/coverage-p6.py "${ARGS[@]}" >>"$LOG" 2>&1
RC=$?
tail -20 "$LOG"
if [ "$STRICT" = "1" ]; then exit $RC; fi
# report-only still fails when no profiles found (RC=1); coverage below target is non-fatal
if [ $RC -eq 1 ] && python3 -c "import json,sys;d=json.load(open('$JSON'));print('1' if d.get('errors')==['no coverage profiles/covdata found'] else '0')" 2>/dev/null | grep -q 1; then exit 1; fi
exit 0
