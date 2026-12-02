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
	default:
		return -1
	}
}

func ToRoadStringsAndPolygons(desc *mapdata.PrefabDescription) ([]RoadString, []Polygon, bool) {
	type rp struct {
		idx        int
		x, y       float64
		neighbors  []int
		lanesLeft  int
		lanesRight int
		offset     float64
	}
	var roadPoints []rp
	var polyPoints []mapdata.MapPoint
	for i, p := range desc.MapPoints {
		if p.Type == "road" {
			roadPoints = append(roadPoints, rp{idx: i, x: p.X, y: p.Y, neighbors: p.Neighbors, lanesLeft: toNumberOrAuto(p.LanesLeft), lanesRight: toNumberOrAuto(p.LanesRight), offset: p.Offset})
		} else {
			polyPoints = append(polyPoints, p)
		}
	}

	var roadStrings []RoadString
	if len(roadPoints) > 0 {
		// Build segments for neighbour pairs (i<j), then greedily join chains.
		type seg struct{ i, j int }
		var segs []seg
		for a := range roadPoints {
			for _, nb := range roadPoints[a].neighbors {
				if nb > a && nb < len(roadPoints) {
					segs = append(segs, seg{a, nb})
				}
			}
		}
		if len(segs) == 0 {
			for a := 0; a+1 < len(roadPoints); a++ {
				segs = append(segs, seg{a, a + 1})
			}
		}
		used := make([]bool, len(segs))
		for si, sg := range segs {
			if used[si] {
				continue
			}
			used[si] = true
			chain := []int{sg.i, sg.j}
			p0 := roadPoints[sg.i]
			for {
				last := chain[len(chain)-1]
				lastPoint := roadPoints[last]
				if lastPoint.lanesLeft != p0.lanesLeft || lastPoint.lanesRight != p0.lanesRight || lastPoint.offset != p0.offset {
					break
				}
				extended := false
				for k, cand := range segs {
					if used[k] {
						continue
					}
					next := -1
					switch {
					case cand.i == last:
						next = cand.j
					case cand.j == last:
						next = cand.i
					default:
						continue
					}
					candPoint := roadPoints[next]
					if candPoint.lanesLeft != p0.lanesLeft || candPoint.lanesRight != p0.lanesRight || candPoint.offset != p0.offset {
						continue
					}
					chain = append(chain, next)
					used[k] = true
					extended = true
					break
				}
				if !extended {
					break
				}
			}
			points := make([][2]float64, len(chain))
			for k, ci := range chain {
				points[k] = [2]float64{roadPoints[ci].x, roadPoints[ci].y}
			}
			rs := RoadString{
				Points:      points,
				Coordinates: points,
				Offset:      p0.offset,
				LanesLeft:   p0.lanesLeft,
				LanesRight:  p0.lanesRight,
				SNC:         len(roadPoints[chain[0]].neighbors),
				ENC:         len(roadPoints[chain[len(chain)-1]].neighbors),
				Parallel:    false,
			}
			roadStrings = append(roadStrings, rs)
		}
	}

	// Polygons: group non-road points by color preserving first-seen order.
	var polygons []Polygon
	if len(polyPoints) > 0 {
		seen := map[int]int{}
		for _, p := range polyPoints {
			z := colorZIndexes[p.Color]
			if p.RoadOver != 0 {
				z += 10
			}
			key := z
			if idx, ok := seen[key]; ok {
				polygons[idx].Points = append(polygons[idx].Points, [2]float64{p.X, p.Y})
			} else {
				seen[key] = len(polygons)
				polygons = append(polygons, Polygon{Points: [][2]float64{{p.X, p.Y}}, ZIndex: z, Color: p.Color})
			}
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
