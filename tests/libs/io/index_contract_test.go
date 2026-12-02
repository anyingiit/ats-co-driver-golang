package io

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-074
// IFACE: docs/05-interfaces/libs.ts#MapDataKeys
// TBD: TBD-LIB-026
func TestGoTestLibs_IO_Index_PublicSurface(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/<pending> (sealed by task-97).
	golden := ""
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-026")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/mapdata public surface re-exports", golden)
		})
	}
}

// REQ: REQ-LIB-079
// IFACE: docs/05-interfaces/libs.ts#MappedData
// TBD: TBD-LIB-026
func TestGoTestLibs_IO_Trace_RequirementInvariants(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/<pending> (sealed by task-97).
	golden := ""
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-026")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "REQ-LIB tracing invariants (all 79 covered)", golden)
		})
	}
}
