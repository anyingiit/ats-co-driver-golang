package map_test

import "testing"

// REQ: REQ-MAP-021
// IFACE: docs/05-interfaces/map.ts#MapDomain
// TBD: TBD-MAP-021a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_021_DomainBoundary(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-021")
}

// REQ: REQ-MAP-024
// IFACE: docs/05-interfaces/map.ts#RuntimeMapTables
// TBD: TBD-MAP-024a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson, parser/usa-cities.json, parser/usa-countries.json
func TestGoTestMAP_024_RuntimeTables(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-024")
}

// REQ: REQ-MAP-052
// IFACE: docs/05-interfaces/map.ts#MapStartupService
// TBD: TBD-MAP-052a
// GOLDEN: G-02/projection-vectors.json, G-05/expected-sha256.json
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_052_DataIntegrity(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-052")
}
