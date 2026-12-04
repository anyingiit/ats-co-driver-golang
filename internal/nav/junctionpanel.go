package nav

// Junction panel: the combined model behind the complex-junction UI.
//
// Complex interchanges confused drivers because the dashboard showed the lane
// hint, the "then" maneuver and the roundabout exit number as three separate
// fragments. The panel combines them into one view:
//
//   - Lanes: which lanes lead where at the upcoming junction and which one to
//     take (P1 laneHint: one entry per input lane, so a lane strip can show
//     every choice).
//   - Then: the maneuver that follows the upcoming one, with the distance to it
//     (P1 thenHint, plus the distance the P1 UI did not carry).
//   - ExitNumber: the roundabout exit number, when the junction is a roundabout
//     (P1 roundaboutExitNumber).
//
// The panel is a pure derivation of the route steps; it never invents a lane or
// a maneuver. A field is omitted when the route does not provide it, so the UI
// can render "no junction here" without guessing.

import (
	"math"
	"strconv"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

// LanePlan is one lane of a junction panel.
type LanePlan struct {
	// Branches are the turn directions this lane can take (P1 lane.branches).
	Branches []BranchType `json:"branches"`
	// ActiveBranch is the branch this lane must follow for the upcoming
	// maneuver, or nil when the lane does not serve it (P1 activeBranch).
	ActiveBranch *BranchType `json:"activeBranch,omitempty"`
}

// ThenHint is the maneuver that follows the upcoming one (P1 thenHint).
type ThenHint struct {
	Direction BranchType `json:"direction"`
	// Distance is how far the driver must travel from the current position
	// before the following maneuver, in game units (the unit of nav.toNext and
	// RouteStep.Distance).
	Distance float64 `json:"distance"`
}

// JunctionPanel is the combined lane + then + exit-number model for the
// upcoming junction. It is nil when the route has no upcoming maneuver.
type JunctionPanel struct {
	Lanes      []LanePlan `json:"lanes"`
	Then       *ThenHint  `json:"then,omitempty"`
	ExitNumber int        `json:"exitNumber,omitempty"`
}

// JunctionOptions configures route maneuver derivation.
type JunctionOptions struct {
	// RoundaboutTokens is the prefab-token set of the generated roundabouts
	// file ({map}-roundabouts.json prefabTokens), the same source P1 uses to
	// decide that a prefab is a roundabout. nil means "no roundabout data
	// loaded", so no prefab is treated as a roundabout.
	RoundaboutTokens map[string]bool
}

// JunctionPanelAt combines the upcoming step (steps[nextIndex]), the step after
// it and the distance to the upcoming maneuver (toNext, game units, as reported
// by nav.toNext) into one panel.
//
// showLanes mirrors the junction.lanes setting: when it is false the panel still
// carries the then/exit information but no lane plan. Lanes are only emitted for
// a junction that offers a real choice (two or more input lanes), matching the
// dashboard lane-strip rule. nil is returned when the route has no upcoming
// maneuver at nextIndex, or when the route has already reached the destination.
func JunctionPanelAt(steps []RouteStep, nextIndex int, toNext float64, showLanes bool) *JunctionPanel {
	if nextIndex < 0 || nextIndex >= len(steps) {
		return nil
	}
	next := &steps[nextIndex]
	if next.Direction == Arrive {
		return nil
	}
	panel := &JunctionPanel{}
	if showLanes && next.Lanes != nil && len(next.Lanes.Branches) >= 2 {
		panel.Lanes = LanePlans(next.Lanes, next.Direction)
	}
	if nextIndex+1 < len(steps) {
		after := &steps[nextIndex+1]
		if isTurnManeuver(after.Direction) {
			panel.Then = &ThenHint{Direction: after.Direction, Distance: toNext + next.Distance}
		}
	}
	if next.Exit > 0 {
		panel.ExitNumber = next.Exit
	}
	if len(panel.Lanes) == 0 && panel.Then == nil && panel.ExitNumber == 0 {
		return nil
	}
	return panel
}

// isTurnManeuver reports whether a direction is a maneuver worth putting in a
// "then" slot: depart/arrive/straight/merge/forks are not turns.
func isTurnManeuver(d BranchType) bool {
	switch d {
	case BranchNone, Depart, Arrive, TurnStraight, Merge, ForkLeft, ForkRight:
		return false
	}
	return true
}

// LanePlans converts a lane hint into wire lane plans. Each entry mirrors one
// input lane of the prefab. ActiveBranch is the branch that matches the maneuver
// direction, or nil when the lane does not serve the maneuver.
func LanePlans(hint *LaneHint, direction BranchType) []LanePlan {
	if hint == nil {
		return nil
	}
	out := make([]LanePlan, 0, len(hint.Branches))
	for _, branches := range hint.Branches {
		plan := LanePlan{Branches: append([]BranchType(nil), branches...)}
		for _, b := range branches {
			if b == direction {
				active := b
				plan.ActiveBranch = &active
				break
			}
		}
		out = append(out, plan)
	}
	return out
}

// ManeuverInfo is the guidance derived from one prefab edge of a route.
type ManeuverInfo struct {
	// RouteIndex is the index of the prefab's entry node in the route node list.
	RouteIndex int
	Direction  BranchType
	// Then is the direction of the following maneuver (BranchNone when the
	// following edge is a plain road).
	Then BranchType
	// Exit is the roundabout exit number for roundabout prefabs, else 0.
	Exit int
	// Lanes is the lane hint when the prefab offers more than one input lane.
	Lanes *LaneHint
	// Distance is the distance from this maneuver to the next one, in game units.
	Distance float64
}

// RouteManeuvers derives the junction maneuvers of a route from the prefab
// descriptions: one ManeuverInfo per prefab edge that has a usable branch.
// Plain-road, company and ferry edges produce nothing, and a prefab whose lane
// data cannot resolve the exit node is skipped rather than guessed at.
func RouteManeuvers(route []NodeUid, lut NodeLUT, md *mapdata.MappedData, opts JunctionOptions) []ManeuverInfo {
	if md == nil || len(route) < 2 {
		return nil
	}
	cum := routeDistances(route, lut)
	laneCache := map[string]map[int][]libsmap.Lane{}
	var out []ManeuverInfo
	for i := 0; i+1 < len(route); i++ {
		p := prefabBetween(md, uint64(route[i]), uint64(route[i+1]))
		if p == nil || p.FerryLinkUID != nil {
			continue
		}
		desc := md.PrefabDescriptions[p.Token]
		if desc == nil {
			continue
		}
		laneInfo, ok := laneCache[p.Token]
		if !ok {
			laneInfo = libsmap.CalculateLaneInfo(desc)
			laneCache[p.Token] = laneInfo
		}
		info, ok := edgeManeuver(p, desc, laneInfo, uint64(route[i]), uint64(route[i+1]), opts)
		if !ok {
			continue
		}
		info.RouteIndex = i
		out = append(out, info)
	}
	for i := 0; i+1 < len(out); i++ {
		out[i].Then = out[i+1].Direction
		out[i].Distance = cum[out[i+1].RouteIndex] - cum[out[i].RouteIndex]
	}
	return out
}

// edgeManeuver computes the maneuver for one prefab edge (entry startUID, exit
// endUID). ok is false when the prefab has no branch from the entry to the exit.
func edgeManeuver(p *mapdata.Prefab, desc *mapdata.PrefabDescription, laneInfo map[int][]libsmap.Lane, startUID, endUID uint64, opts JunctionOptions) (ManeuverInfo, bool) {
	if len(desc.Nodes) == 0 {
		return ManeuverInfo{}, false
	}
	if p.OriginNodeIndex < 0 || p.OriginNodeIndex >= len(desc.Nodes) {
		return ManeuverInfo{}, false
	}
	target := rotateRight(p.NodeUIDs, p.OriginNodeIndex)
	startIdx := indexOfUID(target, startUID)
	endIdx := indexOfUID(target, endUID)
	if startIdx < 0 || endIdx < 0 || startIdx == endIdx {
		return ManeuverInfo{}, false
	}
	inputLanes := laneInfo[startIdx]
	var branch *libsmap.LaneBranch
	for li := range inputLanes {
		for bi := range inputLanes[li].Branches {
			if inputLanes[li].Branches[bi].TargetNodeIndex == endIdx {
				branch = &inputLanes[li].Branches[bi]
				break
			}
		}
		if branch != nil {
			break
		}
	}
	if branch == nil {
		return ManeuverInfo{}, false
	}
	info := ManeuverInfo{}
	roundabout := opts.RoundaboutTokens != nil && opts.RoundaboutTokens[p.Token]
	dir := BranchTypeForAngle(branch.Angle)
	if roundabout {
		dir = RoundaboutBranchFromType(dir)
	}
	info.Direction = dir
	if roundabout {
		info.Exit = RoundaboutExitIndex(startIdx, endIdx, len(laneInfo))
		return info, true
	}
	if isMergeManeuver(p, laneInfo, startIdx, endIdx, dir) {
		info.Direction = Merge
	}
	if len(inputLanes) > 1 {
		info.Lanes = laneHintForBranches(inputLanes, info.Direction)
	}
	return info, true
}

// WireDirection maps an internal BranchType to the P1 wire direction number the
// web client renders (THROUGH=0, SLIGHT_LEFT=1, LEFT=2, SLIGHT_RIGHT=3,
// RIGHT=4, SHARP_LEFT=5, SHARP_RIGHT=6, ROUND_BR=21..ROUND_EXIT=29, MERGE=-1,
// DEPART=-2, ARRIVE=-3). Unknown directions fall back to THROUGH.
func WireDirection(b BranchType) int {
	switch b {
	case TurnStraight:
		return 0
	case TurnSlightLeft:
		return 1
	case TurnLeft:
		return 2
	case TurnSlightRight:
		return 3
	case TurnRight:
		return 4
	case TurnSharpLeft:
		return 5
	case TurnSharpRight:
		return 6
	case Depart:
		return -2
	case Arrive:
		return -3
	case Merge:
		return -1
	case RoundBR:
		return 21
	case RoundBL:
		return 22
	case RoundTR:
		return 23
	case RoundTL:
		return 24
	case RoundT:
		return 25
	case RoundR:
		return 26
	case RoundL:
		return 27
	case RoundB:
		return 28
	}
	return 0
}

// BranchTypeForAngle maps a lane branch angle to a maneuver direction. The angle
// is clamped to ±π first, so the result is always a valid BranchType: lane
// angles come from the prefab spline walk and are already normalised, and a
// clamped out-of-range angle must not drop the lane from the panel.
func BranchTypeForAngle(angle float64) BranchType {
	if angle > math.Pi {
		angle = math.Pi
	}
	if angle < -math.Pi {
		angle = -math.Pi
	}
	dir, _ := BranchTypeFromAngle(Radians(angle))
	return dir
}

// RoundaboutBranchFromType maps a maneuver direction to the matching roundabout
// branch type (P1 toRoundaboutBranchType). Inputs that are not turns fall back
// to a bottom-left roundabout branch, like P1's default arm.
func RoundaboutBranchFromType(d BranchType) BranchType {
	switch d {
	case TurnStraight:
		return RoundT
	case TurnSlightRight:
		return RoundTR
	case TurnSlightLeft:
		return RoundTL
	case TurnRight:
		return RoundR
	case TurnLeft:
		return RoundL
	case TurnSharpRight:
		return RoundBR
	}
	return RoundBL
}

// isMergeManeuver ports the P1 merge rule: a slight left/right maneuver on a
// three-node prefab where exactly one other input node reaches the same exit is
// a merge, not a turn.
func isMergeManeuver(p *mapdata.Prefab, laneInfo map[int][]libsmap.Lane, startIdx, endIdx int, dir BranchType) bool {
	if len(p.NodeUIDs) != 3 {
		return false
	}
	if dir != TurnSlightLeft && dir != TurnSlightRight {
		return false
	}
	others := 0
	for index, lanes := range laneInfo {
		if index == startIdx {
			continue
		}
		for _, l := range lanes {
			for _, b := range l.Branches {
				if b.TargetNodeIndex == endIdx {
					others++
				}
			}
		}
	}
	return others == 1
}

// laneHintForBranches maps each input lane to its branch directions and records
// which input lane serves direction. Active is the lane index, or 0 when no lane
// serves the maneuver (P1 falls back to the first lane).
func laneHintForBranches(inputLanes []libsmap.Lane, direction BranchType) *LaneHint {
	hint := &LaneHint{Branches: make([][]BranchType, 0, len(inputLanes))}
	for _, lane := range inputLanes {
		var branches []BranchType
		for _, b := range lane.Branches {
			branches = append(branches, BranchTypeForAngle(b.Angle))
		}
		hint.Branches = append(hint.Branches, branches)
		for _, b := range branches {
			if b == direction {
				hint.Active = len(hint.Branches) - 1
				break
			}
		}
	}
	return hint
}

// RoundaboutExitIndex ports the P1 formula: with the entry and exit node
// indices in the rotated prefab node list and n nodes, the exit number is
// (entry - exit + n) % n, and 0 becomes n (driving the full circle). n <= 0
// yields 0, so a description without nodes cannot panic.
func RoundaboutExitIndex(entryIdx, exitIdx, n int) int {
	if n <= 0 {
		return 0
	}
	v := (entryIdx - exitIdx + n) % n
	if v == 0 {
		v = n
	}
	return v
}

// RouteTokens builds a prefab-token set from a list (the roundabouts file's
// prefabTokens array).
func RouteTokens(tokens []string) map[string]bool {
	if len(tokens) == 0 {
		return nil
	}
	out := make(map[string]bool, len(tokens))
	for _, t := range tokens {
		out[t] = true
	}
	return out
}

// EnrichRouteSteps rebuilds the route steps from the prefab maneuver data:
// depart, one step per junction maneuver (direction, exit number, lane hint,
// then, distance to the next maneuver) and arrive. Routes without mapdata keep
// their existing depart/arrive steps.
func EnrichRouteSteps(br *BuiltRoute, lut NodeLUT, md *mapdata.MappedData, opts JunctionOptions) {
	if md == nil || len(br.Lookup.NodeUIDsFlat) < 2 {
		return
	}
	route := br.Lookup.NodeUIDsFlat
	maneuvers := RouteManeuvers(route, lut, md, opts)
	steps := make([]RouteStep, 0, len(maneuvers)+2)
	steps = append(steps, RouteStep{Direction: Depart})
	for _, m := range maneuvers {
		step := RouteStep{
			Direction: m.Direction,
			Exit:      m.Exit,
			Distance:  m.Distance,
			Lanes:     m.Lanes,
		}
		if m.Exit > 0 {
			step.Banner = "Exit " + strconv.Itoa(m.Exit)
		}
		if p, ok := lut[route[m.RouteIndex]]; ok {
			// Same convention as BuiltRoute.Points: LonLat carries the graph x/z
			// (game) coordinates; the server converts them for the wire.
			step.LonLat = LngLat{Lng: p.X, Lat: p.Y}
		}
		steps = append(steps, step)
	}
	steps = append(steps, RouteStep{Direction: Arrive, Banner: "Arrive"})
	for i := 0; i+1 < len(steps); i++ {
		steps[i].Then = steps[i+1].Direction
	}
	br.Steps = steps
}
