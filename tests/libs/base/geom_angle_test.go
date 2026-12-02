package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-016
// IFACE: docs/05-interfaces/libs.ts#angleBetweenPoints
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_AngleBetweenPoints(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-009")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.AngleBetweenPoints", golden)
		})
	}
}

// REQ: REQ-LIB-017
// IFACE: docs/05-interfaces/libs.ts#angleBetweenVectors
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_AngleBetweenVectors(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-009")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.AngleBetweenVectors", golden)
		})
	}
}

// REQ: REQ-LIB-021
// IFACE: docs/05-interfaces/libs.ts#normalizeRadians
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_NormalizeRadians(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-009")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.NormalizeRadians", golden)
		})
	}
}

// REQ: REQ-LIB-022
// IFACE: docs/05-interfaces/libs.ts#toRadians, docs/05-interfaces/libs.ts#toDegrees
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_ToRadiansToDegrees(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-009")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.ToRadians/ToDegrees", golden)
		})
	}
}
