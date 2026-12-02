// Package graph implements the generator graph pipeline (REQ-GEN-029..052).
package graph

import (
	"fmt"
	"math"
	"sort"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

// Neighbor is a graph edge (REQ-MAP-017).
type Neighbor struct {
	NodeUID       uint64  `json:"nodeUid"`
	Distance      float64 `json:"distance"`
	Duration      float64 `json:"duration"`
	Direction     string  `json:"direction"`
	DlcGuard      int     `json:"dlcGuard"`
	IsOneLaneRoad bool    `json:"isOneLaneRoad,omitempty"`
	IsFerry       bool    `json:"isFerry,omitempty"`
}

// Neighbors is the forward/backward adjacency of one node.
type Neighbors struct {
	Forward  []Neighbor `json:"forward"`
	Backward []Neighbor `json:"backward"`
}

// ServiceArea is the graph serviceAreas value (REQ-MAP-018).
type ServiceArea struct {
	Facilities  []string `json:"facilities"`
	ItemUID     uint64   `json:"itemUid"`
	ItemType    int      `json:"itemType"`
	Description string   `json:"description"`
}

// Warnings are per-build counters.
type Warnings struct {
	InconsistentRoadLinks int
	UnknownNodeUids       int
	DroppedPrefabs        int
	FudgedEdges           int
	IslandCompanyEdges    int
}

// DebugFeature is one graph-debug.geojson feature.
type DebugFeature struct {
	Type       string         `json:"type"`
	Geometry   map[string]any `json:"geometry"`
	Properties map[string]any `json:"properties"`
}

// Result is the graph build output.
type Result struct {
	Graph        map[uint64]*Neighbors
	ServiceAreas map[uint64]*ServiceArea
	Debug        []DebugFeature
	Warnings     Warnings
}

const mphToMps = 0.44704
const defaultSpeedMph = 30.0

func duration(distance float64) float64 { return distance / (defaultSpeedMph * mphToMps) }

func distance(a, b *mapdata.Node) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	return math.Sqrt(dx*dx + dy*dy)
}

type itemRef struct {
	kind    string
	road    *mapdata.Road
	prefab  *mapdata.Prefab
	company *mapdata.Company
}

func lookup(d *loader.Data, uid uint64) (itemRef, bool) {
	if r, ok := d.Roads[uid]; ok {
		return itemRef{kind: "road", road: r}, true
	}
	if p, ok := d.Prefabs[uid]; ok {
		return itemRef{kind: "prefab", prefab: p}, true
	}
	if c, ok := d.Companies[uid]; ok {
		return itemRef{kind: "company", company: c}, true
	}
	return itemRef{}, false
}

func edge(d *loader.Data, from, to uint64, dir string, ref itemRef, ferryNodes map[uint64]bool) (Neighbor, bool) {
	n := d.Nodes[to]
	fromNode := d.Nodes[from]
	if n == nil || fromNode == nil {
		return Neighbor{}, false
	}
	dist := distance(fromNode, n)
	if ref.kind == "road" && !math.IsNaN(ref.road.Offset) && ref.road.Offset > 0 {
		dist = ref.road.Offset
	}
	return Neighbor{NodeUID: to, Distance: dist, Duration: duration(dist), Direction: dir, IsFerry: ferryNodes[from] || ferryNodes[to]}, true
}

