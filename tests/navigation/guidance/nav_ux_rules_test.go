package guidance

import (
	"testing"

	"ats-co-driver/internal/nav"
)

// REQ: REQ-NAV-018 (guidance step refinement) / evidence/p7/nav-ux-research
// These cases pin the commercial-navigation quiet rules derived from the AMap/Google Maps
// decompilation: forks and merges are quiet, consecutive quiet steps collapse, and a straight
// reminder only survives when it covers a meaningful distance.
func TestGoTestNAV_UXQuietManeuver(t *testing.T) {
	cases := []struct {
		m    nav.Maneuver
		want bool
	}{
		{nav.Maneuver{Direction: nav.TurnStraight}, true},
		{nav.Maneuver{Direction: nav.ForkLeft}, true},
		{nav.Maneuver{Direction: nav.ForkRight}, true},
		{nav.Maneuver{Direction: nav.Merge}, true},
		{nav.Maneuver{Direction: nav.TurnLeft}, false},
		{nav.Maneuver{Direction: nav.TurnRight}, false},
		{nav.Maneuver{Direction: nav.RoundR}, false},
		{nav.Maneuver{Direction: nav.TurnStraight, Ferry: true}, false},
		{nav.Maneuver{Direction: nav.TurnStraight, Roundabout: true}, false},
		{nav.Maneuver{Direction: nav.Depart}, false},
		{nav.Maneuver{Direction: nav.Arrive}, false},
	}
	for i, c := range cases {
		if got := nav.IsQuietManeuver(c.m); got != c.want {
			t.Fatalf("case %d (%v): quiet=%v want %v", i, c.m.Direction, got, c.want)
		}
	}
}

// TestGoTestNAV_UXRefineCollapsesQuiet pins the collapse rules: never two quiet steps in a row,
// short straight reminders merge into the previous step, real maneuvers always survive.
func TestGoTestNAV_UXRefineCollapsesQuiet(t *testing.T) {
	steps := []nav.Maneuver{
		{Direction: nav.Depart},
		{Direction: nav.TurnStraight, Distance: 50},
		{Direction: nav.TurnStraight, Distance: 50},
		{Direction: nav.TurnRight, Distance: 30},
		{Direction: nav.Merge, Distance: 20},
		{Direction: nav.ForkLeft, Distance: 40},
		{Direction: nav.TurnLeft, Distance: 10},
		{Direction: nav.Arrive},
	}
	// Depart, Right, Merge (first of the quiet pair), Left, Arrive: the two short straights merge
	// into Depart and the ForkLeft collapses into the preceding Merge.
	out := nav.LaneGuidanceRefine(steps, 500)
	if len(out) != 5 {
		t.Fatalf("refined len=%d want 5: %v", len(out), dirs(out))
	}
	for i := 1; i < len(out); i++ {
		if nav.IsQuietManeuver(out[i-1]) && nav.IsQuietManeuver(out[i]) {
			t.Fatalf("two quiet steps in a row at %d: %v", i, dirs(out))
		}
	}
	// The real maneuvers must all still be present in order.
	var real []nav.BranchType
	for _, m := range out {
		if !nav.IsQuietManeuver(m) {
			real = append(real, m.Direction)
		}
	}
	want := []nav.BranchType{nav.Depart, nav.TurnRight, nav.TurnLeft, nav.Arrive}
	if len(real) != len(want) {
		t.Fatalf("real maneuvers %v want %v", real, want)
	}
	for i := range want {
		if real[i] != want[i] {
			t.Fatalf("real maneuver %d = %v want %v", i, real[i], want[i])
		}
	}
}

// TestGoTestNAV_UXRefineKeepsLongStraight keeps a straight step that is long enough to matter.
func TestGoTestNAV_UXRefineKeepsLongStraight(t *testing.T) {
	steps := []nav.Maneuver{
		{Direction: nav.TurnRight, Distance: 10},
		{Direction: nav.TurnStraight, Distance: 4000},
		{Direction: nav.TurnLeft, Distance: 10},
	}
	out := nav.LaneGuidanceRefine(steps, 500)
	if len(out) != 3 || out[1].Direction != nav.TurnStraight {
		t.Fatalf("long straight must survive: %v", dirs(out))
	}
}

// TestGoTestNAV_UXShouldAnnounce pins which maneuvers get the primary banner/voice treatment.
func TestGoTestNAV_UXShouldAnnounce(t *testing.T) {
	steps := []nav.Maneuver{
		{Direction: nav.TurnRight},
		{Direction: nav.TurnStraight},
		{Direction: nav.ForkRight},
		{Direction: nav.Merge},
	}
	cases := []struct {
		i    int
		want bool
	}{
		{0, true},  // real turn
		{1, false}, // straight in the middle of the route: quiet
		{2, true},  // fork decides the road: announce
		{3, true},  // last step: announce
		{-1, false},
		{99, false},
	}
	for _, c := range cases {
		if got := nav.ShouldAnnounce(steps, c.i); got != c.want {
			t.Fatalf("ShouldAnnounce(%d)=%v want %v", c.i, got, c.want)
		}
	}
}

func dirs(steps []nav.Maneuver) []nav.BranchType {
	out := make([]nav.BranchType, len(steps))
	for i, s := range steps {
		out[i] = s.Direction
	}
	return out
}
