// Package maplib prefabs engine (REQ-MAP-005/006; task-150).
// Clean-room implementation from REQ/INTERFACE docs; G-04 fixtures verify the
// minimal 2-point path; V-junction/parallel full stages remain P5 (see report).
package libsmap

import (
	"encoding/json"
	"math"
	"strconv"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/geom"
	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/mapdata"
)

type RoadString struct {
	Points      [][2]float64
	Offset      float64
	LanesLeft   int
	LanesRight  int
	SNC         int
	ENC         int
	Coordinates [][2]float64
	Parallel    bool
}

type Polygon struct {
	Points [][2]float64
	ZIndex int
	Color  int
}

type LaneBranch struct {
	CurvePoints     [][2]float64
	TargetNodeIndex int
	Angle           float64
	Semaphores      []SemaphoreRef
	TrafficRules    []TrafficRuleRef
}

type SemaphoreRef struct {
	SemaphoreID int
	CurveIndex  int
}

type TrafficRuleRef struct {
	Rule       string
	CurveIndex int
}

type Lane struct {
	Branches []LaneBranch
}

var colorZIndexes = map[int]int{(0): 3, (1): 0, (2): 2, (3): 1, (4): 99, (5): 98, (6): 97, (7): 96, (8): 95}

// ---- JSON fixture loaders (G-04) ----

type prefabJSON struct {
	UID             string   `json:"uid"`
	Token           string   `json:"token"`
	NodeUIDs        []string `json:"nodeUids"`
	OriginNodeIndex int      `json:"originNodeIndex"`
	X               float64  `json:"x"`
	Y               float64  `json:"y"`
	Hidden          bool     `json:"hidden"`
	FerryLinkUID    string   `json:"ferryLinkUid"`
}

type descNodeJSON struct {
	X, Y, Z, Rotation float64
	InputLanes        []int `json:"inputLanes"`
	OutputLanes       []int `json:"outputLanes"`
}

type mapPointJSON struct {
	X, Y       float64
	Neighbors  []int  `json:"neighbors"`
	Type       string `json:"type"`
	LanesLeft  any    `json:"lanesLeft"`
	LanesRight any    `json:"lanesRight"`
	Offset     float64
	Color      int `json:"color"`
	RoadOver   int `json:"roadOver"`
}

type navCurveJSON struct {
	Start       struct{ X, Y, Rotation float64 } `json:"start"`
	End         struct{ X, Y, Rotation float64 } `json:"end"`
	PrevLines   []int                            `json:"prevLines"`
	NextLines   []int                            `json:"nextLines"`
	SemaphoreID *int                             `json:"semaphoreId"`
	TrafficRule *string                          `json:"trafficRule"`
}

type descJSON struct {
	Token     string         `json:"token"`
	Path      string         `json:"path"`
	Nodes     []descNodeJSON `json:"nodes"`
	MapPoints []mapPointJSON `json:"mapPoints"`
	NavCurves []navCurveJSON `json:"navCurves"`
}

func uidFrom(s string) uint64 {
	if s == "" {
		return 0
	}
	u, err := jsonx.UIDFromHex(s)
	if err != nil {
		panic(err)
	}
	return u
}

// LoadPrefabItemJSON decodes a Prefab item (generator/G-04 fixture fields).
func LoadPrefabItemJSON(data []byte) (*mapdata.Prefab, error) {
	var raw prefabJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	p := &mapdata.Prefab{UID: uidFrom(raw.UID), Token: raw.Token, OriginNodeIndex: raw.OriginNodeIndex, X: raw.X, Y: raw.Y, Hidden: raw.Hidden}
	for _, u := range raw.NodeUIDs {
		p.NodeUIDs = append(p.NodeUIDs, uidFrom(u))
	}
	if raw.FerryLinkUID != "" {
		u := uidFrom(raw.FerryLinkUID)
		p.FerryLinkUID = &u
	}
	return p, nil
}

