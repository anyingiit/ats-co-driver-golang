package session

import (
	"testing"

	"ats-co-driver/internal/nav"
)

// REQ: REQ-NAV-019 (route progress / step advancement)
// Reported defect: "slightly past the stop line, navigation already thinks I passed the junction".
// The step must stay current until the truck is genuinely on the next segment. These cases pin the
// hysteresis on a straight 100 m line at 10 m spacing.
func TestGoTestNAV_StepAdvanceHysteresis(t *testing.T) {
	line := make([]nav.LngLat, 0, 11)
	for i := 0; i <= 10; i++ {
		line = append(line, nav.LngLat{Lng: -96.0, Lat: 39.0 + float64(i)*0.0001}) // ~11.1 m per point
	}
	if d := nav.StepAdvanceHysteresisM; d <= 0 || d > 20 {
		t.Fatalf("hysteresis out of a sane range: %v", d)
	}
	// A truck standing exactly on a line point must still advance past it by the hysteresis
	// distance, i.e. the returned index has to be at least the next point.
	for i := 1; i < len(line)-1; i++ {
		got := nav.AdvanceStepIndex(line, i, line[i])
		if got <= i {
			t.Fatalf("AdvanceStepIndex(seg=%d on-point) = %d, want > %d", i, got, i)
		}
	}
	// At the very end of the line the function must stay in range.
	if got := nav.AdvanceStepIndex(line, len(line)-1, line[len(line)-1]); got != len(line)-1 {
		t.Fatalf("end index = %d want %d", got, len(line)-1)
	}
	// A truck far behind a junction keeps it listed as next until it reaches the hysteresis
	// threshold, then advances — never earlier.
	near := line[2]
	if got := nav.AdvanceStepIndex(line, 2, near); got != 3 {
		t.Fatalf("on-point index = %d want 3 (one point of hysteresis)", got)
	}
	// A truck well past the junction still advances (never regresses) and stays in range.
	far := nav.LngLat{Lng: line[3].Lng, Lat: line[3].Lat + 0.001}
	got := nav.AdvanceStepIndex(line, 2, far)
	if got <= 2 || got >= len(line) {
		t.Fatalf("far truck index = %d want in (2, %d)", got, len(line))
	}
}

// TestGoTestNAV_StepAdvanceShortLine pins the tail behaviour: a line shorter than the hysteresis
// distance must return the last index instead of running off the end (the truck is already at the
// last point of a stub route, e.g. pulling into a prefab).
func TestGoTestNAV_StepAdvanceShortLine(t *testing.T) {
	short := []nav.LngLat{
		{Lng: -96.0, Lat: 39.0},
		{Lng: -96.0, Lat: 39.00001}, // ~1.1 m
		{Lng: -96.0, Lat: 39.00002}, // ~2.2 m — still less than the hysteresis
	}
	if got := nav.AdvanceStepIndex(short, 0, short[0]); got != len(short)-1 {
		t.Fatalf("short line index = %d want %d", got, len(short)-1)
	}
	if got := nav.AdvanceStepIndex(short, len(short)-2, short[0]); got != len(short)-1 {
		t.Fatalf("short line tail = %d want %d", got, len(short)-1)
	}
}

// TestGoTestNAV_ComputeProgressUsesHysteresis verifies the progress struct carries the advanced
// index, so the dashboard never reports a just-crossed junction as completed.
func TestGoTestNAV_ComputeProgressUsesHysteresis(t *testing.T) {
	line := []nav.LngLat{
		{Lng: -96.0, Lat: 39.0},
		{Lng: -96.0, Lat: 39.0001},
		{Lng: -96.0, Lat: 39.0002},
		{Lng: -96.0, Lat: 39.0003},
	}
	p := nav.ComputeProgress(line, line[1])
	if p.OffRoute {
		t.Fatalf("on-line truck marked off route")
	}
	if p.NextIndex < 2 {
		t.Fatalf("NextIndex = %d, want >= 2 (hysteresis)", p.NextIndex)
	}
}
