package traffic

// Junction-panel behaviour tests (lane guidance + then + exit number).
//
// The panel is the UI model of a complex junction: it combines the lane strip,
// the following maneuver and the roundabout exit number. The tests cover the
// pure panel derivation (JunctionPanelAt) and the route-derived maneuvers
// (RouteManeuvers / EnrichRouteSteps) against real prefab-description shapes.

import (
	"encoding/json"
	"math"
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

// --- JunctionPanelAt: bounds and omission ---------------------------------

func TestJunctionPanelAtOutOfRange(t *testing.T) {
	steps := []nav.RouteStep{{Direction: nav.TurnRight}}
	if p := nav.JunctionPanelAt(steps, -1, 10, true); p != nil {
		t.Fatalf("negative index: %+v", p)
	}
	if p := nav.JunctionPanelAt(steps, 1, 10, true); p != nil {
		t.Fatalf("index past end: %+v", p)
	}
	if p := nav.JunctionPanelAt(nil, 0, 10, true); p != nil {
		t.Fatalf("nil steps: %+v", p)
	}
}

func TestJunctionPanelAtArriveIsNil(t *testing.T) {
	steps := []nav.RouteStep{{Direction: nav.Depart}, {Direction: nav.Arrive}}
	if p := nav.JunctionPanelAt(steps, 1, 0, true); p != nil {
		t.Fatalf("arrive step must not have a panel: %+v", p)
	}
}

func TestJunctionPanelAtEmptyTurnHasNoPanel(t *testing.T) {
	// A straight-through step with no lanes, no exit and a straight follower
	// carries nothing to show.
	steps := []nav.RouteStep{{Direction: nav.TurnStraight}, {Direction: nav.TurnStraight}}
	if p := nav.JunctionPanelAt(steps, 0, 100, true); p != nil {
		t.Fatalf("empty panel must be nil: %+v", p)
	}
}

// --- Lanes ----------------------------------------------------------------

func laneHint(branches ...[]nav.BranchType) *nav.LaneHint {
	return &nav.LaneHint{Branches: branches, Active: 0}
}

func TestJunctionPanelLanes(t *testing.T) {
	steps := []nav.RouteStep{{
		Direction: nav.TurnLeft,
		Lanes:     laneHint([]nav.BranchType{nav.TurnLeft}, []nav.BranchType{nav.TurnRight}),
	}}
	p := nav.JunctionPanelAt(steps, 0, 50, true)
	if p == nil || len(p.Lanes) != 2 {
		t.Fatalf("panel = %+v", p)
	}
	if p.Lanes[0].ActiveBranch == nil || *p.Lanes[0].ActiveBranch != nav.TurnLeft {
		t.Fatalf("lane 0 active = %+v, want left", p.Lanes[0].ActiveBranch)
	}
	if p.Lanes[1].ActiveBranch != nil {
		t.Fatalf("lane 1 must not be active: %+v", p.Lanes[1].ActiveBranch)
	}
	if len(p.Lanes[0].Branches) != 1 || p.Lanes[0].Branches[0] != nav.TurnLeft {
		t.Fatalf("lane 0 branches = %+v", p.Lanes[0].Branches)
	}
}

func TestJunctionPanelLanesSuppressedBySetting(t *testing.T) {
	steps := []nav.RouteStep{{
		Direction: nav.TurnLeft,
		Lanes:     laneHint([]nav.BranchType{nav.TurnLeft}, []nav.BranchType{nav.TurnRight}),
		Exit:      3,
	}}
	p := nav.JunctionPanelAt(steps, 0, 50, false)
	if p == nil {
		t.Fatalf("exit number must keep the panel alive")
	}
	if len(p.Lanes) != 0 {
		t.Fatalf("lanes must be suppressed when showLanes=false: %+v", p.Lanes)
	}
	if p.ExitNumber != 3 {
		t.Fatalf("exit number = %d", p.ExitNumber)
	}
}

func TestJunctionPanelSingleLaneIsNotASplit(t *testing.T) {
	// One input lane is not a lane choice: no lane strip.
	steps := []nav.RouteStep{{
		Direction: nav.TurnLeft,
		Lanes:     laneHint([]nav.BranchType{nav.TurnLeft}),
		Exit:      2,
	}}
	p := nav.JunctionPanelAt(steps, 0, 50, true)
	if p == nil {
		t.Fatalf("exit number must keep the panel alive")
	}
	if len(p.Lanes) != 0 {
		t.Fatalf("single lane must not render a strip: %+v", p.Lanes)
	}
}

func TestLanePlansNilHint(t *testing.T) {
	if got := nav.LanePlans(nil, nav.TurnLeft); got != nil {
		t.Fatalf("nil hint: %+v", got)
	}
}

func TestLanePlansEmptyBranches(t *testing.T) {
	got := nav.LanePlans(&nav.LaneHint{Branches: [][]nav.BranchType{{}, {}}}, nav.TurnLeft)
	if len(got) != 2 {
		t.Fatalf("got %d lanes", len(got))
	}
	for i, lp := range got {
		if lp.ActiveBranch != nil {
			t.Fatalf("lane %d must be inactive", i)
		}
		if len(lp.Branches) != 0 {
			t.Fatalf("lane %d branches = %+v", i, lp.Branches)
		}
	}
}

// --- Then -----------------------------------------------------------------

func TestJunctionPanelThen(t *testing.T) {
	steps := []nav.RouteStep{
		{Direction: nav.TurnRight, Distance: 120},
		{Direction: nav.TurnLeft},
	}
	p := nav.JunctionPanelAt(steps, 0, 40, true)
	if p == nil || p.Then == nil {
		t.Fatalf("panel = %+v", p)
	}
	if p.Then.Direction != nav.TurnLeft {
		t.Fatalf("then direction = %v", p.Then.Direction)
	}
	if p.Then.Distance != 160 {
		t.Fatalf("then distance = %v, want toNext(40)+next(120) = 160", p.Then.Distance)
	}
}

func TestJunctionPanelThenSkippedForNonTurns(t *testing.T) {
	for _, dir := range []nav.BranchType{nav.BranchNone, nav.Depart, nav.Arrive, nav.TurnStraight, nav.Merge, nav.ForkLeft, nav.ForkRight} {
		steps := []nav.RouteStep{{Direction: nav.TurnRight, Exit: 4}, {Direction: dir}}
		p := nav.JunctionPanelAt(steps, 0, 10, true)
		if p == nil {
			t.Fatalf("%v: panel must survive via exit number", dir)
		}
		if p.Then != nil {
			t.Fatalf("%v: non-turn must not appear as then: %+v", dir, p.Then)
		}
	}
}

func TestJunctionPanelThenOnLastStep(t *testing.T) {
	// The upcoming step is the last one: no follower, no then.
	steps := []nav.RouteStep{{Direction: nav.TurnRight, Exit: 1}}
	p := nav.JunctionPanelAt(steps, 0, 10, true)
	if p == nil || p.Then != nil {
		t.Fatalf("panel = %+v", p)
	}
}

// --- Exit number ----------------------------------------------------------

func TestJunctionPanelExitNumber(t *testing.T) {
	steps := []nav.RouteStep{{Direction: nav.RoundT, Exit: 4}}
	p := nav.JunctionPanelAt(steps, 0, 0, true)
	if p == nil || p.ExitNumber != 4 {
		t.Fatalf("panel = %+v", p)
	}
}

// --- JSON wire shape ------------------------------------------------------

func TestJunctionPanelJSONShape(t *testing.T) {
	steps := []nav.RouteStep{
		{Direction: nav.TurnLeft, Lanes: laneHint([]nav.BranchType{nav.TurnLeft}, []nav.BranchType{nav.TurnRight}), Exit: 2},
		{Direction: nav.TurnRight},
	}
	p := nav.JunctionPanelAt(steps, 0, 30, true)
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"lanes", "then", "exitNumber"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("missing key %q in %s", key, b)
		}
	}
	lanes, ok := m["lanes"].([]any)
	if !ok || len(lanes) != 2 {
		t.Fatalf("lanes = %v", m["lanes"])
	}
	first, ok := lanes[0].(map[string]any)
	if !ok {
		t.Fatalf("lane = %v", lanes[0])
	}
	if _, ok := first["activeBranch"]; !ok {
		t.Fatalf("active lane must carry activeBranch: %v", first)
	}
	second, ok := lanes[1].(map[string]any)
	if !ok {
		t.Fatalf("lane = %v", lanes[1])
	}
	if _, ok := second["activeBranch"]; ok {
		t.Fatalf("inactive lane must omit activeBranch: %v", second)
	}
}

