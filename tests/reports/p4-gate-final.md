# P4 GATE FINAL (P4-W9d)

| Item | Value |
|---|---|
| status | strict: G0/G1/G2/G3/G5/G6/G7 PASS; G4 FAIL (88.93% statements); strict_ok=false |
| generated | 2026-12-03, task-155 |
| artifacts | tests/reports/p4-gate.{json,md,log}、p4-gate-final.{json,md}、p4-coverage.json、p4-skip-registry.json；clean-room commit 02bc061 |

## 1. 最终 strict 结果

| Gate | 状态 | 证据 |
|---|---|---|
| G0 sync | PASS | 1088 files，assets 148/148 |
| G1 静态 | PASS | cl-verify gofmt/vet/build/deps（go-winio + x/sys allowlist） |
| G2 全测 | PASS | go test -p1 ./tests/... 全绿；3 个 env-gated skip 登记 ADR-025 |
| G3 race | PASS | go test -p1 -race -short ./tests/... ./cmd/...（plugin harness race 已修） |
| G4 覆盖 | FAIL | statements 9250/10402=88.93%、functions 95.09%、blocks 86.52%；39 个 gap 包 |
| G5 资产 | PASS | asset manifest sha256 |
| G6 接口 | PASS | implementable 214/214=100%（policy+overrides 43） |
| G7 handoff | PASS | handoff-smoke 23 pass / 0 fail / 1 skip（real_map） |

## 2. G4 缺口（uncovered / statements）

- internal/server/dashboard 236/693
- internal/launcher 159/518
- internal/platform 142/450
- internal/parser/def 127/1925
- internal/build 88/443
- internal/mapdata 67/482
- internal/server/telemetry 54/306
- internal/generator/graph 44/156
- internal/cli 43/103
- internal/server/tiles 40/283
- internal/server/persistence 16/78
- internal/generator/spritesheet 15/80
- internal/server/routing 14/96
- internal/app/server 13/128
- internal/generator/roundabouts 13/78
- 其余小缺口见 tests/reports/p4-coverage-gaps.json（39 包）

## 3. 剩余与 owner

- G4 only：server/dashboard、launcher、platform、parser/def、build、mapdata、telemetry 等 → coverage agents / parser-def / G4b。
- G4b 报 cmd/assets/build/version/logging 644/644，但全量并集实测 internal/build 88、assets 12 未覆盖 → 需复核/补测。
- 其它 gate 已 PASS；不宣告 P4 完成、不 tag，直至 G4 达标。
- 修复后重跑：bash tests/scripts/gate-p4.sh --strict --with-race

## 4. 复跑命令

    bash tests/scripts/gate-coverage.sh --report-only
    bash tests/scripts/gate-p4.sh --strict --with-race
    bash tests/scripts/handoff-smoke.sh --json tests/reports/p4-handoff.json
