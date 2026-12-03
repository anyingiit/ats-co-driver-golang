#!/usr/bin/env python3
"""P6 cross-platform coverage merge/check.

Accepts Go cover profiles (*.out) and/or GOCOVERDIR covdata directories from
macOS/Windows/Linux runners, merges them by max hit count (per block), optionally
converts covdata with go tool covdata, and enforces internal+cmd coverage:
statements/lines/functions 100%, blocks >= 95%, with registered exemptions.
"""
import argparse, fnmatch, glob, json, os, re, shutil, subprocess, sys, tempfile

def run(cmd, **kw):
    return subprocess.run(cmd, text=True, capture_output=True, **kw)

def find_profiles(roots):
    files, covdirs = [], []
    for r in roots:
        r = os.path.abspath(r)
        if os.path.isfile(r):
            files.append(r)
        elif os.path.isdir(r):
            fs = [f for f in glob.glob(os.path.join(r, "**", "*.out"), recursive=True)]
            if fs:
                files.extend(fs)
            if glob.glob(os.path.join(r, "**", "covcounters*"), recursive=True) or glob.glob(os.path.join(r, "covcounters*")):
                covdirs.append(r)
            elif not fs:
                # also accept a directory of platform subdirectories
                for d in glob.glob(os.path.join(r, "*")):
                    if os.path.isdir(d):
                        files.extend(glob.glob(os.path.join(d, "**", "*.out"), recursive=True))
                        if glob.glob(os.path.join(d, "**", "covcounters*"), recursive=True):
                            covdirs.append(d)
    return files, covdirs

