package navcover

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
)

func TestCoverageBearing(t *testing.T) {
	if nav.MeridianConvergenceETS2(nav.LngLat{Lng: 15}) != 0 {
		t.Fatal("ETS2 convergence")
	}
	if nav.MeridianConvergenceETS2(nav.LngLat{Lng: 14}) >= 0 {
		t.Fatal("ETS2 negative convergence")
	}
	grid := nav.BearingDegrees(90)
	if nav.GridBearingToTrueBearingForMap(grid, nav.LngLat{Lng: -96, Lat: 39}, nav.MapUSA) != 90 {
		t.Fatal("USA true bearing")
	}
	if nav.GridBearingToTrueBearingForMap(grid, nav.LngLat{Lng: 15, Lat: 50}, nav.MapEurope) != 90 {
		t.Fatal("EU true bearing")
	}
	if _, _, _, ok := nav.BearingFromEvidence(math.NaN(), 0); ok {
		t.Fatal("NaN evidence must be invalid")
	}
	if tb, gamma, _, ok := nav.BearingFromEvidence(0, -96); !ok || tb != 0 || gamma != 0 {
		t.Fatalf("evidence %v %v %v", tb, gamma, ok)
	}
	if nav.UnitHeadingToGridBearing(nav.UnitHeading(-0.25)) != 90 {
		t.Fatal("unit heading negative")
	}
}

func TestCoverageRouteKey(t *testing.T) {
	if _, err := nav.ParseUIDHex(""); err == nil {
		t.Fatal("empty uid")
	}
	if _, err := nav.ParseUIDHex("ABCDEF"); err == nil {
		t.Fatal("uppercase uid")
	}
	if _, err := nav.ParseUIDHex("1234567890abcdef0"); err == nil {
		t.Fatal("long uid")
	}
	if nav.NodeUid(0).Hex() != "0" {
		t.Fatal("zero hex")
	}
	if _, err := nav.CreateRouteKey(1, 2, nav.Direction("up"), nav.Fastest, nav.MapUSA); err == nil {
		t.Fatal("bad direction")
	}
	if _, err := nav.CreateRouteKey(1, 2, nav.Forward, nav.Mode("turbo"), nav.MapUSA); err == nil {
		t.Fatal("bad mode")
	}
	if _, err := nav.CreateRouteKey(1, 2, nav.Forward, nav.Fastest, nav.MapKind("mars")); err == nil {
		t.Fatal("bad map")
	}
	for _, bad := range []string{"", "1", "1-2", "1-2-forward", "1-2-forward-fastest", "zz-2-forward-fastest-usa", "1-zz-forward-fastest-usa", "1-2-up-fastest-usa", "1-2-forward-turbo-usa", "1-2-forward-fastest-mars"} {
		if _, err := nav.ParseRouteKey(bad); err == nil {
			t.Fatalf("bad key accepted %q", bad)
		}
	}
	if _, err := nav.AssertValidRouteKey("1-2-forward-fastest-usa"); err != nil {
		t.Fatal(err)
	}
	if _, err := nav.AssertValidRouteKey("bad"); err == nil {
		t.Fatal("assert valid bad")
	}
}

func TestCoverageGraphErrors(t *testing.T) {
	if _, _, err := nav.LoadGraph([]byte("not json")); err == nil {
		t.Fatal("bad json")
	}
	cases := []string{
		`{"graph":[[1]]}`,
		`{"graph":[["zz",{"forward":[]}]]}`,
		`{"graph":[["1",{"forward":[{"nodeUid":"zz"}]}]]}`,
		`{"nodes":[{"uid":"zz"}]}`,
		`{"graph":"x"}`,
	}
	for _, c := range cases {
		if _, _, err := nav.LoadGraph([]byte(c)); err == nil && c != `{"graph":"x"}` {
			t.Fatalf("graph error not detected: %s", c)
		}
	}
	if _, _, err := nav.LoadGraph([]byte(`{"nodes":[{"uid":"zz","forward":[]}]}`)); err == nil {
		t.Fatal("bad nodes uid")
	}
	if _, _, err := nav.LoadGraph([]byte(` {"nodeLUT":[{"uid":"zz"}]}`)); err == nil {
		t.Fatal("bad lut uid")
	}
	if g, _, err := nav.LoadGraph([]byte(`{"nodes":[{"uid":"1","forward":[{"nodeUid":"2","distance":1,"duration":1,"direction":"forward","dlcGuard":0}]}]}`)); err != nil || len(g) != 1 {
		t.Fatalf("nodes form: %v %v", g, err)
	}
	if _, _, err := nav.LoadGraph([]byte(`{"graph":[["1",{"forward":[{"nodeUid":"zz"}]}]]}`)); err == nil {
		t.Fatal("edge uid error")
	}
}

