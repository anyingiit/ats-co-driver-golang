# P6 gate report (generated)

- generated: 2026-12-03T13:03:21.118833+00:00
- mode: strict
- gates: G1=pass, G2=pass, G3=pass, G4=fail, G5=pass, G6=pass, G7=pass, G8=pass, G9=pass
- strict_ok: False

- perf: {"schema": "p6/perf/v1", "version_wall_ms": 242.71, "budget_ms": 2000, "ok": true}
- coverage: {"schema": "p6-coverage/v1", "ok": false, "strict": true, "packages": [{"package": "cmd/ats-co-driver", "statements": 276, "covered": 276, "pct": 100.0, "blocksPct": 98.95}, {"package": "internal/app/server", "statements": 165, "covered": 165, "pct": 100.0, "blocksPct": 100.0}, {"package": "internal/assets", "statements": 45, "covered": 45, "pct": 100.0, "blocksPct": 100.0}, {"package": "internal/build", "statements": 739, "covered": 730, "pct": 98.78, "blocksPct": 98.3}, {"package": "internal/c
- arch: {"schema": "p6/arch-audit/v1", "files": 184, "violations": [], "ok": true}
- p5_ledger: {"schema": "p6/p5-ledger-check/v1", "ledger": "/Users/user_laptop/Workspace/ats-co-driver/docs/refactor/evidence/p5/diff-ledger-final.json", "ok": true, "errors": [], "warnings": [], "stats": {"entries": 71, "known": 20, "accepted": 1, "gapClosed": 7, "blocked": 12, "finalVerify": ["pass"], "unregistered": 0}}
- docs: {"schema": "p6/docs-check/v1", "required": 5, "missing": [], "ok": true}
- handoff: {"schema": "p6/handoff/v1", "binary": "repro1", "repro_sha": "a600440b692cbaea91953f0869bcb9628d784740576f8cd1042ec43e88ccab6b", "repro_sha2": "a600440b692cbaea91953f0869bcb9628d784740576f8cd1042ec43e88ccab6b", "repro_equal": true, "version": "ATS Co-Driver dev", "help_ok": true, "p7_handoff": ["go1.27.4", "three-platform build target", "coverage artifact merge", "P5 ledger gate"], "ok": true}
