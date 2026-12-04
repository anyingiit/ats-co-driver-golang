# tests/scripts — retired

This directory is **empty by design**. Every build, test and verification step is a subcommand of
the Go tool:

```
go run ./cmd/codriver-ci <command> [flags]
```

`go run ./cmd/codriver-ci help` lists them all (coverage-p6, gate-p6, gate-arch, shim-build,
fakehost-build, p7-host-build, build, smoke, package-linux, package-linux-deb,
package-macos-dmg, red-baseline, verify, make, …). The implementations live in `internal/ci/`
and are covered by the same 100 % statement/function gate as the rest of the repository.

## History

These were bash and Python implementations until 2026-12-04:

| Stage | Shell | Python |
|---|---|---|
| original | 105,251 B (24 files) | 23,496 B (7 files) |
| shell→Go wrappers | 50,054 B | 23,496 B |
| **now** | **0 B (0 files)** | **0 B (0 files)** |

They were ported to Go one by one with byte-identical output verified for the JSON/exit-code
contracts (audit-architecture, check-p5-ledger, coverage-p6, gen-manifest), then the wrappers were
deleted once every call site (CI workflows, Makefile, Go test helpers) invoked `cmd/codriver-ci`
directly. The closed-phase gates (gate-p3/p4/plugin, cl-wp, cl-verify, handoff-smoke) were deleted
earlier: their phases are closed and nothing referenced them.

The Makefile remains as a one-line forwarder (`go run ./cmd/codriver-ci make <target>`) purely
because people type `make`; no logic lives there.
