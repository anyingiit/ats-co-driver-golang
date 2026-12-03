#!/usr/bin/env python3
"""P6 G6 — validate the P5 final diff ledger/approvals (behavior handoff gate).

Reads docs/refactor/evidence/p5/diff-ledger-final.json from the main repo and
enforces: unregistered=0, all KNOWN-DIFF approved with a lead reference,
ACCEPTED-DIFF approved, FINAL-VERIFY PASS, GAP-CLOSED >= 7, and only the
approved T2 Windows-blocked cases remain blocked. Exit non-zero on violation.
"""
import argparse, json, os, sys

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", default=os.environ.get("MAIN_REPO", os.path.expanduser("~/Workspace/ats-co-driver")))
    ap.add_argument("--ledger", default="")
    ap.add_argument("--json", default="tests/reports/p6-p5-ledger-check.json")
    args = ap.parse_args()
    path = args.ledger or os.path.join(args.repo, "docs/refactor/evidence/p5/diff-ledger-final.json")
    out = {"schema": "p6/p5-ledger-check/v1", "ledger": path, "ok": False, "errors": [], "warnings": [], "stats": {}}
    try:
        d = json.load(open(path, encoding="utf-8"))
    except Exception as e:
        out["errors"].append("ledger unreadable: %s" % e)
        json.dump(out, open(args.json, "w"), indent=2)
        print(json.dumps(out)); return 1
    entries = d.get("entries", [])
    known = [e for e in entries if e.get("category") == "KNOWN-DIFF"]
    accepted = [e for e in entries if e.get("category") == "ACCEPTED-DIFF"]
    blocked = [e for e in entries if e.get("status") in ("blocked", "deferred")]
    gaps = [e for e in entries if e.get("category") == "GAP-CLOSED"]
    final = [e for e in entries if e.get("category") == "FINAL-VERIFY"]
    stats = {
        "entries": len(entries), "known": len(known), "accepted": len(accepted),
        "gapClosed": len(gaps), "blocked": len(blocked), "finalVerify": [e.get("status") for e in final],
        "unregistered": d.get("unregistered"),
    }
    out["stats"] = stats
    if d.get("unregistered") != 0: out["errors"].append("unregistered != 0")
    for e in known:
        if not e.get("leadApproval"): out["errors"].append("KNOWN-DIFF without leadApproval: %s" % e.get("id"))
        if e.get("status") not in ("approved", "pending-approval"): out["warnings"].append("KNOWN-DIFF status %s: %s" % (e.get("status"), e.get("id")))
        if e.get("status") != "approved": out["errors"].append("KNOWN-DIFF not approved: %s" % e.get("id"))
    for e in accepted:
        if not e.get("leadApproval") or e.get("status") != "approved": out["errors"].append("ACCEPTED-DIFF not approved: %s" % e.get("id"))
    if len(gaps) < 7: out["errors"].append("GAP-CLOSED < 7 (got %d)" % len(gaps))
    if not final or final[0].get("status") != "pass": out["errors"].append("FINAL-VERIFY is not PASS")
    unapproved_blocked = [e.get("id") for e in blocked if e.get("phase") != "P6"]
    if unapproved_blocked: out["errors"].append("blocked entries outside P6: %s" % unapproved_blocked[:5])
    out["ok"] = not out["errors"]
    os.makedirs(os.path.dirname(args.json) or ".", exist_ok=True)
    json.dump(out, open(args.json, "w"), indent=2)
    print(json.dumps({"ok": out["ok"], "stats": stats, "errors": out["errors"][:5], "warnings": out["warnings"][:5]}))
    return 0 if out["ok"] else 1

if __name__ == "__main__":
    sys.exit(main())
