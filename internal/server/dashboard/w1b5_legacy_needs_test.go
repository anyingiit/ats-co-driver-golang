package dashboard

// P6-W1b-5 white-box coverage tests for legacy.go part 3: needs loop, bestStop,
// placeHere, jobProgress, calibrate/rest plans (added tests only; task-206).

import (
	"encoding/json"
	"testing"
	"time"

	"ats-co-driver/internal/nav"
)

// w1b5LongRouteWorld widens the graph distances so game-minute plans are long
// enough for the rest-plan / ETA-calibration branches.
func w1b5LongRouteWorld() *world {
	w := w1b5World()
	w.graph = nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 10000, Duration: 100, Direction: nav.Forward}}},
		2: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 10000, Duration: 100, Direction: nav.Forward}},
			Backward: []nav.Neighbor{{NodeUID: 1, Distance: 10000, Duration: 100, Direction: nav.Backward}}},
		3: {Backward: []nav.Neighbor{{NodeUID: 2, Distance: 10000, Duration: 100, Direction: nav.Backward}}},
	}
	return w
}

func w1b5LongRouted(t *testing.T) (*Server, *legacyState) {
	t.Helper()
	s, l := w1b5StateWithFrame(t)
	s.world = w1b5LongRouteWorld()
	l.world = s.world
	l.finalDest = &destination{ID: "1", Name: "Job", Kind: "job", NodeUID: 3, LngLat: toLngLat(200, 0)}
	if err := l.replan(); err != nil {
		t.Fatalf("long replan: %v", err)
	}
	return s, l
}

func TestW1b5IngestBranches(t *testing.T) {
	s, l := w1b5StateWithFrame(t)
	s.Hub.clients[&wsClient{conn: &memConn{}}] = struct{}{}
	frame := `{"game":"ats","ch":{"truck.world.placement":{"pos":[100,0,0],"rot":[0,0,0]},"truck.speed":5},"cfg":{"job":{"destination.city.id":"city_a","destination.company.id":"co_a","delivery.time":2000}}}`
	l.ingest([]byte(frame)) // job change -> replan + pos broadcast
	if !l.hasFrame || l.lastJobKey == "" {
		t.Fatalf("ingest state hasFrame=%v key=%q", l.hasFrame, l.lastJobKey)
	}
	l.ingest([]byte(frame)) // same job: no replan
	l.ingest([]byte("bad")) // parse error
	if l.hasFrame == false {
		t.Fatal("bad frame cleared state")
	}
	// truckLngLatLocked without a frame.
	l.hasFrame = false
	if _, ok := l.truckLngLatLocked(); ok {
		t.Fatal("no-frame truckLngLat")
	}
}

func TestW1b5JobKeyAndNearestEdgeCases(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	// Job without company/city -> empty key.
	l.frame.Cfg["job"] = json.RawMessage(`{"delivery.time":2000}`)
	if key := l.jobKeyLocked(); key != "" {
		t.Fatalf("empty-id job key = %q", key)
	}
	// LUT node missing from the graph is skipped by nearestStartNodeLocked.
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.world.lut[4] = nav.XZ{X: 500, Y: 500}
	if uid, ok := l.nearestStartNodeLocked(); !ok || uid != 1 {
		t.Fatalf("nearest with orphan lut = %v %v", uid, ok)
	}
	// Empty graph -> no start node.
	w1b5SetFrame(t, l, w1b5BasicFrame)
	saved := l.world
	l.world = w1b5World()
	l.world.graph = nav.GraphData{}
	if _, ok := l.nearestStartNodeLocked(); ok {
		t.Fatal("empty graph start node")
	}
	l.world = saved
	// Default destination name.
	ll := toLngLat(100, 0)
	if d, err := l.addDestination([]float64{ll[0], ll[1]}, "", "", ""); err != nil || d.Name != "Destination" {
		t.Fatalf("default name destination = %+v err=%v", d, err)
	}
	// Facility-less stops are skipped by stopsAlong.
	line := [][2]float64{toLngLat(0, 0), toLngLat(100, 0), toLngLat(200, 0)}
	l.world.stops = append(l.world.stops, Stop{NodeUID: 9, Facilities: []string{"rest_ico"}, X: 100, Y: 0})
	if stops := l.stopsAlong(line, 1/mapScale); len(stops) == 0 {
		t.Fatal("facility stops missing")
	}
}

