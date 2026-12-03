package dashboard

// P6-W1b-5 white-box coverage tests for legacy.go part 2: route engine,
// progress/trip/delivery/rest plans (added tests only; task-206).

import (
	"encoding/json"
	"testing"
	"time"

	"ats-co-driver/internal/nav"
)

// w1b5Routed builds a route from node 1 to node 3 through stop 2 (point) and
// final stop 3 (job).
func w1b5Routed(t *testing.T) (*Server, *legacyState) {
	t.Helper()
	s, l := w1b5StateWithFrame(t)
	l.waypoints = []*destination{{ID: "1", Name: "Stop 2", Kind: "point", NodeUID: 2, LngLat: toLngLat(100, 0)}}
	l.finalDest = &destination{ID: "2", Name: "Stop 3", Kind: "job", NodeUID: 3, LngLat: toLngLat(200, 0)}
	if err := l.replan(); err != nil {
		t.Fatalf("replan: %v", err)
	}
	if l.route == nil {
		t.Fatal("route not built")
	}
	return s, l
}

func TestW1b5RouteLookups(t *testing.T) {
	s, l := w1b5StateWithFrame(t)
	// routeBetween succeeds along the chain and fails for unknown nodes.
	if br, err := l.routeBetween(1, 2); err != nil || br == nil || len(br.Points) == 0 {
		t.Fatalf("routeBetween = %v %v", br, err)
	}
	if _, err := l.routeBetween(1, 99); err == nil {
		t.Fatal("routeBetween unknown accepted")
	}
	// lastNodeUID guards.
	if lastNodeUID(nil) != 0 {
		t.Fatal("nil lastNodeUID")
	}
	if lastNodeUID(&nav.BuiltRoute{}) != 0 {
		t.Fatal("empty lastNodeUID")
	}
	// routeMode settings path through routeBetween.
	l.settings["routeMode"] = "shortest"
	if _, err := l.routeBetween(1, 2); err != nil {
		t.Fatalf("shortest route: %v", err)
	}
	l.settings["routeMode"] = "smallRoads"
	if _, err := l.routeBetween(1, 2); err != nil {
		t.Fatalf("smallRoads route: %v", err)
	}
	l.settings["routeMode"] = "fastest"
	// nodeForLngLat: no world / far away / usable filter.
	ll := toLngLat(0, 0)
	if _, ok := l.nodeForLngLat(ll); !ok {
		t.Fatal("nodeForLngLat node1")
	}
	far := toLngLat(90000, 90000)
	if _, ok := l.nodeForLngLat(far); ok {
		t.Fatal("nodeForLngLat far accepted")
	}
	l.world.usableNodes[1] = false
	l.mu.Lock()
	found, ok := l.nodeForLngLat(ll)
	l.mu.Unlock()
	if ok && found == 1 {
		t.Fatal("nodeForLngLat accepted unusable node")
	}
	l.world.usableNodes[1] = true
	savedWorld := l.world
	l.world = nil
	if _, ok := l.nodeForLngLat(ll); ok {
		t.Fatal("nodeForLngLat nil world accepted")
	}
	if _, ok := l.nearestStartNodeLocked(); ok {
		t.Fatal("nearestStartNodeLocked nil world accepted")
	}
	l.world = savedWorld
	// nearestStartNodeLocked: no frame / no placement.
	l.hasFrame = false
	if _, ok := l.nearestStartNodeLocked(); ok {
		t.Fatal("nearestStartNodeLocked no frame")
	}
	l.hasFrame = true
	delete(l.frame.Ch, "truck.world.placement")
	if _, ok := l.nearestStartNodeLocked(); ok {
		t.Fatal("nearestStartNodeLocked no placement")
	}
	w1b5SetFrame(t, l, w1b5BasicFrame)
	if uid, ok := l.nearestStartNodeLocked(); !ok || uid != 1 {
		t.Fatalf("nearestStartNodeLocked = %v %v", uid, ok)
	}
	if uid := startNodeForTruckLocked(l); uid != 1 {
		t.Fatalf("startNodeForTruckLocked = %v", uid)
	}
	if s.Hub == nil {
		t.Fatal("hub nil")
	}
}

