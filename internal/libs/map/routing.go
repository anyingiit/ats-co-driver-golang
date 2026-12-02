package libsmap

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/libs/geom"
	"ats-co-driver/internal/mapdata"
)

// Route direction/mode/map values (REQ-NAV-001).
type Direction string

const (
	DirectionForward  Direction = "forward"
	DirectionBackward Direction = "backward"
)

type Mode string

const (
	ModeFastest    Mode = "fastest"
	ModeShortest   Mode = "shortest"
	ModeSmallRoads Mode = "smallRoads"
)

type RouteMapKind string

const (
	MapUSA    RouteMapKind = "usa"
	MapEurope RouteMapKind = "europe"
)

// ParsedRouteKey is the parsed form of a RouteKey (REQ-NAV-001).
type ParsedRouteKey struct {
	StartNodeUID uint64
	EndNodeUID   uint64
	Direction    Direction
	Mode         Mode
	Map          RouteMapKind
}

// RouteKeyCodec implements the RouteKey string codec.
type RouteKeyCodec struct{}

var DefaultRouteKeyCodec RouteKeyCodec

func validDirection(d Direction) bool {
	return d == DirectionForward || d == DirectionBackward
}

func validMode(m Mode) bool {
	return m == ModeFastest || m == ModeShortest || m == ModeSmallRoads
}

func validMap(m RouteMapKind) bool {
	return m == MapUSA || m == MapEurope
}

// Create builds a RouteKey from its parts.
func (RouteKeyCodec) Create(start, end uint64, direction Direction, mode Mode, mapKind RouteMapKind) (string, error) {
	if !validDirection(direction) {
		return "", fmt.Errorf("invalid direction %q", direction)
	}
	if !validMode(mode) {
		return "", fmt.Errorf("invalid mode %q", mode)
	}
	if !validMap(mapKind) {
		return "", fmt.Errorf("invalid map %q", mapKind)
	}
	return fmt.Sprintf("%x-%x-%s-%s-%s", start, end, direction, mode, mapKind), nil
}

// Parse parses and validates a RouteKey.
func (RouteKeyCodec) Parse(key string) (ParsedRouteKey, error) {
	parts := strings.Split(key, "-")
	if len(parts) != 5 {
		return ParsedRouteKey{}, fmt.Errorf("route key must have 5 segments, got %d: %q", len(parts), key)
	}
	parseUID := func(s string) (uint64, error) {
		if s == "" {
			return 0, fmt.Errorf("empty uid in route key %q", key)
		}
		for _, c := range s {
			if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
				return 0, fmt.Errorf("uid %q is not lowercase hex", s)
			}
		}
		v, err := strconv.ParseUint(s, 16, 64)
		if err != nil {
			return 0, fmt.Errorf("bad uid %q: %w", s, err)
		}
		return v, nil
	}
	start, err := parseUID(parts[0])
	if err != nil {
		return ParsedRouteKey{}, err
	}
	end, err := parseUID(parts[1])
	if err != nil {
		return ParsedRouteKey{}, err
	}
	dir, mode, kind := Direction(parts[2]), Mode(parts[3]), RouteMapKind(parts[4])
	if !validDirection(dir) || !validMode(mode) || !validMap(kind) {
		return ParsedRouteKey{}, fmt.Errorf("invalid route key %q", key)
	}
	return ParsedRouteKey{StartNodeUID: start, EndNodeUID: end, Direction: dir, Mode: mode, Map: kind}, nil
}

// AssertValid returns the key when valid, otherwise an error.
func (c RouteKeyCodec) AssertValid(key string) (string, error) {
	if _, err := c.Parse(key); err != nil {
		return "", err
	}
	return key, nil
}

// RoutingContext is the graph + coordinates + DLC filter for route search.
type RoutingContext struct {
	NodeLUT          map[uint64]geom.Position
	Graph            map[uint64]*mapdata.GraphNode
	EnabledDlcGuards map[int]bool
	Map              RouteMapKind
}

// RawRoute is the route-search result (RawRouteSuccess/Failure union).
type RawRoute struct {
	Success  bool
	Key      string
	Mode     Mode
	Route    []*mapdata.Neighbor
	Distance float64
	Duration float64
	Score    float64
	NumIters int
}

type routeState struct {
	uid uint64
	dir Direction
}

type routeItem struct {
	state routeState
	g     float64
	f     float64
	seq   int
	index int
}

type routeQueue []*routeItem

func (q routeQueue) Len() int { return len(q) }
func (q routeQueue) Less(i, j int) bool {
	if q[i].f != q[j].f {
		return q[i].f < q[j].f
	}
	if q[i].state.uid != q[j].state.uid {
		return q[i].state.uid < q[j].state.uid
	}
	return q[i].seq < q[j].seq
}
func (q routeQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}
func (q *routeQueue) Push(x any) {
	it := x.(*routeItem)
	it.index = len(*q)
	*q = append(*q, it)
}
func (q *routeQueue) Pop() any {
	old := *q
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	it.index = -1
	*q = old[:n-1]
	return it
}

