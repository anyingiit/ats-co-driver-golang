package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-003
// IFACE: docs/05-interfaces/libs.ts#uidToHex, docs/05-interfaces/libs.ts#uidFromHex
// TBD: TBD-LIB-002
func TestGoTestLibs_IO_UID_HexPatternRoundtrip(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-01/uid-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-01/uid-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-002")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata.UIDCodec", golden)
		})
	}
}

// REQ: REQ-LIB-004
// IFACE: docs/05-interfaces/libs.ts#uidFromHex
// TBD: TBD-LIB-003
func TestGoTestLibs_IO_UID_ReviverNestedFields(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-01/uid-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-01/uid-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-003")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata UID reviver", golden)
		})
	}
}

// REQ: REQ-LIB-055
// IFACE: docs/05-interfaces/libs.ts#UID_HEX_PATTERN
// TBD: TBD-LIB-003
func TestGoTestLibs_IO_UID_InvalidValuesError(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-01/uid-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-01/uid-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-003")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata UID validation errors", golden)
		})
	}
}

// REQ: REQ-LIB-006, REQ-LIB-070
// IFACE: docs/05-interfaces/libs.ts#writeGraphFile
// TBD: TBD-LIB-002
func TestGoTestLibs_IO_UID_WriteBigintHex(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-002")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.WriteGraphFile bigint hex", golden)
		})
	}
}
