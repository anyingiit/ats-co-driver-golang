package maplibs

import (
	"math"
	"testing"

	"ats-co-driver/internal/libs/geom"
	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

type g03Neighbor struct {
	NodeUID       string  `json:"nodeUid"`
	Distance      float64 `json:"distance"`
	Duration      float64 `json:"duration"`
	Direction     string  `json:"direction"`
	DlcGuard      int     `json:"dlcGuard"`
	IsOneLaneRoad bool    `json:"isOneLaneRoad"`
	IsFerry       bool    `json:"isFerry"`
}

type g03Node struct {
	UID      string        `json:"uid"`
	Forward  []g03Neighbor `json:"forward"`
	Backward []g03Neighbor `json:"backward"`
}

type g03Graph struct {
	Nodes []g03Node `json:"nodes"`
}

type g03Case struct {
	Label    string        `json:"label"`
	Key      string        `json:"key"`
	Success  bool          `json:"success"`
	Distance float64       `json:"distance"`
	Duration float64       `json:"duration"`
	Score    float64       `json:"score"`
	Route    []g03Neighbor `json:"route"`
	Context  struct {
		EnabledDlcGuards []int  `json:"enabledDlcGuards"`
		Graph            string `json:"graph"`
		Map              string `json:"map"`
	} `json:"context"`
	NumIters int `json:"numIters"`
}

type g03Doc struct {
	Schema        string              `json:"$schema"`
	Graph         g03Graph            `json:"graph"`
	GraphVariants map[string]g03Graph `json:"graphVariants"`
	NodeLUT       []struct {
		UID string  `json:"uid"`
		X   float64 `json:"x"`
		Y   float64 `json:"y"`
	} `json:"nodeLUT"`
	Cases []g03Case `json:"cases"`
}

func loadG03(t *testing.T) g03Doc {
	t.Helper()
	var doc g03Doc
	loadGolden(t, "G-03/routing-vectors.json", &doc)
	if doc.GraphVariants == nil {
		t.Fatal("G-03 v1.1 missing graphVariants")
	}
	return doc
}

func g03CaseByLabel(t *testing.T, doc g03Doc, label string) g03Case {
	t.Helper()
	for _, c := range doc.Cases {
		if c.Label == label {
			return c
		}
	}
	t.Fatalf("G-03 case %q not found", label)
	return g03Case{}
}

func g03Context(t *testing.T, doc g03Doc, variant string, guards []int) libsmap.RoutingContext {
	t.Helper()
	g := doc.GraphVariants[variant]
	if variant == "" {
		g = doc.Graph
	}
	graph := make(map[uint64]*mapdata.GraphNode, len(g.Nodes))
	for _, n := range g.Nodes {
		uid := uintFromHex(t, n.UID)
		gn := &mapdata.GraphNode{UID: uid}
		for _, e := range n.Forward {
			gn.Neighbors.Forward = append(gn.Neighbors.Forward, &mapdata.Neighbor{
				NodeUID: uintFromHex(t, e.NodeUID), Distance: e.Distance, Duration: e.Duration,
				Direction: e.Direction, DlcGuard: e.DlcGuard, IsOneLaneRoad: e.IsOneLaneRoad, IsFerry: e.IsFerry,
			})
		}
		for _, e := range n.Backward {
			gn.Neighbors.Backward = append(gn.Neighbors.Backward, &mapdata.Neighbor{
				NodeUID: uintFromHex(t, e.NodeUID), Distance: e.Distance, Duration: e.Duration,
				Direction: e.Direction, DlcGuard: e.DlcGuard, IsOneLaneRoad: e.IsOneLaneRoad, IsFerry: e.IsFerry,
			})
		}
		graph[uid] = gn
	}
	lut := make(map[uint64]geom.Position, len(doc.NodeLUT))
	for _, p := range doc.NodeLUT {
		lut[uintFromHex(t, p.UID)] = geom.Position{p.X, p.Y}
	}
	enabled := map[int]bool{}
	for _, guard := range guards {
		enabled[guard] = true
	}
	return libsmap.RoutingContext{NodeLUT: lut, Graph: graph, EnabledDlcGuards: enabled, Map: libsmap.MapUSA}
}

func assertRouteNodes(t *testing.T, label string, got []*mapdata.Neighbor, want []g03Neighbor) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: route length %d want %d", label, len(got), len(want))
	}
	for i := range want {
		if got[i].NodeUID != uintFromHex(t, want[i].NodeUID) {
			t.Fatalf("%s[%d]: node %x want %s", label, i, got[i].NodeUID, want[i].NodeUID)
		}
		if math.Abs(got[i].Distance-want[i].Distance) > 1e-9 || math.Abs(got[i].Duration-want[i].Duration) > 1e-9 {
			t.Fatalf("%s[%d]: distance/duration %v/%v want %v/%v", label, i, got[i].Distance, got[i].Duration, want[i].Distance, want[i].Duration)
		}
		if got[i].Direction != want[i].Direction || got[i].DlcGuard != want[i].DlcGuard {
			t.Fatalf("%s[%d]: direction/guard %s/%d want %s/%d", label, i, got[i].Direction, got[i].DlcGuard, want[i].Direction, want[i].DlcGuard)
		}
	}
}

