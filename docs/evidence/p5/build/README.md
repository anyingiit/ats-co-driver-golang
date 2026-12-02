# P5 build evidence (placeholder schema — no P5 run yet)

> Created by P5-prep task-167. No build/packaging regression evidence exists
> yet. P5 execution writes real artifacts here using the schemas in schemas/.

## Directory convention

```
docs/refactor/evidence/p5/build/
  <case-id>/
    inputs.json             # commit/toolchain/assets/flags/artifact sha256
    baseline-tree.json      # tree-digest of P1 payload
    go-tree.json            # tree-digest of Go payload
    compare.json            # tree-digest compare + DIFF-GO statuses
    container.json          # container-unpack/v1
    sign.json               # sign-normalize/v1
    version.json            # version-derive/v1
    diff-go-checklist.json  # copy filled from template
    logs/                   # build logs / command output
  schemas/                  # JSON Schemas for the above
```

`inputs.json` must freeze: P1/Go commits, Go toolchain, assets manifest sha,
plugin mode (ADR-015), piper/toolchain, installer/7z versions, flags and
artifact sha256 before comparison (DB-01/DB-11).

## Normalization policy

- DB-03: user-visible path/type/mode/size/sha256; mode normalized to 0644/0755.
- DB-04: macOS compare unsigned content (codesign --remove-signature) + verify.
- DB-17: zip/Inno timestamps and signatures are non-deterministic; compare
  extracted trees, never container bytes.
- Unregistered differences = FAIL; DIFF-GO-01..18 statuses must be PASS/NA with
  evidence before gate.

## Status

- 2026-12-03: schemas + template only; P5 not executed.
