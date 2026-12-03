package suggest

import (
	"math"
	"testing"
	"time"
)

func TestBestStopRanking(t *testing.T) {
	stops := []Stop{
		{ID: "b", Name: "B", X: 1, Facilities: []string{"gas_ico"}, OnRoute: true, DetourS: 10},
		{ID: "a", Name: "A", X: 2, Facilities: []string{"gas_ico"}, OnRoute: true, DetourS: 10},
		{ID: "c", Name: "C", X: 3, Facilities: []string{"gas_ico"}, OnRoute: false, DetourS: 1},
	}
	got := BestStop(NeedFuel, stops)
	if got == nil || got.ID != "sug-fuel-a" || got.StopName != "A" {
		t.Fatalf("ranked suggestion = %+v", got)
	}
	if got.DurationS != math.Round(stops[1].DistanceM/22.0) {
		t.Fatalf("duration = %v", got.DurationS)
	}
	if BestStop(NeedNone, stops) != nil {
		t.Fatal("NeedNone should not suggest a stop")
	}
	if BestStop(NeedRest, stops) != nil {
		t.Fatal("no rest facility should not suggest a stop")
	}
	rest := BestStop(NeedRest, []Stop{{ID: "p", Name: "Park", Facilities: []string{"parking_ico"}, OnRoute: true}})
	if rest == nil || rest.Reason != "rest" {
		t.Fatalf("rest suggestion = %+v", rest)
	}
	damage := BestStop(NeedDamage, []Stop{{ID: "s", Name: "Service", Facilities: []string{"service_ico"}, OnRoute: true}})
	if damage == nil || damage.Reason != "damage" {
		t.Fatalf("damage suggestion = %+v", damage)
	}
}

func TestOrchestratorSetMode(t *testing.T) {
	o := NewOrchestrator(ModeAsk)
	o.SetMode(ModeAuto)
	if o.Mode() != ModeAuto {
		t.Fatalf("mode = %q", o.Mode())
	}
	now := time.Unix(1700000000, 0)
	if o.Offer(&Suggestion{Reason: "fuel", StopName: "A"}, now) != true {
		t.Fatal("offer in auto mode")
	}
	if o.AutoAccepted() != 1 {
		t.Fatalf("auto accepted = %d", o.AutoAccepted())
	}
	o.Dismiss(now)
	if o.Offer(&Suggestion{Reason: "fuel"}, now.Add(time.Minute)) {
		t.Fatal("offer during quiet period")
	}
	o.SetMode(ModeOff)
	if o.Offer(&Suggestion{Reason: "fuel"}, now.Add(time.Hour)) {
		t.Fatal("offer in off mode")
	}
	if o.Offer(nil, now) {
		t.Fatal("nil offer accepted")
	}
	if VoiceText(nil) != "" {
		t.Fatal("nil voice text")
	}
	if v := VoiceText(&Suggestion{Reason: "fuel", StopName: "A", DetourS: 0}); v != "fuel stop at A, 1 minutes detour" {
		t.Fatalf("voice text = %q", v)
	}
}
