package nav

// Traffic-light awareness (REQ-NAV-022 parity, plus explicit signal semantics).
//
// P1 (route-step-builder toTrafficIcons) attaches traffic icons to prefab route
// steps:
//
//  1. It walks the prefab's input-lane branches and keeps the first branch that
//     reaches the route exit node.
//  2. If the prefab has the showSemaphores flag, every semaphore on that branch
//     is accumulated, and one trafficLight icon is emitted at the centre of all
//     semaphores of the prefab description.
//  3. Otherwise, traffic rules whose string starts with "stop" or "cross_line"
//     are accumulated, and a stopSign icon is emitted for each rule whose nav
//     curve has a stop-sign model ("107") within 13 m of either curve end.
//
// This file ports that behaviour and adds the pieces the dashboard needs:
//
//   - the stop line of each icon (P1 only emits the icon position),
//   - the along-route distance of the icon and of its stop line,
//   - an explicit source kind so icons stay auditable: TrafficKindParity (the P1
//     rule above) or TrafficKindSignal (a semaphore whose game type is 2 or 9,
//     emitted even when the prefab does not show semaphores).
//
// The semaphore type and the prefab's showSemaphores flag are recorded on every
// icon, so a false positive can always be traced back to its data source.

import (
	"math"
	"strings"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

// TrafficIconType is the wire type of a traffic icon (P1 parity names).
type TrafficIconType string

const (
	// TrafficIconLight is a traffic light.
	TrafficIconLight TrafficIconType = "trafficLight"
	// TrafficIconStop is a stop sign.
	TrafficIconStop TrafficIconType = "stopSign"
)

// TrafficLightKind records which detection rule produced a traffic icon.
type TrafficLightKind string

const (
	// TrafficKindParity is the P1 rule: a showSemaphores prefab whose route
	// branch passes a semaphore (for lights), or a stop/cross_line traffic rule
	// with a stop sign next to it (for stop signs).
	TrafficKindParity TrafficLightKind = "parity"
	// TrafficKindSignal is a semaphore of game type 2 or 9 — the signal
	// variants — detected independently of the showSemaphores flag.
	TrafficKindSignal TrafficLightKind = "signal"
)

const (
	// TrafficLightStopSignModel is the stop-sign model token used by P1.
	TrafficLightStopSignModel = "107"
	// TrafficLightStopSignRadius is how close a stop sign must stand to a nav
	// curve for P1 to attach it to a traffic rule (game units).
	TrafficLightStopSignRadius = 13.0
	// TrafficDefaultHorizon is the default look-ahead horizon used by
	// traffic-light questions ("is there a light within 300 m").
	//
	// Unit: game units, the same unit as nav.toNext / RouteStep.Distance. The
	// display conversion (MAP_SCALE) is a server concern (ADR-017).
	TrafficDefaultHorizon = 300.0
)

// signalSemaphoreTypes are the game semaphore types that P1's data treats as
// signal variants (2 = overhead signal, 9 = signal on a pole).
var signalSemaphoreTypes = map[int]bool{2: true, 9: true}

// TrafficIcon is one traffic light or stop sign found along a route.
//
// X/Z are game map coordinates (the space LngLat is projected from); LngLat is
// the projected position. Along is the distance from the start of the route
// polyline in game units; StopLineAlong is the distance to the stop line (the
// nav-curve end the icon belongs to). RouteIndex is the route node index at the
// start of the prefab edge that owns the icon.
type TrafficIcon struct {
	Type           TrafficIconType  `json:"type"`
	Kind           TrafficLightKind `json:"kind"`
	X              float64          `json:"-"`
	Z              float64          `json:"-"`
	LngLat         LngLat           `json:"lngLat"`
	PrefabToken    string           `json:"prefabToken,omitempty"`
	PrefabUID      NodeUid          `json:"-"`
	SemaphoreType  *int             `json:"semaphoreType,omitempty"`
	ShowSemaphores bool             `json:"showSemaphores"`
	CurveIndex     int              `json:"curveIndex"`
	Rule           string           `json:"rule,omitempty"`
	RouteIndex     int              `json:"-"`
	Along          float64          `json:"along"`
	StopLineAlong  float64          `json:"stopLineAlong"`
	StopLineLngLat LngLat           `json:"stopLineLngLat"`
}

// IsTrafficLight reports whether the icon is a traffic light (not a stop sign).
func (i TrafficIcon) IsTrafficLight() bool { return i.Type == TrafficIconLight }

// TrafficAhead answers "is there a traffic light ahead of me, how far is it and
// how many have I already run". Only traffic lights count; stop signs are not
// lights. Distances are in game units, measured along the route.
type TrafficAhead struct {
	HasTrafficLight bool         `json:"hasTrafficLight"`
	WithinHorizon   bool         `json:"withinHorizon"`
	Distance        float64      `json:"distance"`
	Passed          int          `json:"passed"`
	Nearest         *TrafficIcon `json:"nearest,omitempty"`
}

// TrafficAheadOf summarises the traffic lights around a position given as the
// distance travelled along the route since its start (game units).
//
// A light exactly at the truck position counts as ahead (the truck is at its
// stop line but has not crossed it yet). horizon limits WithinHorizon; a
// negative horizon disables the horizon test.
func TrafficAheadOf(icons []TrafficIcon, along, horizon float64) TrafficAhead {
	out := TrafficAhead{Distance: math.Inf(1)}
	for i := range icons {
		if !icons[i].IsTrafficLight() {
			continue
		}
		if icons[i].Along < along {
			out.Passed++
			continue
		}
		out.HasTrafficLight = true
		if d := icons[i].Along - along; d < out.Distance {
			out.Distance = d
			out.Nearest = &icons[i]
		}
	}
	if !out.HasTrafficLight {
		out.Distance = 0
		return out
	}
	out.WithinHorizon = horizon < 0 || out.Distance <= horizon
	return out
}

// TrafficIconsOnRoute resolves the traffic lights and stop signs along a route.
//
// route is the sequence of graph nodes travelled, lut their game positions and
// md the loaded parser data. Nodes without a connecting prefab (plain roads,
// companies, ferries) never carry traffic icons. Icons come back in route order.
// Nodes missing from lut are treated as zero-distance steps so one bad lookup
// cannot hide the rest of the route.
func TrafficIconsOnRoute(route []NodeUid, lut NodeLUT, md *mapdata.MappedData) []TrafficIcon {
	if md == nil || len(route) < 2 {
		return nil
	}
	cum := routeDistances(route, lut)
	laneCache := map[string]map[int][]libsmap.Lane{}
	var out []TrafficIcon
	for i := 0; i+1 < len(route); i++ {
		prefab := prefabBetween(md, uint64(route[i]), uint64(route[i+1]))
		if prefab == nil {
			continue
		}
		desc := md.PrefabDescriptions[prefab.Token]
		if desc == nil {
			continue
		}
		laneInfo, ok := laneCache[prefab.Token]
		if !ok {
			laneInfo = libsmap.CalculateLaneInfo(desc)
			laneCache[prefab.Token] = laneInfo
		}
		found := prefabTrafficIcons(prefab, desc, laneInfo, uint64(route[i]), uint64(route[i+1]))
		segLen := cum[i+1] - cum[i]
		for _, f := range found {
			icon := f.icon
			icon.RouteIndex = i
			icon.Along = cum[i] + f.fraction*segLen
			icon.StopLineAlong = cum[i] + f.stopFraction*segLen
			mp := libsmap.ToMapPosition([2]float64{icon.X, icon.Z}, prefab, desc, md.Nodes)
			icon.X, icon.Z = mp[0], mp[1]
			icon.LngLat = ToLngLatGame(GameXZ{X: mp[0], Y: mp[1]}, MapUSA)
			sp := libsmap.ToMapPosition([2]float64{f.stopLocalX, f.stopLocalY}, prefab, desc, md.Nodes)
			icon.StopLineLngLat = ToLngLatGame(GameXZ{X: sp[0], Y: sp[1]}, MapUSA)
			out = append(out, icon)
		}
	}
	return out
}

// pendingTrafficIcon is a prefab-local traffic icon before map projection.
// fraction/stopFraction place the icon and its stop line on the prefab edge
// (0 = entry node, 1 = exit node).
type pendingTrafficIcon struct {
	icon         TrafficIcon
	fraction     float64
	stopLocalX   float64
	stopLocalY   float64
	stopFraction float64
}

// prefabTrafficIcons ports P1 toTrafficIcons for one prefab edge: the route
// enters at startUID and leaves at endUID.
func prefabTrafficIcons(p *mapdata.Prefab, desc *mapdata.PrefabDescription, laneInfo map[int][]libsmap.Lane, startUID, endUID uint64) []pendingTrafficIcon {
	if p.FerryLinkUID != nil || len(desc.Nodes) == 0 {
		return nil
	}
	if p.OriginNodeIndex < 0 || p.OriginNodeIndex >= len(desc.Nodes) {
		return nil
	}
	target := rotateRight(p.NodeUIDs, p.OriginNodeIndex)
	startIdx := indexOfUID(target, startUID)
	endIdx := indexOfUID(target, endUID)
	if startIdx < 0 || endIdx < 0 || startIdx == endIdx {
		return nil
	}
	along := prefabAlong(desc, startIdx, endIdx)
	inputLanes := laneInfo[startIdx]
	// The branch must lead to the exit node; P1 keeps the first match only.
	var branch *libsmap.LaneBranch
	for li := len(inputLanes) - 1; li >= 0 && branch == nil; li-- {
		for bi := range inputLanes[li].Branches {
			if inputLanes[li].Branches[bi].TargetNodeIndex == endIdx {
				branch = &inputLanes[li].Branches[bi]
				break
			}
		}
	}
	if branch == nil {
		return nil
	}
	// Semaphores: P1 emits a single light at the centre of all semaphores when
	// showSemaphores is set. We emit the same single light but tag its source
	// kind: signal-type semaphores are TrafficKindSignal, everything else with
	// showSemaphores is TrafficKindParity. Signal-type semaphores are emitted
	// even when the prefab does not show semaphores.
	if p.ShowSemaphores || hasSignalSemaphore(branch, desc) {
		if semType, curveIdx, ok := firstSemaphore(branch, desc); ok {
			centerX, centerY := semaphoreCenter(desc)
			icon := TrafficIcon{
				Type:           TrafficIconLight,
				Kind:           TrafficKindParity,
				X:              centerX,
				Z:              centerY,
				PrefabToken:    p.Token,
				PrefabUID:      NodeUid(p.UID),
				SemaphoreType:  semType,
				ShowSemaphores: p.ShowSemaphores,
				CurveIndex:     curveIdx,
			}
			if semType != nil && signalSemaphoreTypes[*semType] {
				icon.Kind = TrafficKindSignal
			}
			stopX, stopY := curveEnd(desc, curveIdx)
			f := along([2]float64{stopX, stopY})
			return []pendingTrafficIcon{{
				icon:         icon,
				fraction:     f,
				stopLocalX:   stopX,
				stopLocalY:   stopY,
				stopFraction: f,
			}}
		}
	}
	// Stop rules: P1 falls back to stop/cross_line rules, and only emits a stop
	// sign when a stop-sign model stands within 13 m of the rule's nav curve.
	var out []pendingTrafficIcon
	for _, rule := range branch.TrafficRules {
		if !strings.HasPrefix(rule.Rule, "stop") && !strings.HasPrefix(rule.Rule, "cross_line") {
			continue
		}
		if !hasStopSignNear(desc, rule.CurveIndex) {
			continue
		}
		stopX, stopY := curveEnd(desc, rule.CurveIndex)
		icon := TrafficIcon{
			Type:           TrafficIconStop,
			Kind:           TrafficKindParity,
			X:              stopX,
			Z:              stopY,
			PrefabToken:    p.Token,
			PrefabUID:      NodeUid(p.UID),
			ShowSemaphores: p.ShowSemaphores,
			CurveIndex:     rule.CurveIndex,
			Rule:           rule.Rule,
		}
		f := along([2]float64{stopX, stopY})
		out = append(out, pendingTrafficIcon{
			icon:         icon,
			fraction:     f,
			stopLocalX:   stopX,
			stopLocalY:   stopY,
			stopFraction: f,
		})
	}
	return out
}

// hasSignalSemaphore reports whether the branch encounters a semaphore whose
// type is one of the signal variants.
func hasSignalSemaphore(branch *libsmap.LaneBranch, desc *mapdata.PrefabDescription) bool {
	for _, sem := range branch.Semaphores {
		if t := semaphoreType(desc, sem.SemaphoreID); t != nil && signalSemaphoreTypes[*t] {
			return true
		}
	}
	return false
}

// firstSemaphore returns the type and curve index of the first semaphore on the
// branch. ok is false when the branch carries no semaphore at all.
func firstSemaphore(branch *libsmap.LaneBranch, desc *mapdata.PrefabDescription) (typ *int, curveIndex int, ok bool) {
	if len(branch.Semaphores) == 0 {
		return nil, 0, false
	}
	sem := branch.Semaphores[0]
	return semaphoreType(desc, sem.SemaphoreID), sem.CurveIndex, true
}

// semaphoreType maps a prefab nav-curve semaphore id to the semaphore's game
// type, or nil when the id is outside the description's semaphore array.
func semaphoreType(desc *mapdata.PrefabDescription, semaphoreID int) *int {
	if semaphoreID < 0 || semaphoreID >= len(desc.Semaphores) {
		return nil
	}
	t := desc.Semaphores[semaphoreID].Type
	return &t
}

// semaphoreCenter returns the centre of all semaphores of the prefab
// description (P1 uses the centre of their extent). A description without
// semaphores yields the origin.
func semaphoreCenter(desc *mapdata.PrefabDescription) (x, y float64) {
	minX, minY := desc.Semaphores[0].X, desc.Semaphores[0].Y
	maxX, maxY := minX, minY
	for _, s := range desc.Semaphores[1:] {
		minX, minY = math.Min(minX, s.X), math.Min(minY, s.Y)
		maxX, maxY = math.Max(maxX, s.X), math.Max(maxY, s.Y)
	}
	return (minX + maxX) / 2, (minY + maxY) / 2
}

// hasStopSignNear reports whether a stop-sign model stands within
// TrafficLightStopSignRadius of either end of the nav curve (P1 rule).
func hasStopSignNear(desc *mapdata.PrefabDescription, curveIndex int) bool {
	curve := desc.NavCurves[curveIndex]
	startX, startY, endX, endY := curve.StartX, curve.StartY, curve.EndX, curve.EndY
	for _, s := range desc.Signs {
		if s.Model != TrafficLightStopSignModel {
			continue
		}
		dStart := math.Hypot(s.X-startX, s.Y-startY)
		dEnd := math.Hypot(s.X-endX, s.Y-endY)
		if math.Min(dStart, dEnd) <= TrafficLightStopSignRadius {
			return true
		}
	}
	return false
}

// curveEnd returns the end point of a nav curve. The index must be valid.
func curveEnd(desc *mapdata.PrefabDescription, curveIndex int) (x, y float64) {
	c := desc.NavCurves[curveIndex]
	return c.EndX, c.EndY
}

// routeDistances returns the cumulative distance (game units) along route.
func routeDistances(route []NodeUid, lut NodeLUT) []float64 {
	cum := make([]float64, len(route))
	for i := 1; i < len(route); i++ {
		cum[i] = cum[i-1]
		a, okA := lut[route[i-1]]
		b, okB := lut[route[i]]
		if okA && okB {
			cum[i] += DistanceGame(GameXZ{X: a.X, Y: a.Y}, GameXZ{X: b.X, Y: b.Y})
		}
	}
	return cum
}

// prefabAlong returns a projector from a prefab-local point to its fraction along
// the straight entry→exit span of the two description nodes.
func prefabAlong(desc *mapdata.PrefabDescription, startIdx, endIdx int) func([2]float64) float64 {
	a := [2]float64{desc.Nodes[startIdx].X, desc.Nodes[startIdx].Y}
	b := [2]float64{desc.Nodes[endIdx].X, desc.Nodes[endIdx].Y}
	span := math.Hypot(b[0]-a[0], b[1]-a[1])
	if span == 0 {
		return func([2]float64) float64 { return 0 }
	}
	dx, dy := (b[0]-a[0])/span, (b[1]-a[1])/span
	return func(p [2]float64) float64 {
		f := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / span
		return math.Max(0, math.Min(1, f))
	}
}

// rotateRight mirrors P1 rotateRight: rotate a node list right by count. The
// caller guarantees 0 <= count < len(uids) (P1 asserts the same); the origin
// index is validated against the description before this point.
func rotateRight(uids []uint64, count int) []uint64 {
	n := len(uids)
	out := make([]uint64, n)
	for i := 0; i < n; i++ {
		out[i] = uids[(i-count+n)%n]
	}
	return out
}

// indexOfUID returns the index of uid in list, or -1.
func indexOfUID(list []uint64, uid uint64) int {
	for i, u := range list {
		if u == uid {
			return i
		}
	}
	return -1
}

// prefabBetween returns the prefab shared by two adjacent graph nodes, if any.
// A route can name a node the loaded map data does not have (a partially loaded
// map), so missing nodes yield no prefab instead of a panic.
func prefabBetween(md *mapdata.MappedData, a, b uint64) *mapdata.Prefab {
	na, nb := md.Nodes[a], md.Nodes[b]
	if na == nil || nb == nil {
		return nil
	}
	itemA := nodeItemUIDs(na)
	itemB := nodeItemUIDs(nb)
	for _, u := range itemA {
		if !containsUID(itemB, u) {
			continue
		}
		if p := md.Prefabs[u]; p != nil {
			return p
		}
	}
	return nil
}

// nodeItemUIDs returns the non-zero forward/backward item uids of a node.
func nodeItemUIDs(n *mapdata.Node) []uint64 {
	var out []uint64
	if n.ForwardItemUID != 0 {
		out = append(out, n.ForwardItemUID)
	}
	if n.BackwardItemUID != 0 {
		out = append(out, n.BackwardItemUID)
	}
	return out
}

// containsUID reports whether uid is in list.
func containsUID(list []uint64, uid uint64) bool {
	for _, u := range list {
		if u == uid {
			return true
		}
	}
	return false
}
