package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-056
// IFACE: docs/05-interfaces/libs.ts#FocusOptions
// TBD: TBD-LIB-018
func TestGoTestLibs_IO_Focus_City(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-018")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata focus=city", golden)
		})
	}
}

// REQ: REQ-LIB-057
// IFACE: docs/05-interfaces/libs.ts#FocusOptions
// TBD: TBD-LIB-018
func TestGoTestLibs_IO_Focus_CoordsRadius(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-018")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata focus=coords+radius", golden)
		})
	}
}

// REQ: REQ-LIB-058
// IFACE: docs/05-interfaces/libs.ts#ReadMapDataOptions
// TBD: TBD-LIB-019
func TestGoTestLibs_IO_Overrides_IncludeHidden(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-019")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata includeHiddenRoadsAndPrefabs", golden)
		})
	}
}

// REQ: REQ-LIB-059
// IFACE: docs/05-interfaces/libs.ts#MappedDataOverride
// TBD: TBD-LIB-019
func TestGoTestLibs_IO_Overrides_ForceSecret(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-019")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata forceSecret override", golden)
		})
	}
}

// REQ: REQ-LIB-056, REQ-LIB-035
// IFACE: docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-018
func TestGoTestLibs_IO_Focus_UnknownCityExit2(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-018")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata unknown focus city -> exit 2", golden)
		})
	}
}