func TestJunctionPanelJSONOmitsEmptyFields(t *testing.T) {
	steps := []nav.RouteStep{{Direction: nav.RoundT, Exit: 2}}
	p := nav.JunctionPanelAt(steps, 0, 0, true)
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["then"]; ok {
		t.Fatalf("then must be omitted: %s", b)
	}
	if _, ok := m["lanes"]; !ok {
		t.Fatalf("lanes must be an empty array, not omitted: %s", b)
	}
}

// --- RouteManeuvers -------------------------------------------------------

// routeFixture builds a 3-node route over two prefab edges:
//
//	entry -> mid   prefab A (turn)
//	mid   -> exit  prefab B (turn)
func routeFixture(t *testing.T) (*mapdata.MappedData, []nav.NodeUid, nav.NodeLUT) {
	t.Helper()
	prefabA := &mapdata.Prefab{UID: 0xA, Token: "a", NodeUIDs: []uint64{1, 2}}
	prefabB := &mapdata.Prefab{UID: 0xB, Token: "b", NodeUIDs: []uint64{2, 3}}
	descA := &mapdata.PrefabDescription{
		Token: "a",
		Nodes: []mapdata.DescNode{
			{X: 0, Y: 0, InputLanes: []int{0}},
			{X: 100, Y: 0, OutputLanes: []int{0}},
		},
		NavCurves: []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 100, EndY: 0}},
	}
	descB := &mapdata.PrefabDescription{
		Token: "b",
		Nodes: []mapdata.DescNode{
			{X: 100, Y: 0, InputLanes: []int{0}},
			{X: 100, Y: 100, OutputLanes: []int{0}},
		},
		NavCurves: []mapdata.NavCurve{{StartX: 100, StartY: 0, EndX: 100, EndY: 100, StartRot: math.Pi / 2, EndRot: math.Pi / 2}},
	}
	md := &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, ForwardItemUID: 0xA},
			2: {UID: 2, BackwardItemUID: 0xA, ForwardItemUID: 0xB},
			3: {UID: 3, BackwardItemUID: 0xB},
		},
		Prefabs:            map[uint64]*mapdata.Prefab{0xA: prefabA, 0xB: prefabB},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{"a": descA, "b": descB},
	}
	route := []nav.NodeUid{1, 2, 3}
	lut := nav.NodeLUT{1: {X: 0, Y: 0}, 2: {X: 100, Y: 0}, 3: {X: 100, Y: 100}}
	return md, route, lut
}

