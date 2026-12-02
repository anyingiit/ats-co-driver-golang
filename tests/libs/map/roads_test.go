package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-006, REQ-MAP-017
// IFACE: docs/05-interfaces/map-data.ts#RoadType
// TBD: TBD-MAP-006a, TBD-MAP-017a
func TestGoTestLibs_Map_Roads_GetRoadType(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-companies.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-companies.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-006a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetRoadType", golden)
		})
	}
}

// REQ: REQ-MAP-047
// IFACE: docs/05-interfaces/map-data.ts#LaneSpeedClass
// TBD: TBD-MAP-047
func TestGoTestLibs_Map_Roads_LaneSpeedClass(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-companies.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-companies.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-047")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetLaneSpeedClass", golden)
		})
	}
}
