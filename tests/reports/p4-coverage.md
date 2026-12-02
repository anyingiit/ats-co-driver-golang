# P4 coverage (generated)

- ok: False (strict=False)
- statements: 9250/10402 (88.93%, exempt 0)
- functions: 1142/1201 (95.09%, uncovered 59)
- blocks: 6013/6950 (86.52%, exempt 0)
- gaps: 39 packages

## Package gaps

| package | statements | blocks | functions |
|---|---:|---:|---:|
| internal/server/dashboard | 65.9% (457/693) | 275/431 | 56/73 |
| internal/launcher | 69.3% (359/518) | 226/357 | 33/43 |
| internal/platform | 68.4% (308/450) | 225/351 | 53/67 |
| internal/parser/def | 93.4% (1798/1925) | 1229/1341 | 175/176 |
| internal/build | 80.1% (355/443) | 274/351 | 69/70 |
| internal/mapdata | 86.1% (415/482) | 280/333 | 43/43 |
| internal/server/telemetry | 82.4% (252/306) | 122/169 | 33/34 |
| internal/generator/graph | 71.8% (112/156) | 83/121 | 10/11 |
| internal/cli | 58.3% (60/103) | 42/72 | 6/7 |
| internal/server/tiles | 85.9% (243/283) | 129/159 | 33/33 |
| internal/server/persistence | 79.5% (62/78) | 35/49 | 11/12 |
| internal/generator/spritesheet | 81.2% (65/80) | 35/48 | 4/4 |
| internal/server/routing | 85.4% (82/96) | 48/60 | 9/10 |
| internal/app/server | 89.8% (115/128) | 72/85 | 14/18 |
| internal/generator/roundabouts | 83.3% (65/78) | 51/61 | 5/6 |
| internal/generator/commands | 91.8% (135/147) | 100/112 | 24/24 |
| internal/generator/geojson | 94.6% (211/223) | 137/149 | 17/17 |
| internal/assets | 73.3% (33/45) | 24/35 | 6/6 |
| internal/libs/base | 95.0% (189/199) | 134/143 | 56/60 |
| internal/generator/serialize | 89.5% (51/57) | 35/41 | 8/8 |
| internal/protocol | 90.6% (58/64) | 41/47 | 12/12 |
| internal/generator/cli | 79.3% (23/29) | 15/19 | 3/3 |
| internal/server/controls | 91.7% (55/60) | 23/28 | 12/12 |
| internal/server/suggest | 93.4% (71/76) | 45/48 | 11/12 |
| internal/server/voice | 82.8% (24/29) | 12/15 | 5/6 |
| internal/generator/loader | 96.8% (61/63) | 40/42 | 9/9 |
| cmd/ats-co-driver | 100.0% (156/156) | 108/110 | 18/18 |
| cmd/plugin-sidecar | no profile | 0/0 | 0/0 |
| internal/generator | no profile | 0/0 | 0/0 |
| internal/logging | no profile | 0/0 | 0/0 |
| internal/parser | no profile | 0/0 | 0/0 |
| internal/plugin | no profile | 0/0 | 0/0 |
| internal/plugin/httpapi | no profile | 0/0 | 0/0 |
| internal/plugin/ipc | no profile | 0/0 | 0/0 |
| internal/plugin/loglines | no profile | 0/0 | 0/0 |
| internal/plugin/metrics | no profile | 0/0 | 0/0 |
| internal/plugin/panicbound | no profile | 0/0 | 0/0 |
| internal/plugin/state | no profile | 0/0 | 0/0 |
| internal/version | no profile | 0/0 | 0/0 |

## Issues

- core tests rc=1 (see p4-coverage.txt)
- statements/lines 88.93% < 100%
- functions 95.09% < 100% (uncovered 59)
- blocks 86.52% < 95%
- packages with gaps: 39
