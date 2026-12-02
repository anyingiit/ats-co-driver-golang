package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-036, REQ-LIB-037
// IFACE: docs/05-interfaces/libs.ts#LOG_LEVELS, docs/05-interfaces/libs.ts#Logger
// TBD: TBD-LIB-014
func TestGoTestLibs_IO_Logger_Levels(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-09/plugin/plugin-log-samples.txt (sealed by task-97).
	golden := testutil.LibsGolden("G-09/plugin/plugin-log-samples.txt")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-014")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io.Logger levels", golden)
		})
	}
}

// REQ: REQ-LIB-038
// IFACE: docs/05-interfaces/libs.ts#formatLogArg
// TBD: TBD-LIB-014
func TestGoTestLibs_IO_Logger_Formatting(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-09/plugin/plugin-log-samples.txt (sealed by task-97).
	golden := testutil.LibsGolden("G-09/plugin/plugin-log-samples.txt")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-014")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io logger formatting (bigint/prefix)", golden)
		})
	}
}

// REQ: REQ-LIB-039
// IFACE: docs/05-interfaces/libs.ts#LogReporter
// TBD: TBD-LIB-014
func TestGoTestLibs_IO_Logger_OutputTarget(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-09/plugin/plugin-log-samples.txt (sealed by task-97).
	golden := testutil.LibsGolden("G-09/plugin/plugin-log-samples.txt")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-014")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io logger output target", golden)
		})
	}
}

// REQ: REQ-LIB-040
// IFACE: docs/05-interfaces/libs.ts#logger
// TBD: TBD-LIB-014
func TestGoTestLibs_IO_Logger_PublicAPI(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-09/plugin/plugin-log-samples.txt (sealed by task-97).
	golden := testutil.LibsGolden("G-09/plugin/plugin-log-samples.txt")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-014")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/io logger public API", golden)
		})
	}
}
