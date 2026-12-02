package map_test

import "testing"

// REQ: REQ-MAP-031
// IFACE: docs/05-interfaces/map.ts#TileIndexBuilder
// TBD: TBD-MAP-031a
// GOLDEN: G-05/vt-layers.json, G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_031_TileIndexFilter(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-031a", []string{"G-05/vt-layers.json", "G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-032
// IFACE: docs/05-interfaces/map.ts#RoadMergeService
// TBD: TBD-MAP-032a
// GOLDEN: G-05/geojson-small.geojson, G-05/vt-layers.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_032_MergeRoadPieces(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-032a", []string{"G-05/geojson-small.geojson", "G-05/vt-layers.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-033
// IFACE: docs/05-interfaces/map.ts#TileIndexBuilder
// TBD: TBD-MAP-033a
// GOLDEN: G-05/vt-layers.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_033_GeojsonVTParams(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-033a", []string{"G-05/vt-layers.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-034
// IFACE: docs/05-interfaces/map.ts#TileLayerPlanner
// TBD: TBD-MAP-034a
// GOLDEN: G-05/vt-layers.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_034_ZoomLayerPlan(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-034a", []string{"G-05/vt-layers.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-035
// IFACE: docs/05-interfaces/map.ts#TileEncoder
// TBD: TBD-MAP-035a
// GOLDEN: G-05/vt-layers.json, G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_035_VTPBFEncoding(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-035a", []string{"G-05/vt-layers.json", "G-05/expected-sha256.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-036
// IFACE: docs/05-interfaces/map.ts#TileCache
// TBD: TBD-MAP-036a
// GOLDEN: G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_036_TileCacheETag(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-036a", []string{"G-05/expected-sha256.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-037
// IFACE: docs/05-interfaces/map.ts#MapTileService
// TBD: TBD-MAP-037a
// GOLDEN: G-05/vt-layers.json, G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_037_TilesHTTPContract(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-037a", []string{"G-05/vt-layers.json", "G-05/expected-sha256.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-038
// IFACE: docs/05-interfaces/map.ts#TileCoordinateMath
// TBD: TBD-MAP-038a
// GOLDEN: G-05/vt-layers.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_038_TileCoordinates(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-038a", []string{"G-05/vt-layers.json"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-041
// IFACE: docs/05-interfaces/map.ts#TileFeatureProperties
// TBD: TBD-MAP-041a
// GOLDEN: G-05/vt-layers.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_041_TileProperties(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-041a", []string{"G-05/vt-layers.json"}, []string{"gen/usa-map.geojson"})
}