// REQ: REQ-NAV-001
func TestGoTestLibs_Map_Routing_RouteKeyCodec(t *testing.T) {
	codec := libsmap.DefaultRouteKeyCodec
	key, err := codec.Create(0x1001, 0x1004, libsmap.DirectionForward, libsmap.ModeFastest, libsmap.MapUSA)
	if err != nil {
		t.Fatal(err)
	}
	if key != "1001-1004-forward-fastest-usa" {
		t.Fatalf("key=%q", key)
	}
	parsed, err := codec.Parse(key)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.StartNodeUID != 0x1001 || parsed.EndNodeUID != 0x1004 || parsed.Direction != libsmap.DirectionForward ||
		parsed.Mode != libsmap.ModeFastest || parsed.Map != libsmap.MapUSA {
		t.Fatalf("parsed=%+v", parsed)
	}
	if got, err := codec.AssertValid(key); err != nil || got != key {
		t.Fatalf("AssertValid=%q,%v", got, err)
	}
	for _, bad := range []string{
		"1001-1004-forward-fastest",           // too few segments
		"1001-1004-up-fastest-usa",            // bad direction
		"1001-1004-forward-eco-usa",           // bad mode
		"1001-1004-forward-fastest-mars",      // bad map
		"1001-1004-forward-fastest-usa-extra", // too many segments
		"1001-1004-forward-fastest-USA",       // uppercase map
		"0x1001-1004-forward-fastest-usa",     // non-hex
	} {
		if _, err := codec.Parse(bad); err == nil {
			t.Fatalf("Parse(%q) succeeded, want error", bad)
		}
	}
}

// REQ: REQ-NAV-002, ADR-023
func TestGoTestLibs_Map_Routing_FindRouteModes(t *testing.T) {
	doc := loadG03(t)
	for _, label := range []string{
		"fastest via C (duration <= shortest)",
		"shortest via B",
		"smallRoads prefers one-lane B",
	} {
		c := g03CaseByLabel(t, doc, label)
		ctx := g03Context(t, doc, c.Context.Graph, c.Context.EnabledDlcGuards)
		raw, err := libsmap.FindRouteFromKey(c.Key, ctx)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if !raw.Success {
			t.Fatalf("%s: expected success", label)
		}
		requireFloat(t, label+" distance", raw.Distance, c.Distance, 1e-9)
		requireFloat(t, label+" duration", raw.Duration, c.Duration, 1e-9)
		requireFloat(t, label+" score", raw.Score, c.Score, 1e-9)
		assertRouteNodes(t, label, raw.Route, c.Route)
	}
}

// REQ: REQ-NAV-002
func TestGoTestLibs_Map_Routing_DlcGuardFilter(t *testing.T) {
	doc := loadG03(t)
	blocked := g03CaseByLabel(t, doc, "guard-filtered edge blocked")
	ctxBlocked := g03Context(t, doc, blocked.Context.Graph, blocked.Context.EnabledDlcGuards)
	rawBlocked, err := libsmap.FindRouteFromKey(blocked.Key, ctxBlocked)
	if err != nil {
		t.Fatal(err)
	}
	if rawBlocked.Success {
		t.Fatal("guard-filtered edge must be unreachable")
	}
	allowed := g03CaseByLabel(t, doc, "guard allowed")
	ctxAllowed := g03Context(t, doc, allowed.Context.Graph, allowed.Context.EnabledDlcGuards)
	rawAllowed, err := libsmap.FindRouteFromKey(allowed.Key, ctxAllowed)
	if err != nil {
		t.Fatal(err)
	}
	if !rawAllowed.Success {
		t.Fatal("guard allowed route must succeed")
	}
	requireFloat(t, "allowed distance", rawAllowed.Distance, allowed.Distance, 1e-9)
	requireFloat(t, "allowed duration", rawAllowed.Duration, allowed.Duration, 1e-9)
	assertRouteNodes(t, "guard allowed", rawAllowed.Route, allowed.Route)
	if len(rawAllowed.Route) != 2 || rawAllowed.Route[1].DlcGuard != 99 {
		t.Fatalf("allowed route must traverse guard 99 edge: %+v", rawAllowed.Route)
	}
}

// REQ: REQ-NAV-002
func TestGoTestLibs_Map_Routing_SmallRoadsWeight(t *testing.T) {
	doc := loadG03(t)
	c := g03CaseByLabel(t, doc, "smallRoads prefers one-lane B")
	ctx := g03Context(t, doc, c.Context.Graph, c.Context.EnabledDlcGuards)
	raw, err := libsmap.FindRouteFromKey(c.Key, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !raw.Success {
		t.Fatal("smallRoads route must succeed")
	}
	// A->B is not one-lane (distance*10=1000), B->D is one-lane (100) => 1100.
	requireFloat(t, "smallRoads score", raw.Score, 1100, 1e-9)
	requireFloat(t, "smallRoads distance", raw.Distance, 200, 1e-9)
	requireFloat(t, "smallRoads duration", raw.Duration, 20, 1e-9)
	assertRouteNodes(t, "smallRoads", raw.Route, c.Route)
}