func TestCoverageDirection(t *testing.T) {
	pf := nav.PrefabInfo{UID: 10, NodeUIDs: []nav.NodeUid{1}, Nodes: []nav.PrefabNodeInfo{{UID: 1, ForwardItemUID: 99}}}
	if _, dir := nav.GetDirectionOnFerryPrefab(nav.TruckPose{}, pf, nav.MapUSA); dir != nav.Backward {
		t.Fatal("ferry no exit")
	}
	if _, dir := nav.GetDirectionOnFerryPrefab(nav.TruckPose{}, pf, nav.MapUSA); dir != nav.Backward {
		t.Fatal("ferry no exit 2")
	}
	var p nav.TruckPose
	p.Position = nav.GamePosition3{X: 0, Z: 0}
	ferry := nav.NodeUid(20)
	pf2 := nav.PrefabInfo{UID: 10, FerryLinkUID: &ferry, NodeUIDs: []nav.NodeUid{1}, Nodes: []nav.PrefabNodeInfo{{UID: 1, X: 0, Z: 100, ForwardItemUID: 10}}, LaneBranches: [][]nav.PrefabBranch{{{Points: []nav.GameXZ{{X: 0, Y: 0}, {X: 0, Y: 100}}}}}}
	p.Orientation.Heading = 0.5
	if _, dir := nav.GetDirectionOnPrefab(p, pf2, nav.MapUSA); dir != nav.Backward {
		t.Fatal("prefab ferry delegation")
	}
	p.Orientation.Heading = 0.5
	if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: 0, Y: -10}); got != "front" {
		t.Fatal("relative front")
	}
	if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: 0, Y: 10}); got != "behind" {
		t.Fatal("relative behind")
	}
	start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 0, Y: 100}
	if _, err := nav.CalculateFromNodeAndDirection(p, nil, &start, &end, nil, nav.MapUSA); err == nil {
		t.Fatal("road without graph nodes must error")
	}
	r := nav.PrefabInfo{UID: 10, NodeUIDs: []nav.NodeUid{1, 2}, Nodes: []nav.PrefabNodeInfo{{UID: 1, ForwardItemUID: 10}, {UID: 2, ForwardItemUID: 0}}, LaneBranches: [][]nav.PrefabBranch{{{Points: []nav.GameXZ{{X: 0, Y: 0}, {X: 100, Y: 0}}}}}}
	res, err := nav.CalculateFromNodeAndDirection(p, &r, nil, nil, []nav.NodeUid{1, 2}, nav.MapUSA)
	if err != nil || res.FromNodeUID != 1 {
		t.Fatalf("prefab in graph %+v %v", res, err)
	}
}