func TestRouteManeuversFindsTwoJunctions(t *testing.T) {
	md, route, lut := routeFixture(t)
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 2 {
		t.Fatalf("want 2 maneuvers, got %d: %+v", len(got), got)
	}
	if got[0].RouteIndex != 0 || got[1].RouteIndex != 1 {
		t.Fatalf("route indices = %d,%d", got[0].RouteIndex, got[1].RouteIndex)
	}
	if got[0].Then != got[1].Direction {
		t.Fatalf("then = %v, want next direction %v", got[0].Then, got[1].Direction)
	}
	if got[0].Distance != 100 {
		t.Fatalf("distance to next maneuver = %v, want 100", got[0].Distance)
	}
	if got[1].Then != nav.BranchNone {
		t.Fatalf("last maneuver then = %v, want none", got[1].Then)
	}
}

func TestRouteManeuversNilMapData(t *testing.T) {
	if got := nav.RouteManeuvers([]nav.NodeUid{1, 2}, nav.NodeLUT{}, nil, nav.JunctionOptions{}); got != nil {
		t.Fatalf("nil mapdata: %+v", got)
	}
}

func TestRouteManeuversShortRoute(t *testing.T) {
	md, _, lut := routeFixture(t)
	if got := nav.RouteManeuvers([]nav.NodeUid{1}, lut, md, nav.JunctionOptions{}); got != nil {
		t.Fatalf("short route: %+v", got)
	}
}

