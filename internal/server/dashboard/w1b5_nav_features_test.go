package dashboard

// P6-W1b-5 white-box tests for the traffic-light awareness (REQ-NAV-022) and
// junction-panel (REQ-NAV-023) dashboard wiring (added tests only; existing
// cases untouched).

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

// navFeaturesWorld installs a mapdata world with one traffic-light prefab edge
// (1 -> 2) and a two-lane junction prefab edge (2 -> 3) on the fixture graph.
func navFeaturesWorld(t *testing.T, l *legacyState) {
	t.Helper()
	const (
		prefabA = 0xA0
		tokenA  = "2k011"
		prefabB = 0xB0
		tokenB  = "2o0ae"
	)
	descA := &mapdata.PrefabDescription{
		Token: tokenA,
		Nodes: []mapdata.DescNode{
			{X: 0, Y: 0, InputLanes: []int{0}},
			{X: 100, Y: 0, OutputLanes: []int{0}},
		},
		NavCurves:  []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 100, EndY: 0, SemaphoreID: intPtrDash(0)}},
		Semaphores: []mapdata.DescSemaphore{{X: 0, Y: 0, Type: 0, Intervals: [4]float64{15, 2, 23, 2}}},
	}
	descB := &mapdata.PrefabDescription{
		Token: tokenB,
		Nodes: []mapdata.DescNode{
			{X: 100, Y: 0, InputLanes: []int{0, 1}},
			{X: 200, Y: 0, OutputLanes: []int{0, 1}},
		},
		NavCurves: []mapdata.NavCurve{
			{StartX: 100, StartY: 0, EndX: 200, EndY: 0},
			{StartX: 100, StartY: 0, EndX: 200, EndY: 10, EndRot: 0.6},
		},
	}
	l.world.mapData = &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, ForwardItemUID: prefabA, X: 0, Y: 0},
			2: {UID: 2, BackwardItemUID: prefabA, ForwardItemUID: prefabB, X: 100, Y: 0},
			3: {UID: 3, BackwardItemUID: prefabB, X: 200, Y: 0},
		},
		Prefabs: map[uint64]*mapdata.Prefab{
			prefabA: {UID: prefabA, Token: tokenA, NodeUIDs: []uint64{1, 2}, ShowSemaphores: true},
			prefabB: {UID: prefabB, Token: tokenB, NodeUIDs: []uint64{2, 3}},
		},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{tokenA: descA, tokenB: descB},
	}
	l.world.roundaboutTokens = nil
}

func intPtrDash(v int) *int { return &v }

func TestNavFeaturesTrafficIconsOnRoute(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	navFeaturesWorld(t, l)
	l.waypoints = []*destination{{ID: "1", Name: "Mid", Kind: "point", NodeUID: 2, LngLat: toLngLat(100, 0)}}
	l.finalDest = &destination{ID: "2", Name: "End", Kind: "job", NodeUID: 3, LngLat: toLngLat(200, 0)}
	if err := l.replan(); err != nil {
		t.Fatalf("replan: %v", err)
	}
	if len(l.route.icons) == 0 {
		t.Fatalf("no traffic icons on the route")
	}
	lights := 0
	for _, icon := range l.route.icons {
		if icon.IsTrafficLight() {
			lights++
		}
	}
	if lights == 0 {
		t.Fatalf("no traffic lights: %+v", l.route.icons)
	}
	if len(l.route.traffic) != len(l.route.icons) {
		t.Fatalf("traffic items = %d, icons = %d", len(l.route.traffic), len(l.route.icons))
	}
	for _, tr := range l.route.traffic {
		if tr.Type != string(nav.TrafficIconLight) && tr.Type != string(nav.TrafficIconStop) {
			t.Fatalf("unexpected traffic type %q", tr.Type)
		}
		if tr.Idx < 0 || tr.Idx > len(l.route.line) {
			t.Fatalf("traffic index %d out of line range", tr.Idx)
		}
	}
	// The wire payload exposes the icons with their kind and distances.
	payload := l.routeForClient().(map[string]any)
	raw, ok := payload["traffic"].([]map[string]any)
	if !ok || len(raw) != len(l.route.icons) {
		t.Fatalf("wire traffic = %v", payload["traffic"])
	}
	for _, item := range raw {
		for _, key := range []string{"type", "kind", "lngLat", "stopLineLngLat", "along", "stopLineAlong", "showSemaphores"} {
			if _, ok := item[key]; !ok {
				t.Fatalf("missing wire key %q in %v", key, item)
			}
		}
	}
	if _, err := json.Marshal(payload); err != nil {
		t.Fatalf("payload not serialisable: %v", err)
	}
}

