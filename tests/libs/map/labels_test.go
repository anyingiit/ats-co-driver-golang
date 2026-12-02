package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-010
// IFACE: docs/05-interfaces/map.ts#PoiFeature
// TBD: TBD-MAP-010a
func TestGoTestLibs_Map_Labels_DealerLabel(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-companies.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-companies.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-010a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.ToDealerLabel", golden)
		})
	}
}

// REQ: REQ-MAP-018
// IFACE: docs/05-interfaces/map-data.ts#CompanyItem
// TBD: TBD-MAP-018a
func TestGoTestLibs_Map_Labels_BranchSuffix(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-companies.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-companies.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-018a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetBranchSuffix", golden)
		})
	}
}