// LoadPrefabDescriptionJSON decodes a PrefabDescription document.
func LoadPrefabDescriptionJSON(token string, data []byte) (*mapdata.PrefabDescription, error) {
	var raw descJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	d := &mapdata.PrefabDescription{Token: token, Path: raw.Path}
	for _, n := range raw.Nodes {
		d.Nodes = append(d.Nodes, mapdata.DescNode{X: n.X, Y: n.Y, Z: n.Z, Rotation: n.Rotation, InputLanes: n.InputLanes, OutputLanes: n.OutputLanes})
	}
	for _, p := range raw.MapPoints {
		d.MapPoints = append(d.MapPoints, mapdata.MapPoint{X: p.X, Y: p.Y, Neighbors: p.Neighbors, Type: p.Type, LanesLeft: p.LanesLeft, LanesRight: p.LanesRight, Offset: p.Offset, Color: p.Color, RoadOver: p.RoadOver})
	}
	for _, c := range raw.NavCurves {
		nc := mapdata.NavCurve{
			StartX: c.Start.X, StartY: c.Start.Y, StartRot: c.Start.Rotation,
			EndX: c.End.X, EndY: c.End.Y, EndRot: c.End.Rotation,
			PrevLines: c.PrevLines, NextLines: c.NextLines, SemaphoreID: c.SemaphoreID, TrafficRule: c.TrafficRule,
		}
		d.NavCurves = append(d.NavCurves, nc)
	}
	return d, nil
}

// ---- ToMapPosition ----

func ToMapPosition(position [2]float64, prefab *mapdata.Prefab, desc *mapdata.PrefabDescription, nodes map[uint64]*mapdata.Node) [2]float64 {
	prefabOrigin := desc.Nodes[prefab.OriginNodeIndex]
	originNode := nodes[prefab.NodeUIDs[0]]
	originPosition := [2]float64{originNode.X, originNode.Y}
	prefabStart := [2]float64{originPosition[0] - prefabOrigin.X, originPosition[1] - prefabOrigin.Y}
	rotation := originNode.Rotation - prefabOrigin.Rotation
	p := [2]float64{position[0] + prefabStart[0], position[1] + prefabStart[1]}
	sin, cos := math.Sin(rotation), math.Cos(rotation)
	dx, dy := p[0]-originPosition[0], p[1]-originPosition[1]
	return [2]float64{cos*dx - sin*dy + originPosition[0], sin*dx + cos*dy + originPosition[1]}
}

// ---- road strings / polygons ----

func toNumberOrAuto(v any) int {
	switch x := v.(type) {
	case string:
		if x == "auto" {
			return -1
		}
		f, _ := strconv.ParseFloat(x, 64)
		return int(f)
	case float64:
		return int(x)
	case int:
		return x
	default:
		return -1
	}
}

func ToRoadStringsAndPolygons(desc *mapdata.PrefabDescription) ([]RoadString, []Polygon, bool) {
	var roadPoints []prefabRoadPoint
	polyIndex := map[int]int{}
	var polyPoints []mapdata.MapPoint
	for i, p := range desc.MapPoints {
		if p.Type == "road" {
			roadPoints = append(roadPoints, prefabRoadPoint{origin: i, x: p.X, y: p.Y, neighbors: p.Neighbors, lanesLeft: toNumberOrAuto(p.LanesLeft), lanesRight: toNumberOrAuto(p.LanesRight), offset: p.Offset, isStart: p.IsStart})
		} else {
			polyIndex[i] = len(polyPoints)
			polyPoints = append(polyPoints, p)
		}
	}

	roadStrings := buildPrefabRoadStrings(desc, roadPoints)

	// Polygons are connected components of non-road map points. Grouping only
	// by colour merged disjoint prefab parts into one self-intersecting ring;
	// the original generator emits one feature per component.
	var polygons []Polygon
	if len(polyPoints) > 0 {
		adj := make([][]int, len(polyPoints))
		for i, p := range polyPoints {
			for _, nb := range p.Neighbors {
				if j, ok := polyIndex[nb]; ok {
					adj[i] = append(adj[i], j)
				}
			}
		}
		visited := make([]bool, len(polyPoints))
		for start := range polyPoints {
			if visited[start] || len(adj[start]) == 0 {
				continue
			}
			component := []int{}
			prev := -1
			cur := start
			for cur >= 0 && !visited[cur] {
				visited[cur] = true
				component = append(component, cur)
				next := -1
				for _, nb := range adj[cur] {
					if nb != prev && !visited[nb] {
						next = nb
						break
					}
				}
				if next < 0 {
					for _, nb := range adj[cur] {
						if !visited[nb] {
							next = nb
							break
						}
					}
				}
				prev, cur = cur, next
			}
			if len(component) < 3 {
				continue
			}
			p := polyPoints[start]
			z := colorZIndexes[p.Color]
			if p.RoadOver != 0 {
				z += 10
			}
			poly := Polygon{ZIndex: z, Color: p.Color}
			for _, idx := range component {
				poly.Points = append(poly.Points, [2]float64{polyPoints[idx].X, polyPoints[idx].Y})
			}
			polygons = append(polygons, poly)
		}
	}

	isVJunction := len(roadStrings) == 2 && len(roadPoints) == 3 && len(desc.Nodes) == 3
	if isVJunction {
		nonZero := 0
		for _, p := range roadPoints {
			if p.offset != 0 {
				nonZero++
			}
		}
		isVJunction = nonZero == 1
	}
	return roadStrings, polygons, isVJunction
}

