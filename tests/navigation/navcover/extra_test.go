package navcover

import (
	"math"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/nav"
)

func TestNavcoverProjectionHelpers(t *testing.T) {
	if nav.ToLngLatGame(nav.GameXZ{}, nav.MapUSA) != nav.AtsLCC.ToLngLat(nav.GameXZ{}) {
		t.Fatal("ToLngLatGame")
	}
	if nav.ToGameXZ(nav.LngLat{Lng: -96, Lat: 39}, nav.MapEurope) != nav.Ets2LCC.ToGameXZ(nav.LngLat{Lng: -96, Lat: 39}) {
		t.Fatal("ToGameXZ wrapper")
	}
	if nav.DistanceGame(nav.GameXZ{}, nav.GameXZ{X: 3, Y: 4}) != 5 {
		t.Fatal("DistanceGame")
	}
	if math.Abs(nav.ToDegrees(3.141592653589793)) != 180 {
		t.Fatal("ToDegrees")
	}
	if nav.MidPoint(nav.GameXZ{}, nav.GameXZ{X: 2, Y: 2}) != (nav.GameXZ{X: 1, Y: 1}) {
		t.Fatal("MidPoint")
	}
	if nav.GetExtent(nil) != ([4]float64{}) {
		t.Fatal("GetExtent empty")
	}
	if ext := nav.GetExtent([]nav.GameXZ{{X: 2, Y: 3}, {X: -1, Y: 5}, {X: 4, Y: -2}}); ext != ([4]float64{-1, -2, 4, 5}) {
		t.Fatal("GetExtent")
	}
	if nav.RealSecondsToGameSeconds(2) != 40 {
		t.Fatal("RealSecondsToGameSeconds")
	}
	if nav.BearingDegreesBetween(nav.LngLat{Lng: -96, Lat: 39}, nav.LngLat{Lng: -96, Lat: 39}) != 0 {
		t.Fatal("BearingDegreesBetween")
	}
	// ETS2 non-UK and UK roundtrip via ToGameXZ method branches.
	for _, p := range [][2]float64{{15, 50}, {-1.5, 53}, {10, 50}} {
		ll := nav.LngLat{Lng: p[0], Lat: p[1]}
		g := nav.Ets2LCC.ToGameXZ(ll)
		back := nav.Ets2LCC.ToLngLat(g)
		if !nav.ApproxFloat(back.Lng, ll.Lng, 1e-9) || !nav.ApproxFloat(back.Lat, ll.Lat, 1e-9) {
			t.Fatalf("ets2 roundtrip %v -> %v -> %v", ll, g, back)
		}
	}
}