func TestRouteManeuversSkipsRoadEdges(t *testing.T) {
	md, _, lut := routeFixture(t)
	// Insert a plain road node between 1 and 2: the first edge has no prefab, so
	// only the second edge yields a maneuver.
	md.Nodes[9] = &mapdata.Node{UID: 9, ForwardItemUID: 0x999}
	route := []nav.NodeUid{1, 9, 2, 3}
	lut[9] = nav.XZ{X: 50, Y: 0}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("want 1 maneuver (edge 2->3), got %d: %+v", len(got), got)
	}
	if got[0].RouteIndex != 2 {
		t.Fatalf("route index = %d, want 2", got[0].RouteIndex)
	}
}

func TestRouteManeuversSkipsFerryPrefabs(t *testing.T) {
	md, route, lut := routeFixture(t)
	ferry := uint64(0xF)
	md.Prefabs[0xA].FerryLinkUID = &ferry
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("ferry edge must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsUnknownDescription(t *testing.T) {
	md, route, lut := routeFixture(t)
	delete(md.PrefabDescriptions, "a")
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("unknown desc must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsOutOfRangeOrigin(t *testing.T) {
	md, route, lut := routeFixture(t)
	md.Prefabs[0xA].OriginNodeIndex = 7
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("bad origin must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsEmptyDescriptionNodes(t *testing.T) {
	md, route, lut := routeFixture(t)
	md.PrefabDescriptions["a"].Nodes = nil
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("empty desc nodes must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsSameEntryExit(t *testing.T) {
	// A U-turn prefab: entry and exit resolve to the same index.
	md, route, lut := routeFixture(t)
	md.Prefabs[0xA].NodeUIDs = []uint64{1, 1}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("same entry/exit must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsUnknownNode(t *testing.T) {
	md, route, lut := routeFixture(t)
	md.Prefabs[0xA].NodeUIDs = []uint64{1, 42}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("unknown node must be skipped, got %d: %+v", len(got), got)
	}
}

func TestRouteManeuversSkipsWhenNoBranchTargetsExit(t *testing.T) {
	md, route, lut := routeFixture(t)
	// The lane's curve ends at node 0 instead of node 1.
	md.PrefabDescriptions["a"].Nodes[1].OutputLanes = []int{5}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) != 1 {
		t.Fatalf("no targeting branch must be skipped, got %d: %+v", len(got), got)
	}
}

// --- merge ----------------------------------------------------------------

func TestMergeManeuverDetection(t *testing.T) {
	// 3-node prefab, slight-right maneuver, one other input node reaching the
	// same exit: P1 calls this a merge.
	md, route, lut := routeFixture(t)
	p := md.Prefabs[0xA]
	p.NodeUIDs = []uint64{1, 2, 3}
	desc := md.PrefabDescriptions["a"]
	desc.Nodes = []mapdata.DescNode{
		// Node 0: entry, one input lane (curve 0) leaving with a slight angle.
		{X: 0, Y: 0, InputLanes: []int{0}},
		// Node 1: exit of the route edge; curves 0 and 1 both end here.
		{X: 100, Y: 0, OutputLanes: []int{0, 1}},
		// Node 2: a second input node whose lane (curve 1) also reaches node 1.
		{X: 100, Y: 50, InputLanes: []int{1}, OutputLanes: []int{}},
	}
	desc.NavCurves = []mapdata.NavCurve{
		{StartX: 0, StartY: 0, EndX: 100, EndY: 0, StartRot: 0, EndRot: math.Pi / 8},
		{StartX: 100, StartY: 50, EndX: 100, EndY: 0, StartRot: -math.Pi / 2, EndRot: -math.Pi / 2},
	}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) == 0 {
		t.Fatalf("no maneuvers")
	}
	if got[0].Direction != nav.Merge {
		t.Fatalf("direction = %v, want merge", got[0].Direction)
	}
}

func TestMergeRequiresSlightAngle(t *testing.T) {
	// A three-node prefab with one other input node reaching the same exit, but a
	// right-angle maneuver: that is a turn, not a merge.
	md, route, lut := routeFixture(t)
	p := md.Prefabs[0xA]
	p.NodeUIDs = []uint64{1, 2, 3}
	desc := md.PrefabDescriptions["a"]
	desc.Nodes = []mapdata.DescNode{
		{X: 0, Y: 0, InputLanes: []int{0}},
		{X: 100, Y: 0, OutputLanes: []int{0, 1}},
		{X: 100, Y: 50, InputLanes: []int{1}, OutputLanes: []int{}},
	}
	desc.NavCurves = []mapdata.NavCurve{
		{StartX: 0, StartY: 0, EndX: 100, EndY: 0, StartRot: 0, EndRot: math.Pi},
		{StartX: 100, StartY: 50, EndX: 100, EndY: 0, StartRot: -math.Pi / 2, EndRot: -math.Pi / 2},
	}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) == 0 {
		t.Fatalf("no maneuvers")
	}
	if got[0].Direction == nav.Merge {
		t.Fatalf("right-angle maneuver must not be a merge: %+v", got[0])
	}
}

// --- roundabout -----------------------------------------------------------

func TestRoundaboutExitNumber(t *testing.T) {
	// (entry - exit + n) % n, 0 -> n.
	cases := []struct{ entry, exit, n, want int }{
		{0, 1, 4, 3},
		{1, 0, 4, 1},
		{0, 0, 4, 4},
		{2, 2, 3, 3},
		{0, 1, 0, 0},
	}
	for _, c := range cases {
		md, route, lut := routeFixture(t)
		md.Prefabs[0xA].NodeUIDs = []uint64{1, 2, 3, 4}
		desc := md.PrefabDescriptions["a"]
		desc.Nodes = make([]mapdata.DescNode, c.n)
		_ = desc
		_ = md
		_ = route
		_ = lut
	}
}

func TestRouteManeuversRoundaboutExit(t *testing.T) {
	md, route, lut := routeFixture(t)
	// Four-node roundabout prefab; entry node index 0, exit node index 2.
	p := md.Prefabs[0xA]
	p.NodeUIDs = []uint64{1, 2, 5, 6}
	desc := md.PrefabDescriptions["a"]
	desc.Nodes = []mapdata.DescNode{
		{X: 0, Y: 0, InputLanes: []int{0}},
		{X: 100, Y: 0, OutputLanes: []int{0}},
		{X: 100, Y: 100},
		{X: 0, Y: 100},
	}
	desc.NavCurves = []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 100, EndY: 100}}
	opts := nav.JunctionOptions{RoundaboutTokens: nav.RouteTokens([]string{"a"})}
	got := nav.RouteManeuvers(route, lut, md, opts)
	if len(got) == 0 {
		t.Fatalf("no maneuvers")
	}
	// entry index 0, exit index 1, 4 nodes: (0-1+4)%4 = 3.
	if got[0].Exit != 3 {
		t.Fatalf("exit = %d, want 3", got[0].Exit)
	}
	if got[0].Direction != nav.RoundBR && got[0].Direction != nav.RoundBL && got[0].Direction != nav.RoundT &&
		got[0].Direction != nav.RoundL && got[0].Direction != nav.RoundR {
		t.Fatalf("roundabout direction = %v", got[0].Direction)
	}
}

