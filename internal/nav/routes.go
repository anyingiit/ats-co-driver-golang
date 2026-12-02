package nav

import (
	"fmt"
	"math"
)

type RouteLookup struct {
	NodeUIDs     [][]NodeUid
	NodeUIDsFlat []NodeUid
	NodeUIDsSet  map[NodeUid]bool
}

type RerouteInfo struct {
	Reason   string
	OldKey   RouteKey
	NumIters int
}

type BuiltRoute struct {
	Key             RouteKey
	Route           []Neighbor
	Points          []LngLat
	Steps           []RouteStep
	Lookup          RouteLookup
	Distance        float64
	Duration        float64
	Reroute         *RerouteInfo
	FinalIsJob      bool
	DestinationKind string
}

func edgeBetween(graph GraphData, from, to NodeUid, dir Direction) (Neighbor, bool) {
	ns := graph[from]
	edges := ns.Forward
	if dir == Backward {
		edges = ns.Backward
	}
	for _, e := range edges {
		if e.NodeUID == to {
			return e, true
		}
	}
	return Neighbor{}, false
}

// BuildRouteFromNodeUids builds a route over consecutive graph nodes.
func BuildRouteFromNodeUids(uids []NodeUid, graph GraphData, lut NodeLUT) (BuiltRoute, error) {
	if len(uids) < 2 {
		return BuiltRoute{}, fmt.Errorf("need at least 2 node uids")
	}
	br := BuiltRoute{Lookup: RouteLookup{NodeUIDsSet: map[NodeUid]bool{}}}
	br.Route = []Neighbor{{NodeUID: uids[0], Distance: 0, Duration: 0, Direction: Forward, DlcGuard: -1}}
	br.Lookup.NodeUIDs = [][]NodeUid{uids}
	for i := 1; i < len(uids); i++ {
		e, ok := edgeBetween(graph, uids[i-1], uids[i], Forward)
		if !ok {
			e, ok = edgeBetween(graph, uids[i-1], uids[i], Backward)
		}
		if !ok {
			return BuiltRoute{}, fmt.Errorf("no edge %d -> %d", uids[i-1], uids[i])
		}
		br.Route = append(br.Route, e)
		br.Distance += e.Distance
		br.Duration += e.Duration
	}
	for _, uid := range uids {
		if !br.Lookup.NodeUIDsSet[uid] {
			br.Lookup.NodeUIDsSet[uid] = true
			br.Lookup.NodeUIDsFlat = append(br.Lookup.NodeUIDsFlat, uid)
		}
		if p, ok := lut[uid]; ok {
			br.Points = append(br.Points, LngLat{Lng: p.X, Lat: p.Y})
		}
	}
	br.Steps = append(br.Steps, RouteStep{Direction: Depart, Distance: 0, Duration: 0})
	br.Steps = append(br.Steps, RouteStep{Direction: Arrive, Distance: 0, Duration: 0, Banner: "Arrive"})
	return br, nil
}

// GenerateRouteFromKeys routes through one or more keys, ignoring failed keys.
func GenerateRouteFromKeys(keys []string, graph GraphData, lut NodeLUT, enabled map[int]bool) (BuiltRoute, error) {
	if len(keys) == 0 {
		return BuiltRoute{}, fmt.Errorf("empty keys")
	}
	var uids []NodeUid
	var br BuiltRoute
	for _, key := range keys {
		k, err := ParseRouteKey(key)
		if err != nil {
			continue
		}
		raw := FindRoute(k, graph, lut, enabled)
		if !raw.Success {
			continue
		}
		seg := []NodeUid{k.Start}
		for _, e := range raw.Route {
			if e.NodeUID != k.Start {
				seg = append(seg, e.NodeUID)
			}
		}
		if len(uids) == 0 {
			uids = append(uids, seg...)
		} else {
			uids = append(uids, seg[1:]...)
		}
	}
	if len(uids) < 2 {
		return BuiltRoute{}, fmt.Errorf("no usable route")
	}
	var err error
	br, err = BuildRouteFromNodeUids(uids, graph, lut)
	if err != nil {
		return BuiltRoute{}, err
	}
	br.Key, _ = ParseRouteKey(keys[0])
	return br, nil
}

// GenerateRoutes tries the requested key and, when it fails, the opposite direction.
func GenerateRoutes(key string, graph GraphData, lut NodeLUT, enabled map[int]bool) (BuiltRoute, int, error) {
	br, err := GenerateRouteFromKeys([]string{key}, graph, lut, enabled)
	if err == nil {
		return br, 1, nil
	}
	k, perr := ParseRouteKey(key)
	if perr == nil {
		opp := k
		if k.Direction == Forward {
			opp.Direction = Backward
		} else {
			opp.Direction = Forward
		}
		if s, e := CreateRouteKey(opp.Start, opp.End, opp.Direction, opp.Mode, opp.Map); e == nil {
			if br2, err2 := GenerateRouteFromKeys([]string{s}, graph, lut, enabled); err2 == nil {
				return br2, 2, nil
			}
		}
	}
	return BuiltRoute{}, 0, err
}

