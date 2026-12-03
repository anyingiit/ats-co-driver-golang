#!/usr/bin/env bash
# cl-wp.sh - run one P4 work package's P3 tests (or verify expected RED in W0).
# Usage: bash tests/scripts/cl-wp.sh <W0|W1|W2|W3|W4|W5a|W5b|W5|W6|W7|W8|W9|all> [--expect-red] [extra go test args]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
if [ "$#" -eq 0 ]; then echo "usage: $0 <WP> [--expect-red]" >&2; exit 2; fi
WP="$1"
shift
EXPECT_RED=0
EXTRA=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --expect-red) EXPECT_RED=1; shift ;;
    --) shift; EXTRA="$*"; break ;;
    *) EXTRA="$EXTRA $1"; shift ;;
  esac
done
case "$WP" in
  W1*) PKGS="./tests/libs/..." ;;
  W2*) PKGS="./tests/navigation/..." ;;
  W3*) PKGS="./tests/go/parser/..." ;;
  W4*) PKGS="./tests/go/generator/..." ;;
  W5a*) PKGS="./tests/app/platform/..." ;;
  W5b*) PKGS="./tests/app/launcher/..." ;;
  W5*) PKGS="./tests/app/platform/... ./tests/app/launcher/..." ;;
  W6*) PKGS="./tests/app/server/... ./tests/app/suggest/..." ;;
  W7*) PKGS="./tests/plugin/..." ;;
  W8*) PKGS="./tests/web/..." ;;
  W9*) PKGS="./tests/build/..." ;;
  all) PKGS="./tests/..." ;;
  *) echo "unknown WP: $WP" >&2; exit 2 ;;
esac
echo "[cl-wp] WP=$WP packages=$PKGS expect_red=$EXPECT_RED"
if [ "$EXPECT_RED" = "0" ]; then
  go test -count=1 $EXTRA $PKGS
  exit $?
fi
TMP="$(mktemp)"
set +e
go test -count=1 -json $EXTRA $PKGS > "$TMP" 2>&1
GO_EXIT=$?
set -e
python3 - "$TMP" "$GO_EXIT" <<'PY'
import json, sys, collections
path, go_exit = sys.argv[1], int(sys.argv[2])
top = collections.Counter(); sub = collections.Counter(); markers = 0
for line in open(path):
    try: ev = json.loads(line)
    except Exception: continue
    t = ev.get('Test'); a = ev.get('Action')
    if t is None: continue
    if a == 'output' and 'P3-RED-' in ev.get('Output',''):
        markers += 1
    if a in ('pass','fail','skip'):
        (sub if '/' in t else top)[a] += 1
print('[cl-wp] top: pass=%d fail=%d skip=%d | sub: pass=%d fail=%d skip=%d | markers=%d | go_exit=%d'
      % (top['pass'], top['fail'], top['skip'], sub['pass'], sub['fail'], sub['skip'], markers, go_exit))
ok = top['pass'] == 0 and sub['pass'] == 0 and (top['fail'] + sub['fail']) > 0 and go_exit != 0
print('[cl-wp] expected-red: %s' % ('PASS' if ok else 'FAIL'))
sys.exit(0 if ok else 1)
PY