func edgeCost(mode Mode, to *mapdata.Neighbor) float64 {
	if mode == ModeFastest {
		return to.Duration
	}
	if mode == ModeShortest {
		return to.Distance
	}
	// ModeSmallRoads (modes are validated by the key codec before search).
	if to.IsOneLaneRoad {
		return to.Distance
	}
	return to.Distance * 10
}

func heuristic(mode Mode, ctx RoutingContext, fromUID, goalUID uint64) float64 {
	if mode == ModeFastest {
		return 0
	}
	from, ok1 := ctx.NodeLUT[fromUID]
	goal, ok2 := ctx.NodeLUT[goalUID]
	if !ok1 || !ok2 {
		return 0
	}
	return math.Hypot(from[0]-goal[0], from[1]-goal[1])
}

func guardsAllowed(ctx RoutingContext, guard int) bool {
	if ctx.EnabledDlcGuards == nil {
		return true
	}
	return ctx.EnabledDlcGuards[guard]
}

// FindRouteFromKey runs A* over the context graph for a RouteKey.
// On success it returns the full-route totals (ADR-023): distance=sum(route
// edges distance), duration=sum(route edges duration), score=gScore(goal).
func FindRouteFromKey(key string, ctx RoutingContext) (RawRoute, error) {
	parsed, err := DefaultRouteKeyCodec.Parse(key)
	if err != nil {
		return RawRoute{}, err
	}
	if ctx.Map != "" && parsed.Map != ctx.Map {
		return RawRoute{}, fmt.Errorf("route key map %q does not match context map %q", parsed.Map, ctx.Map)
	}
	startNode := ctx.Graph[parsed.StartNodeUID]
	endNode := ctx.Graph[parsed.EndNodeUID]
	if startNode == nil || endNode == nil {
		return RawRoute{}, fmt.Errorf("start or end node not in graph: %x -> %x", parsed.StartNodeUID, parsed.EndNodeUID)
	}
	start := routeState{uid: parsed.StartNodeUID, dir: parsed.Direction}
	goal := parsed.EndNodeUID
	best := map[routeState]float64{start: 0}
	came := map[routeState]routeState{}
	cameEdge := map[routeState]*mapdata.Neighbor{}
	q := &routeQueue{}
	heap.Init(q)
	heap.Push(q, &routeItem{state: start, g: 0, f: heuristic(parsed.Mode, ctx, start.uid, goal), seq: 0})
	seq := 1
	numIters := 0
	for q.Len() > 0 {
		it := heap.Pop(q).(*routeItem)
		numIters++
		if g, ok := best[it.state]; !ok || it.g != g {
			continue
		}
		if it.state.uid == goal {
			route := []*mapdata.Neighbor{{
				NodeUID: parsed.StartNodeUID, Distance: 0, Duration: 0,
				Direction: string(parsed.Direction), DlcGuard: -1,
			}}
			var edges []*mapdata.Neighbor
			cur := it.state
			for cur != start {
				prev := came[cur]
				e := cameEdge[cur]
				edges = append(edges, e)
				cur = prev
			}
			for i := len(edges) - 1; i >= 0; i-- {
				route = append(route, edges[i])
			}
			var distance, duration float64
			for _, e := range route[1:] {
				distance += e.Distance
				duration += e.Duration
			}
			return RawRoute{Success: true, Key: key, Mode: parsed.Mode, Route: route, Distance: distance, Duration: duration, Score: it.g}, nil
		}
		node := ctx.Graph[it.state.uid]
		if node == nil {
			continue
		}
		edges := node.Neighbors.Forward
		if it.state.dir == DirectionBackward {
			edges = node.Neighbors.Backward
		}
		for _, to := range edges {
			if to == nil || !guardsAllowed(ctx, to.DlcGuard) {
				continue
			}
			next := routeState{uid: to.NodeUID, dir: Direction(to.Direction)}
			if next.dir != DirectionForward && next.dir != DirectionBackward {
				next.dir = it.state.dir
			}
			g2 := it.g + edgeCost(parsed.Mode, to)
			if old, ok := best[next]; ok && g2 >= old {
				continue
			}
			best[next] = g2
			came[next] = it.state
			cameEdge[next] = to
			heap.Push(q, &routeItem{state: next, g: g2, f: g2 + heuristic(parsed.Mode, ctx, next.uid, goal), seq: seq})
			seq++
		}
	}
	return RawRoute{Success: false, Key: key, Mode: parsed.Mode, NumIters: numIters}, nil
}

// SortNeighbors is a small deterministic helper kept for tests/debug.
func SortNeighbors(ns []*mapdata.Neighbor) {
	sort.SliceStable(ns, func(i, j int) bool { return ns[i].NodeUID < ns[j].NodeUID })
}