func TestW1b5ProgressEdgeBranches(t *testing.T) {
	_, l := w1b5Routed(t)
	// Off-route truck triggers the second nearestOnLine pass.
	w1b5SetFrame(t, l, `{"game":"ats","ch":{"truck.world.placement":{"pos":[5000,0,5000],"rot":[0,0,0]}}}`)
	if prog := l.routeProgressLocked(); prog == nil || prog.offRouteMeters <= 60 {
		t.Fatalf("off-route progress = %+v", prog)
	}
	// Trip total grows when the truck moves back to the start.
	_, l2 := w1b5Routed(t)
	w1b5SetFrame(t, l2, `{"game":"ats","ch":{"truck.world.placement":{"pos":[200,0,0],"rot":[0,0,0]}}}`)
	first := l2.routeProgressLocked()
	if first == nil {
		t.Fatal("arrived progress nil")
	}
	w1b5SetFrame(t, l2, w1b5BasicFrame)
	second := l2.routeProgressLocked()
	if second == nil || second.remaining <= first.remaining {
		t.Fatalf("trip total update: first=%+v second=%+v", first, second)
	}
}

func TestW1b5CalibrateEta(t *testing.T) {
	_, l := w1b5LongRouted(t)
	// No nav time -> unchanged.
	l.frame.Ch["truck.navigation.time"] = json.RawMessage("0")
	if eta := l.calibrateEtaLocked(); eta != l.etaCal {
		t.Fatalf("zero nav time eta = %v", eta)
	}
	delete(l.frame.Ch, "truck.navigation.time")
	if eta := l.calibrateEtaLocked(); eta != l.etaCal {
		t.Fatalf("missing nav time eta = %v", eta)
	}
	// Ratio inside the accepted band updates the calibration.
	l.frame.Ch["truck.navigation.time"] = json.RawMessage("4800")
	if eta := l.calibrateEtaLocked(); eta == l.etaCal {
		t.Fatalf("in-band eta unchanged = %v", eta)
	}
	// Ratio outside the band keeps the calibration.
	l.etaCal = 1
	l.frame.Ch["truck.navigation.time"] = json.RawMessage("60")
	if eta := l.calibrateEtaLocked(); eta != 1 {
		t.Fatalf("out-of-band eta = %v", eta)
	}
	// Two stops -> not calibrated.
	_, l2 := w1b5Routed(t)
	l2.frame.Ch["truck.navigation.time"] = json.RawMessage("4800")
	if eta := l2.calibrateEtaLocked(); eta != l2.etaCal {
		t.Fatalf("multi-stop eta = %v", eta)
	}
	// No progress (off route) -> unchanged.
	_, l3 := w1b5LongRouted(t)
	w1b5SetFrame(t, l3, `{"game":"ats","ch":{"truck.world.placement":{"pos":[9000,0,9000],"rot":[0,0,0]},"truck.navigation.time":4800}}`)
	if eta := l3.calibrateEtaLocked(); eta != l3.etaCal {
		t.Fatalf("off-route eta = %v", eta)
	}
	// No progress at all (no truck frame) -> unchanged.
	_, l3b := w1b5LongRouted(t)
	l3b.frame.Ch["truck.navigation.time"] = json.RawMessage("4800")
	l3b.hasFrame = false
	if eta := l3b.calibrateEtaLocked(); eta != l3b.etaCal {
		t.Fatalf("no-progress eta = %v", eta)
	}
	// No frame -> unchanged.
	l3.hasFrame = false
	if eta := l3.calibrateEtaLocked(); eta != l3.etaCal {
		t.Fatalf("no-frame eta = %v", eta)
	}
	// Short plan (ours < 5) -> unchanged.
	_, l4 := w1b5StateWithFrame(t)
	l4.finalDest = &destination{ID: "short", Name: "Short", Kind: "job", NodeUID: 2}
	if err := l4.replan(); err != nil {
		t.Fatalf("short replan: %v", err)
	}
	l4.frame.Ch["truck.navigation.time"] = json.RawMessage("4800")
	if eta := l4.calibrateEtaLocked(); eta != l4.etaCal {
		t.Fatalf("short-plan eta = %v", eta)
	}
	// No route -> unchanged.
	l4.route = nil
	if eta := l4.calibrateEtaLocked(); eta != l4.etaCal {
		t.Fatalf("no-route eta = %v", eta)
	}
}

