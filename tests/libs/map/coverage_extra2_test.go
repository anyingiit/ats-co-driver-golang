package maplibs

import (
	"testing"

	"ats-co-driver/internal/libs/geom"
	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

// TestGoTestLibs_Map_Coverage_PrefabLoaders covers the prefab item/description
// JSON loaders including uid parsing, ferry links and nav-curve decoding.
func TestGoTestLibs_Map_Coverage_PrefabLoaders(t *testing.T) {
	item, err := libsmap.LoadPrefabItemJSON([]byte(`{
		"uid":"ff","token":"t","nodeUids":["1","2"],"originNodeIndex":1,
		"x":1,"y":2,"hidden":true,"ferryLinkUid":"3"
	}`))
	if err != nil {
		t.Fatalf("LoadPrefabItemJSON: %v", err)
	}
	if item.UID != 0xff || item.Token != "t" || len(item.NodeUIDs) != 2 || item.NodeUIDs[0] != 1 || item.NodeUIDs[1] != 2 {
		t.Fatalf("item = %+v", item)
	}
	if item.FerryLinkUID == nil || *item.FerryLinkUID != 3 {
		t.Fatalf("ferry link uid = %v", item.FerryLinkUID)
	}
	empty, err := libsmap.LoadPrefabItemJSON([]byte(`{"token":"empty"}`))
	if err != nil || empty.UID != 0 || empty.FerryLinkUID != nil {
		t.Fatalf("empty uid item = %+v,%v", empty, err)
	}
	if _, err := libsmap.LoadPrefabItemJSON([]byte("{")); err == nil {
		t.Fatal("invalid prefab item JSON must error")
	}
	if r := covRecover(t, "bad prefab uid", func() { libsmap.LoadPrefabItemJSON([]byte(`{"uid":"ZZ"}`)) }); r == nil {
		t.Fatal("invalid uid must panic")
	}

	desc, err := libsmap.LoadPrefabDescriptionJSON("cov", []byte(`{
		"token":"cov","path":"/tmp/cov",
		"nodes":[{"X":10,"Y":20,"Z":30,"Rotation":0.5,"inputLanes":[0],"outputLanes":[1,2]}],
		"mapPoints":[{"X":1,"Y":2,"neighbors":[1],"type":"road","lanesLeft":"2","lanesRight":3,"offset":0.5,"color":1,"roadOver":1}],
		"navCurves":[{"start":{"X":0,"Y":0,"Rotation":0},"end":{"X":1,"Y":0,"Rotation":0},
			"prevLines":[0],"nextLines":[1],"semaphoreId":7,"trafficRule":"rule_a"}]
	}`))
	if err != nil {
		t.Fatalf("LoadPrefabDescriptionJSON: %v", err)
	}
	if len(desc.Nodes) != 1 || desc.Nodes[0].X != 10 || desc.Nodes[0].Z != 30 || len(desc.Nodes[0].OutputLanes) != 2 {
		t.Fatalf("desc nodes = %+v", desc.Nodes)
	}
	if len(desc.MapPoints) != 1 || desc.MapPoints[0].LanesLeft != "2" {
		t.Fatalf("desc map points = %+v", desc.MapPoints)
	}
	if len(desc.NavCurves) != 1 || desc.NavCurves[0].SemaphoreID == nil || *desc.NavCurves[0].SemaphoreID != 7 ||
		desc.NavCurves[0].TrafficRule == nil || *desc.NavCurves[0].TrafficRule != "rule_a" {
		t.Fatalf("desc nav curves = %+v", desc.NavCurves)
	}
	if _, err := libsmap.LoadPrefabDescriptionJSON("cov", []byte("{")); err == nil {
		t.Fatal("invalid prefab description JSON must error")
	}
}

// TestGoTestLibs_Map_Coverage_RoadStringChains covers greedy segment chain
// joining, the no-neighbour fallback, lane-mismatch splits and V-junction
// detection with polygon grouping.
func TestGoTestLibs_Map_Coverage_RoadStringChains(t *testing.T) {
	inLanes := func(v any) any { return v }
	road := func(x float64, neighbors []int, left, right any, offset float64) mapdata.MapPoint {
		return mapdata.MapPoint{X: x, Type: "road", Neighbors: neighbors, LanesLeft: inLanes(left), LanesRight: inLanes(right), Offset: offset}
	}

	// Greedy chain over three chained segments.
	desc := &mapdata.PrefabDescription{MapPoints: []mapdata.MapPoint{
		road(0, []int{1}, "2", 2.0, 0),
		road(1, []int{2}, "2", 2.0, 0),
		road(2, []int{1, 3}, "2", 2.0, 0),
		road(3, []int{2}, "2", 2.0, 0),
	}}
	rs, _, _ := libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 1 || len(rs[0].Points) != 4 {
		t.Fatalf("chained road strings = %+v", rs)
	}
	if rs[0].SNC != 1 || rs[0].ENC != 1 {
		t.Fatalf("chained SNC/ENC = %d/%d", rs[0].SNC, rs[0].ENC)
	}

	// Candidate segment whose j endpoint matches the chain tail.
	desc = &mapdata.PrefabDescription{MapPoints: []mapdata.MapPoint{
		road(0, []int{2}, "2", 2.0, 0),
		road(1, []int{2}, "2", 2.0, 0),
		road(2, nil, "2", 2.0, 0),
	}}
	rs, _, _ = libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 1 || len(rs[0].Points) != 3 {
		t.Fatalf("reversed candidate road strings = %+v", rs)
	}

	// Unrelated candidate (default branch) before the next chain segment.
	desc = &mapdata.PrefabDescription{MapPoints: []mapdata.MapPoint{
		road(0, []int{1}, "2", 2.0, 0),
		road(1, []int{4}, "2", 2.0, 0),
		road(2, []int{3}, "2", 2.0, 0),
		road(3, nil, "2", 2.0, 0),
		road(4, []int{5}, "2", 2.0, 0),
		road(5, nil, "2", 2.0, 0),
	}}
	rs, _, _ = libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 2 {
		t.Fatalf("branchy road strings = %d want 2", len(rs))
	}
	if len(rs[0].Points) != 4 || len(rs[1].Points) != 2 {
		t.Fatalf("branchy chain lengths = %d/%d", len(rs[0].Points), len(rs[1].Points))
	}

	// Lane mismatch breaks the chain and skips a candidate point.
	desc = &mapdata.PrefabDescription{MapPoints: []mapdata.MapPoint{
		road(0, []int{1}, "2", 2.0, 0),
		road(1, []int{2}, "9", 9.0, 0),
		road(2, []int{3}, "9", 9.0, 0),
		road(3, nil, "2", 2.0, 0),
	}}
	rs, _, _ = libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 3 {
		t.Fatalf("lane split road strings = %d want 3", len(rs))
	}

	// No neighbour information: consecutive fallback segments plus toNumberOrAuto
	// string/float/bool inputs.
	desc = &mapdata.PrefabDescription{MapPoints: []mapdata.MapPoint{
		road(0, nil, "2", float64(2), 0),
		road(1, nil, true, nil, 0),
		road(2, nil, "auto", "auto", 0),
	}}
	rs, _, _ = libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 2 {
		t.Fatalf("fallback road strings = %d want 2", len(rs))
	}

	// V-junction: two road strings over three road points, three desc nodes and
	// exactly one non-zero offset. Polygons group by colour z-index.
	desc = &mapdata.PrefabDescription{
		Nodes: []mapdata.DescNode{{X: 0}, {X: 1}, {X: 2}},
		MapPoints: []mapdata.MapPoint{
			road(0, nil, "1", 1.0, 5),
			road(1, nil, "2", 2.0, 0),
			road(2, nil, "2", 2.0, 0),
			{X: 10, Y: 10, Type: "poly", Color: 0},
			{X: 11, Y: 11, Type: "poly", Color: 0},
			{X: 12, Y: 12, Type: "poly", Color: 2, RoadOver: 1},
		},
	}
	rs, polys, vj := libsmap.ToRoadStringsAndPolygons(desc)
	if len(rs) != 2 || !vj {
		t.Fatalf("V junction = %d road strings, vj=%v", len(rs), vj)
	}
	if len(polys) != 2 || len(polys[0].Points) != 2 || polys[1].ZIndex != 12 {
		t.Fatalf("polygons = %+v", polys)
	}
}

// covLaneDesc builds a description whose curve graph has semaphore/traffic
// annotations, valid endings and a dead-end input lane.
func covLaneDesc() *mapdata.PrefabDescription {
	sem := 7
	rule := "rule_a"
	return &mapdata.PrefabDescription{
		Nodes: []mapdata.DescNode{
			{X: 0, Y: 0, InputLanes: []int{0, -1, 99}, OutputLanes: []int{1, 2}},
			{X: 10, Y: 0, InputLanes: []int{3}, OutputLanes: []int{4}},
		},
		NavCurves: []mapdata.NavCurve{
			{StartX: 0, StartY: 0, EndX: 10, EndY: 0, NextLines: []int{1, 2}, SemaphoreID: &sem, TrafficRule: &rule},
			{StartX: 10, StartY: 0, EndX: 20, EndY: 5, SemaphoreID: &sem},
			{StartX: 10, StartY: 0, EndX: 20, EndY: -5},
			{StartX: 0, StartY: 0, EndX: 5, EndY: 5},
		},
	}
}

// TestGoTestLibs_Map_Coverage_LaneInfoWalkCurves covers CalculateLaneInfo path
// walking: invalid input lanes, annotated curves, ending targets and dead ends.
func TestGoTestLibs_Map_Coverage_LaneInfoWalkCurves(t *testing.T) {
	desc := covLaneDesc()
	info := libsmap.CalculateLaneInfo(desc)
	if len(info) != 2 {
		t.Fatalf("lane info nodes = %d want 2", len(info))
	}
	nodeLanes := info[0]
	if len(nodeLanes) != 1 {
		t.Fatalf("node 0 lanes = %d want 1", len(nodeLanes))
	}
	if len(nodeLanes[0].Branches) != 2 {
		t.Fatalf("node 0 branches = %d want 2", len(nodeLanes[0].Branches))
	}
	branch := nodeLanes[0].Branches[0]
	if len(branch.Semaphores) != 2 || branch.Semaphores[0].SemaphoreID != 7 || branch.Semaphores[1].CurveIndex != 1 {
		t.Fatalf("semaphores = %+v", branch.Semaphores)
	}
	if len(branch.TrafficRules) != 1 || branch.TrafficRules[0].Rule != "rule_a" {
		t.Fatalf("traffic rules = %+v", branch.TrafficRules)
	}
	if branch.TargetNodeIndex != 0 {
		t.Fatalf("target node index = %d want 0", branch.TargetNodeIndex)
	}
	if len(info[1]) != 1 || len(info[1][0].Branches) != 0 {
		t.Fatalf("dead-end input lane must produce an empty lane: %+v", info[1])
	}
}

// TestGoTestLibs_Map_Coverage_NodeConnections covers unique target de-duplication
// and invalid input lanes in CalculateNodeConnections.
func TestGoTestLibs_Map_Coverage_NodeConnections(t *testing.T) {
	desc := covLaneDesc()
	conns := libsmap.CalculateNodeConnections(desc)
	if got := conns[0]; len(got) != 1 || got[0] != 0 {
		t.Fatalf("node 0 connections = %v want [0]", got)
	}
	if len(conns[1]) != 0 {
		t.Fatalf("node 1 connections = %v want none", conns[1])
	}
}

// TestGoTestLibs_Map_Coverage_RoutingGraphEdges covers routing error branches,
// nil DLC guard contexts, stale queue entries, missing graph nodes, direction
// fallback and neighbour sorting.
func TestGoTestLibs_Map_Coverage_RoutingGraphEdges(t *testing.T) {
	// Missing start/end node.
	graph := map[uint64]*mapdata.GraphNode{1: {UID: 1}}
	if _, err := libsmap.FindRouteFromKey("1-2-forward-fastest-usa", libsmap.RoutingContext{Graph: graph}); err == nil {
		t.Fatal("missing end node must error")
	}
	if _, err := libsmap.FindRouteFromKey("bad-key", libsmap.RoutingContext{Graph: graph}); err == nil {
		t.Fatal("bad route key must error")
	}

	// Simple forward route with nil DLC guard table (all guards allowed).
	simple := map[uint64]*mapdata.GraphNode{
		1: {UID: 1, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{
			{NodeUID: 2, Distance: 1, Duration: 1, Direction: "forward", DlcGuard: 42},
		}}},
		2: {UID: 2},
	}
	raw, err := libsmap.FindRouteFromKey("1-2-forward-fastest-usa", libsmap.RoutingContext{Graph: simple})
	if err != nil || !raw.Success {
		t.Fatalf("nil guard route = %+v,%v", raw, err)
	}
	if _, err := libsmap.FindRouteFromKey("1-2-forward-fastest-europe", libsmap.RoutingContext{Graph: simple, Map: libsmap.MapUSA}); err == nil {
		t.Fatal("route key map mismatch must error")
	}
	// Shortest mode without a node LUT must fall back to a zero heuristic.
	raw, err = libsmap.FindRouteFromKey("1-2-forward-shortest-usa", libsmap.RoutingContext{Graph: simple})
	if err != nil || !raw.Success {
		t.Fatalf("shortest route without LUT = %+v,%v", raw, err)
	}

	// Branchy graph: stale heap entry, missing neighbour node, empty direction
	// fallback and two equal-weight states with the same uid.
	branchy := map[uint64]*mapdata.GraphNode{
		1: {UID: 1, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{
			{NodeUID: 2, Distance: 5, Duration: 5, Direction: "forward"},
			{NodeUID: 2, Distance: 1, Duration: 1, Direction: "forward"},
			{NodeUID: 3, Distance: 1, Duration: 1, Direction: ""},
			{NodeUID: 2, Distance: 1, Duration: 1, Direction: "backward"},
		}}},
		2: {UID: 2},
		9: {UID: 9},
	}
	raw, err = libsmap.FindRouteFromKey("1-9-forward-fastest-usa", libsmap.RoutingContext{Graph: branchy})
	if err != nil {
		t.Fatalf("branchy route: %v", err)
	}
	if raw.Success {
		t.Fatalf("branchy route must not reach the isolated goal: %+v", raw)
	}

	// Backward traversal uses the backward neighbour list.
	back := map[uint64]*mapdata.GraphNode{
		1: {UID: 1},
		2: {UID: 2, Neighbors: mapdata.Neighbors{Backward: []*mapdata.Neighbor{
			{NodeUID: 1, Distance: 2, Duration: 3, Direction: "backward"},
		}}},
	}
	raw, err = libsmap.FindRouteFromKey("2-1-backward-fastest-usa", libsmap.RoutingContext{Graph: back})
	if err != nil || !raw.Success || len(raw.Route) != 2 {
		t.Fatalf("backward route = %+v,%v", raw, err)
	}

	ns := []*mapdata.Neighbor{{NodeUID: 3}, {NodeUID: 1}, {NodeUID: 2}}
	libsmap.SortNeighbors(ns)
	for i, want := range []uint64{1, 2, 3} {
		if ns[i].NodeUID != want {
			t.Fatalf("sorted neighbours = %v", ns)
		}
	}

	// Direct helper coverage for a point in the UK sector round trip.
	if !libsmap.IsEts2UK(-8*4000-1, -2*4000-1) {
		t.Fatal("UK sector predicate")
	}
	_ = geom.Position{}
}
