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
	Ferry      bool
	Traffic    []string
	Lane       *LaneHint
	Roundabout bool
}

func angleDeg(rad float64) float64 { return NormalizeBearing(rad * 180 / math.Pi) }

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

func LaneGuidanceRefine(steps []Maneuver, minDistance float64) []Maneuver {
	var out []Maneuver
	for _, s := range steps {
		if len(out) > 0 && out[len(out)-1].Direction == s.Direction && s.Direction == TurnStraight {
			continue
		}
		out = append(out, s)
	}
	return out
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