func TestNavcoverRouteHelpers(t *testing.T) {
	line := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
	if nav.RouteLengthMeters(line) <= 0 || nav.RouteLengthMeters(nil) != 0 {
		t.Fatal("RouteLengthMeters")
	}
	br := nav.BuiltRoute{Distance: 10, Duration: 2, Points: line}
	if nav.RouteDistanceGame(br) != 10 || nav.RouteTotalDuration(br) != 2 || nav.RouteSegmentCount(br) != 0 {
		t.Fatal("route totals")
	}
	if nav.RouteCenter(br) != line[1] || nav.RouteCenter(nav.BuiltRoute{}) != (nav.LngLat{}) {
		t.Fatal("RouteCenter")
	}
	if nav.RouteBearingAt(br, 5) != 0 || nav.RouteBearingAt(br, 0) == 0 {
		t.Fatal("RouteBearingAt")
	}
	if nav.RouteOffRouteMeters(br, line[0]) < 0 {
		t.Fatal("RouteOffRouteMeters")
	}
	g := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		2: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		3: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward}}},
	}
	lut := nav.NodeLUT{1: {}, 2: {X: 1}, 3: {X: 2}}
	a, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{1, 2}, g, lut)
	if err != nil {
		t.Fatal(err)
	}
	b, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{2, 3}, g, lut)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nav.CombineRoutes(a, b); err != nil {
		t.Fatal(err)
	}
	if _, err := nav.CombineRoutes(a, a); err == nil {
		t.Fatal("non-continuous combine must fail")
	}
	if _, err := nav.SliceAndSpreadRoute(a, 5); err == nil {
		t.Fatal("bad slice must fail")
	}
	if _, err := nav.AddWaypoint(nav.BuiltRoute{}, 1, g, lut); err == nil {
		t.Fatal("empty waypoint must fail")
	}
	a.Key = nav.RouteKey{Start: 1, End: 2, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}
	if _, err := nav.AddWaypoint(a, 3, g, lut); err != nil {
		t.Fatal(err)
	}
	if _, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{1, 3}, g, lut); err == nil {
		t.Fatal("missing edge must fail")
	}
	if _, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{1}, g, lut); err == nil {
		t.Fatal("short uids must fail")
	}
	// Disconnected multi-key -> BuildRoute error branch.
	g2 := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		2: {},
		3: {Forward: []nav.Neighbor{{NodeUID: 4, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		4: {},
	}
	if _, err := nav.GenerateRouteFromKeys([]string{"1-2-forward-fastest-usa", "3-4-forward-fastest-usa"}, g2, nav.NodeLUT{}, nil); err == nil {
		t.Fatal("disconnected keys must fail")
	}
	if _, err := nav.GenerateRouteFromKeys([]string{"bad"}, g2, nav.NodeLUT{}, nil); err == nil {
		t.Fatal("bad keys must fail")
	}
}

func TestNavcoverGraphAndRouting(t *testing.T) {
	bad := []string{
		"not-json",
		`{"graph":[123]}`,
		`{"graph":[[123,{}]]}`,
		`{"graph":[["1",123]]}`,
		`{"graph":[["1",{"forward":[{"nodeUid":"zz"}]}]]}`,
		`{"graph":[["1",{"backward":[{"nodeUid":"zz"}]}]]}`,
		`{"graph":{"nodes":[{"uid":"zz"}]}}`,
		`{"nodeLUT":[{"uid":"zz"}]}`,
		`{"nodeLUT":123}`,
		`{"nodes":123}`,
		`{"nodes":[{"uid":"zz"}]}`,
	}
	for _, b := range bad {
		if _, _, err := nav.LoadGraph([]byte(b)); err == nil {
			t.Fatalf("expected error for %s", b)
		}
	}
	if g, _, err := nav.LoadGraph([]byte(" {\n\"nodes\":[{\"uid\":\"1\"}]}")); err != nil || len(g) != 1 {
		t.Fatalf("nodes form %v %v", g, err)
	}
	if _, _, err := nav.LoadGraph([]byte(`{"graph":[]}`)); err != nil {
		t.Fatal(err)
	}
	stale := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 4, Distance: 10, Duration: 10, Direction: nav.Forward}, {NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		2: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		3: {Forward: []nav.Neighbor{{NodeUID: 4, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		4: {Forward: []nav.Neighbor{{NodeUID: 5, Distance: 20, Duration: 20, Direction: nav.Forward}}},
		5: {},
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 5, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, stale, nav.NodeLUT{}, nil); !r.Success || r.Distance != 23 {
		t.Fatalf("stale route %+v", r)
	}
	mixed := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Backward}}},
		2: {Backward: []nav.Neighbor{{NodeUID: 3, Distance: 1, Duration: 1, Direction: nav.Backward}}},
		3: {},
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 3, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, mixed, nav.NodeLUT{}, nil); !r.Success || r.Distance != 2 {
		t.Fatalf("mixed route %+v", r)
	}
	if r := nav.FindRouteFromKey("bad", mixed, nav.NodeLUT{}, nil); r.Success {
		t.Fatal("bad key route")
	}
}

func TestNavcoverMiscBranches(t *testing.T) {
	if !nav.GuardOk(nil, 0) || !nav.GuardOk(nil, 5) || !nav.GuardOk(map[int]bool{5: true}, 5) || nav.GuardOk(map[int]bool{5: true}, 6) {
		t.Fatal("GuardOk")
	}
	g := nav.GraphData{1: {Forward: []nav.Neighbor{{NodeUID: 2, DlcGuard: 5}}}, 2: {}}
	if !nav.UsableNodes(g, nil)[1] || nav.UsableNodes(g, map[int]bool{})[1] {
		t.Fatal("UsableNodes")
	}
	if len(nav.OwnedStateNames([]string{"foo.scs"})) != 0 || len(nav.OwnedStateNames([]string{"dlc_tex.scs"})) != 0 {
		t.Fatal("OwnedStateNames")
	}
	stops := []nav.Stop{{Name: "b", LngLat: nav.LngLat{Lng: -95.95, Lat: 39}}, {Name: "a", LngLat: nav.LngLat{Lng: -95.95, Lat: 39}}}
	if got := nav.OrderStops(stops, []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}); got[0].Name != "a" {
		t.Fatalf("stop tie %+v", got)
	}
	if nav.TripProgress(10, -5) != 1 {
		t.Fatal("trip progress clamp")
	}
	s := nav.NewNavigationSession()
	s.SetRoute(nav.RouteKey{Start: 1, End: 2}, []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}, []nav.RouteStep{{Direction: nav.Arrive}})
	if p := s.HandleTelemetry(nav.LngLat{Lng: -96, Lat: 39.1}); !p.OffRoute || s.OffRouteSinceMillis == 0 {
		t.Fatalf("offroute session %+v", p)
	}
	// ADR-007 waiting path with a blocked first request.
	q := nav.NewSerialQueue()
	started := make(chan struct{})
	release := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = q.Submit(nav.RouteRequest{Work: func() (string, error) { close(started); <-release; return "a", nil }})
	}()
	<-started
	go func() { _, _ = q.Submit(nav.RouteRequest{Work: func() (string, error) { return "b", nil }}) }()
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if q.MaxPending() < 1 {
		t.Fatal("pending not observed")
	}
	// CalculateFromNodeAndDirection branches.
	var truck nav.TruckPose
	truck.Position = nav.GamePosition3{X: 0, Z: 40}
	start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 0, Y: 100}
	if res, err := nav.CalculateFromNodeAndDirection(truck, nil, &start, &end, []nav.NodeUid{1, 2}, nav.MapUSA); err != nil || res.FromNodeUID != 1 {
		t.Fatalf("road start %+v %v", res, err)
	}
	truck.Position.Z = 90
	if res, err := nav.CalculateFromNodeAndDirection(truck, nil, &start, &end, []nav.NodeUid{1, 2}, nav.MapUSA); err != nil || res.FromNodeUID != 2 {
		t.Fatalf("road end %+v %v", res, err)
	}
}

