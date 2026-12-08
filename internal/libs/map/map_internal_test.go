package libsmap

import (
	"math"
	"testing"

	"ats-co-driver/internal/libs/geom"
	"ats-co-driver/internal/mapdata"
)

func newMapData() *mapdata.MappedData {
	return &mapdata.MappedData{
		Nodes:              map[uint64]*mapdata.Node{},
		Roads:              map[uint64]*mapdata.Road{},
		Prefabs:            map[uint64]*mapdata.Prefab{},
		Companies:          map[uint64]*mapdata.Company{},
		Ferries:            map[string]*mapdata.Ferry{},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{},
	}
}

func TestMapConstantsAndProjectionHelpers(t *testing.T) {
	if _, ok := ScsSourceToAtsDlcGuard("definitely-not-a-source"); ok {
		t.Fatal("unknown source found")
	}
	if _, ok := CountryIDToAtsDlcGuard(-99999); ok {
		t.Fatal("unknown country found")
	}
	if got := ToMillis2Decimals(1.23456789); math.Abs(got-1.23) > 0.02 {
		t.Fatalf("ToMillis2Decimals = %v", got)
	}
	if got := FromAtsCoordsToWgs84(0, 0); got == [2]float64{} {
		t.Fatal("projection zero")
	}
}

func TestGetCommonItemBranches(t *testing.T) {
	d := newMapData()
	d.Nodes[1] = &mapdata.Node{UID: 1, ForwardItemUID: 10}
	d.Nodes[2] = &mapdata.Node{UID: 2, BackwardItemUID: 10}
	if _, err := GetCommonItem(1, 2, d, CommonItemLookups{}); err == nil {
		t.Fatal("unknown common item = nil")
	}
	d.Roads[10] = &mapdata.Road{UID: 10}
	if got, err := GetCommonItem(1, 2, d, CommonItemLookups{}); err != nil || got.(*mapdata.Road).UID != 10 {
		t.Fatalf("road = %v %v", got, err)
	}
	delete(d.Roads, 10)
	d.Prefabs[10] = &mapdata.Prefab{UID: 10, Token: "p"}
	if got, err := GetCommonItem(1, 2, d, CommonItemLookups{}); err != nil || got.(*mapdata.Prefab).UID != 10 {
		t.Fatalf("prefab = %v %v", got, err)
	}
	delete(d.Roads, 10)
	delete(d.Prefabs, 10)
	d.Companies[10] = &mapdata.Company{UID: 10}
	if got, err := GetCommonItem(1, 2, d, CommonItemLookups{}); err != nil || got.(*mapdata.Company).UID != 10 {
		t.Fatalf("company = %v %v", got, err)
	}
	if _, err := GetCommonItem(1, 99, d, CommonItemLookups{}); err == nil {
		t.Fatal("missing node = nil")
	}
	d.Nodes[3] = &mapdata.Node{UID: 3, ForwardItemUID: 20}
	d.Nodes[4] = &mapdata.Node{UID: 4, ForwardItemUID: 21}
	if _, err := GetCommonItem(3, 4, d, CommonItemLookups{}); err == nil {
		t.Fatal("no common item = nil")
	}
	d.Companies[20] = &mapdata.Company{UID: 20}
	if got, err := GetCommonItem(3, 4, d, CommonItemLookups{}); err != nil || got.(*mapdata.Company).UID != 20 {
		t.Fatalf("fallback company = %v %v", got, err)
	}
	delete(d.Companies, 20)
	lookupComp := &mapdata.Company{UID: 21}
	if got, err := GetCommonItem(3, 4, d, CommonItemLookups{CompaniesByPrefab: map[uint64]*mapdata.Company{21: lookupComp}}); err != nil || got.(*mapdata.Company).UID != 21 {
		t.Fatalf("lookup company = %v %v", got, err)
	}

	// U-turn branches.
	if _, err := GetCommonItem(8, 8, d, CommonItemLookups{}); err == nil {
		t.Fatal("uturn no common = nil")
	}
	d.Nodes[8] = &mapdata.Node{UID: 8, ForwardItemUID: 30}
	if _, err := GetCommonItem(8, 8, d, CommonItemLookups{}); err == nil {
		t.Fatal("uturn unknown prefab = nil")
	}
	d.Prefabs[30] = &mapdata.Prefab{UID: 30, Token: "missing"}
	if _, err := GetCommonItem(8, 8, d, CommonItemLookups{}); err == nil {
		t.Fatal("uturn unknown token = nil")
	}
	d.PrefabDescriptions["missing"] = &mapdata.PrefabDescription{Token: "missing"}
	if got, err := GetCommonItem(8, 8, d, CommonItemLookups{}); err != nil || got.(*mapdata.Prefab).UID != 30 {
		t.Fatalf("uturn prefab = %v %v", got, err)
	}

	// Ferries: lookup on B, lookup on A (missing and present).
	f := &mapdata.Ferry{Token: "ferry", UID: 40}
	d.Nodes[5] = &mapdata.Node{UID: 5, ForwardItemUID: 40}
	d.Nodes[6] = &mapdata.Node{UID: 6, ForwardItemUID: 41}
	if _, err := GetCommonItem(5, 6, d, CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{41: nil}}); err == nil {
		t.Fatal("nil ferry accepted")
	}
	if _, err := GetCommonItem(5, 6, d, CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{40: nil}}); err == nil {
		t.Fatal("nil ferry A accepted")
	}
	if got, err := GetCommonItem(5, 6, d, CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{40: f}}); err != nil || got.(*mapdata.Ferry).UID != 40 {
		t.Fatalf("ferry A = %v %v", got, err)
	}
	d.Nodes[7] = &mapdata.Node{UID: 7, ForwardItemUID: 42}
	if got, err := GetCommonItem(5, 7, d, CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{42: f}}); err != nil || got.(*mapdata.Ferry).UID != 40 {
		t.Fatalf("ferry B = %v %v", got, err)
	}
}

