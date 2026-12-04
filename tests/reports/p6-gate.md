# P6 gate report (generated)

- generated: 2026-12-04T01:10:31.035774+00:00
- mode: report-only
- gates: G1=pass, G2=pass, G3=skip, G4=pass, G5=pass, G6=pass, G7=pass, G8=pass, G9=pass
- strict_ok: True

- perf: {"schema": "p6/perf/v1", "version_wall_ms": 182.65, "budget_ms": 2000, "ok": true}
- coverage: {"schema": "p6-coverage/v1", "ok": true, "strict": true, "packages": [{"package": "cmd/ats-co-driver", "statements": 312, "covered": 312, "pct": 100.0, "blocksPct": 99.07}, {"package": "internal/app/server", "statements": 165, "covered": 165, "pct": 100.0, "blocksPct": 100.0}, {"package": "internal/assets", "statements": 45, "covered": 45, "pct": 100.0, "blocksPct": 100.0}, {"package": "internal/build", "statements": 742, "covered": 742, "pct": 100.0, "blocksPct": 100.0}, {"package": "internal/c
- arch: {"schema": "p6/arch-audit/v1", "files": 218, "violations": [], "ok": true}
- p5_ledger: {"schema": "p6/p5-ledger-check/v1", "ledger": "/Users/user_laptop/Workspace/ats-co-driver/docs/refactor/evidence/p5/diff-ledger-final.json", "ok": false, "errors": [], "warnings": [], "stats": {}, "stats": {"entries": 71, "known": 20, "accepted": 1, "gapClosed": 7, "blocked": 12, "finalVerify": ["pass"], "unregistered": 0}, "errors": [], "warnings": [], "ok": true}
- docs: {"schema": "p6/docs-check/v1", "required": 5, "missing": [], "ok": true}
- handoff: {"schema": "p6/handoff/v1", "binary": "repro1", "repro_sha": "9f040b29ad5d54853dee72addae75fcbe3fddd98cd1f1d8289c9c83725171fdf", "repro_sha2": "9f040b29ad5d54853dee72addae75fcbe3fddd98cd1f1d8289c9c83725171fdf", "repro_equal": true, "version": "ATS Co-Driver dev", "help_ok": true, "p7_handoff": ["go1.27.4", "three-platform build target", "coverage artifact merge", "P5 ledger gate"], "ok": true}
