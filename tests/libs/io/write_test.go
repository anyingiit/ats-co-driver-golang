package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-066
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_ArrayPretty(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-023")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteArrayFile pretty bytes", golden)
		})
	}
}

// REQ: REQ-LIB-067
// IFACE: docs/05-interfaces/libs.ts#writeGraphFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_GraphSetMapDistance(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-023")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteGraphFile Set/Map/distance", golden)
		})
	}
}

// REQ: REQ-LIB-068
// IFACE: docs/05-interfaces/libs.ts#writeRoundaboutsFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_Roundabouts(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-023")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteRoundaboutsFile", golden)
		})
	}
}

// REQ: REQ-LIB-069
// IFACE: docs/05-interfaces/libs.ts#writeGeojsonFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_GeojsonLines(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-023")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteGeojsonFile line format", golden)
		})
	}
}

// REQ: REQ-LIB-072
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-025
func TestGoTestLibs_IO_Write_DeterminismOverwrite(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-025")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io deterministic overwrite/truncate", golden)
		})
	}
}

// REQ: REQ-LIB-073
// IFACE: docs/05-interfaces/libs.ts#writeGeojsonFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_EncodingNewlines(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-023")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io UTF-8/no-BOM/newline contract", golden)
		})
	}
}