func Reroute(prev BuiltRoute, key string, graph GraphData, lut NodeLUT, enabled map[int]bool, reason string) (BuiltRoute, error) {
	br, _, err := GenerateRoutes(key, graph, lut, enabled)
	if err != nil {
		return BuiltRoute{}, err
	}
	br.Reroute = &RerouteInfo{Reason: reason, OldKey: prev.Key}
	return br, nil
}

func AddWaypoint(prev BuiltRoute, node NodeUid, graph GraphData, lut NodeLUT) (BuiltRoute, error) {
	mode := prev.Key.Mode
	mapKind := prev.Key.Map
	if mode == "" {
		mode = Fastest
	}
	if mapKind == "" {
		mapKind = MapUSA
	}
	k1, err := CreateRouteKey(prev.Key.Start, node, prev.Key.Direction, mode, mapKind)
	if err != nil {
		return BuiltRoute{}, err
	}
	k2, err := CreateRouteKey(node, prev.Key.End, prev.Key.Direction, mode, mapKind)
	if err != nil {
		return BuiltRoute{}, err
	}
	br1 := FindRouteFromKey(k1, graph, lut, map[int]bool{0: true, 99: true})
	br2 := FindRouteFromKey(k2, graph, lut, map[int]bool{0: true, 99: true})
	if !br1.Success || !br2.Success {
		return BuiltRoute{}, fmt.Errorf("waypoint not reachable")
	}
	uids := []NodeUid{prev.Key.Start}
	for _, e := range br1.Route[1:] {
		uids = append(uids, e.NodeUID)
	}
	for _, e := range br2.Route[1:] {
		uids = append(uids, e.NodeUID)
	}
	br, err := BuildRouteFromNodeUids(uids, graph, lut)
	if err != nil {
		return BuiltRoute{}, err
	}
	br.Reroute = &RerouteInfo{Reason: "waypoint", OldKey: prev.Key}
	return br, nil
}

func SliceAndSpreadRoute(br BuiltRoute, segmentIndex int) (BuiltRoute, error) {
	if segmentIndex < 0 || segmentIndex >= len(br.Lookup.NodeUIDs) {
		return BuiltRoute{}, fmt.Errorf("segment index out of range")
	}
	return br, nil
}

func CombineRoutes(a, b BuiltRoute) (BuiltRoute, error) {
	if a.Lookup.NodeUIDsFlat[len(a.Lookup.NodeUIDsFlat)-1] != b.Lookup.NodeUIDsFlat[0] {
		return BuiltRoute{}, fmt.Errorf("routes are not continuous")
	}
	uids := append(append([]NodeUid{}, a.Lookup.NodeUIDsFlat...), b.Lookup.NodeUIDsFlat[1:]...)
	return BuiltRoute{Lookup: RouteLookup{NodeUIDs: [][]NodeUid{uids}, NodeUIDsFlat: uids, NodeUIDsSet: toSet(uids)}}, nil
}

func toSet(uids []NodeUid) map[NodeUid]bool {
	m := map[NodeUid]bool{}
	for _, u := range uids {
		m[u] = true
	}
	return m
}

func RouteLengthMeters(points []LngLat) float64 {
	var total float64
	for i := 1; i < len(points); i++ {
		total += DistanceMeters(points[i-1], points[i])
	}
	return total
}

func RouteDistanceGame(br BuiltRoute) float64 { return br.Distance }

func RouteCenter(br BuiltRoute) LngLat {
	if len(br.Points) == 0 {
		return LngLat{}
	}
	return br.Points[len(br.Points)/2]
}

func RouteBearingAt(br BuiltRoute, i int) float64 {
	if i+1 >= len(br.Points) {
		return 0
	}
	return BearingDeg(br.Points[i], br.Points[i+1])
}

func RouteTotalDuration(br BuiltRoute) float64 { return br.Duration }

func RouteSegmentCount(br BuiltRoute) int { return len(br.Lookup.NodeUIDs) }

func RouteLookupConsistent(br BuiltRoute) bool { return len(br.Lookup.NodeUIDsFlat) >= 2 }

func RoutePointCount(br BuiltRoute) int { return len(br.Points) }

func RouteOffRouteMeters(br BuiltRoute, p LngLat) float64 {
	return math.Abs(DistanceMeters(p, RouteCenter(br)))
}

func (b BuiltRoute) Success() bool { return len(b.Route) >= 2 }
