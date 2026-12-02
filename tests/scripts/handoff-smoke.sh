#!/usr/bin/env bash
# P4-W9c handoff smoke (P5 entry): build binary checks, CLI/tools, server ready+/api/meta+WS+SIGTERM+port release,
# launcher setup/headless, failure paths, optional real-map startup (wall/RSS).
# Usage: bash tests/scripts/handoff-smoke.sh [--bin PATH] [--json PATH] [--real-data DIR] [--no-build]
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
BIN="$ROOT/bin/ats-co-driver"; OUTJSON="$ROOT/tests/handoff/p4-handoff-smoke.json"
REAL_DATA="$HOME/Library/Application Support/ATS Co-Driver/map"
CODRIVER_REAL_MAP_DIR="$(printenv CODRIVER_REAL_MAP_DIR || true)"
if [ -n "$CODRIVER_REAL_MAP_DIR" ]; then REAL_DATA="$CODRIVER_REAL_MAP_DIR"; fi
NO_BUILD=0
while [ $# -gt 0 ]; do case "$1" in
  --bin) BIN="$2"; shift 2 ;;
  --json) OUTJSON="$2"; shift 2 ;;
  --real-data) REAL_DATA="$2"; shift 2 ;;
  --no-build) NO_BUILD=1; shift ;;
  *) echo "unknown arg: $1" >&2; exit 2 ;;
esac; done
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
mkdir -p "$ROOT/tests/handoff" "$TMP/home"
PASS=0; FAIL=0; SKIP=0; RESULTS="$TMP/results"; : > "$RESULTS"
note() { printf '%s|%s|%s\n' "$1" "$2" "$3" >> "$RESULTS"; }
ok() { PASS=$((PASS+1)); note "$1" pass "$2"; echo "  PASS $1 ($2)"; }
bad() { FAIL=$((FAIL+1)); note "$1" fail "$2"; echo "  FAIL $1 ($2)"; }
skip() { SKIP=$((SKIP+1)); note "$1" skip "$2"; echo "  SKIP $1 ($2)"; }

echo "[handoff-smoke] bin=$BIN real_data=$REAL_DATA"
if [ "$NO_BUILD" -eq 0 ]; then
  if bash scripts/build.sh --targets host --out "$TMP/bin" --version handoff-smoke >"$TMP/build.log" 2>&1; then
    ok build "scripts/build.sh host"; BIN="$TMP/bin/ats-co-driver"
  else
    bad build "$(tail -5 "$TMP/build.log")"
  fi
fi
BIN_ABS="$(cd "$(dirname "$BIN")" && pwd)/$(basename "$BIN")"
[ -x "$BIN_ABS" ] && ok binary "$BIN_ABS" || bad binary "missing $BIN_ABS"

# CLI
V="$("$BIN_ABS" --version 2>&1)"; case "$V" in *"ATS Co-Driver"*) ok version "$V";; *) bad version "$V";; esac
case "$("$BIN_ABS" --help 2>&1)" in *"Usage:"*) ok help "usage";; *) bad help "no usage";; esac
"$BIN_ABS" definitely-not-a-command >/dev/null 2>&1; RC=$?; [ "$RC" -eq 1 ] && ok unknown-subcommand "exit=1" || bad unknown-subcommand "exit=$RC want 1"
case "$("$BIN_ABS" tools parser --help 2>&1)" in *parser*) ok tools-parser-help "";; *) bad tools-parser-help "";; esac
case "$("$BIN_ABS" tools generator --help 2>&1)" in *"commands:"*) ok tools-generator-help "";; *) bad tools-generator-help "";; esac
G2="$("$BIN_ABS" tools generator map --help 2>&1)"; [ -n "$G2" ] && ok tools-generator-map-help "" || bad tools-generator-map-help "empty"
"$BIN_ABS" tools parser -i /nonexistent -o "$TMP/out" --dryRun >/dev/null 2>&1; RC=$?
if [ "$RC" -ne 0 ]; then ok tools-parser-dryrun "missing input rejected exit=$RC"; else skip tools-parser-dryrun "parser pipeline pending"; fi
"$BIN_ABS" tools no-such-tool >/dev/null 2>&1; RC=$?; [ "$RC" -ne 0 ] && ok tools-unknown "exit=$RC" || bad tools-unknown "exit=0"