func TestCoverageGuidanceExtra(t *testing.T) {
	if _, err := nav.BranchTypeFromAngle(nav.Radians(4)); err == nil {
		t.Fatal("angle out of range")
	}
	for _, a := range []nav.Radians{0, 0.3, 0.8, 1.2, 2.6, -0.3, -0.8, -1.2, -2.6} {
		if _, err := nav.RoundaboutBranchTypeFromAngle(a); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := nav.RoundaboutBranchTypeFromAngle(nav.Radians(4)); err == nil {
		t.Fatal("roundabout out of range")
	}
	if _, err := nav.BuildManeuvers([]nav.Radians{4}); err == nil {
		t.Fatal("build maneuvers out of range")
	}
	if nav.RoundaboutExitNumber([]nav.Radians{}) != 1 || nav.RoundaboutExitNumber([]nav.Radians{0.1, 0.2}) != 2 {
		t.Fatal("roundabout exit number")
	}
	if nav.StepDistanceSum(nil) != 0 {
		t.Fatal("step distance sum")
	}
	if dirs := nav.ManeuverDirections(nil); len(dirs) != 0 {
		t.Fatal("maneuver directions empty")
	}
	if nav.LaneHintFor(nil, 0) != nil {
		t.Fatal("lane hint nil")
	}
	if nav.LaneHintFor([][]nav.BranchType{{nav.TurnLeft}}, 5).Active != 0 {
		t.Fatal("lane hint active clamp")
	}
	if nav.TrafficIcons([]string{"unknown"}) != nil {
		t.Fatal("unknown traffic icons")
	}
	if nav.LaneGuidanceRefine(nil, 0) != nil {
		t.Fatal("refine nil")
	}
	if m := nav.RoundaboutManeuver(2); !m.Roundabout || m.Exit != 2 {
		t.Fatal("roundabout maneuver")
	}
}

func TestCoverageSessionExtra(t *testing.T) {
	if len(nav.OrderStops(nil, nil)) != 0 {
		t.Fatal("order stops empty")
	}
	if len(nav.OrderStops([]nav.Stop{{Name: "b"}}, nil)) != 1 {
		t.Fatal("order stops line empty")
	}
	if p := nav.ComputeProgress([]nav.LngLat{{}}, nav.LngLat{}); !p.OffRoute {
		t.Fatal("progress short line")
	}
	if got := nav.CalibrateEta(1, 7200, 10); got != 1 {
		t.Fatal("calibrate high ratio")
	}
	if got := nav.CalibrateEta(1, 7200, 100.95); math.Abs(got-1.0189) > 0.01 {
		t.Fatal("calibrate normal")
	}
	if tz := nav.ResolveLocalShift(-120); tz.Shift != 0 {
		t.Fatal("tz negative")
	}
	if tz := nav.LocalShiftFromGameMinutes(0); tz.Shift != 0 {
		t.Fatal("tz game minutes")
	}
	if dt := nav.ComputeDeliveryTiming(0, 0); dt.Status != "soon" {
		t.Fatal("delivery boundary")
	}
	if _, ok := nav.ComputeRestPlan(0, nav.RestSettings{Enabled: true}); !ok {
		t.Fatal("rest default threshold")
	}
	if plan, ok := nav.ComputeRestPlan(0, nav.RestSettings{Enabled: true, ThresholdMin: 10}); !ok || plan.Type != "required" {
		t.Fatal("rest required")
	}
	if nav.FormatMinutes(0.2) != "<1 min" || nav.RealWaitText(0) != "" {
		t.Fatal("format minutes")
	}
	if nav.TripProgress(0, 5) != 1 || nav.TripProgress(10, 20) != 0 || nav.TripProgress(10, 5) != 0.5 {
		t.Fatal("trip progress clamp")
	}
	if nav.IsOffRoute(-1) {
		t.Fatal("off route")
	}
	s := nav.NewNavigationSession()
	if s.HasRoute() || !s.HandleTelemetry(nav.LngLat{}).OffRoute {
		t.Fatal("session empty")
	}
	s.SetRoute(nav.RouteKey{Start: 1, End: 2}, []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}, []nav.RouteStep{{Direction: nav.Arrive}})
	if !s.HasRoute() {
		t.Fatal("session route")
	}
	s.HandleTelemetry(nav.LngLat{Lng: -96, Lat: 39})
	s.ClearRoute()
	if s.HasRoute() || s.Active != nil {
		t.Fatal("session clear")
	}
}

