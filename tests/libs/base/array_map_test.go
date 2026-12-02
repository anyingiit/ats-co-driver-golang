package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-023
// IFACE: docs/05-interfaces/libs.ts#rotateRight
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_RotateRight(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-011")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.RotateRight", golden)
		})
	}
}

// REQ: REQ-LIB-024
// IFACE: docs/05-interfaces/libs.ts#rotateFromIndex
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_RotateFromIndex(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-011")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.RotateFromIndex", golden)
		})
	}
}

// REQ: REQ-LIB-025, REQ-LIB-026
// IFACE: docs/05-interfaces/libs.ts#putIfAbsent, docs/05-interfaces/libs.ts#mapValues
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Map_PutIfAbsentMapValues(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-011")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.PutIfAbsent/MapValues", golden)
		})
	}
}

// REQ: REQ-LIB-027
// IFACE: docs/05-interfaces/libs.ts#areSetsEqual
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Set_AreSetsEqual(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-011")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.AreSetsEqual", golden)
		})
	}
}

// REQ: REQ-LIB-028
// IFACE: docs/05-interfaces/libs.ts#rotateRight
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_ReferenceAndOrderSemantics(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-LIB-011")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base array/set order semantics", golden)
		})
	}
}