// prefabRoadPoint is one non-polygon map point in a prefab description.
type prefabRoadPoint struct {
	origin     int
	x, y       float64
	neighbors  []int
	lanesLeft  int
	lanesRight int
	offset     float64
	isStart    bool
}

// prefabSegment is one edge between two road map points. Attribute selection
// mirrors the reference implementation: the endpoint with fewer neighbours
// wins, otherwise the minimum lane/offset value is used.
type prefabSegment struct {
	a, b       int
	offset     float64
	lanesLeft  int
	lanesRight int
	snc, enc   int
	used       bool
}

type prefabRoadString struct {
	points     []int
	offset     float64
	lanesLeft  int
	lanesRight int
	snc, enc   int
}

func distanceXY(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x1-x2, y1-y2)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func buildPrefabRoadStrings(desc *mapdata.PrefabDescription, points []prefabRoadPoint) []RoadString {
	byOrigin := make(map[int]int, len(points))
	for i := range points {
		byOrigin[points[i].origin] = i
	}
	segments := make([]prefabSegment, 0, len(points))
	visited := make([]bool, len(points))
	for ai := range points {
		visited[ai] = true
		a := points[ai]
		for _, nbOrigin := range a.neighbors {
			bi, ok := byOrigin[nbOrigin]
			if !ok || visited[bi] {
				continue
			}
			b := points[bi]
			seg := prefabSegment{a: ai, b: bi, snc: len(a.neighbors), enc: len(b.neighbors)}
			if len(a.neighbors) < len(b.neighbors) {
				seg.offset, seg.lanesLeft, seg.lanesRight = a.offset, a.lanesLeft, a.lanesRight
			} else {
				seg.offset = math.Min(a.offset, b.offset)
				seg.lanesLeft = minInt(a.lanesLeft, b.lanesLeft)
				seg.lanesRight = minInt(a.lanesRight, b.lanesRight)
			}
			segments = append(segments, seg)
		}
	}

	shares := func(i int, p prefabRoadPoint) bool {
		return distanceXY(points[i].x, points[i].y, p.x, p.y) < 1
	}
	nearAnyNode := func(p prefabRoadPoint) bool {
		for _, n := range desc.Nodes {
			if distanceXY(p.x, p.y, n.X, n.Y) < 1 {
				return true
			}
		}
		return false
	}
	angleBetween := func(a, b prefabSegment) float64 {
		pa0, pa1 := points[a.a], points[a.b]
		pb0, pb1 := points[b.a], points[b.b]
		var ax, ay, bx, by float64
		switch {
		case distanceXY(pa0.x, pa0.y, pb0.x, pb0.y) < 1:
			ax, ay, bx, by = pa1.x-pa0.x, pa1.y-pa0.y, pb1.x-pb0.x, pb1.y-pb0.y
		case distanceXY(pa0.x, pa0.y, pb1.x, pb1.y) < 1:
			ax, ay, bx, by = pa1.x-pa0.x, pa1.y-pa0.y, pb0.x-pb1.x, pb0.y-pb1.y
		case distanceXY(pa1.x, pa1.y, pb0.x, pb0.y) < 1:
			ax, ay, bx, by = pa0.x-pa1.x, pa0.y-pa1.y, pb1.x-pb0.x, pb1.y-pb0.y
		default:
			ax, ay, bx, by = pa0.x-pa1.x, pa0.y-pa1.y, pb0.x-pb1.x, pb0.y-pb1.y
		}
		return math.Atan2(ax*by-ay*bx, ax*bx+ay*by)
	}
	canJoin := func(a, b prefabSegment) bool {
		if a.offset != b.offset {
			return false
		}
		sameLanes := a.lanesLeft == b.lanesLeft && a.lanesRight == b.lanesRight
		swapped := a.lanesLeft == b.lanesRight && a.lanesRight == b.lanesLeft
		if !sameLanes && !swapped {
			return false
		}
		for _, pa := range []prefabRoadPoint{points[a.a], points[a.b]} {
			if !pa.isStart {
				continue
			}
			for _, pb := range []prefabRoadPoint{points[b.a], points[b.b]} {
				if pb.isStart && distanceXY(pa.x, pa.y, pb.x, pb.y) < 2 {
					return false
				}
			}
		}
		noChoice := false
		switch {
		case distanceXY(points[a.a].x, points[a.a].y, points[b.a].x, points[b.a].y) < 1:
			noChoice = a.snc <= 2 && b.snc <= 2
		case distanceXY(points[a.a].x, points[a.a].y, points[b.b].x, points[b.b].y) < 1:
			noChoice = a.snc <= 2 && b.enc <= 2
		case distanceXY(points[a.b].x, points[a.b].y, points[b.a].x, points[b.a].y) < 1:
			noChoice = a.enc <= 2 && b.snc <= 2
		default:
			noChoice = a.enc <= 2 && b.enc <= 2
		}
		if noChoice {
			return true
		}
		const tolerance = 25 * math.Pi / 180
		return math.Abs(angleBetween(a, b)) > math.Pi-tolerance
	}

	build := func(segIndex int, start prefabRoadPoint) prefabRoadString {
		seg := &segments[segIndex]
		seg.used = true
		first, second := seg.a, seg.b
		if distanceXY(points[first].x, points[first].y, start.x, start.y) >= 2 {
			first, second = second, first
		}
		rs := prefabRoadString{points: []int{first, second}, offset: seg.offset, lanesLeft: seg.lanesLeft, lanesRight: seg.lanesRight, snc: seg.snc, enc: seg.enc}
		prevSeg := segIndex
		for {
			last := rs.points[len(rs.points)-1]
			best := -1
			bestAngle := math.Inf(1)
			for i := range segments {
				if segments[i].used || !(segments[i].a == last || segments[i].b == last) {
					continue
				}
				if !canJoin(segments[prevSeg], segments[i]) {
					continue
				}
				theta := angleBetween(segments[prevSeg], segments[i])
				if theta < bestAngle {
					bestAngle, best = theta, i
				}
			}
			if best < 0 {
				break
			}
			segments[best].used = true
			next := segments[best].a
			if next == last {
				next = segments[best].b
			}
			rs.points = append(rs.points, next)
			prevSeg = best
			if nearAnyNode(points[next]) {
				break
			}
		}
		return rs
	}

	var strings []prefabRoadString
	for _, node := range desc.Nodes {
		start := prefabRoadPoint{x: node.X, y: node.Y}
		for i := range segments {
			if segments[i].used {
				continue
			}
			if !shares(segments[i].a, start) && !shares(segments[i].b, start) {
				continue
			}
			strings = append(strings, build(i, start))
		}
	}
	// Segments that don't touch a prefab node still need to be drawn.
	for {
		unused := -1
		for i := range segments {
			if !segments[i].used {
				unused = i
				break
			}
		}
		if unused < 0 {
			break
		}
		start := points[segments[unused].a]
		strings = append(strings, build(unused, start))
	}

	// Split strings whose lane/offset attributes change mid-way, so the two
	// halves can be offset independently.
	var split []prefabRoadString
	for _, rs := range strings {
		if rs.offset <= 0 || rs.lanesLeft <= 0 || rs.lanesLeft != rs.lanesRight || len(rs.points) <= 2 {
			split = append(split, rs)
			continue
		}
		if len(rs.points) == 3 {
			first, last := points[rs.points[0]], points[rs.points[len(rs.points)-1]]
			if first.offset == last.offset && first.lanesLeft == last.lanesLeft && first.lanesRight == last.lanesRight {
				split = append(split, rs)
				continue
			}
		}
		diff := -1
		first := points[rs.points[0]]
		for i, pi := range rs.points {
			p := points[pi]
			if p.offset != first.offset || p.lanesLeft != first.lanesLeft || p.lanesRight != first.lanesRight {
				diff = i
				break
			}
		}
		if diff <= 0 || diff == len(rs.points)-1 {
			split = append(split, rs)
			continue
		}
		a := rs
		a.points = rs.points[:diff+1]
		a.offset, a.lanesLeft, a.lanesRight = first.offset, first.lanesLeft, first.lanesRight
		b := rs
		b.points = rs.points[diff:]
		p := points[rs.points[diff]]
		b.offset, b.lanesLeft, b.lanesRight = p.offset, p.lanesLeft, p.lanesRight
		split = append(split, a, b)
	}

	out := make([]RoadString, 0, len(split))
	for _, rs := range split {
		coords := make([][2]float64, len(rs.points))
		for i, pi := range rs.points {
			coords[i] = [2]float64{points[pi].x, points[pi].y}
		}
		base := RoadString{Points: coords, Coordinates: coords, Offset: rs.offset, LanesLeft: rs.lanesLeft, LanesRight: rs.lanesRight, SNC: rs.snc, ENC: rs.enc}
		if rs.offset <= 0 || rs.lanesLeft <= 0 || rs.lanesLeft != rs.lanesRight {
			out = append(out, base)
			continue
		}
		half := rs.offset/2 + float64(rs.lanesLeft)/2*4.5
		line := make([]geom.Position, len(coords))
		for i, c := range coords {
			line[i] = geom.Position{c[0], c[1]}
		}
		for _, side := range []struct {
			off  float64
			zero string
		}{{+half, "left"}, {-half, "right"}} {
			shifted := LineOffset(line, side.off)
			coords := make([][2]float64, len(shifted))
			for i, p := range shifted {
				coords[i] = [2]float64{p[0], p[1]}
			}
			rsOut := base
			rsOut.Offset = 0
			rsOut.Parallel = true
			rsOut.Points = coords
			if side.zero == "left" {
				rsOut.LanesLeft = 0
			} else {
				rsOut.LanesRight = 0
			}
			out = append(out, rsOut)
		}
	}
	return out
}

