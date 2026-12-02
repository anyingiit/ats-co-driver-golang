#!/usr/bin/env bash
# P3-WP2 libs base/io/map red-baseline gate (clean-room, golden v1 sealed).
#
# Expected state during P3: go build/vet/gofmt PASS, every skeleton test FAILs
# with a P3-RED-* marker (no PASS, no SKIP). Golden status tests first verify the
# sealed assets/golden v1, then keep the uniform red marker until P4.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 2
REPORT_DIR="$ROOT/tests/reports"
mkdir -p "$REPORT_DIR"
LOG="$REPORT_DIR/red-baseline-libs.log"
JSON="$REPORT_DIR/red-baseline-libs.json"
TXT="$REPORT_DIR/red-baseline-libs.txt"
RUN="$REPORT_DIR/red-baseline-libs.run.json"
: > "$LOG"
ok=1

echo "[G0] go build ./..." | tee -a "$LOG"
go build ./... >>"$LOG" 2>&1 || { echo "build FAIL" | tee -a "$LOG"; ok=0; }

echo "[G1] go vet ./tests/libs/... ./tests/testutil/..." | tee -a "$LOG"
go vet ./tests/libs/... ./tests/testutil/... >>"$LOG" 2>&1 || { echo "vet FAIL" | tee -a "$LOG"; ok=0; }

echo "[G2] gofmt check (tests/libs + tests/testutil)" | tee -a "$LOG"
unformatted="$(gofmt -l tests/libs tests/testutil)"
if [ -n "$unformatted" ]; then
  echo "gofmt FAIL: $unformatted" | tee -a "$LOG"
  ok=0
else
  echo "gofmt PASS" | tee -a "$LOG"
fi

echo "[G3] golden v1 sealed check: assets/golden/MANIFEST.json" | tee -a "$LOG"
if [ -f "$ROOT/assets/golden/MANIFEST.json" ]; then
  echo "sealed golden v1 present" | tee -a "$LOG"
else
  echo "sealed golden v1 MISSING (task-97)" | tee -a "$LOG"
  ok=0
fi

echo "[G4] red run: go test ./tests/libs/... (expect all fail)" | tee -a "$LOG"
go test ./tests/libs/... -count=1 -json > "$RUN" 2>>"$LOG"
test_rc=$?
echo "go test exit=$test_rc (expected non-zero)" | tee -a "$LOG"

python3 - "$ROOT" "$RUN" "$JSON" "$TXT" "$test_rc" <<'PY'
import glob
import json
import os
import sys

root, run_path, json_path, txt_path, test_rc = sys.argv[1:6]
test_rc = int(test_rc)

expected = 0
for path in glob.glob(os.path.join(root, "tests", "libs", "**", "*_test.go"), recursive=True):
    with open(path, encoding="utf-8") as fh:
        expected += sum(1 for line in fh if line.startswith("func TestGoTestLibs"))

events = {}
outputs = {}
for line in open(run_path, encoding="utf-8"):
    line = line.strip()
    if not line:
        continue
    try:
        ev = json.loads(line)
    except json.JSONDecodeError:
        continue
    name = ev.get("Test", "")
    if not name:
        continue
    action = ev.get("Action")
    if action in ("pass", "fail", "skip"):
        events[name] = action
    elif action == "output":
        outputs.setdefault(name, []).append(ev.get("Output", ""))

fails = [n for n, a in events.items() if a == "fail"]
passes = [n for n, a in events.items() if a == "pass"]
skips = [n for n, a in events.items() if a == "skip"]

def classify(name):
    joined = "".join(outputs.get(name, []))
    if "P3-RED-GOLDEN-MISSING" in joined or "P3-RED-GOLDEN-INVALID" in joined:
        return "P3-RED-GOLDEN"
    if "P3-RED-UNIMPLEMENTED" in joined:
        return "P3-RED-UNIMPLEMENTED"
    return "OTHER"

classes = {}
for name in fails:
    cat = classify(name)
    classes[cat] = classes.get(cat, 0) + 1

golden_root = os.path.join(root, "assets", "golden")
golden_files = sum(
    1
    for p in glob.glob(os.path.join(golden_root, "**", "*"), recursive=True)
    if os.path.isfile(p)
)
has_manifest = os.path.isfile(os.path.join(golden_root, "MANIFEST.json"))

red_ok = (
    expected > 0
    and len(events) == expected
    and len(fails) == expected
    and not passes
    and not skips
    and classes.get("OTHER", 0) == 0
    and test_rc != 0
    and has_manifest
)

report = {
    "gate": "p3-wp2-libs-red",
    "expected_tests": expected,
    "ran": len(events),
    "fail": len(fails),
    "pass": len(passes),
    "skip": len(skips),
    "failure_classes": classes,
    "golden_v1_sealed_manifest": has_manifest,
    "golden_v1_files": golden_files,
    "go_test_exit": test_rc,
    "red_ok": red_ok,
}
with open(json_path, "w", encoding="utf-8") as fh:
    json.dump(report, fh, indent=2, sort_keys=True)
    fh.write("\n")

lines = [
    "# P3-WP2 libs (base/io/map) red baseline (generated, sealed golden v1)",
    "",
    "- command: go test ./tests/libs/... -count=1 -json",
    "- expected tests: %d" % expected,
    "- ran: %d, fail: %d, pass: %d, skip: %d" % (len(events), len(fails), len(passes), len(skips)),
    "- failure classes: %s" % json.dumps(classes, sort_keys=True),
    "- sealed golden v1: manifest=%s, files=%d (assets/golden)" % (has_manifest, golden_files),
    "- go test exit: %d (expected non-zero)" % test_rc,
    "- red_ok: %s" % red_ok,
    "- artifacts: red-baseline-libs.json, red-baseline-libs.log, red-baseline-libs.run.json",
    "",
    "## sample failures",
]
for name in sorted(fails)[:12]:
    last = ""
    for out in outputs.get(name, []):
        if "P3-RED-" in out:
            last = out.strip()
    lines.append("- %s :: %s" % (name, last[:160]))
with open(txt_path, "w", encoding="utf-8") as fh:
    fh.write("\n".join(lines) + "\n")

print(json.dumps(report, indent=2, sort_keys=True))
sys.exit(0 if red_ok else 1)
PY
rc=$?
if [ $rc -ne 0 ]; then
  echo "G4 red-baseline check FAIL (see $JSON)" | tee -a "$LOG"
  ok=0
else
  echo "G4 red-baseline check PASS (all skeleton tests red)" | tee -a "$LOG"
fi

echo "[gate] $([ $ok -eq 1 ] && echo PASS || echo FAIL)" | tee -a "$LOG"
[ $ok -eq 1 ] && exit 0 || exit 1
