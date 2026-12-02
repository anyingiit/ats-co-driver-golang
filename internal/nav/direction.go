package nav

import (
	"fmt"
	"math"
	"sort"
)

type PrefabNodeInfo struct {
	UID            NodeUid
	X, Z           float64
	ForwardItemUID NodeUid
}

type PrefabBranch struct {
	Points []GameXZ
}

type PrefabInfo struct {
	UID             NodeUid
	Token           string
	FerryLinkUID    *NodeUid
	NodeUIDs        []NodeUid
	OriginNodeIndex int
	Nodes           []PrefabNodeInfo
	LaneBranches    [][]PrefabBranch
}

// GetRelativePositionOfPoint returns "front" or "behind" for a game point vs truck heading.
func GetRelativePositionOfPoint(truck TruckPose, node GameXZ) string {
	theta := NormalizeRadians(float64(truck.Orientation.Heading)*2*math.Pi + math.Pi/2)
	dirX, dirY := math.Cos(theta), math.Sin(theta)
	vx := node.X - truck.Position.X
	vy := node.Y - truck.Position.Z
	if vx*dirX+vy*dirY < 0 {
		return "behind"
	}
	return "front"
}

// GetDirectionOnRoad uses scoreLine over the road segment to pick forward/backward.
func GetDirectionOnRoad(truck TruckPose, roadStart, roadEnd GameXZ, mapKind MapKind) Direction {
	p := LCCFor(mapKind)
	line := []LngLat{p.ToLngLat(roadStart), p.ToLngLat(roadEnd)}
	score := ScoreLineForTruck(line, truck, mapKind)
	if score >= 0 {
		return Forward
	}
	return Backward
}

func nearestPrefabNode(truck TruckPose, prefab PrefabInfo) PrefabNodeInfo {
	best := prefab.Nodes[0]
	bestD := math.Inf(1)
	for _, n := range prefab.Nodes {
		d := math.Hypot(n.X-truck.Position.X, n.Z-truck.Position.Z)
		if d < bestD {
			best, bestD = n, d
		}
	}
	return best
}

// GetDirectionOnPrefab picks the best lane branch (or nearest node fallback).
func GetDirectionOnPrefab(truck TruckPose, prefab PrefabInfo, mapKind MapKind) (NodeUid, Direction) {
	if prefab.FerryLinkUID != nil {
		return GetDirectionOnFerryPrefab(truck, prefab, mapKind)
	}
	p := LCCFor(mapKind)
	bestScore := math.Inf(-1)
	bestNode := NodeUid(0)
	found := false
	for ti, branches := range prefab.LaneBranches {
		for _, br := range branches {
			line := make([]LngLat, 0, len(br.Points))
			for _, pt := range br.Points {
				line = append(line, p.ToLngLat(pt))
			}
			score := ScoreLineForTruck(line, truck, mapKind)
			if score > bestScore {
				bestScore = score
				if ti < len(prefab.NodeUIDs) {
					bestNode = prefab.NodeUIDs[ti]
				}
				found = true
			}
		}
	}
	if !found {
		n := nearestPrefabNode(truck, prefab)
		bestNode = n.UID
	}
	dir := Backward
	for _, n := range prefab.Nodes {
		if n.UID == bestNode && n.ForwardItemUID == prefab.UID {
			dir = Forward
			break
		}
	}
	return bestNode, dir
}

func GetDirectionOnFerryPrefab(truck TruckPose, prefab PrefabInfo, mapKind MapKind) (NodeUid, Direction) {
	var exit *PrefabNodeInfo
	for i := range prefab.Nodes {
		n := &prefab.Nodes[i]
		if n.ForwardItemUID == prefab.UID {
			exit = n
			break
		}
	}
	if exit == nil {
		return 0, Backward
	}
	pos := GetRelativePositionOfPoint(truck, GameXZ{X: exit.X, Y: exit.Z})
	if pos == "behind" {
		return exit.UID, Backward
	}
	return exit.UID, Forward
}

type FromNodeAndDirection struct {
	FromNodeUID                   NodeUid
	Direction                     Direction
	AllowRetryInOppositeDirection bool
}

// CalculateFromNodeAndDirection resolves a start node/direction from a location
// description; simplified per REQ-NAV-017 (road fallback / prefab / graph retry).
func CalculateFromNodeAndDirection(truck TruckPose, prefab *PrefabInfo, roadStart, roadEnd *GameXZ, graphNodes []NodeUid, mapKind MapKind) (FromNodeAndDirection, error) {
	if prefab != nil {
		node, dir := GetDirectionOnPrefab(truck, *prefab, mapKind)
		inGraph := false
		for _, gn := range graphNodes {
			if gn == node {
				inGraph = true
				break
			}
		}
		if !inGraph {
			// retry from nearest graph node (direction falls back to forward)
			if len(graphNodes) == 0 {
				return FromNodeAndDirection{}, fmt.Errorf("empty graph")
			}
			sort.Slice(graphNodes, func(i, j int) bool { return graphNodes[i] < graphNodes[j] })
			return FromNodeAndDirection{FromNodeUID: graphNodes[0], Direction: Forward, AllowRetryInOppositeDirection: true}, nil
		}
		return FromNodeAndDirection{FromNodeUID: node, Direction: dir}, nil
	}
	if roadStart != nil && roadEnd != nil {
		dir := GetDirectionOnRoad(truck, *roadStart, *roadEnd, mapKind)
		dStart := math.Hypot(roadStart.X-truck.Position.X, roadStart.Y-truck.Position.Z)
		dEnd := math.Hypot(roadEnd.X-truck.Position.X, roadEnd.Y-truck.Position.Z)
		if len(graphNodes) >= 2 {
			if dStart <= dEnd {
				return FromNodeAndDirection{FromNodeUID: graphNodes[0], Direction: dir}, nil
			}
			return FromNodeAndDirection{FromNodeUID: graphNodes[1], Direction: dir}, nil
		}
	}
	return FromNodeAndDirection{}, fmt.Errorf("no location")
}