func TestLineStringHelpers(t *testing.T) {
	d := newMapData()
	d.Nodes[1] = &mapdata.Node{UID: 1, X: 0, Y: 0, Rotation: 0, ForwardItemUID: 10}
	d.Nodes[2] = &mapdata.Node{UID: 2, X: 100, Y: 100, Rotation: 0, BackwardItemUID: 10}
	d.Roads[10] = &mapdata.Road{UID: 10, StartNodeUID: 1, EndNodeUID: 2, Offset: 2}
	if _, err := GetLineString([]uint64{1}, d, CommonItemLookups{}); err == nil {
		t.Fatal("short line = nil")
	}
	if _, err := GetLineString([]uint64{1, 99}, d, CommonItemLookups{}); err == nil {
		t.Fatal("missing node line = nil")
	}
	line, err := GetLineString([]uint64{1, 2}, d, CommonItemLookups{})
	if err != nil || len(line) < 2 {
		t.Fatalf("road line = %v %v", line, err)
	}
	reverse, err := GetLineString([]uint64{2, 1}, d, CommonItemLookups{})
	if err != nil || len(reverse) < 2 {
		t.Fatalf("reverse line = %v %v", reverse, err)
	}
	if got := RoadLineString(d.Nodes[1], d.Nodes[2], d.Roads[10]); len(got) != len(line) {
		t.Fatal("RoadLineString mismatch")
	}
	if got := LineOffset(line, 0); len(got) != len(line) {
		t.Fatal("zero offset")
	}
	if got := LineOffset(line, 3); len(got) != len(line) {
		t.Fatal("offset")
	}
	if got := reversePositions([]geom.Position{{1, 2}, {3, 4}}); got[0] != (geom.Position{3, 4}) {
		t.Fatalf("reverse = %v", got)
	}
	if dist2(geom.Position{0, 0}, geom.Position{3, 4}) != 25 {
		t.Fatal("dist2")
	}

	// Company edge.
	d.Nodes[3] = &mapdata.Node{UID: 3, X: 10, Y: 10, ForwardItemUID: 20}
	d.Nodes[4] = &mapdata.Node{UID: 4, X: 20, Y: 20, ForwardItemUID: 20}
	d.Companies[20] = &mapdata.Company{UID: 20}
	if got, err := GetLineString([]uint64{3, 4}, d, CommonItemLookups{}); err != nil || len(got) != 2 {
		t.Fatalf("company line = %v %v", got, err)
	}

	// Prefab edge, missing description and present.
	d.Nodes[5] = &mapdata.Node{UID: 5, ForwardItemUID: 30}
	d.Nodes[6] = &mapdata.Node{UID: 6, X: 50, Y: 50, BackwardItemUID: 30}
	d.Prefabs[30] = &mapdata.Prefab{UID: 30, Token: "prefab"}
	if _, err := GetLineString([]uint64{5, 6}, d, CommonItemLookups{}); err == nil {
		t.Fatal("missing prefab desc = nil")
	}
	d.PrefabDescriptions["prefab"] = &mapdata.PrefabDescription{Token: "prefab"}
	if got, err := GetLineString([]uint64{5, 6}, d, CommonItemLookups{}); err != nil || len(got) < 2 {
		t.Fatalf("prefab line = %v %v", got, err)
	}

	// Ferry without and with intermediate points, both orientations.
	f := &mapdata.Ferry{Token: "ferry", UID: 40}
	d.Nodes[7] = &mapdata.Node{UID: 7, ForwardItemUID: 40}
	d.Nodes[8] = &mapdata.Node{UID: 8, X: 100, Y: 0, ForwardItemUID: 41}
	look := CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{40: f}}
	if got, err := GetLineString([]uint64{7, 8}, d, look); err != nil || len(got) != 2 {
		t.Fatalf("straight ferry = %v %v", got, err)
	}
	f.Connections = []mapdata.FerryConnection{{IntermediatePoints: []geom.Position{{10, 0}, {50, 10}, {90, 0}}}}
	if got, err := GetLineString([]uint64{7, 8}, d, look); err != nil || len(got) < 4 {
		t.Fatalf("ferry spline = %v %v", got, err)
	}
	f.Token = FerryTravemundeToken
	if got := ferryLineString(d.Nodes[8], d.Nodes[7], f, look); len(got) < 4 {
		t.Fatalf("reverse ferry = %v", got)
	}
	f.Token = "ferry"
	f.Connections[0].IntermediatePoints = []geom.Position{FerryTroublesomePoint, {50, 10}, {90, 0}}
	if got := ferryLineString(d.Nodes[7], d.Nodes[8], f, look); len(got) < 3 {
		t.Fatalf("troublesome ferry = %v", got)
	}
}

