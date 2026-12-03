# Test/verify scripts

Active scripts (used by CI and the phase gate):

| Script | Purpose | Used by |
|---|---|---|
| `coverage-p6.sh` | Collect + merge host coverage across 13 groups; `--strict` enforces 100 % statements | `host-baseline.yml`, `gate-p6.sh` |
| `gate-p6.sh` | Phase-6 gate G1–G10 (build/test/race/coverage/arch/ledger/docs/reproducibility) | manual / release checklist |
| `gate-arch.sh` | Architecture import-boundary audit | `gate-p6.sh` (G5) |
| `gate-coverage.sh` | Legacy P4 coverage gate; superseded by `coverage-p6.sh` | historical |
| `archive/` | Completed phase gates (P3/P4) and one-off verification helpers, kept for the audit trail | none |

Archived in `archive/`: `gate-p3.sh`, `gate-p3-web.sh`, `gate-p4.sh`, `gate-plugin.sh`,
`handoff-smoke.sh`, `cl-wp.sh`, `cl-verify.sh`. They were written for phases that are now closed;
`gate-p4.sh` in particular reports FAIL today because it asserts P4-era state (docs drift, P4 test
mapping). They are not wired into CI and not run by anything.
