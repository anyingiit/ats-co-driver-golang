package startdirection

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
)

func pose(x, z, heading float64) nav.TruckPose {
	var p nav.TruckPose
	p.Position = nav.GamePosition3{X: x, Z: z}
	p.Orientation.Heading = nav.UnitHeading(heading)
	return p
}

func prefabEast(forwardItem nav.NodeUid) nav.PrefabInfo {
	return nav.PrefabInfo{
		UID: 100, Token: "pf_east", NodeUIDs: []nav.NodeUid{1, 2}, OriginNodeIndex: 0,
		Nodes:        []nav.PrefabNodeInfo{{UID: 1, X: 0, Z: 0, ForwardItemUID: forwardItem}, {UID: 2, X: 100, Z: 0, ForwardItemUID: 0}},
		LaneBranches: [][]nav.PrefabBranch{{{Points: []nav.GameXZ{{X: 0, Y: 0}, {X: 100, Y: 0}}}}},
	}
}

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-011a":
		p := nav.FromPosAndBearing(nav.LngLat{Lng: -96, Lat: 39}, 90, nav.MapUSA)
		ll, bearing := nav.ToPosAndBearing(p, nav.MapUSA)
		if math.Abs(ll.Lng-(-96)) > 1e-4 || math.Abs(float64(bearing)-90) > 1 {
			t.Fatalf("USA roundtrip pos=%v bearing=%v", ll, bearing)
		}
	case "TBD-NAV-011b":
		p := nav.FromPosAndBearing(nav.LngLat{Lng: 10, Lat: 50}, 0, nav.MapEurope)
		ll, bearing := nav.ToPosAndBearing(p, nav.MapEurope)
		if math.Abs(ll.Lng-10) > 1e-4 || math.Abs(float64(bearing)) > 1 {
			t.Fatalf("EU roundtrip pos=%v bearing=%v", ll, bearing)
		}
	case "TBD-NAV-011c":
		for _, h := range []float64{0, 0.25, 0.5, 0.75, -0.25} {
			p := pose(0, 0, h)
			ll, bearing := nav.ToPosAndBearing(p, nav.MapUSA)
			back := nav.FromPosAndBearing(ll, float64(bearing), nav.MapUSA)
			if math.Abs(back.Position.X) > 1e-2 || math.Abs(back.Position.Z) > 1e-2 {
				t.Fatalf("heading %v roundtrip game=%v", h, back.Position)
			}
			diff := math.Abs(float64(back.Orientation.Heading) - h)
			if diff > 0.01 && math.Abs(diff-1) > 0.01 {
				t.Fatalf("heading %v roundtrip %v", h, back.Orientation.Heading)
			}
		}
	case "TBD-NAV-013a":
		start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 0, Y: 100}
		if got := nav.GetDirectionOnRoad(pose(0, 50, 0), start, end, nav.MapUSA); got != nav.Backward {
			t.Fatalf("south-facing truck got %v want backward", got)
		}
	case "TBD-NAV-013b":
		start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 0, Y: 100}
		if got := nav.GetDirectionOnRoad(pose(0, 50, 0.5), start, end, nav.MapUSA); got != nav.Forward {
			t.Fatalf("north-facing truck got %v want forward", got)
		}
	case "TBD-NAV-013c":
		start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 100, Y: 0}
		if got := nav.GetDirectionOnRoad(pose(50, 0, 0.75), start, end, nav.MapEurope); got != nav.Forward {
			t.Fatalf("east-facing europe truck got %v want forward", got)
		}
	case "TBD-NAV-014a":
		pf := prefabEast(100)
		node, dir := nav.GetDirectionOnPrefab(pose(10, 0, 0.75), pf, nav.MapUSA)
		if node != 1 || dir != nav.Forward {
			t.Fatalf("lane branch direction node=%v dir=%v", node, dir)
		}
	case "TBD-NAV-014b":
		pf := prefabEast(999)
		_, dir := nav.GetDirectionOnPrefab(pose(10, 0, 0.75), pf, nav.MapUSA)
		if dir != nav.Backward {
			t.Fatalf("forwardItem mismatch dir=%v want backward", dir)
		}
	case "TBD-NAV-014c":
		pf := nav.PrefabInfo{UID: 100, NodeUIDs: []nav.NodeUid{1, 2}, Nodes: []nav.PrefabNodeInfo{{UID: 1, X: 0, Z: 0, ForwardItemUID: 999}, {UID: 2, X: 100, Z: 0, ForwardItemUID: 0}}}
		node, dir := nav.GetDirectionOnPrefab(pose(90, 0, 0.75), pf, nav.MapUSA)
		if node != 2 || dir != nav.Backward {
			t.Fatalf("nearest fallback node=%v dir=%v", node, dir)
		}
	case "TBD-NAV-014d":
		ferry := nav.NodeUid(200)
		pf := prefabEast(100)
		pf.FerryLinkUID = &ferry
		pf.Nodes[0].ForwardItemUID = 100
		node, dir := nav.GetDirectionOnFerryPrefab(pose(0, 190, 0), pf, nav.MapUSA)
		if node != 1 || dir != nav.Backward {
			t.Fatalf("ferry delegate node=%v dir=%v", node, dir)
		}
	case "TBD-NAV-014e":
		pf := prefabEast(100)
		if _, dir := nav.GetDirectionOnPrefab(pose(10, 0, 0.75), pf, nav.MapEurope); dir != nav.Forward {
			t.Fatalf("europe prefab dir=%v", dir)
		}
	case "TBD-NAV-015a":
		pf := prefabEast(100)
		if _, dir := nav.GetDirectionOnFerryPrefab(pose(0, 50, 0.75), pf, nav.MapUSA); dir != nav.Forward {
			t.Fatalf("ferry front dir=%v want forward", dir)
		}
	case "TBD-NAV-015b":
		pf := prefabEast(100)
		if _, dir := nav.GetDirectionOnFerryPrefab(pose(0, 190, 0), pf, nav.MapUSA); dir != nav.Backward {
			t.Fatalf("ferry behind dir=%v want backward", dir)
		}
	case "TBD-NAV-016a":
		p := pose(0, 0, 0.25)
		if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: -100, Y: 0}); got != "front" {
			t.Fatalf("west point got %v", got)
		}
		if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: 100, Y: 0}); got != "behind" {
			t.Fatalf("east point got %v", got)
		}
	case "TBD-NAV-016b":
		p := pose(0, 0, 0.5)
		if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: 0, Y: -100}); got != "front" {
			t.Fatalf("south point got %v", got)
		}
		if got := nav.GetRelativePositionOfPoint(p, nav.GameXZ{X: 0, Y: 100}); got != "behind" {
			t.Fatalf("north point got %v", got)
		}
		neg := pose(0, 0, -0.25)
		if got := nav.GetRelativePositionOfPoint(neg, nav.GameXZ{X: 100, Y: 0}); got != "front" {
			t.Fatalf("negative heading point got %v", got)
		}
	case "TBD-NAV-017a":
		start, end := nav.GameXZ{X: 0, Y: 0}, nav.GameXZ{X: 0, Y: 100}
		res, err := nav.CalculateFromNodeAndDirection(pose(0, 40, 0.5), nil, &start, &end, []nav.NodeUid{1, 2}, nav.MapUSA)
		if err != nil || res.FromNodeUID != 1 || res.AllowRetryInOppositeDirection {
			t.Fatalf("road fallback %+v err=%v", res, err)
		}
	case "TBD-NAV-017b":
		if _, err := nav.CalculateFromNodeAndDirection(pose(0, 0, 0), nil, nil, nil, nil, nav.MapUSA); err == nil {
			t.Fatalf("unknown location must error")
		}
	case "TBD-NAV-017c":
		pf := prefabEast(100)
		res, err := nav.CalculateFromNodeAndDirection(pose(10, 0, 0.75), &pf, nil, nil, []nav.NodeUid{1, 2}, nav.MapUSA)
		if err != nil || res.FromNodeUID != 1 || res.Direction != nav.Forward {
			t.Fatalf("prefab in graph %+v err=%v", res, err)
		}
	case "TBD-NAV-017d":
		pf := prefabEast(100)
		res, err := nav.CalculateFromNodeAndDirection(pose(10, 0, 0.75), &pf, nil, nil, []nav.NodeUid{3, 4}, nav.MapUSA)
		if err != nil || !res.AllowRetryInOppositeDirection {
			t.Fatalf("prefab retry %+v err=%v", res, err)
		}
	case "TBD-NAV-017e":
		ferry := nav.NodeUid(200)
		pf := prefabEast(100)
		pf.FerryLinkUID = &ferry
		if _, dir := nav.GetDirectionOnPrefab(pose(0, 190, 0), pf, nav.MapUSA); dir != nav.Backward {
			t.Fatalf("ferry prefab direction %v", dir)
		}
	case "TBD-NAV-017f":
		pf := prefabEast(100)
		if _, err := nav.CalculateFromNodeAndDirection(pose(0, 0, 0), &pf, nil, nil, nil, nav.MapUSA); err == nil {
			t.Fatalf("empty graph must error")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