func TestW1b5AddDestinationBranches(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	if _, err := l.addDestination([]float64{1}, "x", "", ""); err == nil {
		t.Fatal("bad lngLat accepted")
	}
	if _, err := l.addDestination([]float64{0, 0}, "x", "", ""); err == nil {
		t.Fatal("no-road destination accepted")
	}
	ll := toLngLat(100, 0)
	long := make([]byte, 120)
	for i := range long {
		long[i] = 'n'
	}
	d, err := l.addDestination([]float64{ll[0], ll[1]}, string(long), "", "")
	if err != nil || d.Kind != "point" || len(d.Name) != 80 {
		t.Fatalf("default destination = %+v err=%v", d, err)
	}
	// Append and replace modes.
	if _, err := l.addDestination([]float64{ll[0], ll[1]}, "Second", "fuel", "append"); err != nil {
		t.Fatalf("append destination: %v", err)
	}
	if len(l.waypoints) != 2 || l.finalDest != nil {
		t.Fatalf("append state waypoints=%d final=%v", len(l.waypoints), l.finalDest)
	}
	if _, err := l.addDestination([]float64{ll[0], ll[1]}, "Final", "job", "replace"); err != nil {
		t.Fatalf("replace destination: %v", err)
	}
	if len(l.waypoints) != 0 || l.finalDest == nil || l.finalDest.Kind != "job" {
		t.Fatalf("replace state waypoints=%d final=%v", len(l.waypoints), l.finalDest)
	}
}

