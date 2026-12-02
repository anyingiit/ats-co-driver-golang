package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-015
// IFACE: docs/05-interfaces/map.ts#DlcGuardCatalog
// TBD: TBD-MAP-015a
func TestGoTestLibs_Map_Constants_AtsDlcGuards(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-015a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.AtsDlcGuards", golden)
		})
	}
}

// REQ: REQ-MAP-015
// IFACE: docs/05-interfaces/map.ts#DlcGuardCatalog
// TBD: TBD-MAP-015a
func TestGoTestLibs_Map_Constants_Ets2DlcGuards(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-015a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.Ets2DlcGuards", golden)
		})
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/map-data.ts#ItemType
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Constants_ColorsAndItemTypes(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-050a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.MapAreaColor/ItemType", golden)
		})
	}
}

// REQ: REQ-MAP-018, REQ-MAP-047
// IFACE: docs/05-interfaces/map.ts#FacilityIcon
// TBD: TBD-MAP-018a, TBD-MAP-047
func TestGoTestLibs_Map_Constants_FacilityAndLaneClasses(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-018a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.FacilityIcon/LaneSpeedClass", golden)
		})
	}
}