func TestNavFeaturesAppendTrafficIconsGuards(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	// No map data: nothing happens.
	l.world.mapData = nil
	r := &activeRoute{}
	l.appendTrafficIcons(r, &nav.BuiltRoute{}, 0)
	if len(r.icons) != 0 || len(r.traffic) != 0 {
		t.Fatalf("nil map data produced icons")
	}
	// nil built route.
	l.world.mapData = &mapdata.MappedData{}
	l.appendTrafficIcons(r, nil, 0)
	if len(r.icons) != 0 {
		t.Fatalf("nil built route produced icons")
	}
	// nil world.
	l2 := &legacyState{}
	l2.appendTrafficIcons(r, &nav.BuiltRoute{}, 0)
	if len(r.icons) != 0 {
		t.Fatalf("nil world produced icons")
	}
}

func TestNavFeaturesAppendTrafficIconsIndexClamp(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	navFeaturesWorld(t, l)
	// A route leg whose icon resolves to a node index outside the current line.
	br := &nav.BuiltRoute{
		Lookup:  nav.RouteLookup{NodeUIDsFlat: []nav.NodeUid{1, 2}},
		Points:  []nav.LngLat{{Lng: 0, Lat: 0}, {Lng: 100, Lat: 0}},
		Route:   []nav.Neighbor{{NodeUID: 1}},
		Steps:   []nav.RouteStep{{Direction: nav.Depart}},
	}
	r := &activeRoute{}
	l.appendTrafficIcons(r, br, 0)
	if len(r.icons) == 0 {
		t.Fatalf("expected icons")
	}
	// Force the clamp: a leg offset past the end of the line.
	r = &activeRoute{}
	l.appendTrafficIcons(r, br, 99)
	for _, tr := range r.traffic {
		if tr.Idx != 99 {
			t.Fatalf("clamped index = %d, want the leg start 99", tr.Idx)
		}
	}
	if len(r.traffic) == 0 {
		t.Fatalf("no traffic items")
	}
}

func TestNavFeaturesTrafficAhead(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	navFeaturesWorld(t, l)
	l.waypoints = []*destination{{ID: "1", Name: "Mid", Kind: "point", NodeUID: 2, LngLat: toLngLat(100, 0)}}
	l.finalDest = &destination{ID: "2", Name: "End", Kind: "job", NodeUID: 3, LngLat: toLngLat(200, 0)}
	if err := l.replan(); err != nil {
		t.Fatalf("replan: %v", err)
	}
	navOut := l.navLocked().(map[string]any)
	ahead, ok := navOut["trafficAhead"].(nav.TrafficAhead)
	if !ok {
		t.Fatalf("trafficAhead missing: %v", navOut["trafficAhead"])
	}
	if !ahead.HasTrafficLight {
		t.Fatalf("no light ahead: %+v", ahead)
	}
	if _, err := json.Marshal(navOut["trafficAhead"]); err != nil {
		t.Fatalf("trafficAhead not serialisable: %v", err)
	}
	// No icons: no trafficAhead key.
	l.route.icons = nil
	navOut = l.navLocked().(map[string]any)
	if _, ok := navOut["trafficAhead"]; ok {
		t.Fatalf("trafficAhead must be omitted without icons")
	}
}

func TestNavFeaturesTrafficAheadGuards(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	if _, ok := l.trafficAheadLocked(nil); ok {
		t.Fatal("nil progress accepted")
	}
	l.route = nil
	if _, ok := l.trafficAheadLocked(&progressInfo{}); ok {
		t.Fatal("nil route accepted")
	}
	l.route = &activeRoute{}
	if _, ok := l.trafficAheadLocked(&progressInfo{}); ok {
		t.Fatal("no icons accepted")
	}
	l.route.icons = []nav.TrafficIcon{{Type: nav.TrafficIconLight}}
	if _, ok := l.trafficAheadLocked(nil); ok {
		t.Fatal("nil progress with icons accepted")
	}
	// Index outside the cumulative table falls back to the route start.
	l.route.cum = nil
	if _, ok := l.trafficAheadLocked(&progressInfo{nearestIndex: 5}); !ok {
		t.Fatal("out-of-range index rejected")
	}
}

