package map_test

import "testing"

// REQ: REQ-MAP-039
// IFACE: docs/05-interfaces/map.ts#MapAssetService
// TBD: TBD-MAP-039a
// GOLDEN: G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_039_StaticAssetsHTTP(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-039a", []string{"G-05/expected-sha256.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-040
// IFACE: docs/05-interfaces/map.ts#MapLibreStyleProvider
// TBD: TBD-MAP-040a
// GOLDEN: G-05/vt-layers.json, G-06/sprites-coordinates.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_040_MapLibreStyle(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-040a", []string{"G-05/vt-layers.json", "G-06/sprites-coordinates.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-042
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-042a
// GOLDEN: G-02/projection-vectors.json, G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_042_MetaAPI(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-042a", []string{"G-02/projection-vectors.json", "G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-043
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-043a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson, parser/usa-cities.json
func TestGoTestMAP_043_CitiesAPI(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-043a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson", "parser/usa-cities.json"})
}

// REQ: REQ-MAP-044
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-044a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson, parser/usa-cities.json, parser/usa-pois.json
func TestGoTestMAP_044_SearchAPI(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-044a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson", "parser/usa-cities.json", "parser/usa-pois.json"})
}

// REQ: REQ-MAP-045
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-045a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_045_MapDlcAPI(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-045a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

