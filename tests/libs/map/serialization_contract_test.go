package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-003
// IFACE: docs/05-interfaces/map.ts#MapGeoJson
// TBD: TBD-MAP-003a
func TestGoTestLibs_Map_Serialization_GeojsonTopLevel(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-MAP-003a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteGeojsonFile map contract", golden)
		})
	}
}

// REQ: REQ-MAP-016, REQ-GEN-015
// IFACE: docs/05-interfaces/map.ts#GraphJsonNeighbors
// TBD: TBD-MAP-016a, TBD-GEN-015a
func TestGoTestLibs_Map_Serialization_GraphJson(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-MAP-016a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata.WriteGraphFile JSON contract", golden)
		})
	}
}

// REQ: REQ-GEN-009, REQ-GEN-013
// IFACE: docs/05-interfaces/map-data.ts#MapData
// TBD: TBD-GEN-009a, TBD-GEN-013a
func TestGoTestLibs_Map_Serialization_MappedDataConsumerShape(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-GEN-009a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata MappedData consumer shape", golden)
		})
	}
}

// REQ: REQ-MAP-003, REQ-GEN-014
// IFACE: docs/05-interfaces/map.ts#MapGeoJson
// TBD: TBD-MAP-003a, TBD-GEN-014a
func TestGoTestLibs_Map_Serialization_GeojsonWriterLines(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-MAP-003a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteGeojsonFile line bytes", golden)
		})
	}
}
