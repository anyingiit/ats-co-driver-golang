package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-007
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-005
func TestGoTestLibs_IO_Format_JsonNumberFormat(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/geojson-small.geojson (sealed by task-97).
	golden := testutil.LibsGolden("G-05/geojson-small.geojson")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-005")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io JSON number formatting", golden)
		})
	}
}

// REQ: REQ-LIB-008
// IFACE: docs/05-interfaces/libs.ts#writeGraphFile
// TBD: TBD-LIB-006
func TestGoTestLibs_IO_Format_TwoDecimalPreserve(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/geojson-small.geojson (sealed by task-97).
	golden := testutil.LibsGolden("G-05/geojson-small.geojson")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-006")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io distance 2dp preserve", golden)
		})
	}
}

// REQ: REQ-LIB-071
// IFACE: docs/05-interfaces/libs.ts#TO_FIXED_2_GOLDEN
// TBD: TBD-LIB-024
func TestGoTestLibs_IO_Format_ToFixedGolden(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-01/jsnum-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-01/jsnum-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-024")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io ToFixed2 ECMA semantics", golden)
		})
	}
}
