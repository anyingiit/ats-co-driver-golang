# P4 GATE FINAL (P4-W9d)

generated: 2026-12-02T23:24:47.585651+00:00
strict_ok: **false** (G3/G4 未收口)

| Gate | Status | Evidence |
|---|---|---|
| G0 sync | PASS | setup-cleanroom --check (1088 files, assets 148/148) |
| G1 static | PASS | cl-verify: gofmt/vet/build/deps (go-winio + x/sys allowlist) |
| G2 tests | PASS | go test -p1 ./tests/... green; 3 env-gated skips in ADR-025 registry |
| G3 race | SKIP/PENDING | report-only skipped; last known 4 plugin harness DATA RACE (W7) |
| G4 coverage | PARTIAL | per-agent 100% claims; aggregate blocked by concurrent writers; last clean union 86.38% stmts / 94.51% funcs / 83.64% blocks; cmd 45.07% before G4b |
| G5 assets | PASS | asset manifest sha256 |
| G6 interface | PASS | implementable 214/214 = 100% (policy + 42 overrides) |
| G7 handoff | PASS | handoff-smoke 23 pass / 0 fail / 1 skip (real_map) |

## Remaining

- G3: plugin harness DATA RACE (tests/plugin/integration 040a-043a) -> plugin W7 owner.
- G4: coverage aggregate collision (coverage.out/p4-coverage.json written by parallel agents); need serialized aggregation; cmd G4b reports 644/644 statements.
- strict: after G3/G4 close run bash tests/scripts/gate-p4.sh --strict --with-race.

## Reproduce

    bash tests/scripts/gate-p4.sh --report-only
    bash tests/scripts/gate-coverage.sh --strict
