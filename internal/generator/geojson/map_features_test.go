package geojson

import (
	"encoding/csv"
	"math"
	"strings"
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func testData() *loader.Data {
	nodes := map[uint64]*mapdata.Node{
		1: {UID: 1, X: 0, Y: 0, Rotation: 0},
		2: {UID: 2, X: 1000, Y: 0, Rotation: 0},
		3: {UID: 3, X: 2000, Y: 0, Rotation: 0},
	}
	return &loader.Data{
		MappedData: &mapdata.MappedData{
			Map:   "usa",
			Nodes: nodes,
			Roads: map[uint64]*mapdata.Road{
				10: {UID: 10, StartNodeUID: 1, EndNodeUID: 2, RoadLookToken: "look", DlcGuard: 2},
				11: {UID: 11, StartNodeUID: 2, EndNodeUID: 3, RoadLookToken: "look", Hidden: true, Secret: true},
			},
			RoadLooks: map[string]*mapdata.RoadLook{
				"look": {Token: "look", LanesLeft: []string{"a"}, LanesRight: []string{"b"}, Offset: 4, LaneOffset: 2},
			},
			Prefabs: map[uint64]*mapdata.Prefab{
				20: {UID: 20, Token: "cross", NodeUIDs: []uint64{1, 2}, OriginNodeIndex: 0, DlcGuard: 1},
				21: {UID: 21, Token: "roadwork", NodeUIDs: []uint64{2, 3}},
				22: {UID: 22, Token: "rail", NodeUIDs: []uint64{1, 3}},
				23: {UID: 23, Token: "hidden", NodeUIDs: []uint64{1}, Hidden: true},
			},
			PrefabDescriptions: map[string]*mapdata.PrefabDescription{
				"cross": {Token: "cross", Path: "/prefab/cross", Nodes: []mapdata.DescNode{{X: 0, Y: 0}, {X: 1000, Y: 0}},
					MapPoints: []mapdata.MapPoint{
						{X: 0, Y: 0, Type: "poly", Neighbors: []int{1}, Color: 1, RoadOver: 1},
						{X: 1000, Y: 0, Type: "poly", Neighbors: []int{0}, Color: 1},
						{X: 0, Y: 0, Type: "road", Neighbors: []int{3}, LanesLeft: "auto", LanesRight: "auto"},
						{X: 1000, Y: 0, Type: "road", Neighbors: []int{2}, LanesLeft: "auto", LanesRight: "auto"},
					}},
				"roadwork": {Token: "roadwork", Path: "/prefab/roadwork/x"},
				"rail":     {Token: "rail", Path: "/prefab/_xrail_x"},
				"hidden":   {Token: "hidden", Path: "/prefab/hidden"},
			},
			Cities:    map[string]*mapdata.City{"bakersfield": {Token: "bakersfield", Name: "Bakersfield", X: 500, Y: 0}},
			Countries: map[string]*mapdata.Country{"us": {Token: "us", Name: "United States", X: 5, Y: 5}},
			Pois:      []*mapdata.Poi{{Type: "gas", Icon: "gas_ico", X: 10, Y: 10, Label: "Fuel", PrefabUID: 20}},
			Ferries: map[string]*mapdata.Ferry{
				"f": {Token: "f", UID: 1, NodeUID: 1, Connections: []mapdata.FerryConnection{{NodeUID: 2}}},
			},
		},
		MapAreas: []loader.MapArea{{UID: 1, NodeUIDs: []uint64{1, 2, 3}, Color: 2}},
		Signs: []loader.Sign{
			{UID: 1, NodeUID: 1, Token: "exit", TextItems: []string{"<b>EXIT</b> 12"}},
			{UID: 2, Token: "distance", TextItems: []string{"EXIT 1 MILE"}},
			{UID: 3, Token: "side", TextItems: []string{"7"}},
		},
		SignDescriptions: map[string]*loader.SignDescription{
			"exit":     {Token: "exit", Name: "exit sign", ModelDesc: "/model/sign/navigation/exit"},
			"distance": {Token: "distance", Name: "exit sign", ModelDesc: "/model/sign/navigation/exit"},
			"side":     {Token: "side", Name: "side board green", ModelDesc: "/model/sign/navigation/side"},
		},
	}
}

func featuresOfType(feats []map[string]any, typ string) []map[string]any {
	var out []map[string]any
	for _, f := range feats {
		props := f["properties"].(map[string]any)
		if props["type"] == typ {
			out = append(out, f)
		}
	}
	return out
}

func TestMapFeatureCollectionLayers(t *testing.T) {
	d := testData()
	feats, err := MapFeatureCollection(d)
	if err != nil {
		t.Fatal(err)
	}
	for typ, want := range map[string]int{
		"city": 1, "country": 1, "prefab": 0, "mapArea": 1, "poi": 1,
		"road": 5, "traffic": 2, "exit": 2, "ferry": 1,
	} {
		if got := len(featuresOfType(feats, typ)); got != want {
			t.Errorf("%s features = %d, want %d", typ, got, want)
		}
	}
	// No prefab polygon is emitted for the mapPoint ring (adjacency is empty),
	// but prefab road strings are.
	if got := len(featuresOfType(feats, "road")); got < 3 {
		t.Errorf("road features = %d, want prefab roads too", got)
	}
	poi := featuresOfType(feats, "poi")[0]["properties"].(map[string]any)
	if poi["sprite"] != "gas_ico" || poi["poiName"] != "Fuel" || poi["prefabUid"] != "14" || poi["label"] != "Fuel" {
		t.Errorf("poi props = %v", poi)
	}
	area := featuresOfType(feats, "mapArea")[0]["properties"].(map[string]any)
	if area["color"] != "blue" || area["dlcGuard"] != nil {
		t.Errorf("mapArea props = %v", area)
	}
	if got := featuresOfType(feats, "exit")[0]["properties"].(map[string]any)["name"]; got != "12" {
		t.Errorf("exit name = %v", got)
	}
}

func TestMapFeatureCollectionNilData(t *testing.T) {
	if _, err := MapFeatureCollection(nil); err == nil {
		t.Fatal("nil data error = nil")
	}
	if _, err := MapFeatureCollection(&loader.Data{}); err == nil {
		t.Fatal("missing mapped data error = nil")
	}
}

func TestNormalizeSignText(t *testing.T) {
	got := normalizeSignText([]string{"<b>EXIT</b><br>12", "<span>US 99</span>"})
	if got[0] != "EXIT 12" || got[1] != "US 99" {
		t.Fatalf("normalizeSignText = %v", got)
	}
	if !hasDistanceText([]string{"12 MILE"}) || hasDistanceText([]string{"EXIT 12"}) {
		t.Fatal("hasDistanceText mismatch")
	}
}

func TestRoadCoalescing(t *testing.T) {
	props := func() map[string]any {
		return map[string]any{"type": "road", "roadType": "freeway", "dlcGuard": 0, "secret": false, "hidden": false, "leftLanes": 0, "rightLanes": 2}
	}
	a := roadFeature{props: props(), coords: [][]float64{{0, 0}, {0.01, 0}}, start: 1, end: 2, id: "a"}
	b := roadFeature{props: props(), coords: [][]float64{{0.01001, 0}, {0.02, 0}}, start: 2, end: 3, id: "b"}
	out := coalesceRoads([]roadFeature{a, b})
	if len(out) != 1 {
		t.Fatalf("coalesced features = %d, want 1", len(out))
	}
	mid := out[0].coords[1]
	if math.Abs(mid[0]-0.010005) > 1e-9 || out[0].start != 1 || out[0].end != 3 {
		t.Fatalf("coalesced = %+v", out[0])
	}
}

func TestRoadCoalescingKeepsIncompatible(t *testing.T) {
	a := roadFeature{props: map[string]any{"roadType": "freeway", "leftLanes": 1, "rightLanes": 1}, coords: [][]float64{{0, 0}, {1, 0}}, start: 1, end: 2, id: "a"}
	b := roadFeature{props: map[string]any{"roadType": "local", "leftLanes": 1, "rightLanes": 1}, coords: [][]float64{{1, 0}, {2, 0}}, start: 2, end: 3, id: "b"}
	if out := coalesceRoads([]roadFeature{a, b}); len(out) != 2 {
		t.Fatalf("features = %d, want 2", len(out))
	}
}

func TestRoadCoalescingNudgesSharedNodeEnds(t *testing.T) {
	a := roadFeature{props: map[string]any{"roadType": "local"}, coords: [][]float64{{0, 0}, {1, 0}}, start: 1, end: 2, id: "a"}
	b := roadFeature{props: map[string]any{"roadType": "local"}, coords: [][]float64{{0.00001, 0}, {0, 1}}, start: 1, end: 3, id: "b"}
	out := coalesceRoads([]roadFeature{a, b})
	if len(out) != 2 {
		t.Fatalf("features = %d, want 2", len(out))
	}
	if out[0].coords[0][0] != out[1].coords[0][0] || out[0].coords[0][0] != 0.000005 {
		t.Fatalf("endpoints not nudged: %v %v", out[0].coords[0], out[1].coords[0])
	}
}

func TestFuseVJunctions(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Prefabs: map[uint64]*mapdata.Prefab{20: {UID: 20, NodeUIDs: []uint64{1, 2, 3}}},
	}}
	roads := []roadFeature{
		{props: map[string]any{"leftLanes": 0, "rightLanes": 1}, coords: [][]float64{{0, 0}, {1, 0}}, start: 1, end: 2, id: "a"},
		{props: map[string]any{"leftLanes": 0, "rightLanes": 1}, coords: [][]float64{{3, 0}, {2, 0}}, start: 3, end: 2, id: "b"},
	}
	v := []roadFeature{
		{props: map[string]any{"leftLanes": 1, "rightLanes": 1}, coords: [][]float64{{1, 0}, {2, 0}}, id: "20road0"},
	}
	fuseVJunctions(d, &roads, v)
	if len(roads) != 2 {
		t.Fatalf("roads = %d, want 2 (V stub fused)", len(roads))
	}
	if got := roads[0].coords[len(roads[0].coords)-1][0]; math.Abs(got-1.5) > 1e-9 {
		t.Fatalf("road a end = %v, want 1.5", got)
	}
	if got := roads[1].coords[len(roads[1].coords)-1][0]; math.Abs(got-1.5) > 1e-9 {
		t.Fatalf("road b end = %v, want 1.5", got)
	}
}

