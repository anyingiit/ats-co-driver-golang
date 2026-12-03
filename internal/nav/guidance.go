package nav

import (
	"fmt"
	"math"
	"strings"
)

type LaneHint struct {
	Branches [][]BranchType
	Active   int
}

type Maneuver struct {
	Direction  BranchType
	Banner     string
	Then       BranchType
	Exit       int
	Distance   float64
	Ferry      bool
	Traffic    []string
	Lane       *LaneHint
	Roundabout bool
}

// BranchTypeFromAngle maps a turn angle in radians to a non-roundabout branch type.
func BranchTypeFromAngle(angle Radians) (BranchType, error) {
	rawDeg := float64(angle) * 180 / math.Pi
	if math.Abs(rawDeg) > 180 {
		return BranchNone, fmt.Errorf("angle out of range")
	}
	deg := NormalizeBearing(rawDeg)
	a := math.Abs(deg)
	var dir BranchType
	if a <= 15 {
		dir = TurnStraight
	} else if a <= 45 {
		if deg > 0 {
			dir = TurnSlightRight
		} else {
			dir = TurnSlightLeft
		}
	} else if a <= 135 {
		if deg > 0 {
			dir = TurnRight
		} else {
			dir = TurnLeft
		}
	} else {
		if deg > 0 {
			dir = TurnSharpRight
		} else {
			dir = TurnSharpLeft
		}
	}
	return dir, nil
}

// RoundaboutBranchTypeFromAngle maps an angle (radians) to a roundabout branch type.
func RoundaboutBranchTypeFromAngle(angle Radians) (BranchType, error) {
	dir, err := BranchTypeFromAngle(angle)
	if err != nil {
		return BranchNone, err
	}
	switch dir {
	case TurnStraight:
		return RoundT, nil
	case TurnSlightRight:
		return RoundTR, nil
	case TurnSlightLeft:
		return RoundTL, nil
	case TurnRight:
		return RoundR, nil
	case TurnLeft:
		return RoundL, nil
	case TurnSharpRight:
		return RoundBR, nil
	default:
		return RoundBL, nil
	}
}

// BuildManeuvers constructs depart/angled maneuvers/arrive steps from turn angles (radians).
func BuildManeuvers(angles []Radians) ([]Maneuver, error) {
	out := []Maneuver{{Direction: Depart}}
	for _, a := range angles {
		dir, err := BranchTypeFromAngle(a)
		if err != nil {
			return nil, err
		}
		out = append(out, Maneuver{Direction: dir})
	}
	out = append(out, Maneuver{Direction: Arrive, Banner: "Arrive"})
	for i := 0; i+1 < len(out); i++ {
		out[i].Then = out[i+1].Direction
	}
	return out, nil
}

func LaneHintFor(branches [][]BranchType, active int) *LaneHint {
	if len(branches) == 0 {
		return nil
	}
	if active < 0 || active >= len(branches) {
		active = 0
	}
	return &LaneHint{Branches: branches, Active: active}
}

// IsQuietManeuver reports whether a step should stay out of the driver's attention unless it is the
// only way forward. Derived from commercial navigation practice (see
// evidence/p7/nav-ux-research/README.md): Google splits `KEEP_*`/`FORK_*`/`MERGE_*` from real
// `TURN_*` maneuvers and does not raise a full banner for them, and AMap arbitrates every tip
// through a single priority slot so a reminder can never interrupt an upcoming turn.
func IsQuietManeuver(m Maneuver) bool {
	switch m.Direction {
	case TurnStraight, ForkLeft, ForkRight, Merge:
		return !m.Ferry && !m.Roundabout
	}
	return false
}

// LaneGuidanceRefine collapses consecutive quiet steps and keeps at most one straight-ahead
// reminder between two real maneuvers. `minDistance` is the route length (game metres) a quiet step
// has to cover before it is worth announcing at all.
func LaneGuidanceRefine(steps []Maneuver, minDistance float64) []Maneuver {
	var out []Maneuver
	run := 0.0 // accumulated quiet distance since the last real maneuver
	for _, s := range steps {
		if !IsQuietManeuver(s) {
			run = 0
			out = append(out, s)
			continue
		}
		if len(out) > 0 && IsQuietManeuver(out[len(out)-1]) {
			run += s.Distance
			continue // never two quiet steps in a row
		}
		if len(out) > 0 && s.Direction == TurnStraight && run+s.Distance < minDistance {
			run += s.Distance
			continue // short straight reminder right after a maneuver: stay quiet
		}
		out = append(out, s)
	}
	return out
}

// ShouldAnnounce decides whether a maneuver deserves the primary (banner + voice) treatment.
// Real turns, roundabouts, ferries, arrivals and the final step always do; a quiet maneuver only
// does when it is the only continuation left (nothing else follows) or it is a mandatory keep.
func ShouldAnnounce(steps []Maneuver, i int) bool {
	if i < 0 || i >= len(steps) {
		return false
	}
	m := steps[i]
	if !IsQuietManeuver(m) {
		return true
	}
	if m.Direction == ForkLeft || m.Direction == ForkRight {
		return true // a fork changes which road you end up on
	}
	return i == len(steps)-1
}

func TrafficIcons(types []string) []string {
	var out []string
	for _, t := range types {
		switch strings.ToLower(t) {
		case "traffic_light":
			out = append(out, "traffic_light")
		case "stop":
			out = append(out, "stop_sign")
		case "yield":
			out = append(out, "yield")
		}
	}
	return out
}

func FerryManeuver(name string) Maneuver {
	return Maneuver{Direction: TurnStraight, Banner: "Ferry: " + name, Ferry: true}
}

func RoundaboutManeuver(exit int) Maneuver {
	return Maneuver{Direction: RoundR, Exit: exit, Roundabout: true, Banner: "Roundabout"}
}

func RoundaboutExitNumber(angles []Radians) int {
	if len(angles) == 0 {
		return 1
	}
	return len(angles)
}

func StepDistanceSum(steps []Maneuver) float64 { return 0 }

func ManeuverDirections(steps []Maneuver) []BranchType {
	out := make([]BranchType, 0, len(steps))
	for _, s := range steps {
		out = append(out, s.Direction)
	}
	return out
}
