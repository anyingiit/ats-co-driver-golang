package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-049
// IFACE: docs/05-interfaces/libs.ts#readRoundaboutsData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_ReadRoundaboutsData(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-016")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata.ReadRoundaboutsData", golden)
		})
	}
}

// REQ: REQ-LIB-050
// IFACE: docs/05-interfaces/libs.ts#RoundaboutDataView
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_ReviverAndDescsIndex(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-016")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata roundabouts reviver/descsIndex", golden)
		})
	}
}

// REQ: REQ-LIB-051
// IFACE: docs/05-interfaces/libs.ts#readGraphDataFromZip
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_FromZip(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-05/graph-small.json (sealed by task-97).
	golden := testutil.LibsGolden("G-05/graph-small.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-016")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata read*FromZip", golden)
		})
	}
}
