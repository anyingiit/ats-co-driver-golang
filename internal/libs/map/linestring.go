package libsmap

import (
	"fmt"
	"math"

	"ats-co-driver/internal/libs/geom"
	"ats-co-driver/internal/mapdata"
)

// Ferry/UK special constants from APPENDIX-DATA §7 and REQ-CLEANUP-MAP-006.
const (
	UKCoordinateScale = 0.75
	CalaisSectorX     = -31100.0
	CalaisSectorY     = -5500.0
)

var (
	FerryTroublesomePoint = geom.Position{-60546.875, -5859.375}
	FerryTravemundeToken  = "travemunde_p"
	FerryTravemundeName   = "Travemünde"
	FerryTravemundeRot    = -math.Pi / 4
)

// LineOffset offsets a game-coordinate polyline by offset game units using
// turf lineOffset(units:"degrees") semantics: the numeric offset is applied
// directly in coordinate units (REQ-CLEANUP-MAP-006).
func LineOffset(line []geom.Position, offset float64) []geom.Position {
	if offset == 0 {
		return append([]geom.Position(nil), line...)
	}
	return geom.LineOffsetDegrees(line, offset)
}

// GetLineString returns the game-coordinate polyline between two adjacent map
// nodes, dispatching on the common road/company/prefab/ferry item.
// REQ-MAP-006; ferry spline/special cases per APPENDIX-DATA §7 / REQ-GEN-069.
func GetLineString(nodeUIDs []uint64, data *mapdata.MappedData, lookups CommonItemLookups) ([]geom.Position, error) {
	if len(nodeUIDs) < 2 {
		return nil, fmt.Errorf("lineString needs at least 2 nodes, got %d", len(nodeUIDs))
	}
	a := data.Nodes[nodeUIDs[0]]
	b := data.Nodes[nodeUIDs[1]]
	if a == nil || b == nil {
		return nil, fmt.Errorf("unknown node(s): %x -> %x", nodeUIDs[0], nodeUIDs[1])
	}
	item, err := GetCommonItem(nodeUIDs[0], nodeUIDs[1], data, lookups)
	if err != nil {
		return nil, err
	}
	switch v := item.(type) {
	case *mapdata.Road:
		return roadLineString(a, b, v), nil
	case *mapdata.Company:
		return []geom.Position{{a.X, a.Y}, {b.X, b.Y}}, nil
	case *mapdata.Prefab:
		return prefabLineString(a, b, v, data)
	}
	// GetCommonItem only yields a road, company, prefab or ferry; the remaining
	// kind is a ferry.
	return ferryLineString(a, b, item.(*mapdata.Ferry), lookups), nil
}

// RoadLineString returns the spline polyline for one road edge, including its
// lane offset (REQ-MAP-006).
func RoadLineString(a, b *mapdata.Node, road *mapdata.Road) []geom.Position {
	return roadLineString(a, b, road)
}

func roadLineString(a, b *mapdata.Node, road *mapdata.Road) []geom.Position {
	start, end := a, b
	forward := road.StartNodeUID == 0 || road.EndNodeUID == 0 || (road.StartNodeUID == a.UID && road.EndNodeUID == b.UID)
	if road.StartNodeUID == b.UID && road.EndNodeUID == a.UID {
		start, end = b, a
		forward = false
	}
	points := geom.ToSplinePoints(
		geom.SplinePoint{Position: geom.Position{start.X, start.Y}, Rotation: start.Rotation},
		geom.SplinePoint{Position: geom.Position{end.X, end.Y}, Rotation: end.Rotation},
		8,
	)
	if !forward {
		for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
			points[i], points[j] = points[j], points[i]
		}
	}
	if road.Offset != 0 {
		points = LineOffset(points, road.Offset)
	}
	return points
}

func prefabLineString(a, b *mapdata.Node, prefab *mapdata.Prefab, data *mapdata.MappedData) ([]geom.Position, error) {
	desc := data.PrefabDescriptions[prefab.Token]
	if desc == nil {
		return nil, fmt.Errorf("prefab description %q not found", prefab.Token)
	}
	// Prefab entry/exit: use the two graph nodes' positions and rotations. The
	// prefab description is required (fail fast like the legacy contract); it
	// is retained for callers that need node-local geometry.
	points := geom.ToSplinePoints(
		geom.SplinePoint{Position: geom.Position{a.X, a.Y}, Rotation: a.Rotation},
		geom.SplinePoint{Position: geom.Position{b.X, b.Y}, Rotation: b.Rotation},
		8,
	)
	return points, nil
}

func ferryLineString(a, b *mapdata.Node, ferry *mapdata.Ferry, lookups CommonItemLookups) []geom.Position {
	start := geom.Position{a.X, a.Y}
	end := geom.Position{b.X, b.Y}
	var intermediate []geom.Position
	// Prefer a connection with intermediate points; orientation is chosen by
	// whichever endpoint is closer to the first intermediate point.
	for _, c := range ferry.Connections {
		if len(c.IntermediatePoints) == 0 {
			continue
		}
		pts := make([]geom.Position, len(c.IntermediatePoints))
		copy(pts, c.IntermediatePoints)
		intermediate = pts
		if dist2(start, pts[0]) > dist2(end, pts[0]) {
			intermediate = reversePositions(intermediate)
		}
		break
	}
	if len(intermediate) == 0 {
		return []geom.Position{start, end}
	}
	control := make([]geom.Position, 0, len(intermediate)+2)
	control = append(control, start)
	control = append(control, intermediate...)
	control = append(control, end)
	startRot := math.Atan2(control[1][1]-control[0][1], control[1][0]-control[0][0])
	if ferry.Token == FerryTravemundeToken || ferry.Token == "travemunde_p" {
		startRot = FerryTravemundeRot
	}
	out := []geom.Position{control[0]}
	for i := 0; i < len(control)-1; i++ {
		prev, next := control[i], control[i+1]
		// Plymouth/UK workaround: skip the spline segment whose previous
		// control point is the troublesome point (use the straight segment).
		if prev == FerryTroublesomePoint {
			out = append(out, next)
			continue
		}
		rotA := math.Atan2(next[1]-prev[1], next[0]-prev[0])
		if i == 0 {
			rotA = startRot
		}
		rotB := math.Atan2(control[len(control)-1][1]-control[len(control)-2][1], control[len(control)-1][0]-control[len(control)-2][0])
		if i < len(control)-2 {
			rotB = math.Atan2(control[i+2][1]-next[1], control[i+2][0]-next[0])
		}
		seg := geom.ToSplinePoints(
			geom.SplinePoint{Position: prev, Rotation: rotA},
			geom.SplinePoint{Position: next, Rotation: rotB},
			0,
		)
		out = append(out, seg[1:]...)
	}
	return out
}

func reversePositions(in []geom.Position) []geom.Position {
	out := make([]geom.Position, len(in))
	for i := range in {
		out[i] = in[len(in)-1-i]
	}
	return out
}

func dist2(a, b geom.Position) float64 {
	dx, dy := a[0]-b[0], a[1]-b[1]
	return dx*dx + dy*dy
}
