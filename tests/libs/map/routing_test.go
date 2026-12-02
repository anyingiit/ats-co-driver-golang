package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-016
// IFACE: docs/05-interfaces/navigation.ts#RouteKeyCodec
// TBD: TBD-MAP-016a
func TestGoTestLibs_Map_Routing_RouteKeyCodec(t *testing.T) {
	// RouteKey grammar <hex>-<hex>-<dir>-<mode>-<map>.
	// Golden v1: tests/fixtures/goldens/libs/G-03/routing-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-03/routing-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-016a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.RouteKeyCodec", golden)
		})
	}
}

// REQ: REQ-MAP-017
// IFACE: docs/05-interfaces/navigation.ts#RouteSearchService
// TBD: TBD-MAP-017a
func TestGoTestLibs_Map_Routing_FindRouteModes(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-03/routing-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-03/routing-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-017a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.FindRoute (fastest/shortest/smallRoads)", golden)
		})
	}
}

// REQ: REQ-MAP-017, REQ-MAP-026
// IFACE: docs/05-interfaces/navigation.ts#RoutingContext
// TBD: TBD-MAP-017a, TBD-MAP-026a
func TestGoTestLibs_Map_Routing_DlcGuardFilter(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-03/routing-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-03/routing-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-017a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.FindRoute DLC filter", golden)
		})
	}
}

// REQ: REQ-MAP-017
// IFACE: docs/05-interfaces/navigation.ts#RouteCostModel
// TBD: TBD-MAP-017a
func TestGoTestLibs_Map_Routing_SmallRoadsWeight(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-03/routing-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-03/routing-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-017a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map smallRoads weight (one-lane x1 else x10)", golden)
		})
	}
}