func TestW1b5DeliveryTimingBranches(t *testing.T) {
	_, l := w1b5Routed(t)
	// Missing game time or due time -> nil.
	delete(l.frame.Ch, "game.time")
	if l.deliveryTimingLocked() != nil {
		t.Fatal("timing without game time")
	}
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.frame.Cfg["job"] = json.RawMessage(`{"cargo":"c"}`)
	if l.deliveryTimingLocked() != nil {
		t.Fatal("timing without due")
	}
	// Dashlink ETA when the game nav channels are missing and the plan exists.
	_, d := w1b5Routed(t)
	w1b5SetFrame(t, d, w1b5BasicFrame)
	delete(d.frame.Ch, "truck.navigation.time")
	delete(d.frame.Ch, "truck.navigation.distance")
	d.frame.Cfg["car_job"] = json.RawMessage(`{"delivery.time":2000}`)
	timing := d.deliveryTimingLocked()
	if timing == nil || timing["etaSource"] != "dashlink" {
		t.Fatalf("dashlink timing = %v", timing)
	}
	// No job info -> nil.
	d.frame.Cfg["job"] = json.RawMessage(`{}`)
	delete(d.frame.Cfg, "car_job")
	if d.deliveryTimingLocked() != nil {
		t.Fatal("no-job timing")
	}
}

func TestW1b5JobProgressAndPlaceHere(t *testing.T) {
	_, l := w1b5Routed(t)
	// Route-based job progress.
	if got := l.jobProgressLocked(); got == nil {
		t.Fatal("route job progress nil")
	}
	// No info / no planned distance.
	l.frame.Cfg["job"] = json.RawMessage(`{}`)
	if l.jobProgressLocked() != nil {
		t.Fatal("no-info job progress")
	}
	l.frame.Cfg["job"] = json.RawMessage(`{"cargo":"c","delivery.time":2000}`)
	if l.jobProgressLocked() != nil {
		t.Fatal("no-planned-km job progress")
	}
	// placeHere: disabled/not connected/paused/no-frame/speed guard/silent nil.
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.settings["actionPrompt"] = map[string]any{"enabled": true}
	l.connected = true
	l.paused = nil
	if l.placeHereLocked() != nil {
		t.Fatal("placeHere passed guard")
	}
	l.connected = false
	if l.placeHereLocked() != nil {
		t.Fatal("placeHere disconnected")
	}
	l.connected = true
	l.hasFrame = false
	if l.placeHereLocked() != nil {
		t.Fatal("placeHere no frame")
	}
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.frame.Ch["truck.speed"] = json.RawMessage("20")
	if l.placeHereLocked() != nil {
		t.Fatal("placeHere fast")
	}
}

func TestW1b5BestStopBranches(t *testing.T) {
	_, l := w1b5Routed(t)
	// Route-aware search returns the fuel stop and skips unknown candidates.
	if res := l.bestStop("fuel"); res == nil || res.NodeUID != 2 {
		t.Fatalf("best stop = %+v", res)
	}
	// Unreachable candidate is skipped.
	l.world.stops = append(l.world.stops, Stop{NodeUID: 99, Facilities: []string{"gas_ico"}, X: 100, Y: 0})
	if res := l.bestStop("fuel"); res == nil {
		t.Fatal("best stop with unreachable candidate nil")
	}
	// More than five candidates truncate to five.
	for i := 0; i < 8; i++ {
		l.world.stops = append(l.world.stops, Stop{NodeUID: 2, Facilities: []string{"gas_ico"}, X: 100, Y: 0})
	}
	if res := l.bestStop("fuel"); res == nil || res.NodeUID != 2 {
		t.Fatal("best stop truncation")
	}
	// No route: nearest-drive search, >5 candidates truncate.
	_, n := w1b5StateWithFrame(t)
	n.world.stops = nil
	for i := 0; i < 8; i++ {
		n.world.stops = append(n.world.stops, Stop{NodeUID: 2, Facilities: []string{"gas_ico"}, X: 100, Y: 0})
	}
	if res := n.bestStop("fuel"); res == nil {
		t.Fatal("no-route best stop nil")
	}
	// No matching facilities -> nil.
	n.world.stops = nil
	if res := n.bestStop("fuel"); res != nil {
		t.Fatalf("facility-less best stop = %+v", res)
	}
	// Nil world / no frame / no placement.
	n.world = nil
	if n.bestStop("fuel") != nil {
		t.Fatal("nil-world best stop")
	}
	_, n2 := w1b5StateWithFrame(t)
	n2.hasFrame = false
	if n2.bestStop("fuel") != nil {
		t.Fatal("no-frame best stop")
	}
	n2.hasFrame = true
	delete(n2.frame.Ch, "truck.world.placement")
	if n2.bestStop("fuel") != nil {
		t.Fatal("no-placement best stop")
	}
}

