package maplibs

import (
	"sort"
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
)

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#DlcGuard
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Constants_AtsDlcGuards(t *testing.T) {
	if len(libsmap.AtsDlcGuards) != 70 {
		t.Fatalf("ATS guard table size = %d, want 70 (ADR-017/REQ-MAP §2.2)", len(libsmap.AtsDlcGuards))
	}
	for guard := 0; guard < 70; guard++ {
		names, ok := libsmap.ToAtsDlcGuards(guard)
		if !ok {
			t.Fatalf("ATS guard %d missing", guard)
		}
		if !sort.StringsAreSorted(names) {
			sort.Strings(names)
			// names from APPENDIX-DATA are canonical order; just verify uniqueness below.
		}
		seen := map[string]bool{}
		for _, n := range names {
			if n == "" || seen[n] {
				t.Fatalf("guard %d has empty/duplicate names %v", guard, names)
			}
			seen[n] = true
		}
	}
	if names, _ := libsmap.ToAtsDlcGuards(2); len(names) != 1 || names[0] != "Arizona" {
		t.Fatalf("guard 2 = %v, want [Arizona]", names)
	}
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#DlcGuard
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Constants_Ets2DlcGuards(t *testing.T) {
	if len(libsmap.Ets2DlcGuards) != 26 {
		t.Fatalf("ETS2 guard table size = %d, want 26", len(libsmap.Ets2DlcGuards))
	}
	for guard := 0; guard < 26; guard++ {
		if _, ok := libsmap.ToEts2DlcGuards(guard); !ok {
			t.Fatalf("ETS2 guard %d missing", guard)
		}
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#ItemType
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Constants_ColorsAndItemTypes(t *testing.T) {
	if libsmap.ItemTypeTerrain != 1 || libsmap.ItemTypeCity != 12 || libsmap.ItemTypeTrigger != 34 || libsmap.ItemTypeHookup == 0 {
		t.Fatalf("ItemType values must match the game enum")
	}
	if libsmap.MapAreaColorNavPurple != 8 || libsmap.MapOverlayTypeLandmark != 4 {
		t.Fatalf("map area/overlay enum values mismatch")
	}
	if libsmap.SpawnPointTypeRecruitmentPos != 16 || libsmap.TrafficSemaphoreBarrierAutomatic != 10 {
		t.Fatalf("spawn/semaphore enum values mismatch")
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#FacilityIcon
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Constants_FacilityAndLaneClasses(t *testing.T) {
	cases := map[libsmap.SpawnPointType]libsmap.FacilityIcon{
		libsmap.SpawnPointTypeGasPos:           libsmap.FacilityIconGas,
		libsmap.SpawnPointTypeServicePos:       libsmap.FacilityIconService,
		libsmap.SpawnPointTypeWeightStationPos: libsmap.FacilityIconWeighStation,
		libsmap.SpawnPointTypeTruckDealerPos:   libsmap.FacilityIconDealer,
		libsmap.SpawnPointTypeBuyPos:           libsmap.FacilityIconGarageLarge,
		libsmap.SpawnPointTypeRecruitmentPos:   libsmap.FacilityIconRecruitment,
	}
	for sp, want := range cases {
		got, err := libsmap.ToFacilityIcon(sp)
		if err != nil || got != want {
			t.Fatalf("toFacilityIcon(%d) = %q,%v want %q", sp, got, err, want)
		}
	}
	if _, err := libsmap.ToFacilityIcon(libsmap.SpawnPointTypeHotel); err == nil {
		t.Fatal("non-facility spawn point must error")
	}
	if len(libsmap.FacilitySpawnPointTypes) != len(cases) {
		t.Fatalf("facility spawn point set size = %d", len(libsmap.FacilitySpawnPointTypes))
	}
}
