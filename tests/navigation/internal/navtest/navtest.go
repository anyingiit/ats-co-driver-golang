package navtest

import "testing"

// RequireImpl marks a P3 navigation test whose P4 implementation is not available yet.
// Every P3-WP3 skeleton test fails through this marker; P4 removes the call when the
// behaviour lands. Shared testutil helpers are per-WP files; this local copy keeps the
// WP3 red baseline self-contained.
func RequireImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (implementation pending; see docs/refactor/reports/p3-wp3-navigation.md)", id)
}

// Sealed golden v1 paths (assets/golden; see assets/golden/README.md + MANIFEST.json).
const (
	GoldenUIDVectors       = "assets/golden/G-01/uid-vectors.json"
	GoldenProjection       = "assets/golden/G-02/projection-vectors.json"
	GoldenRoutingVectors   = "assets/golden/G-03/routing-vectors.json"
	GoldenLineStrings      = "assets/golden/G-04/linestring-cases.json"
	GoldenPrefabTransforms = "assets/golden/G-04/prefab-transforms.json"
	GoldenGraphSmall       = "assets/golden/G-05/graph-small.json"
	GoldenGeojsonSmall     = "assets/golden/G-05/geojson-small.geojson"
	GoldenPluginState      = "assets/golden/G-09/plugin/state-sample.json"
	GoldenMiniMapGraph     = "assets/golden/fixtures/mini-map/gen/usa-graph.json"
	GoldenMiniMapParser    = "assets/golden/fixtures/mini-map/parser/"
	GoldenTelemetry        = "assets/golden/fixtures/telemetry/plugin-telemetry-samples.json"
	GoldenStraightSamples  = "assets/golden/fixtures/telemetry/plugin-straight-samples.json"

	// ADR-006 evidence (also sealed in assets/golden fixtures/telemetry).
	Bug2BearingEvidencePath = "docs/evidence/bug2-bearing-samples.json"
)

// Missing golden list (P3 follow-up; full route-step/guidance tapes are P5 real-map).
var MissingGolden = []string{
	"junction-vectors.json (REQ-NAV-041)",
	"spoken-phrase-vectors.json (REQ-NAV-037..039)",
	"route-step/guidance end-to-end tapes (P5 real map)",
}
