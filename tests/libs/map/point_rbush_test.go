package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-015
// IFACE: docs/05-interfaces/navigation.ts#PointSpatialIndex
// TBD: TBD-MAP-015a
func TestGoTestLibs_Map_PointRBush_FindClosest(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-nodes.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-nodes.json")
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
			testutil.RequireFunc(t, "internal/map.PointRBush.FindClosest", golden)
		})
	}
}

// REQ: REQ-MAP-015
// IFACE: docs/05-interfaces/navigation.ts#PointSpatialIndex
// TBD: TBD-MAP-015a
func TestGoTestLibs_Map_PointRBush_FindAllRadiusMaxPredicate(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-nodes.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-nodes.json")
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
			testutil.RequireFunc(t, "internal/map.PointRBush.FindAll", golden)
		})
	}
}

// REQ: REQ-MAP-015, REQ-MAP-026
// IFACE: docs/05-interfaces/navigation.ts#PointSpatialIndex
// TBD: TBD-MAP-015a, TBD-MAP-026a
func TestGoTestLibs_Map_PointRBush_DeterministicOrder(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-nodes.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-nodes.json")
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
			testutil.RequireFunc(t, "internal/map.PointRBush tie/order determinism", golden)
		})
	}
}