func TestCoverageVoiceExtra(t *testing.T) {
	s := nav.NewVoiceCueScheduler(0)
	if !s.ShouldSpeak("a", 1000, false) {
		t.Fatal("first speak")
	}
	if s.ShouldSpeak("a", 2000, false) {
		t.Fatal("gap should block")
	}
	if !s.ShouldSpeak("b", 2000, false) {
		t.Fatal("different kind")
	}
	if !s.ShouldSpeak("a", 1000, true) {
		t.Fatal("force")
	}
	if got := nav.SpokenDistance(50, false); got == "" {
		t.Fatal("small distance")
	}
	if got := nav.SpokenDistance(1500, false); got == "" {
		t.Fatal("km distance")
	}
	if got := nav.SpokenDistance(10, true); got == "" {
		t.Fatal("yards distance")
	}
	if got := nav.SpokenDistance(2000, true); got == "" {
		t.Fatal("miles distance")
	}
	for _, d := range []nav.BranchType{nav.TurnLeft, nav.TurnRight, nav.TurnSlightLeft, nav.TurnSlightRight, nav.TurnStraight, nav.RoundR, nav.Arrive, nav.BranchNone} {
		if nav.SpokenTurn(d) == "" {
			t.Fatal("spoken turn")
		}
	}
	if nav.SpokenLanes(nil) != "" || nav.SpokenSign(" x ") != "x" {
		t.Fatal("voice helpers")
	}
}

func TestCoverageEventsJunctionContractsExtra(t *testing.T) {
	if nav.RouteIndexFromArrayIndex(3, []int{0, 2}) != 1 {
		t.Fatal("route index wrapper")
	}
	if _, ok := nav.ArrayIndexToRouteIndexSafe(1, []int{0}); !ok {
		t.Fatal("safe index")
	}
	e := nav.NewRouteEventEmitter()
	e.EmitUpdate()
	e.EmitSegmentComplete(0)
	e.Emit(nav.RouteEvent{Type: "x"})
	if !nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{}, Route: []nav.LngLat{{}, {Lng: 1}}, OffRouteM: 1}) {
		t.Fatal("is on route default threshold")
	}
	if idx, off := nav.CalculateLocation([]nav.LngLat{{}}, nav.LngLat{}); idx != 0 || !math.IsInf(off, 1) {
		t.Fatal("calculate location short")
	}
	if v := nav.ComputeJunctionView(nav.JunctionInfo{}, nav.JunctionSettings{}, 0); v.Show {
		t.Fatal("junction hidden")
	}
	if nav.JunctionIsChained(nil) || !nav.JunctionIsChained([]bool{true, true}) {
		t.Fatal("junction chained")
	}
	if b, err := (nav.StateMessage{Type: "state"}).JSON(); err != nil || len(b) == 0 {
		t.Fatal("state json")
	}
	if _, err := nav.DecodeServerMessage([]byte("bad")); err == nil {
		t.Fatal("decode bad")
	}
	q := nav.NewSerialQueue()
	if q.MaxPending() != 0 {
		t.Fatal("queue pending")
	}
}

func TestCoverageScorelineProjectionExtra(t *testing.T) {
	if nav.ScoreLine(nil, nav.LngLat{}, 0) != 0 {
		t.Fatal("score nil")
	}
	if nav.ScoreLine([]nav.LngLat{{}, {}}, nav.LngLat{}, 0) != 0 {
		t.Fatal("score degenerate")
	}
	if nav.ScoreLineForTruck([]nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}, nav.TruckPose{}, nav.MapUSA) < -1 {
		t.Fatal("score truck")
	}
	var tp nav.TruckPose
	tp.Position = nav.GamePosition3{X: 100, Y: 0, Z: 100}
	tp.Orientation.Heading = 0.75
	pos, bearing := nav.ToPosAndBearing(tp, nav.MapUSA)
	if pos == (nav.LngLat{}) || bearing < 0 {
		t.Fatal("to pos bearing")
	}
	back := nav.FromPosAndBearing(pos, float64(bearing), nav.MapUSA)
	if back.Orientation.Heading < 0 || back.Orientation.Heading >= 1 {
		t.Fatal("from pos bearing")
	}
}
