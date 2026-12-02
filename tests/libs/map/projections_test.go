package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-046, REQ-MAP-050
// IFACE: docs/05-interfaces/navigation.ts#ProjectionService
// TBD: TBD-MAP-046a, TBD-MAP-050a
func TestGoTestLibs_Map_Projections_AtsForwardInverse(t *testing.T) {
	// ADR-017 单位链: game unit -> map metre 每轴; ATS origin [0,0] <-> [-96,39].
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
	testutil.RequireLibsImpl(t, "TBD-MAP-046a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.FromWgs84ToAtsCoords/FromAtsCoordsToWgs84", golden)
		})
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/navigation.ts#ProjectionService
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_Ets2ForwardInverse(t *testing.T) {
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
	testutil.RequireLibsImpl(t, "TBD-MAP-050a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.FromWgs84ToEts2Coords/FromEts2CoordsToWgs84", golden)
		})
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/navigation.ts#LccProjectionParams
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_UkSectorBoundary(t *testing.T) {
	// UK scale 0.75 and Calais sector boundary (-8,-2) cases.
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
	testutil.RequireLibsImpl(t, "TBD-MAP-050a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map ETS2 UK sector hack", golden)
		})
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/navigation.ts#LccProjectionParams
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_LccParamsAndConvergence(t *testing.T) {
	// ATS/ETS2 LCC constants and lengthOfDegree 111194.87428468118.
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
	testutil.RequireLibsImpl(t, "TBD-MAP-050a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map LCC params n/F/rho0", golden)
		})
	}
}
