package testutil

// P3-WP3 navigation helpers for P4 and cross-WP reuse. Added as a NEW file;
// existing per-WP testutil files are not modified. The WP3 skeleton itself uses
// tests/navigation/internal/navtest so its red baseline does not depend on other WPs' files.

import "testing"

// RequireNavImpl marks a navigation test whose P4 implementation is pending.
func RequireNavImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (navigation implementation pending; see docs/refactor/reports/p3-wp3-navigation.md)", id)
}

// Nav golden v1 sealed paths (assets/golden v1, MANIFEST 84 files).
const (
	NavGoldenUIDVectors       = "assets/golden/G-01/uid-vectors.json"
	NavGoldenProjection       = "assets/golden/G-02/projection-vectors.json"
	NavGoldenRoutingVectors   = "assets/golden/G-03/routing-vectors.json"
	NavGoldenPrefabTransforms = "assets/golden/G-04/prefab-transforms.json"
	NavGoldenGraphSmall       = "assets/golden/G-05/graph-small.json"
	NavGoldenMiniMapGraph     = "assets/golden/fixtures/mini-map/gen/usa-graph.json"
	NavGoldenTelemetry        = "assets/golden/fixtures/telemetry/plugin-telemetry-samples.json"
	NavBug2Evidence           = "docs/evidence/bug2-bearing-samples.json"
)
