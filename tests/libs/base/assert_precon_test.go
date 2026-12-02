package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-030
// IFACE: docs/05-interfaces/libs.ts#assert
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Assert_Assert(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-012")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Assert", golden)
		})
	}
}

// REQ: REQ-LIB-029
// IFACE: docs/05-interfaces/libs.ts#assertExists
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Assert_AssertExists(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-012")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.AssertExists", golden)
		})
	}
}

// REQ: REQ-LIB-031, REQ-LIB-032
// IFACE: docs/05-interfaces/libs.ts#Preconditions
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Precon_CheckArgumentCheckState(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-012")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Preconditions.CheckArgument/CheckState", golden)
		})
	}
}

// REQ: REQ-LIB-033
// IFACE: docs/05-interfaces/libs.ts#Preconditions
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Precon_CheckExists(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-012")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Preconditions.CheckExists", golden)
		})
	}
}

// REQ: REQ-LIB-034
// IFACE: docs/05-interfaces/libs.ts#ERROR_MESSAGES
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Errors_MessageGold(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-02/projection-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-02/projection-vectors.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-LIB-012")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.ERROR_MESSAGES", golden)
		})
	}
}

// REQ: REQ-LIB-035, REQ-LIB-078
// IFACE: docs/05-interfaces/libs.ts#LibErrorCode, docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-013
func TestGoTestLibs_Base_Errors_ExitCodeClassification(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/G-02/projection-vectors.json (sealed by task-97).
	golden := testutil.LibsGolden("G-02/projection-vectors.json")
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
			testutil.RequireFunc(t, "internal/base.LibErrorCode -> CLI exit code", golden)
		})
	}
}
