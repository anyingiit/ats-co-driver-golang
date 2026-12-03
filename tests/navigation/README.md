# tests/navigation - P3-WP3 navigation Go test skeleton

Rebuilt after the P3 clean-room refresh incident (task-112); original task-103 commit was lost by the refresh.
Generated from docs: REQ-NAV 55 + REQ-MAP consumption face, docs/05-interfaces, docs/P1-TEST-MAP.md titles, sealed assets/golden v1 and docs/evidence/bug2-bearing-samples.json.
No P1 tests or product source were read or copied.

- Naming: TestGoTestNAV_<REQ-ID><case>; headers REQ / IFACE / TBD / GOLDEN.
- Every test fails via tests/navigation/internal/navtest.RequireImpl (P3-RED-UNIMPLEMENTED) until P4 lands.
- Red baseline: tests/reports/red-baseline-navigation.txt (go test ./tests/navigation/... -v).
- Inventory: tests/navigation/testdata/nav-test-id-map.json.
- ADR-006 bearing: docs/evidence/bug2-bearing-samples.json + assets/golden/fixtures/telemetry/plugin-straight-samples.json.
- ADR-007 serial route queue tests live in adr007/.
- ADR-017 unit chain: assets/golden/G-02/projection-vectors.json (mapconsume/).
