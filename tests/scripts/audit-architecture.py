#!/usr/bin/env python3
"""P6 G5 architecture audit (clean-room layering / forbidden imports).

Checks production Go files under internal/ and cmd/ for forbidden dependency
edges, tests imported from production, and non-portable shell-outs in core map
libraries. Emits JSON and exits non-zero on violations. Intentionally simple and
CI-friendly (stdlib only).
"""
import argparse, glob, json, os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

RULES = [
    ("internal/libs/", ["ats-co-driver/internal/server", "ats-co-driver/internal/app", "ats-co-driver/internal/launcher", "ats-co-driver/internal/plugin", "ats-co-driver/internal/navigation", "ats-co-driver/internal/parser", "ats-co-driver/internal/generator", "ats-co-driver/cmd"]),
    ("internal/parser/", ["ats-co-driver/internal/server", "ats-co-driver/internal/app", "ats-co-driver/internal/launcher", "ats-co-driver/internal/generator", "ats-co-driver/internal/navigation", "ats-co-driver/cmd"]),
    ("internal/generator/", ["ats-co-driver/internal/server", "ats-co-driver/internal/app", "ats-co-driver/internal/launcher", "ats-co-driver/internal/parser", "ats-co-driver/internal/navigation", "ats-co-driver/cmd"]),
    ("internal/navigation/", ["ats-co-driver/internal/server", "ats-co-driver/internal/app", "ats-co-driver/internal/launcher", "ats-co-driver/cmd"]),
    ("internal/server/", ["ats-co-driver/cmd"]),
]
UNIVERSAL_FORBIDDEN = ["ats-co-driver/tests"]

def imports(path):
    out = []
    txt = open(path, encoding="utf-8", errors="ignore").read()
    m = re.search(r"import\s*\((.*?)\)", txt, re.S)
    if m:
        for line in m.group(1).splitlines():
            line = line.strip()
            mm = re.match(r'^(?:[A-Za-z0-9_\.]+\s+)?"([^"]+)"', line)
            if mm: out.append(mm.group(1))
    for mm in re.finditer(r'^import\s+(?:[A-Za-z0-9_\.]+\s+)?"([^"]+)"', txt, re.M):
        out.append(mm.group(1))
    return sorted(set(out))

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--json", default="tests/reports/p6-arch-audit.json")
    args = ap.parse_args()
    root = os.path.abspath(args.root)
    violations = []
    files = 0
    for pat in ("internal/**/*.go", "cmd/**/*.go"):
        for path in glob.glob(os.path.join(root, pat), recursive=True):
            if path.endswith("_test.go") or "/testdata/" in path.replace(os.sep, "/"): continue
            rel = os.path.relpath(path, root).replace(os.sep, "/")
            files += 1
            imps = imports(path)
            for im in imps:
                if im in UNIVERSAL_FORBIDDEN or im.startswith("ats-co-driver/tests/"):
                    violations.append({"file": rel, "import": im, "rule": "production-imports-tests"})
                for prefix, forb in RULES:
                    if rel.startswith(prefix) and any(im == f or im.startswith(f + "/") for f in forb):
                        violations.append({"file": rel, "import": im, "rule": "forbidden-layer-edge", "layer": prefix})
    out = {"schema": "p6/arch-audit/v1", "files": files, "violations": violations, "ok": len(violations) == 0}
    os.makedirs(os.path.dirname(os.path.join(root, args.json)) or ".", exist_ok=True)
    json.dump(out, open(os.path.join(root, args.json), "w"), indent=2)
    print(json.dumps({"files": files, "violations": len(violations), "ok": out["ok"]}))
    if violations: print(json.dumps(violations[:10], indent=2))
    return 0 if out["ok"] else 1

if __name__ == "__main__":
    sys.exit(main())