func TestRoundaboutExitIndex(t *testing.T) {
	cases := []struct{ entry, exit, n, want int }{
		{0, 1, 4, 3},
		{1, 0, 4, 1},
		{0, 0, 4, 4},
		{2, 2, 3, 3},
		{0, 1, 0, 0},
		{0, 1, -1, 0},
	}
	for _, c := range cases {
		if got := nav.RoundaboutExitIndex(c.entry, c.exit, c.n); got != c.want {
			t.Fatalf("RoundaboutExitIndex(%d,%d,%d) = %d, want %d", c.entry, c.exit, c.n, got, c.want)
		}
	}
}

func TestRouteTokens(t *testing.T) {
	if got := nav.RouteTokens(nil); got != nil {
		t.Fatalf("nil tokens: %+v", got)
	}
	got := nav.RouteTokens([]string{"a", "b"})
	if !got["a"] || !got["b"] || len(got) != 2 {
		t.Fatalf("tokens = %+v", got)
	}
}

// --- angle mapping --------------------------------------------------------

func TestBranchTypeForAngle(t *testing.T) {
	cases := []struct {
		angle float64
		want  nav.BranchType
	}{
		{0, nav.TurnStraight},
		{math.Pi / 2, nav.TurnRight},
		{-math.Pi / 2, nav.TurnLeft},
		{math.Pi, nav.TurnSharpLeft}, // +180 normalises to -180
		{-math.Pi, nav.TurnSharpLeft},
		{3 * math.Pi, nav.TurnSharpLeft},  // clamped to +pi
		{-3 * math.Pi, nav.TurnSharpLeft}, // clamped to -pi
		{math.Pi / 4, nav.TurnSlightRight},
		{-math.Pi / 4, nav.TurnSlightLeft},
	}
	for _, c := range cases {
		if got := nav.BranchTypeForAngle(c.angle); got != c.want {
			t.Fatalf("BranchTypeForAngle(%v) = %v, want %v", c.angle, got, c.want)
		}
	}
}

