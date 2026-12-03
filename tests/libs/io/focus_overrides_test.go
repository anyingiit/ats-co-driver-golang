package io

import (
	"encoding/json"
	"testing"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-LIB-056
// IFACE: docs/05-interfaces/libs.ts#FocusOptions
// TBD: TBD-LIB-018
func TestGoTestLibs_IO_Focus_City(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{
		Keys:  []string{"cities", "companies"},
		Focus: &mapdata.FocusOptions{Type: "city", City: "alpha", RadiusMeters: 500},
	})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(data.Cities) != 1 || data.Cities["city_a"] == nil {
		t.Fatalf("focus city Alpha should keep only city_a, got %v", data.Cities)
	}
	if len(data.Companies) != 1 || data.Companies[0xaa] == nil {
		t.Fatalf("focus radius should keep only company aa, got %d", len(data.Companies))
	}
}

// REQ: REQ-LIB-057
// IFACE: docs/05-interfaces/libs.ts#FocusOptions
// TBD: TBD-LIB-018
func TestGoTestLibs_IO_Focus_CoordsRadius(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{
		Keys:  []string{"nodes", "roads", "cities"},
		Focus: &mapdata.FocusOptions{Type: "coords", Coords: [2]float64{100, 100}, RadiusMeters: 500},
	})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	// Focus keeps the 4 near nodes (padding 1000); the reference trimming then keeps
	// only the 2 nodes referenced by the focused roads (01, 05).
	if len(data.Nodes) != 2 {
		t.Fatalf("nodes after focus+reference trimming = %d, want 2 (01, 05)", len(data.Nodes))
	}
	if data.Nodes[0x01] == nil || data.Nodes[0x05] == nil {
		t.Fatalf("focused referenced nodes 01/05 must be preserved")
	}
	if data.Nodes[0x04] != nil {
		t.Fatalf("far node 04 must be filtered by focus")
	}
	if len(data.Roads) != 1 || data.Roads[0x10] == nil {
		t.Fatalf("roads radius 500 should keep only road 10, got %d", len(data.Roads))
	}
	if len(data.Cities) != 1 || data.Cities["city_a"] == nil {
		t.Fatalf("cities focus should keep city_a only")
	}
}

// REQ: REQ-LIB-058
// IFACE: docs/05-interfaces/libs.ts#ReadMapDataOptions
// TBD: TBD-LIB-019
func TestGoTestLibs_IO_Overrides_IncludeHidden(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	keys := []string{"roads", "prefabs"}
	def, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: keys})
	if err != nil {
		t.Fatalf("read default: %v", err)
	}
	if len(def.Roads) != 2 || len(def.Prefabs) != 2 {
		t.Fatalf("default hidden filtering: roads=%d prefabs=%d, want 2/2", len(def.Roads), len(def.Prefabs))
	}
	all, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: keys, IncludeHiddenRoadsAndPrefabs: true})
	if err != nil {
		t.Fatalf("read includeHidden: %v", err)
	}
	if len(all.Roads) != 3 || len(all.Prefabs) != 3 {
		t.Fatalf("includeHidden: roads=%d prefabs=%d, want 3/3", len(all.Roads), len(all.Prefabs))
	}
	if all.Roads[0x11] == nil || all.Prefabs[0xb2] == nil {
		t.Fatalf("hidden road 11 / prefab b2 must be present with includeHidden")
	}
}

// REQ: REQ-LIB-059
// IFACE: docs/05-interfaces/libs.ts#ForceSecretOverride
// TBD: TBD-LIB-019
func TestGoTestLibs_IO_Overrides_ForceSecret(t *testing.T) {
	overrides := []map[string]any{{"type": "forceSecret", "comment": "test", "roadAndPrefabUids": []string{"11"}}}
	body, _ := json.Marshal(overrides)
	path := writeTempFile(t, "overrides.json", body)
	src := ioutil.FromDir(fixtureDir(t))
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: []string{"roads"}, DataOverridesJSONPath: &path})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	road := data.Roads[0x11]
	if road == nil {
		t.Fatalf("forceSecret road 0x11 should now be included")
	}
	if !road.Secret || road.Hidden {
		t.Fatalf("forceSecret must set secret=true/hidden=false, got secret=%v hidden=%v", road.Secret, road.Hidden)
	}
}

// REQ: REQ-LIB-035
// IFACE: docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-013
func TestGoTestLibs_IO_Focus_UnknownCityExit2(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	_, err := mapdata.ReadMapData(src, "usa", mapdata.Options{
		Keys:  []string{"cities"},
		Focus: &mapdata.FocusOptions{Type: "city", City: "Atlantis", RadiusMeters: 1},
	})
	mustLibCode(t, err, base.CodeUnknownFocusCity)
}