// ---- lane info ----

func curvePoints(c mapdata.NavCurve) [][2]float64 {
	pts := geom.ToSplinePoints(
		geom.SplinePoint{Position: geom.Position{c.StartX, c.StartY}, Rotation: c.StartRot},
		geom.SplinePoint{Position: geom.Position{c.EndX, c.EndY}, Rotation: c.EndRot},
		0,
	)
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{p[0], p[1]}
	}
	return out
}

func endingCurveToNode(desc *mapdata.PrefabDescription) map[int]int {
	out := map[int]int{}
	for nodeIndex, node := range desc.Nodes {
		for _, lane := range node.OutputLanes {
			out[lane] = nodeIndex
		}
	}
	return out
}

// walkCurves returns all curve paths from inputLane to ending nodes.
func walkCurves(desc *mapdata.PrefabDescription, inputLane int, ending map[int]int) [][]int {
	var paths [][]int
	var dfs func(curve int, prefix []int)
	dfs = func(curve int, prefix []int) {
		path := append(append([]int(nil), prefix...), curve)
		if _, ok := ending[curve]; ok && len(desc.NavCurves[curve].NextLines) == 0 {
			paths = append(paths, path)
			return
		}
		nexts := desc.NavCurves[curve].NextLines
		if len(nexts) == 0 {
			// An ending curve with no next lines was returned above, so nothing
			// is appended here.
			return
		}
		for _, nx := range nexts {
			dfs(nx, path)
		}
	}
	dfs(inputLane, nil)
	return paths
}