func TestW1b5ReplanAndBuildRoute(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	// No stops -> route cleared.
	if err := l.replan(); err != nil || l.route != nil {
		t.Fatalf("empty replan = %v route=%v", err, l.route)
	}
	// Stops present but no truck position -> error.
	l.waypoints = []*destination{{ID: "1", Name: "Stop", NodeUID: 2}}
	l.hasFrame = false
	if err := l.replan(); err == nil || err.Error() != "No position from the game yet" {
		t.Fatalf("no-position replan = %v", err)
	}
	w1b5SetFrame(t, l, w1b5BasicFrame)
	// Unreachable stop -> skipped notice, no legs -> error.
	l.waypoints = []*destination{{ID: "2", Name: "Nowhere", NodeUID: 99}}
	if err := l.replan(); err == nil || err.Error() != "No route found" {
		t.Fatalf("unreachable replan = %v", err)
	}
	// Mixed reachable/unreachable stops: notice + route built.
	l.waypoints = []*destination{
		{ID: "3", Name: "Stop 2", NodeUID: 2},
		{ID: "4", Name: "Unreachable", NodeUID: 99},
	}
	if err := l.replan(); err != nil || l.route == nil {
		t.Fatalf("mixed replan = %v route=%v", err, l.route)
	}
	if len(l.route.stops) != 1 {
		t.Fatalf("route stops = %d", len(l.route.stops))
	}
	// A route whose points cannot be projected produces < 2 line points.
	saved := l.world
	l.world = w1b5World()
	l.world.graph = nav.GraphData{
		10: {Forward: []nav.Neighbor{{NodeUID: 11, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		11: {},
	}
	l.world.lut = nav.NodeLUT{10: {X: 0, Y: 0}}
	l.world.usableNodes = map[uint64]bool{10: true, 11: true}
	if _, err := l.buildRoute(10, []*destination{{ID: "5", Name: "No points", NodeUID: 11}}); err == nil {
		t.Fatal("short line route accepted")
	}
	// Zero-length line (duplicate LUT points) takes the physPerLine fallback.
	l.world.graph = nav.GraphData{
		20: {Forward: []nav.Neighbor{{NodeUID: 21, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		21: {},
	}
	l.world.lut = nav.NodeLUT{20: {X: 0, Y: 0}, 21: {X: 0, Y: 0}}
	r, err := l.buildRoute(20, []*destination{{ID: "6", Name: "Zero", NodeUID: 21}})
	if err != nil || r == nil {
		t.Fatalf("zero-length route = %v %v", r, err)
	}
	if r.physPerLine != 1/mapScale {
		t.Fatalf("physPerLine fallback = %v", r.physPerLine)
	}
	l.world = saved
	// clearRoute: no own stops marks job routing off; own stops clear; all=true.
	l.jobRouteOff = false
	l.waypoints = nil
	l.finalDest = nil
	l.clearRoute(false)
	if !l.jobRouteOff {
		t.Fatal("clearRoute empty did not disable job routing")
	}
	l.jobRouteOff = false
	l.waypoints = []*destination{{ID: "7", Name: "Stop", NodeUID: 2}}
	l.clearRoute(false)
	if l.jobRouteOff || len(l.waypoints) != 0 {
		t.Fatalf("clearRoute own = off:%v waypoints:%d", l.jobRouteOff, len(l.waypoints))
	}
	l.clearRoute(true)
	if !l.jobRouteOff {
		t.Fatal("clearRoute all did not disable job routing")
	}
}

func TestW1b5StopsAlongAndRefuel(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	line := [][2]float64{toLngLat(0, 0), toLngLat(100, 0), toLngLat(200, 0)}
	// No world -> nil.
	saved := l.world
	l.world = nil
	if stops := l.stopsAlong(line, 1); stops != nil {
		t.Fatalf("nil world stops = %v", stops)
	}
	l.world = saved
	// Only facility stops near the line are returned.
	stops := l.stopsAlong(line, 1/mapScale)
	if len(stops) == 0 {
		t.Fatal("no stops along line")
	}
	// Far facility stops are excluded by the bounding box.
	l.world.stops = append(l.world.stops, Stop{NodeUID: 4, Facilities: []string{"gas_ico"}, X: 90000, Y: 90000})
	if got := l.stopsAlong(line, 1/mapScale); len(got) != len(stops) {
		t.Fatalf("far stop included: %d", len(got))
	}
	// Refuel timer: with a frame the completion frame carries the fuel pct.
	_, rl := w1b5StateWithFrame(t)
	oldDelay := refuelDelay
	refuelDelay = 10 * time.Millisecond
	defer func() { refuelDelay = oldDelay }()
	rl.startRefuel()
	time.Sleep(40 * time.Millisecond)
}

func TestW1b5ProgressHelpers(t *testing.T) {
	_, l := w1b5Routed(t)
	line := l.route.line
	// nearestOnLine: normal, duplicate-point zero length, from clamp, past end.
	if seg, _, dist := nearestOnLine(line, line[0], 0, len(line)); seg != 0 || dist > 1 {
		t.Fatalf("nearestOnLine start = %d %v", seg, dist)
	}
	same := [][2]float64{line[0], line[0]}
	if seg, t0, _ := nearestOnLine(same, line[0], 0, len(same)); seg != 0 || t0 != 0 {
		t.Fatalf("nearestOnLine zero = %d %v", seg, t0)
	}
	if seg, _, _ := nearestOnLine(line, line[1], 1, 2); seg != 1 {
		t.Fatalf("nearestOnLine from = %d", seg)
	}
	if seg, _, _ := nearestOnLine(line, line[2], 99, 99); seg != 99 {
		t.Fatalf("nearestOnLine empty range = %d", seg)
	}
	// routeProgressLocked: full state.
	prog := l.routeProgressLocked()
	if prog == nil || prog.next < 0 {
		t.Fatalf("progress = %+v", prog)
	}
	// nil route / no frame / no placement.
	l.route = nil
	if l.routeProgressLocked() != nil {
		t.Fatal("nil route progress")
	}
	_, l2 := w1b5Routed(t)
	l2.hasFrame = false
	if l2.routeProgressLocked() != nil {
		t.Fatal("no-frame progress")
	}
	l2.hasFrame = true
	delete(l2.frame.Ch, "truck.world.placement")
	if l2.routeProgressLocked() != nil {
		t.Fatal("no-placement progress")
	}
	// Short route line path.
	_, l3 := w1b5Routed(t)
	l3.route.line = [][2]float64{toLngLat(0, 0)}
	l3.route.steps = []map[string]any{{}}
	if got := l3.routeProgressLocked(); got == nil || got.next != 0 {
		t.Fatalf("short line progress = %+v", got)
	}
	// Progress 1 when no trip total is derived (at the destination).
	_, l4 := w1b5Routed(t)
	w1b5SetFrame(t, l4, `{"game":"ats","ch":{"truck.world.placement":{"pos":[200,0,0],"rot":[0,0,0]}}}`)
	l4.tripFinalID = ""
	if got := l4.routeProgressLocked(); got == nil || got.progress != 1 {
		t.Fatalf("arrived progress = %+v", got)
	}
	// gameMinutesAlongLocked guards.
	if v := l.gameMinutesAlongLocked(1, 1); v != 0 {
		t.Fatalf("empty along = %v", v)
	}
	l.route = nil
	if v := l.gameMinutesAlongLocked(0, 1); v != 0 {
		t.Fatalf("nil route along = %v", v)
	}
	_, l5 := w1b5Routed(t)
	v := l5.gameMinutesAlongLocked(0, len(l5.route.line)-1)
	if v <= 0 {
		t.Fatalf("along = %v", v)
	}
	// Zero-distance route: default seconds per metre.
	l5.route.distance = 0
	if v := l5.gameMinutesAlongLocked(0, 1); v <= 0 {
		t.Fatalf("zero distance along = %v", v)
	}
	// navLocked emits the next/after steps.
	_, l6 := w1b5Routed(t)
	if got := l6.navLocked(); got == nil {
		t.Fatal("nav nil")
	}
	l6.route.steps = nil
	if got := l6.navLocked().(map[string]any); got["next"] != nil || got["after"] != nil {
		t.Fatalf("nav empty steps = %v", got)
	}
}

func TestW1b5Plans(t *testing.T) {
	_, l := w1b5Routed(t)
	l.settings["eta"] = map[string]any{"fuelStopMin": 15.0, "serviceStopMin": 25.0, "pointStopMin": 0.0, "lightWaitSec": 15.0, "stopSignWaitSec": 4.0}
	// tripPlan needs a progress and a route.
	plan := l.tripPlanLocked()
	if plan == nil {
		t.Fatal("trip plan nil")
	}
	if plan["totalMin"].(float64) <= 0 {
		t.Fatalf("trip plan = %v", plan)
	}
	// Traffic lights/signs between the stops.
	l.route.traffic = []trafficItem{{Idx: 1, Type: "trafficLight"}, {Idx: 2, Type: "stopSign"}}
	plan = l.tripPlanLocked()
	if plan["lights"].(int) == 0 || plan["signs"].(int) == 0 {
		t.Fatalf("trip traffic = %v", plan)
	}
	// Non-final stop kinds add stay minutes.
	l.route.stops = []*destination{
		{ID: "a", Kind: "fuel", Name: "Fuel"},
		{ID: "b", Kind: "service", Name: "Service"},
		{ID: "c", Kind: "rest", Name: "Rest"},
		{ID: "d", Kind: "point", Name: "Point"},
		{ID: "e", Kind: "job", Name: "Job"},
	}
	l.route.stopEnd = []int{0, 0, 1, 1, len(l.route.line) - 1}
	l.settings["rest"] = map[string]any{"durationMin": 600.0}
	if plan = l.tripPlanLocked(); plan == nil || plan["stopMin"].(float64) == 0 {
		t.Fatalf("trip stays = %v", plan)
	}
	// No route / no progress -> nil.
	l.route = nil
	if l.tripPlanLocked() != nil {
		t.Fatal("nil route plan")
	}
	// deliveryTiming: game-time path without own stops.
	_, d := w1b5StateWithFrame(t)
	d.settings["delivery"] = map[string]any{"windowHours": 5.0}
	timing := d.deliveryTimingLocked()
	if timing == nil {
		t.Fatal("timing nil")
	}
	if timing["etaSource"] != "game" {
		t.Fatalf("timing etaSource = %v", timing["etaSource"])
	}
	if timing["earliestGuessed"] != true || timing["spare"] == nil {
		t.Fatalf("timing guess = %v", timing)
	}
	// Own stops + job destination route -> dashlink eta source.
	_, d2 := w1b5Routed(t)
	d2.settings["delivery"] = map[string]any{"windowHours": 5.0}
	if err := d2.PersistSetJobWindowForTest(); err != nil {
		t.Fatal(err)
	}
	timing = d2.deliveryTimingLocked()
	if timing == nil {
		t.Fatalf("dashlink timing nil route=%+v", d2.route)
	}
	// Early arrival + spare branch.
	d2.frame.Ch["game.time"] = json.RawMessage("9999")
	d2.frame.Ch["truck.navigation.time"] = json.RawMessage("60")
	d2.frame.Ch["truck.navigation.distance"] = json.RawMessage("100")
	timing = d2.deliveryTimingLocked()
	if timing == nil {
		t.Fatal("timing with window")
	}
	// restPlan: disabled / planOnRoute / nil route / existing rest stop.
	if d2.restPlanLocked() != nil {
		t.Fatal("rest plan without route stops")
	}
	d2.route = nil
	if d2.restPlanLocked() != nil {
		t.Fatal("rest plan nil route")
	}
}

func (l *legacyState) PersistSetJobWindowForTest() error {
	key := l.jobKeyLocked()
	if key == "" {
		key = "job@city@2000"
	}
	return l.srv.Persist.SetJobWindow(key, 900)
}

func TestW1b5RestPlanBranches(t *testing.T) {
	_, l := w1b5Routed(t)
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "prefer": "withFuel", "useSpareTime": true, "durationMin": 30.0}
	l.frame.Ch["rest.stop"] = json.RawMessage("0.01")
	// Route with a parking+fuel stop ahead and a job destination.
	l.route.onRoute = []onRouteStop{{Stop: Stop{NodeUID: 3, Facilities: []string{"parking_ico", "gas_ico"}, X: 200, Y: 0}, Index: 2}}
	l.route.destination = &destination{ID: "j", Kind: "job", Name: "Job"}
	plan := l.restPlanLocked()
	if plan == nil || plan["type"] != "required" {
		t.Fatalf("required rest plan = %v", plan)
	}
	// No reachable stop fits -> ahead[0].
	l.frame.Ch["rest.stop"] = json.RawMessage("1")
	if plan := l.restPlanLocked(); plan == nil {
		t.Fatal("rest plan fallback nil")
	}
	// No rest.stop channel -> timing branch; arriving early with spare time.
	delete(l.frame.Ch, "rest.stop")
	l.frame.Ch["truck.navigation.time"] = json.RawMessage("60")
	l.frame.Ch["truck.navigation.distance"] = json.RawMessage("100")
	plan = l.restPlanLocked()
	if plan == nil || plan["type"] != "spare" {
		t.Fatalf("spare rest plan = %v", plan)
	}
	// Without useSpareTime the same early arrival waits.
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "useSpareTime": false, "durationMin": 30.0}
	plan = l.restPlanLocked()
	if plan == nil || plan["type"] != "wait" {
		t.Fatalf("wait rest plan = %v", plan)
	}
	// No window guess -> earliest nil, spare without early arrival.
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "useSpareTime": true, "durationMin": 30.0}
	l.settings["delivery"] = map[string]any{"windowHours": 0.0}
	plan = l.restPlanLocked()
	if plan == nil || plan["type"] != "spare" {
		t.Fatalf("spare-no-window rest plan = %v", plan)
	}
	// Negative spare -> no plan.
	l.frame.Ch["game.time"] = json.RawMessage("9999")
	if plan := l.restPlanLocked(); plan != nil {
		t.Fatalf("negative spare rest plan = %v", plan)
	}
	_ = time.Second
	// Disabled / planOnRoute off / existing rest stop.
	l.settings["rest"] = map[string]any{"enabled": false}
	if l.restPlanLocked() != nil {
		t.Fatal("disabled rest plan")
	}
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": false}
	if l.restPlanLocked() != nil {
		t.Fatal("off rest plan")
	}
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true}
	l.route.stops = []*destination{{ID: "r", Kind: "rest", Name: "Rest"}}
	if l.restPlanLocked() != nil {
		t.Fatal("existing rest stop plan")
	}
	l.route.stops = nil
	l.route.onRoute = nil
	if l.restPlanLocked() != nil {
		t.Fatal("no ahead rest plan")
	}
}
