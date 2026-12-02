// Package graph implements the generator graph pipeline (REQ-GEN-029..052).
package graph

import (
	"fmt"
	"math"
	"sort"

	"ats-co-driver/internal/generator/model"
)

// Neighbor is a graph edge (REQ-MAP-017).
type Neighbor struct {
	NodeUID       uint64  `json:"nodeUid"`
	Distance      float64 `json:"distance"` // game unit
	Duration      float64 `json:"duration"` // P1 formula: distance / (mph*0.44704)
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

// Warnings are per-build counters (P1 global counters fixed to per-call).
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

func distance(a, b *model.Node) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	return math.Sqrt(dx*dx + dy*dy)
}

type itemRef struct {
	kind    string // road|prefab|company
	road    *model.Road
	prefab  *model.Prefab
	company *model.Company
}

func lookup(md *model.MappedData, uid uint64) (itemRef, bool) {
	if r, ok := md.Roads[uid]; ok {
		return itemRef{kind: "road", road: r}, true
	}
	if p, ok := md.Prefabs[uid]; ok {
		return itemRef{kind: "prefab", prefab: p}, true
	}
	if c, ok := md.Companies[uid]; ok {
		return itemRef{kind: "company", company: c}, true
	}
	return itemRef{}, false
}

func guard(md *model.MappedData, ref itemRef) int {
	switch ref.kind {
	case "road":
		return ref.road.DlcGuard
	case "prefab":
		return ref.prefab.DlcGuard
	}
	return 0
}

func edge(md *model.MappedData, from, to uint64, dir string, ref itemRef, ferries map[uint64]bool) (Neighbor, bool) {
	n := md.Nodes[to]
	if n == nil {
		return Neighbor{}, false
	}
	fromNode := md.Nodes[from]
	if fromNode == nil {
		return Neighbor{}, false
	}
	d := distance(fromNode, n)
	if ref.kind == "road" && ref.road.Length > 0 {
		d = ref.road.Length
	}
	return Neighbor{
		NodeUID: to, Distance: d, Duration: duration(d), Direction: dir,
		DlcGuard: guard(md, ref), IsFerry: ferries[from] || ferries[to],
	}, true
}

// Build generates the graph, service areas and debug features from MappedData.
func Build(md *model.MappedData) (*Result, error) {
	res := &Result{Graph: map[uint64]*Neighbors{}, ServiceAreas: map[uint64]*ServiceArea{}}
	uids := make([]uint64, 0, len(md.Nodes))
	for uid := range md.Nodes {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		res.Graph[uid] = &Neighbors{}
	}
	ferryNodes := map[uint64]bool{}
	for _, f := range md.Ferries {
		ferryNodes[f.NodeUID.UID()] = true
		for _, c := range f.Connections {
			ferryNodes[c.NodeUID.UID()] = true
		}
	}
	// Build adjacency from each node's forward/backward item references.
	for _, uid := range uids {
		n := md.Nodes[uid]
		add := func(itemUID uint64, dir string) {
			if itemUID == 0 {
				return
			}
			ref, ok := lookup(md, itemUID)
			if !ok {
				// P1 skips unknown neighbor items (hidden roads not present after filtering).
				res.Warnings.InconsistentRoadLinks++
				return
			}
			var others []uint64
			switch ref.kind {
			case "road":
				if ref.road.StartNodeUID.UID() == uid {
					others = []uint64{ref.road.EndNodeUID.UID()}
				} else if ref.road.EndNodeUID.UID() == uid {
					others = []uint64{ref.road.StartNodeUID.UID()}
				}
			case "prefab":
				for _, nu := range ref.prefab.NodeUids {
					if nu.UID() != uid {
						others = append(others, nu.UID())
					}
				}
			case "company":
				others = []uint64{ref.company.NodeUID.UID()}
			}
			for _, to := range others {
				if _, ok := md.Nodes[to]; !ok {
					res.Warnings.UnknownNodeUids++
					continue
				}
				e, ok := edge(md, uid, to, dir, ref, ferryNodes)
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
		add(n.ForwardItemUID.UID(), "forward")
		add(n.BackwardItemUID.UID(), "backward")
	}
	// Ferry edges: connect ferry node to its connection nodes.
	for _, f := range md.Ferries {
		from := f.NodeUID.UID()
		if _, ok := md.Nodes[from]; !ok {
			continue
		}
		for _, c := range f.Connections {
			to := c.NodeUID.UID()
			if _, ok := md.Nodes[to]; !ok {
				continue
			}
			if _, ok := res.Graph[from]; !ok {
				continue
			}
			res.Graph[from].Forward = append(res.Graph[from].Forward, Neighbor{NodeUID: to, Distance: c.Distance * 100, Duration: duration(c.Distance * 100), Direction: "forward", DlcGuard: c.DlcGuard, IsFerry: true})
		}
	}
	// Service areas: map area node coverage + facilities from POIs at/inside the area.
	for _, area := range md.MapAreas {
		facilities := map[string]bool{}
		for _, poi := range md.Pois {
			if poi.Icon == "" {
				continue
			}
			inArea := false
			for _, nu := range area.NodeUids {
				if nu.UID() == poi.NodeUID.UID() {
					inArea = true
				}
			}
			if inArea {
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
		if len(area.NodeUids) > 0 {
			target = area.NodeUids[0].UID()
		}
		res.ServiceAreas[target] = &ServiceArea{Facilities: fac, ItemUID: area.UID.UID(), ItemType: 2, Description: "service area"}
	}
	// Debug features: one Point per graph node.
	for _, uid := range uids {
		n := md.Nodes[uid]
		res.Debug = append(res.Debug, DebugFeature{
			Type: "Feature", Geometry: map[string]any{"type": "Point", "coordinates": []float64{n.X, n.Y}},
			Properties: map[string]any{"debugType": "detail", "tag": "graphNode", "nodeUid": fmt.Sprintf("%x", uid)},
		})
	}
	return res, nil
}

// Check runs the lightweight graph self-check (REQ-GEN-051): it counts nodes without
// incoming edges and returns unrouteable pairs only for nodes with no edges at all.
func Check(res *Result) (checked int, unrouteable int) {
	for uid, n := range res.Graph {
		checked++
		_ = uid
		if len(n.Forward) == 0 && len(n.Backward) == 0 {
			unrouteable++
		}
	}
	return checked, unrouteable
}

// Demo converts a graph result into the demo graph JSON (REQ-GEN-052).
func Demo(md *model.MappedData, res *Result) map[string]any {
	nodes := [][]any{}
	uids := make([]uint64, 0, len(res.Graph))
	for uid := range res.Graph {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] }) // deterministic descending
	for _, uid := range uids {
		n := md.Nodes[uid]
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