def merge_profiles(files, out):
    blocks = {}
    for f in files:
        try:
            for line in open(f, encoding="utf-8", errors="ignore"):
                line = line.strip()
                if not line or line.startswith("mode:"): continue
                parts = line.rsplit(" ", 2)
                if len(parts) != 3: continue
                loc, n, c = parts[0], int(parts[1]), int(parts[2])
                old = blocks.get(loc)
                if old is None or c > old[1]: blocks[loc] = (n, c)
        except Exception:
            continue
    with open(out, "w", encoding="utf-8") as fh:
        fh.write("mode: atomic" + chr(10))
        for loc in sorted(blocks):
            n, c = blocks[loc]
            fh.write("%s %d %d" % (loc, n, c) + chr(10))
    return len(blocks)

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--inputs", default="", help="comma-separated dirs/files of cover profiles or GOCOVERDIR covdata")
    ap.add_argument("--out-dir", default="tests/reports/p6-coverage")
    ap.add_argument("--json", default="tests/reports/p6-coverage.json")
    ap.add_argument("--strict", action="store_true")
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
    ap.add_argument("--md", default="")
    ap.add_argument("--groups", default="")
    args = ap.parse_args()
    root = os.path.abspath(args.root)
    outdir = os.path.join(root, args.out_dir) if not os.path.isabs(args.out_dir) else args.out_dir
    os.makedirs(outdir, exist_ok=True)
    roots = [x for x in args.inputs.split(",") if x.strip()] or [outdir]
    files, covdirs = find_profiles(roots)
    merged = os.path.join(outdir, "merged.out")
    covtext = None
    if covdirs:
        merged_dir = os.path.join(outdir, "covdata-merged")
        shutil.rmtree(merged_dir, ignore_errors=True)
        r = run(["go", "tool", "covdata", "merge", "-i=" + ",".join(covdirs), "-o=" + merged_dir], cwd=root)
        if r.returncode != 0:
            print(r.stderr); return 2
        covtext = os.path.join(outdir, "covdata.out")
        r = run(["go", "tool", "covdata", "textfmt", "-i=" + merged_dir, "-o=" + covtext], cwd=root)
        if r.returncode != 0:
            print(r.stderr); return 2
        files.append(covtext)
    nblocks = merge_profiles(files, merged) if files else 0
    if nblocks == 0:
        out = {"schema": "p6-coverage/v1", "ok": False, "errors": ["no coverage profiles/covdata found"], "inputs": roots}
        json.dump(out, open(os.path.join(root, args.json), "w"), indent=2)
        print(json.dumps(out)); return 1
    try:
        ex = json.load(open(os.path.join(root, "tests/coverage-exemptions.json"), encoding="utf-8")).get("exemptions", [])
    except Exception:
        ex = []
    def exempt(path, metric, line=None, func=""):
        for e in ex:
            if e.get("metric", "") not in ("", metric): continue
            p = e.get("path", "")
            if not (fnmatch.fnmatch(path, p) or fnmatch.fnmatch(os.path.basename(path), p)): continue
            if e.get("func") and e.get("func") != func: continue
            if line is not None and e.get("lineStart") is not None:
                if not (int(e["lineStart"]) <= line <= int(e.get("lineEnd", e["lineStart"]))): continue
            return True
        return False
    per = {}
    stmt_total = stmt_cov = block_total = block_cov = 0
    for line in open(merged, encoding="utf-8"):
        line = line.strip()
        if not line or line.startswith("mode:"): continue
        parts = line.rsplit(" ", 2)
        if len(parts) != 3: continue
        loc, n, c = parts[0], int(parts[1]), int(parts[2])
        f, info = loc.split(":", 1)
        if f.startswith("ats-co-driver/"): f = f[len("ats-co-driver/"):]
        if not (f.startswith("internal/") or f.startswith("cmd/")): continue
        start_s = re.split("[.,]", info)[0]
        start = int(start_s) if start_s.isdigit() else 0
        st = per.setdefault(f, {"statements": 0, "covered": 0, "blocks": 0, "blocksCovered": 0, "exemptStatements": 0, "exemptBlocks": 0})
        st["statements"] += n; st["blocks"] += 1
        stmt_total += n; block_total += 1
        if c > 0: st["covered"] += n; st["blocksCovered"] += 1; stmt_cov += n; block_cov += 1
        if exempt(f, "statements", start): st["exemptStatements"] += n
        if exempt(f, "blocks", start): st["exemptBlocks"] += 1
    funf = os.path.join(outdir, "cover-func.txt")
    r = run(["go", "tool", "cover", "-func=" + merged], cwd=root)
    open(funf, "w").write(r.stdout + r.stderr)
    ftotal = fcov = 0; funcs = []
    for line in (r.stdout + r.stderr).splitlines():
        m = re.match(r"^(.*):(\d+):\s+(\S+)\s+([0-9.]+)%$", line.strip())
        if not m: continue
        f, name, pct = m.group(1), m.group(3), float(m.group(4))
        if f.startswith("ats-co-driver/"): f = f[len("ats-co-driver/"):]
        if not (f.startswith("internal/") or f.startswith("cmd/")): continue
        ftotal += 1
        if pct > 0 and not exempt(f, "functions", int(m.group(2)), name): fcov += 1
        if pct <= 0: funcs.append({"file": f, "func": name, "pct": pct})
    eff_stmt_total = max(1, stmt_total)
    eff_block_total = max(1, block_total - sum(v["exemptBlocks"] for v in per.values()))
    eff_block_cov = max(0, block_cov - sum(v["blocksCovered"] for v in per.values() if False))
    # block coverage uses effective denominator after exemptions; covered blocks are all non-exempt covered
    eff_block_cov = block_cov - sum(min(v["exemptBlocks"], v["blocksCovered"]) for v in per.values())
    stmt_pct = 100.0 * stmt_cov / eff_stmt_total
    func_pct = 100.0 * fcov / max(1, ftotal)
    block_pct = 100.0 * eff_block_cov / max(1, eff_block_total)
    errors = []
    if stmt_pct < 100.0 - 1e-9: errors.append("statements %.2f%% < 100%%" % stmt_pct)
    if func_pct < 100.0 - 1e-9: errors.append("functions %.2f%% < 100%%" % func_pct)
    if block_pct < 95.0 - 1e-9: errors.append("blocks %.2f%% < 95%%" % block_pct)
    groups = []
    if args.groups and os.path.isfile(os.path.join(root, args.groups) if not os.path.isabs(args.groups) else args.groups):
        gp = os.path.join(root, args.groups) if not os.path.isabs(args.groups) else args.groups
        for line in open(gp):
            parts = line.split()
            if len(parts) == 2: groups.append({"group": parts[0], "rc": int(parts[1])})
    test_pkgs = []
    rp = run(["go", "list", "./tests/..."], cwd=root)
    if rp.returncode == 0: test_pkgs = [x for x in rp.stdout.splitlines() if x.strip()]
    packages = {}
    for f, st in per.items():
        pkg = os.path.dirname(f)
        q = packages.setdefault(pkg, {"statements": 0, "covered": 0, "blocks": 0, "blocksCovered": 0})
        for k in ("statements", "covered", "blocks", "blocksCovered"): q[k] += st[k]
    package_rows = []
    for pkg, q in sorted(packages.items()):
        pct = 100.0 * q["covered"] / max(1, q["statements"])
        bpct = 100.0 * q["blocksCovered"] / max(1, q["blocks"])
        package_rows.append({"package": pkg, "statements": q["statements"], "covered": q["covered"], "pct": round(pct, 2), "blocksPct": round(bpct, 2)})
    gaps = [r for r in package_rows if r["pct"] < 100.0 or r["blocksPct"] < 95.0]
    out = {"schema": "p6-coverage/v1", "ok": not errors, "strict": args.strict, "packages": package_rows, "packageGaps": gaps, "collectionGroups": groups, "testPackages": len(test_pkgs),
           "inputs": roots, "profiles": len(files), "covdataDirs": len(covdirs), "blocksProfile": nblocks,
           "statements": {"covered": stmt_cov, "total": stmt_total, "pct": round(stmt_pct, 4)},
           "functions": {"covered": fcov, "total": ftotal, "pct": round(func_pct, 4)},
           "blocks": {"covered": eff_block_cov, "total": eff_block_total, "pct": round(block_pct, 4)},
           "errors": errors, "uncoveredFunctions": funcs[:20], "merged": os.path.relpath(merged, root)}
    os.makedirs(os.path.dirname(os.path.join(root, args.json)) or ".", exist_ok=True)
    json.dump(out, open(os.path.join(root, args.json), "w"), indent=2)
    if args.md:
        md = os.path.join(root, args.md) if not os.path.isabs(args.md) else args.md
        os.makedirs(os.path.dirname(md) or ".", exist_ok=True)
        lines = ["# P6 coverage gaps (generated)", "", "- ok: %s" % out["ok"], "- statements: %s/%s (%s%%)" % (stmt_cov, stmt_total, round(stmt_pct, 2)), "- functions: %s/%s (%s%%)" % (fcov, ftotal, round(func_pct, 2)), "- blocks: %s/%s (%s%%)" % (eff_block_cov, eff_block_total, round(block_pct, 2)), "", "| package | statements | covered | stmt % | blocks % |", "|---|---|---|---|---|"]
        for r in package_rows:
            lines.append("| %s | %d | %d | %.2f | %.2f |" % (r["package"], r["statements"], r["covered"], r["pct"], r["blocksPct"]))
        open(md, "w").write("\n".join(lines) + "\n")
    print(json.dumps({k: out[k] for k in ("ok", "statements", "functions", "blocks", "errors")}, indent=2))
    return 0 if out["ok"] or not args.strict else 1

if __name__ == "__main__":
    sys.exit(main())
