#!/usr/bin/env python3
"""Report coverage of the rear-camera capture module from a P6 host profile.

The P6 gate collects per-group profiles into tests/reports/p6-coverage/host/.
This script reports how many functions of the new camera code are covered
without depending on the aggregate gate (which can be red for unrelated,
concurrently developed packages).

Usage:
  # from a profile
  python3 tests/capture/coverage_camera.py --profile tests/reports/p6-coverage/host/internal.out
  # or from a pre-generated func listing
  go tool cover -func=<profile> > /tmp/p6-funcs.txt
  python3 tests/capture/coverage_camera.py /tmp/p6-funcs.txt
"""
import argparse
import re
import subprocess
import sys

PREFIXES = (
    "internal/capture/",
    "internal/server/camera/",
    "internal/sys/capture",
)

FUNC_RE = re.compile(r"^(.*):(\d+):\s+(\S+)\s+([0-9.]+)%$")


def load_funcs(path):
    rows = []
    for line in open(path, encoding="utf-8", errors="ignore"):
        m = FUNC_RE.match(line.rstrip("\n"))
        if not m:
            continue
        f, name, pct = m.group(1), m.group(3), float(m.group(4))
        if f.startswith("ats-co-driver/"):
            f = f[len("ats-co-driver/"):]
        rows.append((f, name, pct))
    return rows


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("funcfile", nargs="?", help="output of go tool cover -func=<profile>")
    ap.add_argument("--profile", help="Go cover profile to analyse directly")
    args = ap.parse_args()

    if args.profile:
        out = subprocess.run(["go", "tool", "cover", "-func=" + args.profile],
                             capture_output=True, text=True)
        if out.returncode != 0:
            sys.exit("go tool cover failed: %s" % (out.stderr.strip() or out.stdout.strip()))
        tmp = "/tmp/camera-funcs.txt"
        open(tmp, "w").write(out.stdout)
        rows = load_funcs(tmp)
        source = args.profile
    elif args.funcfile:
        rows = load_funcs(args.funcfile)
        source = args.funcfile
    else:
        ap.error("provide a func listing or --profile")

    new = [r for r in rows if r[0].startswith(PREFIXES)]
    total = len(new)
    covered = sum(1 for _, _, pct in new if pct > 0)
    print("source: %s" % source)
    print("camera module functions: %d/%d covered (%.1f%%)" % (
        covered, total, 100.0 * covered / max(1, total)))
    missing = [(f, n) for f, n, pct in new if pct <= 0]
    for f, n in missing:
        print("  UNCOVERED %s %s" % (f, n))
    if not missing and total:
        print("OK: every function of the camera module is covered")
    return 0 if total and not missing else 1


if __name__ == "__main__":
    sys.exit(main())
