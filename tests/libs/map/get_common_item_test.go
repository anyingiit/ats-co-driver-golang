package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#Node
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_CommonItem_Dispatch(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-roads.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-roads.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-006a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetCommonItem", golden)
		})
	}
}

// REQ: REQ-MAP-006, REQ-NAV-011
// IFACE: docs/05-interfaces/map-data.ts#Ferry, docs/05-interfaces/map-data.ts#CompanyItem
// TBD: TBD-MAP-006a, TBD-NAV-011a
func TestGoTestLibs_Map_CommonItem_Fallbacks(t *testing.T) {
	// Golden v1: tests/fixtures/goldens/libs/fixtures/mini-map/parser/usa-roads.json (sealed by task-97).
	golden := testutil.LibsGolden("fixtures/mini-map/parser/usa-roads.json")
	cases := []struct {
		name string
	}{
		{"spec-example"},
		{"positive-values"},
		{"negative-values"},
		{"zero"},
		{"empty-input"},
	}
	testutil.RequireLibsImpl(t, "TBD-MAP-006a")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.RequireFunc(t, "internal/map.GetCommonItem ferry/company/prefab fallback", golden)
		})
	}
}