func TestPointIndexAndRouteKeyHelpers(t *testing.T) {
	idx := NewPointIndex([]Point{{0, 0}, {1, 1}, {2, 2}})
	if _, err := idx.FindAll(0, 0, 0, 1, nil); err == nil {
		t.Fatal("zero radius accepted")
	}
	if _, err := idx.FindAll(0, 0, 5, 0, nil); err == nil {
		t.Fatal("zero max accepted")
	}
	got, err := idx.FindAll(0, 0, 5, 2, func(p Point) bool { return p.X > 0 })
	if err != nil || len(got) == 0 {
		t.Fatalf("FindAll = %v %v", got, err)
	}
	if p, ok := idx.FindClosest(0, 0, 0, nil); !ok || p.X != 0 {
		t.Fatalf("closest no radius = %v %v", p, ok)
	}
	if p, ok := idx.FindClosest(5, 5, 1, nil); ok || p.X != 0 {
		t.Fatalf("closest out of radius = %v %v", p, ok)
	}
	if p, ok := idx.FindClosest(0, 0, 5, func(p Point) bool { return p.X == 1 }); !ok || p.X != 1 {
		t.Fatalf("closest filtered = %v %v", p, ok)
	}
	if _, err := DefaultRouteKeyCodec.Create(1, 2, "sideways", ModeFastest, MapUSA); err == nil {
		t.Fatal("bad direction accepted")
	}
	if _, err := DefaultRouteKeyCodec.Create(1, 2, DirectionForward, "warp", MapUSA); err == nil {
		t.Fatal("bad mode accepted")
	}
	if _, err := DefaultRouteKeyCodec.Create(1, 2, DirectionForward, ModeFastest, "moon"); err == nil {
		t.Fatal("bad map accepted")
	}
	key, err := DefaultRouteKeyCodec.Create(1, 2, DirectionForward, ModeFastest, MapUSA)
	if err != nil || key != "1-2-forward-fastest-usa" {
		t.Fatalf("key = %q %v", key, err)
	}
	if parsed, err := DefaultRouteKeyCodec.Parse(key); err != nil || parsed.StartNodeUID != 1 || parsed.EndNodeUID != 2 {
		t.Fatalf("parse = %+v %v", parsed, err)
	}
	if _, err := DefaultRouteKeyCodec.AssertValid(key); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "1-2", "z-2-forward-fastest-usa", "-2-forward-fastest-usa", "1-2-up-fastest-usa", "1-2-forward-fastest-moon"} {
		if _, err := DefaultRouteKeyCodec.Parse(bad); err == nil {
			t.Errorf("Parse(%q) = nil", bad)
		}
		if _, err := DefaultRouteKeyCodec.AssertValid(bad); err == nil {
			t.Errorf("AssertValid(%q) = nil", bad)
		}
	}
	if guardsAllowed(RoutingContext{}, 1) != true || guardsAllowed(RoutingContext{EnabledDlcGuards: map[int]bool{1: false}}, 1) {
		t.Fatal("guardsAllowed")
	}
	ctx := RoutingContext{NodeLUT: map[uint64]geom.Position{1: {0, 0}, 2: {3, 4}}}
	if heuristic(ModeFastest, ctx, 1, 2) != 0 || heuristic(ModeShortest, ctx, 1, 2) != 5 || heuristic(ModeShortest, ctx, 1, 99) != 0 {
		t.Fatal("heuristic")
	}
	if edgeCost(ModeFastest, &mapdata.Neighbor{Duration: 2, Distance: 10}) != 2 || edgeCost(ModeShortest, &mapdata.Neighbor{Duration: 2, Distance: 10}) != 10 || edgeCost(ModeSmallRoads, &mapdata.Neighbor{Distance: 10, IsOneLaneRoad: true}) != 10 || edgeCost(ModeSmallRoads, &mapdata.Neighbor{Distance: 10}) != 100 {
		t.Fatal("edgeCost")
	}
	q := &routeQueue{}
	h1 := &routeItem{f: 2, state: routeState{uid: 2}, seq: 1}
	h2 := &routeItem{f: 1, state: routeState{uid: 1}, seq: 2}
	h3 := &routeItem{f: 1, state: routeState{uid: 1}, seq: 3}
	q.Push(h1)
	q.Push(h2)
	q.Push(h3)
	if !q.Less(1, 0) || !q.Less(2, 0) || q.Less(0, 2) {
		t.Fatal("routeQueue.Less")
	}
	ns := []*mapdata.Neighbor{{NodeUID: 2}, {NodeUID: 1}}
	SortNeighbors(ns)
	if ns[0].NodeUID != 1 {
		t.Fatal("SortNeighbors")
	}
}
