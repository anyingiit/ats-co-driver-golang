# P3-WP8 build/CI test skeleton (clean-room)

Status: RED baseline by design (P3). Every test calls tests/requireImpl and fails
with P3-RED-UNIMPLEMENTED; P4 removes the call as behaviour is implemented.

- Scope: REQ-BUILD P3-testable subset (artifact layout/manifest, VERSION+ldflags, Go notices baseline,
  codriver-build CLI/pipeline/manifest/reproducibility, CI matrix data, runtime payload manifest).
- Not covered here (P5/P6): real three-platform packaging, codesign/Inno, real build artifacts, Linux runner,
  CI execution itself. See REQ-BUILD section 0.5 and reports/p4-wp9b-build-tests.md.
- Test map: tests/build/testdata/test-id-map.json (one TBD-BUILD-* id per test, 56 tests).
- Gate: tests/scripts/gate-p3.sh (from repo root) or go test ./tests/build/ -json.
- Golden dependency: clean-room docs/04-requirements/REQ-BUILD.md, docs/05-interfaces/build.ts,
  docs/06-go-design/build-system.md, assets/asset-manifest.json, docs/P1-TEST-MAP.md.
