package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_ToMapPosition(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/prefab-transforms.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/prefab-transforms.json")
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
			testutil.RequireFunc(t, "internal/map.ToMapPosition", golden)
		})
	}
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_LaneInfo(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/prefab-transforms.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/prefab-transforms.json")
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
			testutil.RequireFunc(t, "internal/map.CalculateLaneInfo", golden)
		})
	}
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_NodeConnections(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/prefab-transforms.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/prefab-transforms.json")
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
			testutil.RequireFunc(t, "internal/map.CalculateNodeConnections", golden)
		})
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map.ts#PrefabFeature
// TBD: TBD-MAP-006a, TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_RoadStringsAndPolygons(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/prefab-transforms.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/prefab-transforms.json")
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
			testutil.RequireFunc(t, "internal/map.ToRoadStringsAndPolygons", golden)
		})
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map.ts#RoadCoalescingService
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Prefabs_VJunctionAndParallel(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-04/prefab-transforms.json (sealed by task-97).
	golden := testutil.LibsGolden("G-04/prefab-transforms.json")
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
			testutil.RequireFunc(t, "internal/map ToRoadStringsAndPolygons V/parallel stages", golden)
		})
	}
}
