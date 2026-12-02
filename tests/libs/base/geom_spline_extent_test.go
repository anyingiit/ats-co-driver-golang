package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-018
// IFACE: docs/05-interfaces/libs.ts#toSplinePoints
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_ToSplinePoints(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-010")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.ToSplinePoints", golden)
		})
	}
}

// REQ: REQ-LIB-019
// IFACE: docs/05-interfaces/libs.ts#getExtent
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_GetExtent(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-010")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.GetExtent", golden)
		})
	}
}

// REQ: REQ-LIB-020
// IFACE: docs/05-interfaces/libs.ts#contains, docs/05-interfaces/libs.ts#grow
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_ContainsGrow(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-010")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Contains/Grow", golden)
		})
	}
}
