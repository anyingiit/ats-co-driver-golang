# P6 gate report (generated)

- generated: 2026-12-07T21:41:07.963705+00:00
- mode: report-only
- gates: G1=pass, G2=pass, G3=skip, G4=pass, G5=pass, G6=pass, G7=pass, G8=pass, G9=pass
- strict_ok: True

- perf: {"schema": "p6/perf/v1", "version_wall_ms": 251.93, "budget_ms": 2000, "ok": true}
- coverage: {"schema": "p6-coverage/v1", "ok": true, "strict": true, "uncovered": ["cmd/ats-co-driver/commands.go:154.13,154.13", "cmd/ats-co-driver/launcher_server.go:169.12,169.12", "internal/capture/manager.go:407.10,407.10", "internal/capture/manager.go:412.10,412.10", "internal/launcher/default.go:183.13,183.13", "internal/launcher/default.go:189.13,189.13", "internal/launcher/mapbuild.go:131.33,131.33", "internal/launcher/supervisor_spawn.go:69.13,69.13", "internal/platform/steamlinux.go:89.31,89.31",
- arch: {"schema": "p6/arch-audit/v1", "files": 252, "violations": [], "ok": true}
- p5_ledger: {"schema": "p6/p5-ledger-check/v1", "ledger": "/Users/user_laptop/Workspace/ats-co-driver/docs/refactor/evidence/p5/diff-ledger-final.json", "ok": false, "errors": [], "warnings": [], "stats": {}, "stats": {"entries": 71, "known": 20, "accepted": 1, "gapClosed": 7, "blocked": 12, "finalVerify": ["pass"], "unregistered": 0}, "errors": [], "warnings": [], "ok": true}
- docs: {"schema": "p6/docs-check/v1", "required": 5, "missing": [], "ok": true}
- handoff: {"schema": "p6/handoff/v1", "binary": "repro1", "repro_sha": "680a0a81fab63156614925e6e4e70ee23ac1e04d5c9ab7a624a34c4f5ad6764c", "repro_sha2": "680a0a81fab63156614925e6e4e70ee23ac1e04d5c9ab7a624a34c4f5ad6764c", "repro_equal": true, "version": "ATS Co-Driver dev", "help_ok": true, "p7_handoff": ["go1.27.4", "three-platform build target", "coverage artifact merge", "P5 ledger gate"], "ok": true}