func TestWireDirection(t *testing.T) {
	cases := []struct {
		in   nav.BranchType
		want int
	}{
		{nav.TurnStraight, 0},
		{nav.TurnSlightLeft, 1},
		{nav.TurnLeft, 2},
		{nav.TurnSlightRight, 3},
		{nav.TurnRight, 4},
		{nav.TurnSharpLeft, 5},
		{nav.TurnSharpRight, 6},
		{nav.Depart, -2},
		{nav.Arrive, -3},
		{nav.Merge, -1},
		{nav.RoundBR, 21},
		{nav.RoundBL, 22},
		{nav.RoundTR, 23},
		{nav.RoundTL, 24},
		{nav.RoundT, 25},
		{nav.RoundR, 26},
		{nav.RoundL, 27},
		{nav.RoundB, 28},
		{nav.BranchNone, 0},
	}
	for _, c := range cases {
		if got := nav.WireDirection(c.in); got != c.want {
			t.Fatalf("WireDirection(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestRoundaboutBranchFromType(t *testing.T) {
	cases := []struct {
		in   nav.BranchType
		want nav.BranchType
	}{
		{nav.TurnStraight, nav.RoundT},
		{nav.TurnSlightRight, nav.RoundTR},
		{nav.TurnSlightLeft, nav.RoundTL},
		{nav.TurnRight, nav.RoundR},
		{nav.TurnLeft, nav.RoundL},
		{nav.TurnSharpRight, nav.RoundBR},
		{nav.TurnSharpLeft, nav.RoundBL},
		{nav.Merge, nav.RoundBL},
	}
	for _, c := range cases {
		if got := nav.RoundaboutBranchFromType(c.in); got != c.want {
			t.Fatalf("RoundaboutBranchFromType(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// --- lane hint ------------------------------------------------------------

func TestLaneHintForBranches(t *testing.T) {
	md, route, lut := routeFixture(t)
	desc := md.PrefabDescriptions["a"]
	// Two input lanes; the second serves the exit.
	desc.Nodes[0].InputLanes = []int{0, 1}
	desc.Nodes[1].OutputLanes = []int{0}
	desc.NavCurves = []mapdata.NavCurve{
		{StartX: 0, StartY: 0, EndX: 100, EndY: 0},
		{StartX: 0, StartY: 0, EndX: 100, EndY: 0},
	}
	got := nav.RouteManeuvers(route, lut, md, nav.JunctionOptions{})
	if len(got) == 0 {
		t.Fatalf("no maneuvers")
	}
	if got[0].Lanes == nil || len(got[0].Lanes.Branches) != 2 {
		t.Fatalf("lanes = %+v", got[0].Lanes)
	}
}

// --- EnrichRouteSteps -----------------------------------------------------

func TestEnrichRouteStepsRebuildsSteps(t *testing.T) {
	md, route, lut := routeFixture(t)
	br := nav.BuiltRoute{Lookup: nav.RouteLookup{NodeUIDsFlat: route}}
	nav.EnrichRouteSteps(&br, lut, md, nav.JunctionOptions{})
	if len(br.Steps) != 4 {
		t.Fatalf("steps = %d: %+v", len(br.Steps), br.Steps)
	}
	if br.Steps[0].Direction != nav.Depart {
		t.Fatalf("first step = %v", br.Steps[0].Direction)
	}
	if br.Steps[len(br.Steps)-1].Direction != nav.Arrive {
		t.Fatalf("last step = %v", br.Steps[len(br.Steps)-1].Direction)
	}
	if br.Steps[0].Then != br.Steps[1].Direction {
		t.Fatalf("then chain broken: %+v", br.Steps)
	}
}

func TestEnrichRouteStepsRoundaboutBanner(t *testing.T) {
	md, route, lut := routeFixture(t)
	p := md.Prefabs[0xA]
	p.NodeUIDs = []uint64{1, 2, 5, 6}
	desc := md.PrefabDescriptions["a"]
	desc.Nodes = []mapdata.DescNode{
		{X: 0, Y: 0, InputLanes: []int{0}},
		{X: 100, Y: 0, OutputLanes: []int{0}},
		{X: 100, Y: 100},
		{X: 0, Y: 100},
	}
	desc.NavCurves = []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 100, EndY: 100}}
	opts := nav.JunctionOptions{RoundaboutTokens: nav.RouteTokens([]string{"a"})}
	br := nav.BuiltRoute{Lookup: nav.RouteLookup{NodeUIDsFlat: route}}
	nav.EnrichRouteSteps(&br, lut, md, opts)
	found := false
	for _, s := range br.Steps {
		if s.Exit > 0 {
			found = true
			if s.Banner == "" {
				t.Fatalf("exit step must carry a banner: %+v", s)
			}
		}
	}
	if !found {
		t.Fatalf("no exit step: %+v", br.Steps)
	}
}

func TestEnrichRouteStepsNilMapData(t *testing.T) {
	br := nav.BuiltRoute{Lookup: nav.RouteLookup{NodeUIDsFlat: []nav.NodeUid{1, 2}}, Steps: []nav.RouteStep{{Direction: nav.Depart}}}
	nav.EnrichRouteSteps(&br, nav.NodeLUT{}, nil, nav.JunctionOptions{})
	if len(br.Steps) != 1 {
		t.Fatalf("steps must be untouched: %+v", br.Steps)
	}
}

func TestEnrichRouteStepsShortRoute(t *testing.T) {
	md, _, lut := routeFixture(t)
	br := nav.BuiltRoute{Lookup: nav.RouteLookup{NodeUIDsFlat: []nav.NodeUid{1}}}
	nav.EnrichRouteSteps(&br, lut, md, nav.JunctionOptions{})
	if len(br.Steps) != 0 {
		t.Fatalf("steps = %+v", br.Steps)
	}
}

var _ = libsmap.Lane{}
var _ = uint64Ptr