// junctionPanelRoute builds a route whose upcoming maneuver is a roundabout exit
// with a lane choice followed by a turn: every junction-panel field is populated.
func junctionPanelRoute() *activeRoute {
	hint := &nav.LaneHint{Branches: [][]nav.BranchType{{nav.TurnLeft}, {nav.TurnRight}}, Active: 0}
	return &activeRoute{
		destination: &destination{ID: "d", Name: "D"},
		line:        [][2]float64{toLngLat(0, 0), toLngLat(100, 0), toLngLat(200, 0)},
		cum:         []float64{0, 100, 200},
		physPerLine: 1,
		steps: []map[string]any{
			{"direction": "1"}, // depart
			{"direction": "3", "exit": 2.0, "distance": 100.0, "lanes": hint},
			{"direction": "4"}, // right turn follows
			{"direction": "2"}, // arrive
		},
		// The second step starts at line index 1, so the step after the depart is
		// the upcoming maneuver while the truck sits at line index 0.
		stepStart: []int{0, 1, 2, 2},
	}
}

func TestNavFeaturesJunctionPanel(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	w1b5SetFrame(t, l, `{"game":"ats","ch":{"truck.world.placement":{"pos":[10,0,0],"rot":[0,0,0]},"truck.speed":10}}`)
	l.route = junctionPanelRoute()
	navOut := l.navLocked().(map[string]any)
	panel, ok := navOut["junctionPanel"].(*nav.JunctionPanel)
	if !ok {
		t.Fatalf("junctionPanel missing: %v", navOut)
	}
	if len(panel.Lanes) != 2 {
		t.Fatalf("lanes = %+v", panel.Lanes)
	}
	if panel.Then == nil || panel.Then.Direction != nav.TurnRight {
		t.Fatalf("then = %+v", panel.Then)
	}
	if panel.ExitNumber != 2 {
		t.Fatalf("exit = %d", panel.ExitNumber)
	}
	if _, err := json.Marshal(navOut["junctionPanel"]); err != nil {
		t.Fatalf("junctionPanel not serialisable: %v", err)
	}
	// junction.lanes=false drops the lanes but keeps then/exit.
	l.settings["junction"] = map[string]any{"lanes": false}
	panel = l.junctionPanelLocked().(*nav.JunctionPanel)
	if len(panel.Lanes) != 0 {
		t.Fatalf("lanes must be hidden: %+v", panel.Lanes)
	}
	if panel.Then == nil || panel.ExitNumber != 2 {
		t.Fatalf("then/exit must survive: %+v", panel)
	}
	// An empty junction settings object defaults to showing lanes.
	l.settings["junction"] = map[string]any{}
	if panel := l.junctionPanelLocked().(*nav.JunctionPanel); len(panel.Lanes) != 2 {
		t.Fatalf("lanes default = %+v", panel.Lanes)
	}
}

func TestNavFeaturesJunctionPanelGuards(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	// No route.
	if got := l.junctionPanelLocked(); got != nil {
		t.Fatalf("nil route panel = %v", got)
	}
	// Route but no telemetry frame: routeProgressLocked returns nil.
	l.hasFrame = false
	l.route = &activeRoute{}
	if got := l.junctionPanelLocked(); got != nil {
		t.Fatalf("no progress panel = %v", got)
	}
	l.hasFrame = true
	// Route whose upcoming step is the destination: no panel (the arrive guard).
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.route = &activeRoute{
		destination: &destination{ID: "d", Name: "D"},
		line:        [][2]float64{toLngLat(0, 0), toLngLat(100, 0)},
		cum:         []float64{0, 100},
		physPerLine: 1,
		steps:       []map[string]any{{"direction": "1"}, {"direction": "2"}},
		stepStart:   []int{0, 0},
	}
	if got := l.junctionPanelLocked(); got != nil {
		t.Fatalf("arrive panel = %v", got)
	}
	// Route with a single straight step: no panel.
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.route = &activeRoute{
		destination: &destination{ID: "d", Name: "D"},
		line:        [][2]float64{toLngLat(0, 0), toLngLat(100, 0)},
		cum:         []float64{0, 100},
		physPerLine: 1,
		steps:       []map[string]any{{"direction": "9"}},
		stepStart:   []int{0},
	}
	if got := l.junctionPanelLocked(); got != nil {
		t.Fatalf("no-maneuver panel = %v", got)
	}
}