func TestW1b5NeedsLoop(t *testing.T) {
	// Interval guard: a recent check is skipped.
	_, l := w1b5StateWithFrame(t)
	l.lastCheck = time.Now()
	l.maybeCheckNeeds()

	// skip variants: suggestions off / existing suggestion / disconnected /
	// paused all return before checkNeeds.
	for _, mutate := range []func(*legacyState){
		func(l *legacyState) { l.settings["suggestions"] = "off" },
		func(l *legacyState) { l.suggestion = &legacySuggestion{ID: "s"} },
		func(l *legacyState) { l.connected = false },
		func(l *legacyState) { l.paused = ptrBool(true) },
	} {
		_, s := w1b5StateWithFrame(t)
		s.lastCheck = time.Time{}
		mutate(s)
		s.maybeCheckNeeds()
	}

	// checkNeeds early return with an outstanding suggestion.
	_, c := w1b5StateWithFrame(t)
	c.suggestion = &legacySuggestion{ID: "s"}
	c.checkNeeds()

	// Fuel threshold triggers a suggestion broadcast.
	_, f := w1b5StateWithFrame(t)
	f.settings["fuel"] = map[string]any{"enabled": true, "thresholdPct": 25.0}
	f.frame.Ch["truck.fuel.amount"] = json.RawMessage("10")
	f.suggestion, f.lastCheck = nil, time.Time{}
	f.maybeCheckNeeds()
	if f.suggestion == nil {
		t.Fatal("fuel suggestion missing")
	}
	// Auto mode accepts immediately.
	_, a := w1b5StateWithFrame(t)
	a.settings["fuel"] = map[string]any{"enabled": true, "thresholdPct": 25.0}
	a.settings["suggestions"] = "auto"
	a.frame.Ch["truck.fuel.amount"] = json.RawMessage("10")
	a.suggestion, a.lastCheck = nil, time.Time{}
	a.maybeCheckNeeds()
	if a.suggestion != nil {
		t.Fatal("auto suggestion not accepted")
	}
	// Fuel stop already in the route -> heading() true, damage disabled.
	_, h := w1b5Routed(t)
	h.route.stops[0].Kind = "fuel"
	h.settings["fuel"] = map[string]any{"enabled": true, "thresholdPct": 25.0}
	h.settings["damage"] = map[string]any{"enabled": false}
	h.frame.Ch["truck.fuel.amount"] = json.RawMessage("10")
	h.suggestion = nil
	h.checkNeeds()
	if h.suggestion != nil {
		t.Fatal("heading fuel still suggested")
	}
	// Damage threshold triggers a service suggestion.
	_, d := w1b5StateWithFrame(t)
	d.settings["fuel"] = map[string]any{"enabled": false}
	d.settings["damage"] = map[string]any{"enabled": true, "thresholdPct": 10.0}
	d.frame.Ch["truck.wear.engine"] = json.RawMessage("0.6")
	d.suggestion = nil
	d.checkNeeds()
	if d.suggestion == nil || d.suggestion.Kind != "service" {
		t.Fatalf("damage suggestion = %+v", d.suggestion)
	}
	// No matching stops: both trySuggest calls fail and the loop re-locks.
	_, n := w1b5StateWithFrame(t)
	n.settings["fuel"] = map[string]any{"enabled": true, "thresholdPct": 25.0}
	n.settings["damage"] = map[string]any{"enabled": true, "thresholdPct": 10.0}
	n.frame.Ch["truck.fuel.amount"] = json.RawMessage("10")
	n.frame.Ch["truck.wear.engine"] = json.RawMessage("0.6")
	n.world.stops = nil
	n.suggestion = nil
	n.checkNeeds()
	if n.suggestion != nil {
		t.Fatal("suggestion without stops")
	}
	// Route without a stop of the requested kind: heading() returns false at
	// the end of its loop (and the suggestion is still broadcast).
	_, r := w1b5Routed(t)
	r.route.stops = []*destination{{ID: "x", Kind: "point"}}
	r.settings["fuel"] = map[string]any{"enabled": true, "thresholdPct": 25.0}
	r.settings["damage"] = map[string]any{"enabled": false}
	r.frame.Ch["truck.fuel.amount"] = json.RawMessage("10")
	r.suggestion = nil
	r.checkNeeds()
	if r.suggestion == nil {
		t.Fatal("heading-false fuel suggestion missing")
	}
	// Already-passed stops are skipped by the trip plan.
	_, p := w1b5Routed(t)
	w1b5SetFrame(t, p, `{"game":"ats","ch":{"truck.world.placement":{"pos":[200,0,0],"rot":[0,0,0]}}}`)
	p.route.stops = []*destination{{ID: "a", Kind: "point", Name: "A"}, {ID: "b", Kind: "point", Name: "B"}}
	p.route.stopEnd = []int{0, len(p.route.line) - 1}
	if plan := p.tripPlanLocked(); plan == nil {
		t.Fatal("passed-stop trip plan nil")
	}
	if !r.stopFits("fuel")(Stop{Facilities: []string{"gas_ico"}}) {
		t.Fatal("stopFits fuel")
	}
	// shown() with a detour value.
	detour := 42.0
	if got := (&bestStopResult{Detour: &detour}).shown(); got["detour"] != detour {
		t.Fatalf("shown detour = %v", got)
	}
}

