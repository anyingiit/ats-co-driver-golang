# Test/verify scripts

Every script here is a **thin wrapper** that execs `cmd/codriver-ci` (Go). All logic lives in
`internal/ci/` so it is unit-tested to 100 % and portable — the wrappers only resolve the module
root and forward `$@`.

| Wrapper | Go subcommand | Purpose |
|---|---|---|
| `tests/scripts/coverage-p6.sh` | `coverage-p6` | collect + merge coverage, `--strict` enforces 100 % statements/functions |
| `tests/scripts/gate-p6.sh` | `gate-p6` | phase-6 gate G1–G10 |
| `tests/scripts/gate-arch.sh` | `gate-arch` | architecture import-boundary audit (G5) |
| `tests/scripts/gate-coverage.sh` | `gate-coverage` | legacy P4 coverage gate |
| `plugin-shim/build.sh` | `shim-build` | build the B2 shim (`.dylib`/`.so`) |
| `plugin-shim/build-windows.sh` | `shim-build-windows` | cross-build the Windows shim DLL |
| `plugin-shim/coverage.sh` | `shim-coverage` | shim C/C++ coverage (lines ≥95 %, branches ≥85 %) |
| `tests/plugin/fakehost/build.sh` | `fakehost-build` | build the fake SDK hosts (incl. `host_cov`) |
| `tests/plugin/p7/host/build.sh` | `p7-host-build` | build the P7 real-plugin host |
| `tests/plugin/p7/ci.sh` | `p7-ci` | P7 plugin host CI lane |
| `scripts/build.sh` | `build` | host/cross product build + manifest |
| `scripts/ci-linux.sh` | `ci-linux` | Linux CI job body |
| `scripts/smoke.sh` | `smoke` | product smoke check |
| `scripts/package-linux.sh` | `package-linux` | Linux tar.gz |
| `scripts/package-linux-deb.sh` | `package-linux-deb` | Linux .deb |
| `scripts/package-macos-dmg.sh` | `package-macos-dmg` | macOS DMG |
| `tests/libs/run-red-baseline.sh` | `red-baseline` | P3 libs red-baseline gate |

Run any of them directly through Go instead: `go run ./cmd/codriver-ci <subcommand> [flags]`.

## History

These were real bash/python implementations until 2026-12-04. They were ported to Go and replaced
by wrappers (shell: 105 KB → 7.6 KB; python: 23 KB → 0). The closed-phase gates (`gate-p3.sh`,
`gate-p4.sh`, `gate-plugin.sh`, `cl-wp.sh`, `cl-verify.sh`, `handoff-smoke.sh`, `gate-p3-web.sh`)
were deleted: their phases are closed, nothing referenced them, and `gate-p4.sh` reported FAIL
against current state by design.
