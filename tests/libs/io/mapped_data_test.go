package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-052
// IFACE: docs/05-interfaces/libs.ts#MAP_DATA_KEY_KINDS, docs/05-interfaces/libs.ts#MappedData
// TBD: TBD-LIB-017
func TestGoTestLibs_IO_MapData_AllKeysShape(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-017")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata.MappedData all 25 keys", golden)
		})
	}
}

// REQ: REQ-LIB-053
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-017
func TestGoTestLibs_IO_MapData_AlwaysReadAndRequestedValidation(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-017")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata ReadMapData requested-key validation", golden)
		})
	}
}

// REQ: REQ-LIB-054
// IFACE: docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-013
func TestGoTestLibs_IO_MapData_MissingFilesExit(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-013")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata missing JSON files -> exit 1", golden)
		})
	}
}

// REQ: REQ-LIB-062, REQ-LIB-063
// IFACE: docs/05-interfaces/libs.ts#MappedDataForKeys
// TBD: TBD-LIB-021
func TestGoTestLibs_IO_MapData_ShapeAndOrder(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-021")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata MappedData key types/order", golden)
		})
	}
}

// REQ: REQ-LIB-064
// IFACE: docs/05-interfaces/libs.ts#readMapDataFromZip
// TBD: TBD-LIB-022
func TestGoTestLibs_IO_MapData_SourceAndEurope(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-022")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata source variants + europe projection branch", golden)
		})
	}
}

// REQ: REQ-LIB-065
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-021
func TestGoTestLibs_IO_MapData_LogContract(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-021")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata read logs", golden)
		})
	}
}
