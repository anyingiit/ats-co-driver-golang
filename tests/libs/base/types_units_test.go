package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-001
// IFACE: docs/05-interfaces/libs.ts#Position, docs/05-interfaces/libs.ts#Extent
// TBD: TBD-LIB-001
func TestGoTestLibs_Base_Types_PositionExtentJsonShape(t *testing.T) {
	// REQ-LIB-001: JSON shape [x,y] / [minX,minY,maxX,maxY], PositionLike matrix.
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
	testutil.RequireLibsImpl(t, "TBD-LIB-001")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Position/Extent", golden)
		})
	}
}

// REQ: REQ-LIB-002
// IFACE: docs/05-interfaces/libs.ts#PhysicalMeters, docs/05-interfaces/libs.ts#GameMeters, docs/05-interfaces/libs.ts#MapMeters
// TBD: TBD-LIB-001
func TestGoTestLibs_Base_Units_AliasesNotInterchangeable(t *testing.T) {
	// ADR-017: GameMeters=game unit, MapMeters/PhysicalMeters=map metre; MAP_SCALE display-only.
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
	testutil.RequireLibsImpl(t, "TBD-LIB-001")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base unit aliases", golden)
		})
	}
}

// REQ: REQ-LIB-005
// IFACE: docs/05-interfaces/libs.ts#JsonValue, docs/05-interfaces/libs.ts#Nullable
// TBD: TBD-LIB-004
func TestGoTestLibs_Base_Types_JsonValueNullable(t *testing.T) {
	// REQ-LIB-005 JSON container types; no runtime behaviour beyond JSON tags.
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
	testutil.RequireLibsImpl(t, "TBD-LIB-004")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.JonValue/Nullable", golden)
		})
	}
}

// REQ: REQ-LIB-075
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-026
func TestGoTestLibs_Base_Platform_NoOsSpecificBranch(t *testing.T) {
	// REQ-LIB-075: base has no OS-specific branches (checked via BUILD tags in P4).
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
			testutil.RequireFunc(t, "internal/base platform-independence", golden)
		})
	}
}

// REQ: REQ-LIB-076
// IFACE: docs/05-interfaces/libs.ts#delay, docs/05-interfaces/libs.ts#throttle, docs/05-interfaces/libs.ts#debounce
// TBD: TBD-LIB-017
func TestGoTestLibs_Base_Timing_DelayThrottleSemantics(t *testing.T) {
	// REQ-LIB-076: delay/throttle semantics; debounce out of product binary.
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
	testutil.RequireLibsImpl(t, "TBD-LIB-017")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/base.Delay/Throttle", golden)
		})
	}
}

// REQ: REQ-LIB-077
// IFACE: docs/05-interfaces/libs.ts#logger
// TBD: TBD-LIB-026
func TestGoTestLibs_Base_Nonfunctional_PerfBaselinePlaceholder(t *testing.T) {
	// REQ-LIB-077: perf baseline captured with real map data in P5; P3 only records placeholder.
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
			testutil.RequireFunc(t, "internal/base benchmarks", golden)
		})
	}
}
