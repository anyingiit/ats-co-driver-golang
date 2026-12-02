package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-013
// IFACE: docs/05-interfaces/libs.ts#distance, docs/05-interfaces/libs.ts#magnitude
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_DistanceMagnitude(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-008")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Distance/Magnitude", golden)
		})
	}
}

// REQ: REQ-LIB-014
// IFACE: docs/05-interfaces/libs.ts#midPoint, docs/05-interfaces/libs.ts#center, docs/05-interfaces/libs.ts#dot
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_MidPointCenterDot(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-008")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.MidPoint/Center/Dot", golden)
		})
	}
}

// REQ: REQ-LIB-015
// IFACE: docs/05-interfaces/libs.ts#centroid
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_Centroid(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-008")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Centroid", golden)
		})
	}
}
