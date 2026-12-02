package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-009
// IFACE: docs/05-interfaces/libs.ts#translate
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Translate(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Translate", golden)
		})
	}
}

// REQ: REQ-LIB-009
// IFACE: docs/05-interfaces/libs.ts#add
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Add(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Add", golden)
		})
	}
}

// REQ: REQ-LIB-010
// IFACE: docs/05-interfaces/libs.ts#subtract
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Subtract(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Subtract", golden)
		})
	}
}

// REQ: REQ-LIB-011
// IFACE: docs/05-interfaces/libs.ts#scale
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Scale(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Scale", golden)
		})
	}
}

// REQ: REQ-LIB-011
// IFACE: docs/05-interfaces/libs.ts#nonUniformScale
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_NonUniformScale(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.NonUniformScale", golden)
		})
	}
}

// REQ: REQ-LIB-012
// IFACE: docs/05-interfaces/libs.ts#rotate
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Rotate(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-007")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Rotate", golden)
		})
	}
}
