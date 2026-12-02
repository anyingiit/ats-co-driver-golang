package map_test

import "testing"

// REQ: REQ-MAP-028
// IFACE: docs/05-interfaces/map.ts#MapDlcRuntime
// TBD: TBD-MAP-028a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_028_MapDlcMode(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-028a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-029
// IFACE: docs/05-interfaces/map.ts#MapDlcHotReloader
// TBD: TBD-MAP-029a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_029_DlcHotReload(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-029a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-030
// IFACE: docs/05-interfaces/map.ts#MapDataChangedMessage
// TBD: TBD-MAP-030a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_030_MapdataWS(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-030a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

// REQ: REQ-MAP-051
// IFACE: docs/05-interfaces/map.ts#MapDlcRuntime
// TBD: TBD-MAP-051a
// GOLDEN: G-05/geojson-small.geojson
// FIXTURE: gen/usa-map.geojson
func TestGoTestMAP_051_OwnedStateNames(t *testing.T) {
	requireMAPImpl(t, "TBD-MAP-051a", []string{"G-05/geojson-small.geojson"}, []string{"gen/usa-map.geojson"})
}