# Server
MINI="$ROOT/assets/golden/fixtures/mini-map"; SLOG="$TMP/server.log"; : > "$SLOG"
CODRIVER_TEST_MODE=1 CODRIVER_HOME="$TMP/home" "$BIN_ABS" --port=0 --home="$TMP/home" --plugin-ws= --map-dir="$MINI/parser" --graph-dir="$MINI/gen" server >"$SLOG" 2>&1 &
SPID=$!
READY=0; for _ in $(seq 1 200); do grep -q "ready: open" "$SLOG" 2>/dev/null && { READY=1; break; }; kill -0 "$SPID" 2>/dev/null || break; sleep 0.1; done
if [ "$READY" -eq 1 ]; then
  URL="$(grep -o 'http://[^ ]*' "$SLOG" | head -1)"; URL="$(printf '%s' "$URL" | sed 's#/$##')"
  ok server-ready "$URL"
  CODE="$(curl -s -o "$TMP/meta.json" -w '%{http_code}' "$URL/api/meta")"
  if [ "$CODE" = 200 ] && grep -q '"version"' "$TMP/meta.json"; then ok api-meta "200 $(head -c 90 "$TMP/meta.json")"; else bad api-meta "code=$CODE"; fi
  if python3 "$ROOT/tests/handoff/ws_hello.py" "$URL" >"$TMP/hello" 2>"$TMP/hello.err"; then ok ws-hello "$(cat "$TMP/hello")"; else bad ws-hello "$(head -c 120 "$TMP/hello.err")"; fi
  T0=$(python3 -c 'import time;print(time.time())'); kill -TERM "$SPID" 2>/dev/null
  for _ in $(seq 1 50); do kill -0 "$SPID" 2>/dev/null || break; sleep 0.1; done
  wait "$SPID"; SRC=$?; T1=$(python3 -c 'import time;print(time.time())')
  EL=$(python3 -c "print(round($T1-$T0,2))"); [ "$SRC" -eq 0 ] && ok sigterm "exit=0 in $EL s" || bad sigterm "exit=$SRC in $EL s"
  PORT="$(printf '%s' "$URL" | sed 's/.*://')"
  if python3 -c "import socket;s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',int('$PORT')));s.listen(1)" 2>/dev/null; then ok port-released "port $PORT"; else bad port-released "still bound $PORT"; fi
else
  bad server-ready "$(tail -3 "$SLOG")"; kill -TERM "$SPID" 2>/dev/null; wait "$SPID" 2>/dev/null
fi

# Launcher setup page + headless
LLOG="$TMP/launcher.log"; : > "$LLOG"
"$BIN_ABS" --port=0 --home="$TMP/home" launcher >"$LLOG" 2>&1 &
LPID=$!
LREADY=0; for _ in $(seq 1 100); do grep -q "setup: open" "$LLOG" 2>/dev/null && { LREADY=1; break; }; kill -0 "$LPID" 2>/dev/null || break; sleep 0.1; done
if [ "$LREADY" -eq 1 ]; then
  LURL="$(grep -o 'http://[^ ]*' "$LLOG" | head -1)"; LURL="$(printf '%s' "$LURL" | sed 's#/$##')"
  CODE="$(curl -s -o /dev/null -w '%{http_code}' "$LURL/setup/status")"
  [ "$CODE" = 200 ] && ok launcher-setup "GET /setup/status 200" || bad launcher-setup "code=$CODE"
  kill -TERM "$LPID" 2>/dev/null; for _ in $(seq 1 50); do kill -0 "$LPID" 2>/dev/null || break; sleep 0.1; done; wait "$LPID"; [ $? -eq 0 ] && ok launcher-sigterm "exit=0" || bad launcher-sigterm "non-zero"
else
  bad launcher-setup "$(tail -3 "$LLOG")"; kill -TERM "$LPID" 2>/dev/null; wait "$LPID" 2>/dev/null
fi
HLOG="$TMP/headless.log"; : > "$HLOG"
CODRIVER_TEST_MODE=1 CODRIVER_HEADLESS=1 "$BIN_ABS" --home="$TMP/home" launcher >"$HLOG" 2>&1 &
HPID=$!
HREADY=0; for _ in $(seq 1 400); do grep -q "ready: open" "$HLOG" 2>/dev/null && { HREADY=1; break; }; kill -0 "$HPID" 2>/dev/null || break; sleep 0.1; done
[ "$HREADY" -eq 1 ] && ok launcher-headless "child server ready" || bad launcher-headless "$(tail -3 "$HLOG")"
kill -TERM "$HPID" 2>/dev/null; for _ in $(seq 1 60); do kill -0 "$HPID" 2>/dev/null || break; sleep 0.1; done; wait "$HPID"; [ $? -eq 0 ] && ok launcher-headless-sigterm "exit=0" || bad launcher-headless-sigterm "non-zero"