func TestNavFeaturesLaneHintWire(t *testing.T) {
	if got := laneHintWire(nil, nav.TurnLeft); got != nil {
		t.Fatalf("nil hint = %v", got)
	}
	hint := &nav.LaneHint{Branches: [][]nav.BranchType{{nav.TurnLeft}, {nav.TurnRight}}, Active: 0}
	got := laneHintWire(hint, nav.TurnLeft)
	m, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("wire = %v", got)
	}
	lanes, ok := m["lanes"].([]map[string]any)
	if !ok || len(lanes) != 2 {
		t.Fatalf("lanes = %v", m["lanes"])
	}
	if lanes[0]["activeBranch"] != 2 {
		t.Fatalf("active branch = %v, want 2 (LEFT)", lanes[0]["activeBranch"])
	}
	if _, ok := lanes[1]["activeBranch"]; ok {
		t.Fatalf("inactive lane must omit activeBranch: %v", lanes[1])
	}
	if _, err := json.Marshal(got); err != nil {
		t.Fatalf("wire not serialisable: %v", err)
	}
}

func TestNavFeaturesLaneHintFromStep(t *testing.T) {
	if got := laneHintFromStep(map[string]any{}); got != nil {
		t.Fatalf("missing lanes = %v", got)
	}
	hint := &nav.LaneHint{Branches: [][]nav.BranchType{{nav.TurnLeft}}}
	if got := laneHintFromStep(map[string]any{"lanes": hint}); got != hint {
		t.Fatalf("lanes = %v", got)
	}
	if got := laneHintFromStep(map[string]any{"lanes": "not-a-hint"}); got != nil {
		t.Fatalf("wrong type = %v", got)
	}
}

func TestNavFeaturesRouteStepsLocked(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	l.route = &activeRoute{steps: []map[string]any{
		{"direction": "2", "exit": 3.0, "distance": 120.0},
		{"direction": "bad"},
		{"direction": float64(4)},
	}}
	steps := l.routeStepsLocked()
	if len(steps) != 3 {
		t.Fatalf("steps = %d", len(steps))
	}
	// "2" is nav.Arrive in the internal branch enum.
	if steps[0].Direction != nav.Arrive || steps[0].Exit != 3 || steps[0].Distance != 120 {
		t.Fatalf("step 0 = %+v", steps[0])
	}
	if steps[1].Direction != nav.BranchNone {
		t.Fatalf("bad direction = %v", steps[1].Direction)
	}
	if steps[2].Direction != nav.BranchNone {
		t.Fatalf("non-string direction = %v", steps[2].Direction)
	}
}

func TestNavFeaturesTrafficWireGuards(t *testing.T) {
	if got := trafficWire(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil route = %v", got)
	}
	if got := trafficWire(&activeRoute{}); got == nil || len(got) != 0 {
		t.Fatalf("no icons = %v", got)
	}
	typ := 9
	r := &activeRoute{icons: []nav.TrafficIcon{{
		Type: nav.TrafficIconLight, Kind: nav.TrafficKindSignal,
		LngLat: nav.LngLat{Lng: 1, Lat: 2}, StopLineLngLat: nav.LngLat{Lng: 3, Lat: 4},
		PrefabToken: "2k011", SemaphoreType: &typ, ShowSemaphores: true,
		Along: 1, StopLineAlong: 2, Rule: "cross_line",
	}}}
	got := trafficWire(r)
	if len(got) != 1 {
		t.Fatalf("wire = %v", got)
	}
	for _, key := range []string{"type", "kind", "lngLat", "stopLineLngLat", "along", "stopLineAlong", "showSemaphores", "prefabToken", "semaphoreType", "rule"} {
		if _, ok := got[0][key]; !ok {
			t.Fatalf("missing key %q in %v", key, got[0])
		}
	}
	if _, err := json.Marshal(got); err != nil {
		t.Fatalf("wire not serialisable: %v", err)
	}
}

// TestNavFeaturesRoundaboutsLoaded covers the generated roundabouts file read in
// buildWorld: the prefab-token set becomes the junction panel's roundabout data.
func TestNavFeaturesRoundaboutsLoaded(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "usa-roundabouts.json", `{"prefabTokens":["2k030","2o08l"],"descs":[]}`)
	w := buildWorld(Config{ParserDir: dir})
	if !w.roundaboutTokens["2k030"] || !w.roundaboutTokens["2o08l"] {
		t.Fatalf("roundabout tokens = %v", w.roundaboutTokens)
	}
	// A missing or broken file leaves the feature off (nil set).
	bad := t.TempDir()
	writeFixture(t, bad, "usa-roundabouts.json", "{not-json")
	if w := buildWorld(Config{ParserDir: bad}); w.roundaboutTokens != nil {
		t.Fatalf("broken roundabouts file = %v", w.roundaboutTokens)
	}
	if w := buildWorld(Config{ParserDir: filepath.Join(dir, "missing")}); w.roundaboutTokens != nil {
		t.Fatalf("missing roundabouts file = %v", w.roundaboutTokens)
	}
}
