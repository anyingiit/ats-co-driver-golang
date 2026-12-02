package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-046
// IFACE: docs/05-interfaces/libs.ts#readGraphData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_ReadGraphData(t *testing.T) {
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
			testutil.RequireFunc(t, "internal/mapdata.ReadGraphData", golden)
		})
	}
}

// REQ: REQ-LIB-047
// IFACE: docs/05-interfaces/libs.ts#GraphDataView
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_GraphReviver(t *testing.T) {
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
			testutil.RequireFunc(t, "internal/mapdata graph reviver", golden)
		})
	}
}

// REQ: REQ-LIB-048
// IFACE: docs/05-interfaces/libs.ts#readGraphData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_ReadErrors(t *testing.T) {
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
			testutil.RequireFunc(t, "internal/mapdata graph read errors", golden)
		})
	}
}
