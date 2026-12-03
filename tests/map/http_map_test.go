package map_test

import "testing"

// REQ: REQ-MAP-039
// IFACE: docs/05-interfaces/map.ts#MapAssetService
// TBD: TBD-MAP-039a
// GOLDEN: G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_039_StaticAssetsHTTP(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-039")
}

// REQ: REQ-MAP-040
// IFACE: docs/05-interfaces/map.ts#MapLibreStyleProvider
// TBD: TBD-MAP-040a
// GOLDEN: G-05/vt-layers.json, G-06/sprites-coordinates.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_040_MapLibreStyle(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-040")
}

// REQ: REQ-MAP-042
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-042a
// GOLDEN: G-02/projection-vectors.json, G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_042_MetaAPI(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-042")
}

// REQ: REQ-MAP-043
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-043a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson, parser/usa-cities.json
func TestGoTestMAP_043_CitiesAPI(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-043")
}

// REQ: REQ-MAP-044
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-044a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson, parser/usa-cities.json, parser/usa-pois.json
func TestGoTestMAP_044_SearchAPI(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-044")
}

// REQ: REQ-MAP-045
// IFACE: docs/05-interfaces/map.ts#MapHttpApi
// TBD: TBD-MAP-045a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_045_MapDlcAPI(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-045")
}
