# P6 gate report (generated)

- generated: 2026-12-03T02:41:50.510979+00:00
- mode: report-only
- gates: G1=pass, G2=fail, G3=fail, G4=partial, G5=pass, G6=pass, G7=pass, G8=pass, G9=pass
- strict_ok: False

- perf: {"schema": "p6/perf/v1", "version_wall_ms": 455.72, "budget_ms": 2000, "ok": true}
- coverage: {"schema": "p6-coverage/v1", "ok": false, "strict": true, "inputs": ["tests/reports/p6-coverage/host"], "profiles": 12, "covdataDirs": 0, "blocksProfile": 9090, "statements": {"covered": 12307, "total": 13713, "pct": 89.747}, "functions": {"covered": 1439, "total": 1507, "pct": 95.4877}, "blocks": {"covered": 8164, "total": 9090, "pct": 89.813}, "errors": ["statements 89.75% < 100%", "functions 95.49% < 100%", "blocks 89.81% < 95%"], "uncoveredFunctions": [{"file": "internal/app/server/transport
- arch: {"schema": "p6/arch-audit/v1", "files": 182, "violations": [], "ok": true}
- p5_ledger: {"schema": "p6/p5-ledger-check/v1", "ledger": "/Users/user_laptop/Workspace/ats-co-driver/docs/refactor/evidence/p5/diff-ledger-final.json", "ok": true, "errors": [], "warnings": [], "stats": {"entries": 71, "known": 20, "accepted": 1, "gapClosed": 7, "blocked": 12, "finalVerify": ["pass"], "unregistered": 0}}
- docs: {"schema": "p6/docs-check/v1", "required": 5, "missing": [], "ok": true}
- handoff: {"schema": "p6/handoff/v1", "binary": "repro1", "repro_sha": "679c850af93a38d71fa539c746225842f510a472eea6dee13134b89329aaf311", "repro_sha2": "679c850af93a38d71fa539c746225842f510a472eea6dee13134b89329aaf311", "repro_equal": true, "version": "ATS Co-Driver dev", "help_ok": true, "p7_handoff": ["go1.27.4", "three-platform build target", "coverage artifact merge", "P5 ledger gate"], "ok": true}
