package routes

import (
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

func load(t *testing.T) (nav.GraphData, nav.NodeLUT) {
	t.Helper()
	b, err := navtest.ReadFile(navtest.Golden("G-03/routing-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	g, lut, err := nav.LoadGraph(b)
	if err != nil {
		t.Fatal(err)
	}
	return g, lut
}

func uid(s string) nav.NodeUid {
	u, err := nav.ParseUIDHex(s)
	if err != nil {
		panic(err)
	}
	return u
}

func enabled() map[int]bool { return map[int]bool{0: true, 99: true} }

func runCase(t *testing.T, id string) {
	g, lut := load(t)
	switch id {
	case "TBD-NAV-004a":
		br, err := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		if err != nil || br.Distance != 300 || br.Duration != 10 {
			t.Fatalf("generate %+v err=%v", br, err)
		}
	case "TBD-NAV-004b":
		br, err := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-shortest-usa"}, g, lut, enabled())
		if err != nil || br.Distance != 200 || len(br.Steps) < 2 {
			t.Fatalf("shortest generate %+v err=%v", br, err)
		}
	case "TBD-NAV-004c":
		br, err := nav.GenerateRouteFromKeys([]string{"1001-1002-forward-fastest-usa", "1002-1004-forward-fastest-usa"}, g, lut, enabled())
		if err != nil || br.Distance != 200 || len(br.Lookup.NodeUIDsFlat) != 3 {
			t.Fatalf("multi-key %+v err=%v", br, err)
		}
	case "TBD-NAV-004d":
		if _, err := nav.GenerateRouteFromKeys([]string{"1001-1006-forward-fastest-usa", "1001-1004-forward-fastest-usa"}, g, lut, enabled()); err != nil {
			t.Fatalf("failed key should be ignored: %v", err)
		}
	case "TBD-NAV-004e":
		if _, err := nav.GenerateRouteFromKeys(nil, g, lut, enabled()); err == nil {
			t.Fatalf("empty keys must error")
		}
	case "TBD-NAV-004f":
		br, err := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		if err != nil || !br.Lookup.NodeUIDsSet[uid("1001")] || !br.Lookup.NodeUIDsSet[uid("1004")] {
			t.Fatalf("lookup %+v err=%v", br.Lookup, err)
		}
	case "TBD-NAV-005a":
		br, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if err != nil || br.Steps[len(br.Steps)-1].Direction != nav.Arrive {
			t.Fatalf("arrive step %+v err=%v", br.Steps, err)
		}
	case "TBD-NAV-005b":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		last := br.Steps[len(br.Steps)-1]
		if last.Distance != 0 || last.Duration != 0 {
			t.Fatalf("arrive must be 0/0: %+v", last)
		}
	case "TBD-NAV-005c":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if br.Steps[0].Direction != nav.Depart {
			t.Fatalf("first step depart")
		}
	case "TBD-NAV-005d":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if br.Steps[len(br.Steps)-1].Banner == "" {
			t.Fatalf("arrive banner empty")
		}
	case "TBD-NAV-006a":
		if br, iters, err := nav.GenerateRoutes("1001-1004-forward-fastest-usa", g, lut, enabled()); err != nil || iters != 1 || br.Distance != 300 {
			t.Fatalf("generate first %+v iters=%d err=%v", br, iters, err)
		}
	case "TBD-NAV-006b":
		if br, iters, err := nav.GenerateRoutes("1001-1004-backward-fastest-usa", g, lut, enabled()); err != nil || iters != 2 || !br.Success() {
			t.Fatalf("opposite retry %+v iters=%d err=%v", br, iters, err)
		}
	case "TBD-NAV-006c":
		if _, _, err := nav.GenerateRoutes("bad-key", g, lut, enabled()); err == nil {
			t.Fatalf("invalid key must error")
		}
	case "TBD-NAV-006d":
		if _, _, err := nav.GenerateRoutes("1001-1006-forward-fastest-usa", g, lut, enabled()); err == nil {
			t.Fatalf("unreachable key must error")
		}
	case "TBD-NAV-006e":
		if _, _, err := nav.GenerateRoutes("1001-1004-forward-fastest-usa", nav.GraphData{}, nav.NodeLUT{}, enabled()); err == nil {
			t.Fatalf("empty graph must error")
		}
	case "TBD-NAV-007a":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1002-forward-fastest-usa"}, g, lut, enabled())
		br, err := nav.Reroute(prev, "1001-1004-forward-fastest-usa", g, lut, enabled(), "off-route")
		if err != nil || br.Reroute == nil || br.Reroute.Reason != "off-route" {
			t.Fatalf("reroute %+v err=%v", br.Reroute, err)
		}
	case "TBD-NAV-007b":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1002-forward-fastest-usa"}, g, lut, enabled())
		br, _ := nav.Reroute(prev, "1001-1004-forward-shortest-usa", g, lut, enabled(), "replan")
		if br.Reroute == nil || br.Reroute.OldKey.Start != prev.Key.Start {
			t.Fatalf("reroute old key missing")
		}
	case "TBD-NAV-007c":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1002-forward-fastest-usa"}, g, lut, enabled())
		if _, err := nav.Reroute(prev, "bad", g, lut, enabled(), "x"); err == nil {
			t.Fatalf("reroute invalid must error")
		}
	case "TBD-NAV-008a":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		br, err := nav.AddWaypoint(prev, uid("1002"), g, lut)
		if err != nil || br.Lookup.NodeUIDsSet[uid("1002")] != true || len(br.Route) < 2 {
			t.Fatalf("waypoint %+v err=%v", br.Lookup, err)
		}
	case "TBD-NAV-008b":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		br, _ := nav.AddWaypoint(prev, uid("1002"), g, lut)
		if br.Reroute == nil || br.Reroute.Reason != "waypoint" {
			t.Fatalf("waypoint reroute info")
		}
	case "TBD-NAV-008c":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		if _, err := nav.AddWaypoint(prev, 9999, g, lut); err == nil {
			t.Fatalf("invalid waypoint must error")
		}
	case "TBD-NAV-008d":
		if _, err := nav.AddWaypoint(nav.BuiltRoute{}, 1002, g, lut); err == nil {
			t.Fatalf("empty route waypoint must error")
		}
	case "TBD-NAV-008e":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1002-forward-fastest-usa"}, g, lut, enabled())
		if _, err := nav.AddWaypoint(prev, uid("1002"), g, lut); err != nil {
			t.Fatalf("same waypoint should work: %v", err)
		}
	case "TBD-NAV-008f":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		br, err := nav.AddWaypoint(prev, uid("1002"), g, lut)
		if err != nil || br.Distance != 200 || prev.Distance != 300 {
			t.Fatalf("waypoint distance %v prev %v", br.Distance, prev.Distance)
		}
	case "TBD-NAV-008g":
		prev, _ := nav.GenerateRouteFromKeys([]string{"1001-1004-forward-fastest-usa"}, g, lut, enabled())
		if _, err := nav.AddWaypoint(prev, uid("1002"), nav.GraphData{}, nav.NodeLUT{}); err == nil {
			t.Fatalf("waypoint empty graph must error")
		}
	case "TBD-NAV-009a":
		br, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if err != nil || br.Distance != 200 || br.Duration != 20 {
			t.Fatalf("build by uids %+v err=%v", br, err)
		}
	case "TBD-NAV-009b":
		if _, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1004")}, g, lut); err == nil {
			t.Fatalf("missing edge must error")
		}
	case "TBD-NAV-009c":
		if _, err := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001")}, g, lut); err == nil {
			t.Fatalf("short uids must error")
		}
	case "TBD-NAV-010a":
		a, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002")}, g, lut)
		b, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1002"), uid("1004")}, g, lut)
		if _, err := nav.CombineRoutes(a, b); err != nil {
			t.Fatalf("combine %v", err)
		}
	case "TBD-NAV-010b":
		a, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002")}, g, lut)
		b, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1003"), uid("1004")}, g, lut)
		if _, err := nav.CombineRoutes(a, b); err == nil {
			t.Fatalf("non-continuous combine must error")
		}
	case "TBD-NAV-010c":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if _, err := nav.SliceAndSpreadRoute(br, 0); err != nil {
			t.Fatalf("slice 1 %v", err)
		}
	case "TBD-NAV-010d":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if _, err := nav.SliceAndSpreadRoute(br, 5); err == nil {
			t.Fatalf("slice out of range must error")
		}
	case "TBD-NAV-010e":
		br, _ := nav.BuildRouteFromNodeUids([]nav.NodeUid{uid("1001"), uid("1002"), uid("1004")}, g, lut)
		if !nav.RouteLookupConsistent(br) || nav.RoutePointCount(br) < 2 {
			t.Fatalf("lookup consistency")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