func TestW1b5BestStopEdgeBranches(t *testing.T) {
	// Matching facility stop outside the route bounding box is skipped.
	_, l := w1b5Routed(t)
	l.world.stops = append(l.world.stops, Stop{NodeUID: 2, Facilities: []string{"gas_ico"}, X: 90000, Y: 90000})
	if res := l.bestStop("fuel"); res == nil {
		t.Fatal("bbox best stop nil")
	}
	// No start node (empty graph) and no route -> nil.
	_, n := w1b5StateWithFrame(t)
	n.world.graph = nav.GraphData{}
	if res := n.bestStop("fuel"); res != nil {
		t.Fatalf("no-start best stop = %+v", res)
	}
}

func TestW1b5RestPlanReachable(t *testing.T) {
	_, l := w1b5LongRouted(t)
	l.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "prefer": "any", "useSpareTime": true, "durationMin": 30.0}
	l.frame.Ch["rest.stop"] = json.RawMessage("50")
	l.route.onRoute = []onRouteStop{
		{Stop: Stop{NodeUID: 2, Facilities: []string{"parking_ico"}, X: 100, Y: 0}, Index: 1},
		{Stop: Stop{NodeUID: 3, Facilities: []string{"parking_ico"}, X: 200, Y: 0}, Index: 2},
	}
	plan := l.restPlanLocked()
	if plan == nil || plan["type"] != "required" {
		t.Fatalf("reachable rest plan = %v", plan)
	}
	// Progress nil (no truck frame) -> nil.
	_, l2 := w1b5LongRouted(t)
	l2.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "durationMin": 30.0}
	l2.frame.Ch["rest.stop"] = json.RawMessage("50")
	l2.hasFrame = false
	if l2.restPlanLocked() != nil {
		t.Fatal("no-progress rest plan")
	}
	// Destination not a job -> nil.
	_, l3 := w1b5LongRouted(t)
	l3.settings["rest"] = map[string]any{"enabled": true, "planOnRoute": true, "durationMin": 30.0}
	delete(l3.frame.Ch, "rest.stop")
	l3.route.destination.Kind = "point"
	plan = l3.restPlanLocked()
	if plan != nil {
		t.Fatalf("non-job rest plan = %v", plan)
	}
}

func TestW1b5ManualSuggestAndAccept(t *testing.T) {
	_, l := w1b5Routed(t)
	if _, err := l.manualSuggest("fuel"); err != nil {
		t.Fatalf("manual suggest fuel: %v", err)
	}
	l.suggestion = nil
	if _, err := l.manualSuggest("rest"); err != nil {
		t.Fatalf("manual suggest rest: %v", err)
	}
	l.suggestion = nil
	if _, err := l.manualSuggest("service"); err != nil {
		t.Fatalf("manual suggest service: %v", err)
	}
	l.suggestion = nil
	if _, err := l.manualSuggest("anything"); err != nil {
		t.Fatalf("manual suggest default: %v", err)
	}
	// acceptSuggestion with no suggestion returns after clearing.
	l.suggestion = nil
	l.acceptSuggestion()
	// acceptSuggestion trims the "on your route" suffix and sets the waypoint.
	l.suggestion = &legacySuggestion{ID: "s2", Kind: "fuel",
		Stop:    map[string]any{"name": "Fuel station · on your route", "lngLat": []float64{1, 2}},
		NodeUID: 2}
	l.acceptSuggestion()
	found := false
	for _, w := range l.waypoints {
		if w.Kind == "fuel" && w.Name == "Fuel station" {
			found = true
		}
	}
	if !found {
		t.Fatalf("accepted waypoint missing: %+v", l.waypoints)
	}
	// Integer helpers cover both comparison directions.
	if maxInt(5, 2) != 5 || minInt(5, 2) != 2 {
		t.Fatal("maxInt/minInt reverse")
	}
}