func TestNavcoverMoreBranches(t *testing.T) {
	g := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 5, Duration: 5, Direction: nav.Forward}, {NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward}}},
		2: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 10, Duration: 10, Direction: nav.Forward}}},
		3: {},
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 3, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, nil); !r.Success || r.Distance != 5 {
		t.Fatalf("worse candidate route %+v", r)
	}
	if _, err := nav.GenerateRouteFromKeys([]string{"bad", "1-3-forward-fastest-usa"}, g, nav.NodeLUT{}, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := nav.LoadGraph([]byte(`{"graph":[["1",{"forward":[{"nodeUid":"2","distance":1,"duration":1,"direction":"forward","dlcGuard":0}]}]]}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := nav.LoadGraph([]byte(`{"graph":{"nodes":[{"uid":"1","forward":[]}]}}`)); err != nil {
		t.Fatal(err)
	}
}

func TestNavcoverCompletionBranches(t *testing.T) {
	if _, _, err := nav.LoadGraph([]byte("{}")); err != nil {
		t.Fatal(err)
	}
	g := nav.GraphData{1: {}, 2: {}}
	if _, err := nav.GenerateRouteFromKeys([]string{"1-1-forward-fastest-usa"}, g, nav.NodeLUT{}, nil); err == nil {
		t.Fatal("single-node route must fail BuildRoute")
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 1, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, nil); !r.Success || len(r.Route) != 1 {
		t.Fatalf("same node route %+v", r)
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 2, Direction: nav.Backward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, nil); r.Success {
		t.Fatalf("unreachable backward route %+v", r)
	}
}

func TestNavcoverGuardSkip(t *testing.T) {
	g := nav.GraphData{1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: nav.Forward, DlcGuard: 5}}}, 2: {}}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 2, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, map[int]bool{}); r.Success {
		t.Fatalf("guard skip route %+v", r)
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 2, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, map[int]bool{5: true}); !r.Success {
		t.Fatalf("guard allowed route %+v", r)
	}
}

func TestNavcoverEmptyDirection(t *testing.T) {
	g := nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 1, Duration: 1, Direction: ""}}},
		2: {},
	}
	if r := nav.FindRoute(nav.RouteKey{Start: 1, End: 2, Direction: nav.Forward, Mode: nav.Fastest, Map: nav.MapUSA}, g, nav.NodeLUT{}, nil); !r.Success || r.Distance != 1 {
		t.Fatalf("empty direction route %+v", r)
	}
}

func TestNavcoverProjectionDepth(t *testing.T) {
	base := nav.LccParams{Lat1: 33, Lat2: 45, Lat0: 39, Lon0: -96, FactorEast: 0.000176689948, FactorNorth: -0.00017706234, Radius: 6370997}
	// Equal standard parallels branch in projInit.
	eq := base
	eq.Lat2 = 33
	_ = eq.ToLngLat(nav.GameXZ{X: 100, Y: 100})
	// NaN branch: invalid standard parallel forces NaN ns then fallback sin(lat1).
	bad := base
	bad.Lat2 = 200
	_ = bad.ToLngLat(nav.GameXZ{X: 100, Y: 100})
	// adjustLon positive overflow (lon > SPI) and negative overflow (lon < -SPI).
	east := base
	east.Lon0 = 170
	_ = east.ToLngLat(nav.GameXZ{X: 1e8, Y: 1e7})
	west := base
	west.Lon0 = -170
	_ = west.ToLngLat(nav.GameXZ{X: -1e8, Y: -1e7})
	// NormalizeRadians negative-mod branch.
	if got := nav.NormalizeRadians(-2 * math.Pi); math.Abs(got) > 1e-9 {
		t.Fatalf("NormalizeRadians(-2pi)=%v", got)
	}
}
