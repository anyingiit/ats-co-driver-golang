package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-060
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-020
func TestGoTestLibs_IO_Trim_NodesReference(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-020")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata nodes reference trimming", golden)
		})
	}
}

// REQ: REQ-LIB-061
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-020
func TestGoTestLibs_IO_Trim_CompanyPrefabConsistency(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-020")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata companies/prefabs consistency", golden)
		})
	}
}
