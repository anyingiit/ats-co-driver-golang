package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/navigation.ts#ProjectionService, docs/05-interfaces/INTERFACE-MAP-MAP.md
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_LineString_Road(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/linestring-cases.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/linestring-cases.json")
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
			testutil.RequireFunc(t, "internal/map.GetLineString road branch", golden)
		})
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_LineString_Prefab(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/linestring-cases.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/linestring-cases.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-005a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetLineString prefab branch", golden)
		})
	}
}

// REQ: REQ-MAP-006, REQ-NAV-011
// IFACE: docs/05-interfaces/navigation.ts#ProjectionService
// TBD: TBD-MAP-006a, TBD-NAV-011a
func TestGoTestLibs_Map_LineString_FerrySpecialCases(t *testing.T) {
	// Travemunde -pi/4, Plymouth troublesome point, UK projection.
	// Golden v1: tests/fixtures/goldens/libs/G-04/linestring-cases.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/linestring-cases.json")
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
			testutil.RequireFunc(t, "internal/map.GetLineString ferry branch", golden)
		})
	}
}

// REQ: REQ-MAP-006, REQ-NAV-011
// IFACE: docs/05-interfaces/map-data.ts#CompanyItem
// TBD: TBD-MAP-006a, TBD-NAV-011a
func TestGoTestLibs_Map_LineString_CompanyBranch(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/linestring-cases.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/linestring-cases.json")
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
			testutil.RequireFunc(t, "internal/map.GetLineString company branch", golden)
		})
	}
}