// angleBetweenVectors returns the angle between the first segment of first and
// the last segment of last. CalculateLaneInfo always feeds it spline output, so
// both slices hold at least two points.
func angleBetweenVectors(first, last [][2]float64) float64 {
	return base.AngleBetweenVectors(
		[2]base.Position{{first[0][0], first[0][1]}, {first[1][0], first[1][1]}},
		[2]base.Position{{last[len(last)-2][0], last[len(last)-2][1]}, {last[len(last)-1][0], last[len(last)-1][1]}},
	)
}

// CalculateLaneInfo returns node index -> lanes starting at that node.
func CalculateLaneInfo(desc *mapdata.PrefabDescription) map[int][]Lane {
	ending := endingCurveToNode(desc)
	out := map[int][]Lane{}
	for nodeIndex, node := range desc.Nodes {
		lanes := []Lane{}
		for _, inputLane := range node.InputLanes {
			if inputLane < 0 || inputLane >= len(desc.NavCurves) {
				continue
			}
			lane := Lane{}
			for _, path := range walkCurves(desc, inputLane, ending) {
				var pts [][2]float64
				branch := LaneBranch{}
				for _, ci := range path {
					curve := desc.NavCurves[ci]
					pts = append(pts, curvePoints(curve)...)
					if curve.SemaphoreID != nil {
						branch.Semaphores = append(branch.Semaphores, SemaphoreRef{SemaphoreID: *curve.SemaphoreID, CurveIndex: ci})
					}
					if curve.TrafficRule != nil {
						branch.TrafficRules = append(branch.TrafficRules, TrafficRuleRef{Rule: *curve.TrafficRule, CurveIndex: ci})
					}
				}
				// simplify tolerance 0.1 (REQ-MAP/generator prefab lane info)
				simplified := geom.Simplify(geomPositions(pts), 0.1)
				branch.CurvePoints = ptsFromGeom(simplified)
				if len(path) > 0 {
					if target, ok := ending[path[len(path)-1]]; ok {
						branch.TargetNodeIndex = target
					}
				}
				branch.Angle = angleBetweenVectors(branch.CurvePoints, branch.CurvePoints)
				lane.Branches = append(lane.Branches, branch)
			}
			lanes = append(lanes, lane)
		}
		out[nodeIndex] = lanes
	}
	return out
}

func geomPositions(pts [][2]float64) []geom.Position {
	out := make([]geom.Position, len(pts))
	for i, p := range pts {
		out[i] = geom.Position{p[0], p[1]}
	}
	return out
}

func ptsFromGeom(pts []geom.Position) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{p[0], p[1]}
	}
	return out
}

// CalculateNodeConnections returns node index -> unique ending node indices.
func CalculateNodeConnections(desc *mapdata.PrefabDescription) map[int][]int {
	ending := endingCurveToNode(desc)
	out := map[int][]int{}
	for nodeIndex, node := range desc.Nodes {
		for _, inputLane := range node.InputLanes {
			if inputLane < 0 || inputLane >= len(desc.NavCurves) {
				continue
			}
			for _, path := range walkCurves(desc, inputLane, ending) {
				last := path[len(path)-1]
				// walkCurves only returns paths that end on an ending curve.
				target := ending[last]
				found := false
				for _, existing := range out[nodeIndex] {
					if existing == target {
						found = true
						break
					}
				}
				if !found {
					out[nodeIndex] = append(out[nodeIndex], target)
				}
			}
		}
	}
	return out
}

var _ = jsonx.UIDToHex
