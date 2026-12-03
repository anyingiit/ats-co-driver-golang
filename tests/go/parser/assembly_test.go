package parser

// ASM framework tests (DefSnapshot adapter + postProcess/LUT/classification/
// POI/elevation/output). No def package import here: adapter covered separately.

import (
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/mapfiles"
	"ats-co-driver/internal/parser/output"
	"ats-co-driver/internal/parser/sector"
)

func asmNode(uid uint64, x, y float64) sector.Node {
	return sector.Node{UID: uid, X: x, Y: y, Z: 1, Rotation: 0.5, ForwardItemUID: 1, BackwardItemUID: 2, ForwardCountryID: 3, BackwardCountryID: 4}
}

func asmInput() mapfiles.Input {
	return mapfiles.Input{
		Def: mapfiles.DefSnapshot{
			Cities:     map[string]bool{"c": true},
			Countries:  map[string]bool{"us": true},
			Companies:  map[string]string{"comp": "Comp Inc"},
			RoadLooks:  map[string]bool{"rl": true},
			Prefabs:    map[string]mapfiles.PrefabDef{"pf": {Path: "pf.ppd", Nodes: [][2]float64{{1, 2}}, SpawnPoints: []mapfiles.SpawnPoint{{X: 1, Y: 2, Type: "GasPos"}, {X: 1, Y: 2, Type: "ServicePos"}, {X: 1, Y: 2, Type: "WeightStationPos"}, {X: 1, Y: 2, Type: "TruckDealerPos"}, {X: 1, Y: 2, Type: "BuyPos"}, {X: 1, Y: 2, Type: "RecruitmentPos"}, {X: 1, Y: 2, Type: "Unknown"}}, TriggerPoints: []mapfiles.TriggerPoint{{X: 1, Y: 2, Action: "hud_parking"}, {X: 1, Y: 2, Action: "other"}}}},
			Models:     map[string]bool{"m": true},
			Signs:      map[string]bool{"sig": true},
			Ferries:    map[string]mapfiles.FerryDef{"fer": {Name: "Port", NameLocalized: "port_loc"}, "missing": {Name: "NoItem"}, "ghost": {Name: "Ghost"}},
			Viewpoints: map[string]string{"46": "vp_loc", "77": "vp_loc2", "landmark_lm3": "vp_missing"},
			Vegetation: map[string]bool{"veg": true},
			CitiesJSON: []any{map[string]any{"token": "c", "name": "City", "nameLocalized": "@@c@@"}},
			DefData: map[string][]any{
				"countries":          {map[string]any{"token": "us"}},
				"prefabDescriptions": {jsonx.KVList{{Key: "token", Value: "pf"}}, jsonx.KVList{{Key: "token", Value: "unused"}}},
				"signDescriptions":   {jsonx.KVList{{Key: "token", Value: "sig"}}, map[string]any{"token": "unused2"}},
			},
		},
		Sectors: []mapfiles.SectorInput{
			{
				Nodes: []sector.Node{asmNode(1, 10, 20), asmNode(2, 11, 21), asmNode(3, 12, 22)},
				Items: []map[string]any{
					{"uid": uint64(100), "type": 12, "token": "c", "x": 1.0, "y": 2.0, "hidden": true, "width": 10.0, "height": 20.0},
					{"uid": uint64(137), "type": 12, "token": "c", "x": 3.0, "y": 4.0, "hidden": false, "width": 30.0, "height": 40.0},
					{"uid": uint64(134), "type": 12, "token": "unknown", "x": 1.0, "y": 2.0},
					{"uid": uint64(101), "type": 3, "roadLookToken": "rl", "startNodeUid": uint64(1), "endNodeUid": uint64(2), "x": 1.0, "y": 2.0},
					{"uid": uint64(102), "type": 3, "roadLookToken": "missing", "startNodeUid": uint64(99), "endNodeUid": uint64(98), "x": 0.0, "y": 0.0},
					{"uid": uint64(103), "type": 4, "token": "pf", "nodeUids": []uint64{1, 2}, "x": 0.0, "y": 0.0},
					{"uid": uint64(104), "type": 4, "token": "nopf", "nodeUids": []uint64{1}},
					{"uid": uint64(105), "type": 42, "nodeUids": []uint64{2}, "x": 0.0, "y": 0.0},
					{"uid": uint64(106), "type": 18, "overlayType": 0, "token": "", "x": 0.0, "y": 0.0},
					{"uid": uint64(107), "type": 18, "overlayType": 0, "token": "missing", "x": 0.0, "y": 0.0},
					{"uid": uint64(108), "type": 18, "overlayType": 0, "token": "ico", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(109), "type": 18, "overlayType": 1, "token": "ico", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(110), "type": 18, "overlayType": 4, "token": "lm", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(111), "type": 18, "overlayType": 4, "token": "lm2", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(131), "type": 18, "overlayType": 4, "token": "lm3", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(112), "type": 19, "token": "fer", "train": false, "nodeUid": uint64(1), "x": 0.0, "y": 0.0},
					{"uid": uint64(113), "type": 19, "token": "fer", "train": true, "nodeUid": uint64(2), "x": 0.0, "y": 0.0},
					{"uid": uint64(114), "type": 19, "token": "missing", "nodeUid": uint64(99)},
					{"uid": uint64(135), "type": 19, "token": "nofi", "nodeUid": uint64(1)},
					{"uid": uint64(115), "type": 6, "token": "comp", "cityToken": "c", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(116), "type": 6, "token": "noicon", "nodeUid": uint64(2)},
					{"uid": uint64(132), "type": 6, "token": "noname", "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(133), "type": 6, "token": "badnode", "nodeUid": uint64(999), "x": 1.0, "y": 2.0},
					{"uid": uint64(117), "type": 46, "flags": 1, "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(118), "type": 46, "flags": 0, "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(119), "type": 46, "flags": 0, "nodeUid": uint64(1), "x": 1.0, "y": 2.0},
					{"uid": uint64(120), "type": 34, "nodeUids": []uint64{1}, "x": 1.0, "y": 2.0, "actions": []any{[]any{"hud_parking", []uint32{}}}},
					{"uid": uint64(121), "type": 36, "token": "sig", "nodeUid": uint64(1)},
					{"uid": uint64(122), "type": 36, "token": "unknown", "nodeUid": uint64(2)},
					{"uid": uint64(123), "type": 5, "token": "m", "nodeUid": uint64(1)},
					{"uid": uint64(124), "type": 5, "token": "veg", "nodeUid": uint64(2)},
					{"uid": uint64(125), "type": 5, "token": "unknown", "nodeUid": uint64(3)},
					{"uid": uint64(126), "type": 41, "nodeUids": []uint64{1}},
					{"uid": uint64(127), "type": 1, "startNodeUid": uint64(1), "endNodeUid": uint64(2)},
					{"uid": uint64(128), "type": 2, "startNodeUid": uint64(2), "endNodeUid": uint64(3)},
					{"uid": uint64(129), "type": 44, "startNodeUid": uint64(1), "endNodeUid": uint64(3)},
					{"uid": uint64(130), "type": 99},
				},
			},
			{Nodes: []sector.Node{asmNode(2, 30, 40)}},
		},
		Icons:               map[string]bool{"ico": true, "noname": true, "badnode": true},
		FilterDefReferences: true,
		L10n:                map[string]string{"landmark_lm": "Landmark", "port_loc": "Port Localized", "vp_loc": "Viewpoint", "c": "City Localized"},
	}
}

func TestASMPostProcess(t *testing.T) {
	in := asmInput()
	// add viewpoint entries for cutscene uids 118/119 (and one missing)
	in.Def.Viewpoints = map[string]string{"118": "vp_loc"}
	a, err := mapfiles.PostProcess(in)
	if err != nil {
		t.Fatal(err)
	}
	nodes, _ := a.MapData["nodes"].([]any)
	if len(nodes) != 2 {
		t.Fatalf("nodes %d", len(nodes))
	}
	if len(a.MapData["cities"].([]any)) != 1 || len(a.MapData["ferries"].([]any)) != 2 {
		t.Fatalf("cities/ferries")
	}
	city := a.MapData["cities"].([]any)[0].(map[string]any)
	if city["name"] != "City Localized" || city["x"] != 3.0 || len(city["areas"].([]any)) != 2 {
		t.Fatalf("city merge/localize: %v", city)
	}
	if len(a.MapData["prefabDescriptions"].([]any)) != 1 || len(a.MapData["signDescriptions"].([]any)) != 1 {
		t.Fatalf("def filter: %v %v", a.MapData["prefabDescriptions"], a.MapData["signDescriptions"])
	}
	if len(a.MapData["cities"].([]any)) != 1 || len(a.MapData["ferries"].([]any)) != 2 {
		t.Fatalf("cities/ferries: %v %v", a.MapData["cities"], a.MapData["ferries"])
	}
	if len(a.POIs) < 8 {
		t.Fatalf("pois %d: %v", len(a.POIs), a.POIs)
	}
	keys := []string{"roads", "prefabs", "mapAreas", "companies", "cutscenes", "triggers", "signs", "models", "trajectories", "elevation", "countries"}
	for _, k := range append(keys, "cities", "ferries", "dividers") {
		if _, ok := a.MapData[k]; !ok {
			t.Fatalf("missing key %s", k)
		}
	}
	if len(a.Log) == 0 {
		t.Fatal("expected warning logs")
	}
}

func TestASMPOIFallbackNoIcons(t *testing.T) {
	in := asmInput()
	in.Icons = nil
	a, err := mapfiles.PostProcess(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.POIs) == 0 {
		t.Fatal("expected fallback POIs without icon set")
	}
}

func TestASMWriteAssembly(t *testing.T) {
	in := asmInput()
	a, err := mapfiles.PostProcess(in)
	if err != nil {
		t.Fatal(err)
	}
	if err := mapfiles.WriteAssembly(t.TempDir(), "usa", nil); err == nil {
		t.Fatal("nil assembly must fail")
	}
	dir := t.TempDir()
	if err := mapfiles.WriteAssembly(dir, "usa", a); err != nil {
		t.Fatal(err)
	}
	for _, name := range output.FileNames("all", "usa") {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	iconBytes, err := os.ReadFile(filepath.Join(dir, "usa-icons.png"))
	if err != nil || len(iconBytes) == 0 {
		t.Fatal("icons placeholder missing")
	}
	verBytes, err := os.ReadFile(filepath.Join(dir, "usa-version.txt"))
	if err != nil || len(verBytes) == 0 {
		t.Fatal("version missing")
	}
	// Dataset conversion failure: a non-array MapData key.
	bad := &mapfiles.Assembly{MapData: map[string]any{"nodes": 1}}
	if err := mapfiles.WriteAssembly(dir, "usa", bad); err == nil {
		t.Fatal("invalid map data must fail")
	}
	// Typed write failure: target JSON path is a directory.
	blocked := t.TempDir()
	blockedFile := filepath.Join(blocked, "usa-nodes.json")
	if err := os.Mkdir(blockedFile, 0o755); err != nil {
		t.Fatal(err)
	}
	good, err := mapfiles.PostProcess(asmInput())
	if err != nil {
		t.Fatal(err)
	}
	if err := mapfiles.WriteAssembly(blocked, "usa", good); err == nil {
		t.Fatal("typed write error expected")
	}
}

func TestASMDefAdapter(t *testing.T) {
	r := emptyDefResult()
	r.Cities.Set("city", &def.City{Token: "city"})
	r.Countries.Set("us", &def.Country{Token: "us"})
	r.Companies.Set("comp", &def.Company{Token: "comp", Name: "Comp"})
	r.RoadLooks.Set("rl", &def.RoadLook{Token: "rl"})
	r.Prefabs.Set("pf", &def.PrefabDescription{Token: "pf", Path: "p.ppd", Nodes: []def.PrefabNode{{X: 1, Y: 2}}, SpawnPoints: []def.SpawnPoint{{Type: 3, X: 1, Y: 2}, {Type: 4}, {Type: 6}, {Type: 7}, {Type: 15}, {Type: 16}, {Type: 10}, {Type: 1}}, TriggerPoints: []def.TriggerPoint{{X: 1, Y: 2, Action: "hud_parking"}, {X: 1, Y: 2, Action: "other"}}})
	r.Models.Set("m", &def.ModelDescription{Token: "m"})
	r.Signs.Set("sig", &def.SignDescription{Token: "sig"})
	r.Ferries.Set("fer", &def.Ferry{Token: "fer", Name: "Ferry", NameLocalized: "loc"})
	r.Vegetation.Add("veg")
	r.Viewpoints.Set(7, "vpt")
	snap := mapfiles.SnapshotFromResult(r)
	if !snap.Cities["city"] || !snap.Countries["us"] || snap.Companies["comp"] != "Comp" || !snap.RoadLooks["rl"] || !snap.Models["m"] || !snap.Signs["sig"] {
		t.Fatalf("snapshot %+v", snap)
	}
	if snap.Prefabs["pf"].Path != "p.ppd" || len(snap.Prefabs["pf"].SpawnPoints) != 8 || len(snap.Prefabs["pf"].TriggerPoints) != 2 {
		t.Fatalf("prefab %+v", snap.Prefabs["pf"])
	}
	if snap.Ferries["fer"].NameLocalized != "loc" || !snap.Vegetation["veg"] || snap.Viewpoints["7"] != "vpt" {
		t.Fatalf("snapshot %+v", snap)
	}
	// empty result adapter still works
	empty := mapfiles.SnapshotFromResult(emptyDefResult())
	if empty.Cities == nil || empty.DefData == nil {
		t.Fatal("empty snapshot")
	}
}

func emptyDefResult() *def.Result {
	return &def.Result{
		Achievements:   def.NewOrdered[*def.Achievement](),
		Routes:         def.NewOrdered[*def.Route](),
		Cities:         def.NewOrdered[*def.City](),
		Countries:      def.NewOrdered[*def.Country](),
		Companies:      def.NewOrdered[*def.Company](),
		Cargoes:        def.NewOrdered[*def.Cargo](),
		Ferries:        def.NewOrdered[*def.Ferry](),
		Prefabs:        def.NewOrdered[*def.PrefabDescription](),
		Models:         def.NewOrdered[*def.ModelDescription](),
		RoadLooks:      def.NewOrdered[*def.RoadLook](),
		Signs:          def.NewOrdered[*def.SignDescription](),
		Vegetation:     def.NewTokenSet(),
		MileageTargets: def.NewOrdered[*def.MileageTarget](),
		Viewpoints:     def.NewUIDNames(),
	}
}

func TestASMCityVariants(t *testing.T) {
	in := asmInput()
	in.MaxDLCGuard = 15
	in.Def.CitiesJSON = []any{
		jsonx.KVList{{Key: "token", Value: "kv"}, {Key: "dlcGuard", Value: float64(10)}},
		jsonx.KVList{{Key: "token", Value: "dlc"}, {Key: "dlcGuard", Value: float64(20)}},
		jsonx.KVList{{Key: "token", Value: "unseen"}},
		123,
	}
	in.Sectors[0].Items = append(in.Sectors[0].Items, map[string]any{"uid": uint64(136), "type": 12, "token": "kv", "x": 1.0, "y": 2.0})
	a, err := mapfiles.PostProcess(in)
	if err != nil {
		t.Fatal(err)
	}
	cities, _ := a.MapData["cities"].([]any)
	if len(cities) != 1 { // kv; dlc filtered, unseen has no CityArea
		t.Fatalf("cities %d: %v", len(cities), cities)
	}
}

func TestASMDefFilterBranches(t *testing.T) {
	in := asmInput()
	in.Def.DefData = map[string][]any{
		"prefabDescriptions": {123, jsonx.KVList{{Key: "x", Value: "y"}}},
		"signDescriptions":   {"bad"},
	}
	if _, err := mapfiles.PostProcess(in); err != nil {
		t.Fatal(err)
	}
}

func TestASMDefDataNoFilter(t *testing.T) {
	in := asmInput()
	in.FilterDefReferences = false
	a, err := mapfiles.PostProcess(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.MapData["prefabDescriptions"].([]any)) != 2 || len(a.MapData["signDescriptions"].([]any)) != 2 {
		t.Fatalf("no-filter def data: %v %v", a.MapData["prefabDescriptions"], a.MapData["signDescriptions"])
	}
}