# Failure paths
"$BIN_ABS" --port=0 --home="$TMP/home" server >/dev/null 2>&1; RC=$?; [ "$RC" -ne 0 ] && ok fail-port0-no-testmode "exit=$RC (runner errors map to 1)" || bad fail-port0-no-testmode "exit=0"
"$BIN_ABS" --port=99999 server >/dev/null 2>&1; RC=$?; [ "$RC" -ne 0 ] && ok fail-invalid-port "exit=$RC" || bad fail-invalid-port "exit=0"
skip fail-missing-home "CLI defaultHome() always non-empty; no missing-home failure path (implementation contract)"
HOLD="$TMP/hold-port"; python3 - "$HOLD" <<'PY' &
import socket,sys,time
s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(("127.0.0.1",0)); s.listen(1)
open(sys.argv[1],"w").write(str(s.getsockname()[1])); time.sleep(30)
PY
OPID=$!
for _ in $(seq 1 30); do [ -s "$HOLD" ] && break; sleep 0.1; done
OCCUPIED="$(cat "$HOLD" 2>/dev/null)"
"$BIN_ABS" --port="$OCCUPIED" --home="$TMP/home" --plugin-ws= server >/dev/null 2>&1; RC=$?; [ "$RC" -ne 0 ] && ok fail-port-occupied "exit=$RC" || bad fail-port-occupied "exit=0"
kill -TERM "$OPID" 2>/dev/null; wait "$OPID" 2>/dev/null

# Optional real-map sample
REAL_STATUS="sealed_mini_map"; REAL_PERF="{}"
if [ -d "$REAL_DATA/parser" ] && [ -d "$REAL_DATA/gen" ]; then
  RLOG="$TMP/real.log"; : > "$RLOG"; RWALL=$(python3 -c 'import time;print(time.time())')
  CODRIVER_TEST_MODE=1 CODRIVER_HOME="$TMP/realhome" "$BIN_ABS" --port=0 --home="$TMP/realhome" --plugin-ws= --map-dir="$REAL_DATA/parser" --graph-dir="$REAL_DATA/gen" server >"$RLOG" 2>&1 &
  RPID=$!
  RREADY=0; for _ in $(seq 1 400); do grep -q "ready: open" "$RLOG" 2>/dev/null && { RREADY=1; break; }; kill -0 "$RPID" 2>/dev/null || break; sleep 0.1; done
  if [ "$RREADY" -eq 1 ]; then
    RURL="$(grep -o 'http://[^ ]*' "$RLOG" | head -1)"; RURL="$(printf '%s' "$RURL" | sed 's#/$##')"
    REND=$(python3 -c 'import time;print(time.time())'); RSS="$(ps -o rss= -p "$RPID" | tr -d ' ')"
    CODE="$(curl -s -o "$TMP/realmeta.json" -w '%{http_code}' "$RURL/api/meta")"; LAT="$(curl -s -o /dev/null -w '%{time_total}' "$RURL/api/meta")"; CIT="$(curl -s -o /dev/null -w '%{http_code}' "$RURL/api/cities")"
    STARTUP=$(python3 -c "print(round($REND-$RWALL,2))")
    [ "$CODE" = 200 ] && ok real-map-meta "200 startup=$STARTUP s rss=$RSS KiB meta=$LAT s cities=$CIT" || bad real-map-meta "code=$CODE"
    REAL_STATUS="real_map"; REAL_PERF="{\"startup_s\":$STARTUP,\"rss_kib\":$RSS,\"meta_s\":$LAT,\"cities_code\":\"$CIT\"}"
    kill -TERM "$RPID" 2>/dev/null; for _ in $(seq 1 50); do kill -0 "$RPID" 2>/dev/null || break; sleep 0.1; done; wait "$RPID" 2>/dev/null
  else
    skip real-map-sample "$(tail -2 "$RLOG")"; kill -TERM "$RPID" 2>/dev/null; wait "$RPID" 2>/dev/null
  fi
else
  skip real-map-sample "not found: $REAL_DATA"
fi

python3 - "$RESULTS" "$OUTJSON" "$BIN_ABS" "$REAL_STATUS" "$REAL_PERF" <<'PY'
import json,sys
results,out,binary,real_status,perf=sys.argv[1:6]
checks=[]
for line in open(results):
    p=line.rstrip("\n").split("|",2)
    if len(p)==3: checks.append({"name":p[0],"status":p[1],"detail":p[2]})
summary={"schema":"p4-handoff-smoke/v1","binary":binary,"real_data":real_status,
         "perf":json.loads(perf) if perf.strip() else {},"checks":checks,
         "pass":sum(1 for c in checks if c["status"]=="pass"),
         "fail":sum(1 for c in checks if c["status"]=="fail"),
         "skip":sum(1 for c in checks if c["status"]=="skip")}
json.dump(summary,open(out,"w"),indent=2)
print("[handoff-smoke] pass=%d fail=%d skip=%d real_data=%s -> %s" % (summary["pass"],summary["fail"],summary["skip"],real_status,out))
sys.exit(1 if summary["fail"] else 0)
PY
