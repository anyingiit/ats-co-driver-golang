# P5 evidence (placeholder schema/directory — no P5 run yet)

> Created by P5-prep task-163. **No regression evidence has been produced yet.**
> P5 execution will write real evidence here; this directory only fixes the
> contract and directory conventions so every P5 owner emits comparable data.

## Directory convention

```
docs/refactor/evidence/p5/
  wire/
    <case-id>/wire-contract-diff.json
    <case-id>/wire-contract-diff.md
  behavior/
    <case-id>/behavior-diff.json
    <case-id>/behavior-diff.md
  schemas/
    wire-contract-diff.schema.json
    behavior-diff.schema.json
  README.md
```

Each case must record: legacy/candidate identifiers (commit/binary sha),
fixture/config sha256, command line, environment, timestamp, verdict and every
registered difference with an ADR/REQ reference. Unregistered differences are
P5 failures.

## Harness

- `src/scripts/p5/wire-contract-diff.mjs` — HTTP 21 + WS 12/3 + plugin state +
  CLI + home files, normalized via `normalization-rules.json`.
- `src/scripts/p5/behavior-diff.mjs` — states/routes/ETA/events aligned by
  sequence and time window, tolerances in `behavior-tolerances.json`.
- Schema files in this directory validate the JSON outputs above.

## Normalization policy (registered, no ad-hoc)

Timestamps, loopback ports, UUIDs/random ids, repo/temp absolute paths, user
agents and request ids are normalized/ignored; float tolerances only where an
ADR/REQ entry exists (ADR-002 ETA/clock, ADR-017 projection ULP, ADR-023
RawRoute full totals). Contract JSON is otherwise byte/semantic exact.

## Status

- 2026-12-03: placeholder schemas + directory convention only; P5 not executed.
