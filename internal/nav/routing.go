package nav

import (
	"container/heap"
	"encoding/json"
	"fmt"
)

type NodeLUT map[NodeUid]XZ

type graphEdge struct {
	NodeUID       string `json:"nodeUid"`
	Distance      float64
	Duration      float64
	Direction     string
	DlcGuard      int
	IsOneLaneRoad bool `json:"isOneLaneRoad"`
}

type graphNode struct {
	UID      string
	Forward  []graphEdge
	Backward []graphEdge
}

type graphDoc struct {
	Graph   [][]json.RawMessage `json:"graph"`
	Nodes   []graphNode         `json:"nodes"`
	NodeLUT []struct {
		UID  string
		X, Y float64
	} `json:"nodeLUT"`
}

// LoadGraph parses either the G-05 array form or the G-03 {nodes:[...]} form.
func LoadGraph(data []byte) (GraphData, NodeLUT, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, err
	}
	graph := GraphData{}
	lut := NodeLUT{}
	if nraw, ok := raw["nodeLUT"]; ok {
		var nodes []struct {
			UID  string
			X, Y float64
		}
		if err := json.Unmarshal(nraw, &nodes); err != nil {
			return nil, nil, err
		}
		for _, n := range nodes {
			uid, err := ParseUIDHex(n.UID)
			if err != nil {
				return nil, nil, err
			}
			lut[uid] = XZ{X: n.X, Y: n.Y}
		}
	}
	if graw, ok := raw["graph"]; ok {
		trimmed := bytesTrimLeft(graw)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			var pairs [][]json.RawMessage
			if err := json.Unmarshal(graw, &pairs); err != nil {
				return nil, nil, err
			}
			for _, pair := range pairs {
				if len(pair) != 2 {
					return nil, nil, fmt.Errorf("bad graph pair")
				}
				var uid string
				if err := json.Unmarshal(pair[0], &uid); err != nil {
					return nil, nil, err
				}
				var ns struct {
					Forward  []graphEdge `json:"forward"`
					Backward []graphEdge `json:"backward"`
				}
				if err := json.Unmarshal(pair[1], &ns); err != nil {
					return nil, nil, err
				}
				if err := addGraphNode(graph, uid, ns.Forward, ns.Backward); err != nil {
					return nil, nil, err
				}
			}
		} else {
			var obj struct {
				Nodes []graphNode `json:"nodes"`
			}
			if err := json.Unmarshal(graw, &obj); err != nil {
				return nil, nil, err
			}
			for _, n := range obj.Nodes {
				if err := addGraphNode(graph, n.UID, n.Forward, n.Backward); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	if len(graph) == 0 {
		var nodes []graphNode
		if nraw, ok := raw["nodes"]; ok {
			_ = json.Unmarshal(nraw, &nodes)
		}
		for _, n := range nodes {
			if err := addGraphNode(graph, n.UID, n.Forward, n.Backward); err != nil {
				return nil, nil, err
			}
		}
	}
	if len(lut) == 0 {
		for uid := range graph {
			lut[uid] = XZ{}
		}
	}
	return graph, lut, nil
}

func bytesTrimLeft(b []byte) []byte {
	for len(b) > 0 && (b[0] == ' ' || b[0] == '\n' || b[0] == '\t' || b[0] == '\r') {
		b = b[1:]
	}
	return b
}

func addGraphNode(graph GraphData, uid string, fwd, bwd []graphEdge) error {
	n, err := ParseUIDHex(uid)
	if err != nil {
		return err
	}
	ns := Neighbors{}
	for _, e := range fwd {
		to, err := ParseUIDHex(e.NodeUID)
		if err != nil {
			return err
		}
		ns.Forward = append(ns.Forward, Neighbor{NodeUID: to, Distance: e.Distance, Duration: e.Duration, Direction: Direction(e.Direction), DlcGuard: e.DlcGuard, IsOneLaneRoad: e.IsOneLaneRoad})
	}
	for _, e := range bwd {
		to, err := ParseUIDHex(e.NodeUID)
		if err != nil {
			return err
		}
		ns.Backward = append(ns.Backward, Neighbor{NodeUID: to, Distance: e.Distance, Duration: e.Duration, Direction: Direction(e.Direction), DlcGuard: e.DlcGuard})
	}
	graph[n] = ns
	return nil
}

func EdgeCost(mode Mode, n Neighbor) float64 {
	switch mode {
	case Shortest:
		return n.Distance
	case SmallRoads:
		if n.IsOneLaneRoad {
			return n.Distance
		}
		return n.Distance * 10
	default:
		return n.Duration
	}
}

type pqItem struct {
	node      NodeUid
	direction Direction
	cost      float64
	index     int
}

type priorityQueue []*pqItem

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].cost < pq[j].cost }
func (pq priorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i]; pq[i].index = i; pq[j].index = j }
func (pq *priorityQueue) Push(x any) {
	item := x.(*pqItem)
	item.index = len(*pq)
	*pq = append(*pq, item)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

type routeState struct {
	node      NodeUid
	direction Direction
}

func FindRoute(key RouteKey, graph GraphData, lut NodeLUT, enabled map[int]bool) RawRoute {
	if _, ok := graph[key.Start]; !ok {
		return RawRoute{Success: false, Key: key, Mode: key.Mode, NumIters: 1}
	}
	if _, ok := graph[key.End]; !ok {
		return RawRoute{Success: false, Key: key, Mode: key.Mode, NumIters: 1}
	}
	dist := map[routeState]float64{{key.Start, key.Direction}: 0}
	prev := map[routeState]routeState{}
	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &pqItem{node: key.Start, direction: key.Direction})
	iters := 0
	var found *routeState
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*pqItem)
		iters++
		state := routeState{cur.node, cur.direction}
		if cur.cost > dist[state] {
			continue
		}
		if cur.node == key.End {
			found = &state
			break
		}
		ns := graph[cur.node]
		var edges []Neighbor
		if cur.direction == Forward {
			edges = ns.Forward
		} else {
			edges = ns.Backward
		}
		for _, e := range edges {
			if enabled != nil && e.DlcGuard != 0 && !enabled[e.DlcGuard] {
				continue
			}
			nextDir := e.Direction
			if nextDir == "" {
				nextDir = cur.direction
			}
			st := routeState{e.NodeUID, nextDir}
			nc := cur.cost + EdgeCost(key.Mode, e)
			if old, ok := dist[st]; !ok || nc < old {
				dist[st] = nc
				prev[st] = state
				heap.Push(pq, &pqItem{node: e.NodeUID, direction: nextDir, cost: nc})
			}
		}
	}
	if found == nil {
		return RawRoute{Success: false, Key: key, Mode: key.Mode, NumIters: iters}
	}
	var states []routeState
	for st := *found; ; {
		states = append(states, st)
		p, ok := prev[st]
		if !ok {
			break
		}
		if p.node == key.Start && p.direction == key.Direction {
			break
		}
		st = p
	}
	// reconstruct forward
	for i, j := 0, len(states)-1; i < j; i, j = i+1, j-1 {
		states[i], states[j] = states[j], states[i]
	}
	route := []Neighbor{{NodeUID: key.Start, Distance: 0, Duration: 0, Direction: key.Direction, DlcGuard: -1}}
	var totalD, totalDur, score float64
	for _, st := range states {
		if st.node == key.Start {
			continue
		}
		ns := graph[key.Start]
		_ = ns
		// find edge from previous state
		var prevNode NodeUid
		if len(route) > 0 {
			prevNode = route[len(route)-1].NodeUID
		}
		var edge Neighbor
		foundEdge := false
		edges := graph[prevNode].Forward
		if key.Direction == Backward {
			edges = graph[prevNode].Backward
		}
		_ = foundEdge
		for _, e := range edges {
			if e.NodeUID == st.node {
				edge = e
				foundEdge = true
				break
			}
		}
		if !foundEdge {
			edges = graph[prevNode].Backward
			for _, e := range edges {
				if e.NodeUID == st.node {
					edge = e
					foundEdge = true
					break
				}
			}
		}
		route = append(route, edge)
		totalD += edge.Distance
		totalDur += edge.Duration
		score += EdgeCost(key.Mode, edge)
	}
	return RawRoute{Success: true, Key: key, Mode: key.Mode, Route: route, Distance: totalD, Duration: totalDur, Score: score}
}

func FindRouteFromKey(key string, graph GraphData, lut NodeLUT, enabled map[int]bool) RawRoute {
	k, err := ParseRouteKey(key)
	if err != nil {
		return RawRoute{Success: false, NumIters: 1}
	}
	return FindRoute(k, graph, lut, enabled)
}
