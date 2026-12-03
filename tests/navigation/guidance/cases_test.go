package guidance

import (
	"strings"
	"testing"

	"ats-co-driver/internal/nav"
)

func letterIndex(id string) int { return int(id[len(id)-1] - 'a') }

var testAngles = []nav.Radians{0, 0.3, -0.3, 0.8, -0.8, 1.2, -1.2, 2.6, -2.6, 0.7, -0.7, 0.2, -0.2, 1.5}

func runCase(t *testing.T, id string) {
	li := letterIndex(id)
	switch {
	case strings.Contains(id, "018"):
		n := li % 3
		angles := make([]nav.Radians, n)
		steps, err := nav.BuildManeuvers(angles)
		if err != nil || len(steps) != n+2 || steps[0].Direction != nav.Depart || steps[len(steps)-1].Direction != nav.Arrive {
			t.Fatalf("calculateSteps n=%d steps=%v err=%v", n, steps, err)
		}
		if li == 3 {
			if _, err := nav.BranchTypeFromAngle(nav.Radians(4)); err == nil {
				t.Fatalf("out-of-range angle must error")
			}
		}
	case strings.Contains(id, "019"):
		angle := testAngles[li%len(testAngles)]
		dir, err := nav.BranchTypeFromAngle(angle)
		if err != nil || dir == nav.BranchNone {
			t.Fatalf("branch from angle %v: %v %v", angle, dir, err)
		}
		steps, _ := nav.BuildManeuvers([]nav.Radians{angle})
		if len(steps) != 3 || steps[0].Direction != nav.Depart || steps[2].Direction != nav.Arrive {
			t.Fatalf("builder steps %v", steps)
		}
		if steps[0].Then != steps[1].Direction {
			t.Fatalf("then hint mismatch")
		}
	case strings.Contains(id, "020"):
		switch li % 7 {
		case 0:
			if dir, _ := nav.BranchTypeFromAngle(nav.Radians(0)); dir != nav.TurnStraight {
				t.Fatalf("straight mapping got %v", dir)
			}
		case 1:
			lh := nav.LaneHintFor([][]nav.BranchType{{nav.TurnLeft, nav.TurnRight}}, 1)
			if lh == nil || lh.Active != 0 || len(lh.Branches) != 1 {
				t.Fatalf("lane hint %+v", lh)
			}
		case 2:
			if lh := nav.LaneHintFor(nil, 0); lh != nil {
				t.Fatalf("empty lane hint must be nil")
			}
		case 3:
			if dir, _ := nav.BranchTypeFromAngle(nav.Radians(1.2)); dir != nav.TurnRight {
				t.Fatalf("right mapping got %v", dir)
			}
		case 4:
			if dir, _ := nav.BranchTypeFromAngle(nav.Radians(-1.2)); dir != nav.TurnLeft {
				t.Fatalf("left mapping got %v", dir)
			}
		case 5:
			steps, _ := nav.BuildManeuvers([]nav.Radians{0.3, -0.3})
			ref := nav.LaneGuidanceRefine(steps, 0)
			if len(ref) == 0 {
				t.Fatalf("refine empty")
			}
		case 6:
			if dir, _ := nav.BranchTypeFromAngle(nav.Radians(2.6)); dir != nav.TurnSharpRight {
				t.Fatalf("sharp right got %v", dir)
			}
		}
	case strings.Contains(id, "021"):
		if li%2 == 0 {
			m := nav.RoundaboutManeuver(li%3 + 1)
			if !m.Roundabout || m.Exit < 1 {
				t.Fatalf("roundabout maneuver %+v", m)
			}
		} else {
			dir, err := nav.RoundaboutBranchTypeFromAngle(nav.Radians(1.2))
			if err != nil || dir != nav.RoundR {
				t.Fatalf("roundabout branch %v %v", dir, err)
			}
		}
	case strings.Contains(id, "022"):
		icons := nav.TrafficIcons([]string{"traffic_light", "stop", "yield"})
		if len(icons) != 3 || icons[0] != "traffic_light" {
			t.Fatalf("traffic icons %v", icons)
		}
	case strings.Contains(id, "023"):
		steps, _ := nav.BuildManeuvers([]nav.Radians{0.1, -0.1})
		if refined := nav.LaneGuidanceRefine(steps, 0); len(refined) == 0 || len(refined) > len(steps) {
			t.Fatalf("lane refine %v", refined)
		}
	case strings.Contains(id, "024"):
		m := nav.FerryManeuver("Dover")
		if !m.Ferry || !strings.Contains(m.Banner, "Dover") {
			t.Fatalf("ferry maneuver %+v", m)
		}
	case strings.Contains(id, "025"):
		steps, _ := nav.BuildManeuvers([]nav.Radians{0.3, 1.2})
		dirs := nav.ManeuverDirections(steps)
		if len(dirs) != 4 || dirs[0] != nav.Depart || dirs[3] != nav.Arrive {
			t.Fatalf("step directions %v", dirs)
		}
		if nav.RoundaboutExitNumber(nil) != 1 {
			t.Fatalf("roundabout exit default")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