func TestFuseVJunctionsKeepsUnmovableRoads(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{Prefabs: map[uint64]*mapdata.Prefab{}}}
	roads := []roadFeature{{props: map[string]any{}, coords: [][]float64{{0, 0}, {1, 0}}, start: 1, id: "a"}}
	v := []roadFeature{
		{props: map[string]any{}, coords: [][]float64{{1, 0}, {2, 0}}, id: "20road0"},
		{props: map[string]any{}, coords: [][]float64{{2, 0}, {3, 0}}, id: "20road1"},
	}
	fuseVJunctions(d, &roads, v)
	if len(roads) != 3 {
		t.Fatalf("roads = %d, want V stubs kept", len(roads))
	}
}

func TestAuxiliaryFeatureConverters(t *testing.T) {
	d := testData()
	d.Models = []loader.Model{{UID: 7, NodeUID: 1}, {UID: 6, X: 2, Y: 3}}
	if got := len(Achievements(d, []loader.Achievement{{Token: "a"}, {Token: "b"}})); got != 2 {
		t.Errorf("achievements = %d", got)
	}
	if got := len(Achievements(&loader.Data{MappedData: &mapdata.MappedData{}}, []loader.Achievement{{Token: "a"}})); got != 1 {
		t.Errorf("achievements no cities = %d", got)
	}
	if got := len(PopulatedPlaces(d)); got != 1 {
		t.Errorf("populated places = %d", got)
	}
	d.MileageTargets = []loader.MileageTarget{{Token: "t", NodeUID: 1}, {Token: "foreign", NodeUID: 99}}
	if got := len(ExtraLabels(d)); got != 2 {
		t.Errorf("extra labels = %d", got)
	}
	if got := len(Search(d)); got != 2 {
		t.Errorf("search = %d", got)
	}
	d.PrefabDescriptions["curves"] = &mapdata.PrefabDescription{Token: "curves", NavCurves: []mapdata.NavCurve{
		{StartX: 0, StartY: 0, EndX: 1, EndY: 1},
		{StartX: 1, StartY: 1, EndX: 2, EndY: 2, SemaphoreID: intPtr(4), TrafficRule: strPtr("rule")},
	}}
	if got := len(PrefabCurves(d)); got != 2 {
		t.Errorf("prefab curves = %d", got)
	}
	if got := len(Footprints(d)); got != 2 {
		t.Errorf("footprints = %d", got)
	}
	d.Elevation = [][3]float64{{0, 0, 0}, {10, 0, 100}, {0, 10, 50}, {10, 10, 20}}
	if got := len(Contours(d)); got == 0 {
		t.Error("contours = 0")
	}
	if got := len(Contours(&loader.Data{MappedData: &mapdata.MappedData{Elevation: [][3]float64{{0, 0, 1}, {1, 0, 1}, {0, 1, 1}}}})); got != 0 {
		t.Errorf("flat contours = %d", got)
	}
	r := csv.NewReader(strings.NewReader("name;country;x;y;z\nCity;US;1.0;2.0;3.0\nbad;US;x;2;3\n"))
	if _, err := Ets2Villages(r); err == nil {
		t.Error("bad x error = nil")
	}
	r = csv.NewReader(strings.NewReader("name;country;x;y;z\nCity;US;1.0;2.0;3.0\n"))
	if got, err := Ets2Villages(r); err != nil || len(got) != 1 {
		t.Errorf("villages = %v, %v", got, err)
	}
	if absInt(-2) != 2 || toInt(float64(3)) != 3 || toInt("x") != 0 {
		t.Error("numeric helpers")
	}
	if got := lineStringFromPositions(nil); got["type"] != "LineString" {
		t.Errorf("lineStringFromPositions = %v", got)
	}
	if got := bboxRing(0, 0, 1); len(got) != 5 {
		t.Errorf("bboxRing = %v", got)
	}
}

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }
