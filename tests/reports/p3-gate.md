# P3 aggregate gate summary (generated)

- mode: report
- clean-room sync: drift
- trace: structural=True, req 978/1266 (TBD-only 0, NA 16, missing 0), iface 197/1876, TBD 1950 {"P3": 1805, "P5": 102, "P6": 35, "decision": 8}, tests 1324 mapped 1300 unmapped 24
- red baseline: expected 1300, fail 1297, pass 0, skip 0, red_ok=False
- golden/assets: True (132 assets)
- hard_ok: False, close_ok: False

## close issues
- cleanroom sync: drift
- TBD decision: 8
- P3-test-missing REQ: 150 (see req-test-matrix.json P3MissingList)

## waiting items
- WP6c/d (TEL/UIAPI/SUG, app-server task-115) in progress: server+suggest skeleton/maps present; confirm task-115 complete before P3 close
- unmapped top-level tests: 24 (owner WPs: tests/go/generator, tests/go/parser, tests/testutil/apptest, tests/web)
- interface annotations missing: 1679/1876 (P3 plan gate #5)
- P3-test-missing REQs: 150; full list in tests/reports/req-test-matrix.json (P3MissingList) + p3-test-missing.md