// Build generates graph/serviceAreas/debug features from the mapdata view.
func Build(d *loader.Data) (*Result, error) {
	if d == nil || d.MappedData == nil {
		return nil, fmt.Errorf("nil mapped data")
	}
	res := &Result{Graph: map[uint64]*Neighbors{}, ServiceAreas: map[uint64]*ServiceArea{}}
	uids := make([]uint64, 0, len(d.Nodes))
	for uid := range d.Nodes {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		res.Graph[uid] = &Neighbors{}
	}
	ferryNodes := map[uint64]bool{}
	for _, f := range d.Ferries {
		ferryNodes[f.NodeUID] = true
		for _, c := range f.Connections {
			ferryNodes[c.NodeUID] = true
		}
	}
	for _, uid := range uids {
		n := d.Nodes[uid]
		add := func(itemUID uint64, dir string) {
			if itemUID == 0 {
				return
			}
			ref, ok := lookup(d, itemUID)
			if !ok {
				res.Warnings.InconsistentRoadLinks++
				return
			}
			var others []uint64
			switch ref.kind {
			case "road":
				if ref.road.StartNodeUID == uid {
					others = []uint64{ref.road.EndNodeUID}
				} else if ref.road.EndNodeUID == uid {
					others = []uint64{ref.road.StartNodeUID}
				}
			case "prefab":
				for _, nu := range ref.prefab.NodeUIDs {
					if nu != uid {
						others = append(others, nu)
					}
				}
			case "company":
				others = []uint64{ref.company.NodeUID}
			}
			for _, to := range others {
				if _, ok := d.Nodes[to]; !ok {
					res.Warnings.UnknownNodeUids++
					continue
				}
				e, ok := edge(d, uid, to, dir, ref, ferryNodes)
				if !ok {
					continue
				}
				if dir == "forward" {
					res.Graph[uid].Forward = append(res.Graph[uid].Forward, e)
				} else {
					res.Graph[uid].Backward = append(res.Graph[uid].Backward, e)
				}
			}
		}
		add(n.ForwardItemUID, "forward")
		add(n.BackwardItemUID, "backward")
	}
	for _, f := range d.Ferries {
		from := f.NodeUID
		if _, ok := d.Nodes[from]; !ok {
			continue
		}
		for _, c := range f.Connections {
			to := c.NodeUID
			if _, ok := d.Nodes[to]; !ok {
				continue
			}
			dist := c.Distance
			if math.IsNaN(dist) || dist == 0 {
				dist = distance(d.Nodes[from], d.Nodes[to])
			}
			res.Graph[from].Forward = append(res.Graph[from].Forward, Neighbor{NodeUID: to, Distance: dist, Duration: duration(dist), Direction: "forward", IsFerry: true})
		}
	}
	// Service areas: every facility POI whose node (or item nodes) belongs to the
	// area, grouped by area node; itemType follows the owning map item (2=prefab,
	// 3=company) and description lists the facility kinds (REQ-MAP-018).
	for _, area := range d.MapAreas {
		nodeSet := map[uint64]bool{}
		for _, nu := range area.NodeUIDs {
			nodeSet[nu] = true
		}
		facilities := map[string]bool{}
		for _, poi := range d.Pois {
			hit := nodeSet[poi.NodeUID]
			for _, nu := range poi.ItemNodeUIDs {
				if nodeSet[nu] {
					hit = true
				}
			}
			if hit && poi.Icon != "" {
				facilities[poi.Icon] = true
			}
		}
		if len(facilities) == 0 {
			continue
		}
		fac := make([]string, 0, len(facilities))
		for f := range facilities {
			fac = append(fac, f)
		}
		sort.Strings(fac)
		target := uint64(0)
		if len(area.NodeUIDs) > 0 {
			target = area.NodeUIDs[0]
		}
		kinds := make([]string, 0, len(fac))
		for _, f := range fac {
			kinds = append(kinds, facilityKind(f))
		}
		res.ServiceAreas[target] = &ServiceArea{Facilities: fac, ItemUID: area.UID, ItemType: areaItemType(fac), Description: areaDescription(kinds)}
	}
	for _, uid := range uids {
		n := d.Nodes[uid]
		res.Debug = append(res.Debug, DebugFeature{Type: "Feature", Geometry: map[string]any{"type": "Point", "coordinates": []float64{n.X, n.Y}}, Properties: map[string]any{"debugType": "detail", "tag": "graphNode", "nodeUid": fmt.Sprintf("%x", uid)}})
	}
	return res, nil
}

func facilityKind(icon string) string {
	switch icon {
	case "gas_ico":
		return "fuel"
	case "parking_ico":
		return "parking"
	case "service_ico":
		return "service"
	case "weigh_station_ico":
		return "weigh station"
	case "dealer_ico":
		return "dealer"
	case "garage_large_ico":
		return "garage"
	case "recruitment_ico":
		return "recruitment"
	}
	return icon
}
func areaItemType(facilities []string) int {
	for _, f := range facilities {
		if f == "dealer_ico" || f == "garage_large_ico" {
			return 3
		}
	}
	return 2
}
func areaDescription(kinds []string) string {
	if len(kinds) == 0 {
		return "service area"
	}
	out := "service area: "
	for i, k := range kinds {
		if i > 0 {
			out += ", "
		}
		out += k
	}
	return out
}

// Check runs the lightweight graph self-check (REQ-GEN-051).
func Check(res *Result) (checked int, unrouteable int) {
	for _, n := range res.Graph {
		checked++
		if len(n.Forward) == 0 && len(n.Backward) == 0 {
			unrouteable++
		}
	}
	return checked, unrouteable
}

// Demo converts a graph result into the demo graph JSON (REQ-GEN-052).
func Demo(d *loader.Data, res *Result) map[string]any {
	nodes := [][]any{}
	uids := make([]uint64, 0, len(res.Graph))
	for uid := range res.Graph {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
	for _, uid := range uids {
		n := d.Nodes[uid]
		if n == nil {
			continue
		}
		nodes = append(nodes, []any{fmt.Sprintf("%x", uid), []float64{n.X, n.Y}})
	}
	return map[string]any{"demoGraph": graphEntries(res), "demoNodes": nodes, "demoCompanies": []any{}, "demoCompanyDefs": []any{}}
}

func graphEntries(res *Result) [][]any {
	uids := make([]uint64, 0, len(res.Graph))
	for uid := range res.Graph {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	out := [][]any{}
	for _, uid := range uids {
		n := res.Graph[uid]
		conv := func(xs []Neighbor) []map[string]any {
			items := []map[string]any{}
			for _, e := range xs {
				items = append(items, map[string]any{"n": fmt.Sprintf("%x", e.NodeUID), "l": e.Distance, "m": e.Duration, "d": map[bool]string{true: "f", false: "b"}[e.Direction == "forward"], "g": e.DlcGuard})
			}
			return items
		}
		out = append(out, []any{fmt.Sprintf("%x", uid), map[string]any{"f": conv(n.Forward), "b": conv(n.Backward)}})
	}
	return out
}
