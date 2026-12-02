package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-041
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_InterfaceContract(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-cities.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-cities.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-015")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.FileSource", golden)
		})
	}
}

// REQ: REQ-LIB-042
// IFACE: docs/05-interfaces/libs.ts#fromDir
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_FromDir(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-cities.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-cities.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-015")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.FromDir", golden)
		})
	}
}

// REQ: REQ-LIB-043
// IFACE: docs/05-interfaces/libs.ts#fromZip
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_FromZip(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-cities.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-cities.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-015")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.FromZip", golden)
		})
	}
}

// REQ: REQ-LIB-044
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_MissingEntryErrors(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-cities.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-cities.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-015")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io FileSource missing-entry errors", golden)
		})
	}
}

// REQ: REQ-LIB-045
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_PathSemantics(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-cities.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-cities.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-015")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io FileSource path semantics", golden)
		})
	}
}
