package nav

import "math"

type RouteEvent struct {
	Type         string
	SegmentIndex int
	RouteIndex   int
	Meters       float64
}

type RouteEventEmitter struct {
	listeners map[string]map[int]func(RouteEvent)
	nextID    int
}

func NewRouteEventEmitter() *RouteEventEmitter {
	return &RouteEventEmitter{listeners: map[string]map[int]func(RouteEvent){}}
}

func (e *RouteEventEmitter) On(kind string, fn func(RouteEvent)) (cancel func()) {
	if e.listeners[kind] == nil {
		e.listeners[kind] = map[int]func(RouteEvent){}
	}
	e.nextID++
	id := e.nextID
	e.listeners[kind][id] = fn
	return func() { delete(e.listeners[kind], id) }
}

func (e *RouteEventEmitter) Emit(ev RouteEvent) int {
	n := 0
	for _, fn := range e.listeners[ev.Type] {
		fn(ev)
		n++
	}
	return n
}

func (e *RouteEventEmitter) EmitUpdate() { e.Emit(RouteEvent{Type: "update"}) }
func (e *RouteEventEmitter) EmitProgress(index int) {
	e.Emit(RouteEvent{Type: "progress", RouteIndex: index})
}
func (e *RouteEventEmitter) EmitSegmentComplete(index int) {
	e.Emit(RouteEvent{Type: "segmentComplete", SegmentIndex: index})
}

type TruckOnRouteContext struct {
	Truck     LngLat
	Route     []LngLat
	OffRouteM float64
}

func IsTruckOnRoute(ctx TruckOnRouteContext) bool {
	best := math.Inf(1)
	for i := 0; i+1 < len(ctx.Route); i++ {
		d, _, _ := PointToSegmentMeters(ctx.Truck, ctx.Route[i], ctx.Route[i+1])
		if d < best {
			best = d
		}
	}
	threshold := ctx.OffRouteM
	if threshold == 0 {
		threshold = OFF_ROUTE_M
	}
	return best <= threshold
}

func ArrayIndexToRouteIndex(arrayIndex int, stepStart []int) int {
	idx := 0
	for i, s := range stepStart {
		if arrayIndex >= s {
			idx = i
		}
	}
	return idx
}

func ArrayIndexToRouteIndexSafe(arrayIndex int, stepStart []int) (int, bool) {
	if arrayIndex < 0 {
		return 0, false
	}
	return ArrayIndexToRouteIndex(arrayIndex, stepStart), true
}

func CalculateLocation(route []LngLat, truck LngLat) (nearestIndex int, offRouteMeters float64) {
	best := math.Inf(1)
	for i := 0; i+1 < len(route); i++ {
		d, _, _ := PointToSegmentMeters(truck, route[i], route[i+1])
		if d < best {
			best = d
			nearestIndex = i
		}
	}
	if math.IsInf(best, 1) {
		return 0, math.Inf(1)
	}
	return nearestIndex, best
}

func RouteIndexFromArrayIndex(arrayIndex int, stepStart []int) int {
	return ArrayIndexToRouteIndex(arrayIndex, stepStart)
}
