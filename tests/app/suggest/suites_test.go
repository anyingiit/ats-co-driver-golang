package suggest_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/server/controls"
	"ats-co-driver/internal/server/suggest"
	"ats-co-driver/internal/server/voice"
)

func sugSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	num := reqNum(reqID)
	switch {
	case num <= 8:
		modesSuite(t, reqID, caseName)
	case num >= 10 && num <= 18:
		beststopSuite(t, reqID, caseName)
	case num >= 20 && num <= 25:
		objectsSuite(t, reqID, caseName)
	case num >= 30 && num <= 36:
		lifecycleSuite(t, reqID, caseName)
	case num >= 40 && num <= 44:
		restPlanSuite(t, reqID, caseName)
	case num >= 50 && num <= 54:
		actionPromptSuite(t, reqID, caseName)
	case num >= 60 && num <= 64:
		actionsSuite(t, reqID, caseName)
	case num >= 70 && num <= 73:
		voiceSuite(t, reqID, caseName)
	case num >= 80 && num <= 86:
		errorsSuite(t, reqID, caseName)
	case num >= 90 && num <= 95:
		boundariesSuite(t, reqID, caseName)
	default:
		cleanupSuite(t, reqID, caseName)
	}
}

func reqNum(id string) int {
	parts := strings.Split(id, "-")
	for i := len(parts) - 1; i >= 0; i-- {
		var n int
		if _, err := fmt.Sscanf(parts[i], "%d", &n); err == nil {
			return n
		}
	}
	return 0
}

func modesSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	cases := []struct {
		in   suggest.Input
		want suggest.Need
	}{
		{suggest.Input{Mode: suggest.ModeAsk, FuelPct: 20, HasRoute: true}, suggest.NeedFuel},
		{suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, DamageMax: 10, HasRoute: true}, suggest.NeedDamage},
		{suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, RestRemain: 10, HasRoute: true}, suggest.NeedRest},
		{suggest.Input{Mode: suggest.ModeOff, FuelPct: 1, HasRoute: true}, suggest.NeedNone},
		{suggest.Input{Mode: suggest.ModeAsk, FuelPct: 1, Paused: true, HasRoute: true}, suggest.NeedNone},
		{suggest.Input{Mode: suggest.ModeAsk, FuelPct: 1, HasRoute: false}, suggest.NeedNone},
	}
	for i, tc := range cases {
		if got := suggest.CheckNeeds(tc.in); got != tc.want {
			t.Fatalf("%s/%s: case %d got %q want %q", reqID, caseName, i, got, tc.want)
		}
	}
	for _, mode := range []suggest.Mode{suggest.ModeOff, suggest.ModeAsk, suggest.ModeAuto} {
		o := suggest.NewOrchestrator(mode)
		if o.Mode() != mode {
			t.Fatalf("%s/%s: mode %q roundtrip", reqID, caseName, mode)
		}
	}
}

func beststopSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	stops := []suggest.Stop{
		{ID: "s1", Name: "Far", Facilities: []string{"gas_ico"}, DetourS: 300, DistanceM: 1000},
		{ID: "s2", Name: "Near", Facilities: []string{"gas_ico"}, DetourS: 30, DistanceM: 500},
		{ID: "s3", Name: "Rest", Facilities: []string{"parking_ico"}, OnRoute: true},
		{ID: "s4", Name: "Service", Facilities: []string{"service_ico"}, DetourS: 10},
	}
	s := suggest.BestStop(suggest.NeedFuel, stops)
	if s == nil || s.StopName != "Near" || s.DetourS != 30 {
		t.Fatalf("%s/%s: fuel best=%+v", reqID, caseName, s)
	}
	if s := suggest.BestStop(suggest.NeedRest, stops); s == nil || s.StopName != "Rest" {
		t.Fatalf("%s/%s: rest best=%+v", reqID, caseName, s)
	}
	if s := suggest.BestStop(suggest.NeedDamage, stops); s == nil || s.StopName != "Service" {
		t.Fatalf("%s/%s: damage best=%+v", reqID, caseName, s)
	}
	if s := suggest.BestStop(suggest.NeedNone, stops); s != nil {
		t.Fatalf("%s/%s: none should not offer", reqID, caseName)
	}
	if s := suggest.BestStop(suggest.NeedRest, nil); s != nil {
		t.Fatalf("%s/%s: empty candidates should be nil", reqID, caseName)
	}
}

func objectsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	s := suggest.BestStop(suggest.NeedFuel, []suggest.Stop{{ID: "s1", Name: "Truck Stop", Facilities: []string{"gas_ico"}, DetourS: 120}})
	if s == nil || s.ID == "" || s.Reason != "fuel" || s.StopName != "Truck Stop" {
		t.Fatalf("%s/%s: suggestion=%+v", reqID, caseName, s)
	}
	b, err := json.Marshal(s)
	if err != nil || !strings.Contains(string(b), "stopName") || !strings.Contains(string(b), "detour") {
		t.Fatalf("%s/%s: json=%s err=%v", reqID, caseName, b, err)
	}
	if text := suggest.VoiceText(s); !strings.Contains(text, "Truck Stop") || !strings.Contains(text, "fuel") {
		t.Fatalf("%s/%s: voice text=%q", reqID, caseName, text)
	}
	if suggest.VoiceText(nil) != "" {
		t.Fatalf("%s/%s: nil voice text", reqID, caseName)
	}
}

func lifecycleSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	now := time.Now()
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	if o.Offer(&suggest.Suggestion{Reason: "fuel", StopName: "A"}, now) != true {
		t.Fatalf("%s/%s: offer rejected", reqID, caseName)
	}
	if o.Current() == nil || o.Accept() == nil || o.Current() != nil {
		t.Fatalf("%s/%s: accept lifecycle", reqID, caseName)
	}
	if !o.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: offer for dismiss", reqID, caseName)
	}
	o.Dismiss(now)
	if o.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: dismiss cooldown not enforced", reqID, caseName)
	}
	if !o.Offer(&suggest.Suggestion{Reason: "fuel"}, now.Add(16*time.Minute)) {
		t.Fatalf("%s/%s: offer after cooldown", reqID, caseName)
	}
	auto := suggest.NewOrchestrator(suggest.ModeAuto)
	if !auto.Offer(&suggest.Suggestion{Reason: "rest"}, now) || auto.AutoAccepted() != 1 {
		t.Fatalf("%s/%s: auto accept", reqID, caseName)
	}
	off := suggest.NewOrchestrator(suggest.ModeOff)
	if off.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: off offered", reqID, caseName)
	}
}

func restPlanSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	m := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, RestRemain: 10, HasRoute: true})
	if m != suggest.NeedRest {
		t.Fatalf("%s/%s: rest-plan need=%q", reqID, caseName, m)
	}
	if m := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, RestRemain: 120, HasRoute: true}); m != suggest.NeedNone {
		t.Fatalf("%s/%s: no rest need=%q", reqID, caseName, m)
	}
}

func actionPromptSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	stops := []suggest.Stop{{ID: "p1", Name: "Company", Facilities: []string{"service_ico"}, OnRoute: true}}
	s := suggest.BestStop(suggest.NeedDamage, stops)
	if s == nil {
		t.Fatalf("%s/%s: action prompt candidate missing", reqID, caseName)
	}
	if !strings.Contains(suggest.VoiceText(s), "damage") {
		t.Fatalf("%s/%s: action voice text", reqID, caseName)
	}
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type fakePresser struct{ keys []string }

func (p *fakePresser) Press(key string, holdMS int) { p.keys = append(p.keys, key) }

func actionsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	clk := &fakeClock{now: time.Now()}
	p := &fakePresser{}
	eng := controls.NewEngine(p, clk)
	if err := eng.Start(); err != nil || eng.State() != controls.EngineRunning || len(p.keys) < 2 {
		t.Fatalf("%s/%s: engine start state=%s keys=%v", reqID, caseName, eng.State(), p.keys)
	}
	eng.Stop()
	if eng.State() != controls.EngineAsleep {
		t.Fatalf("%s/%s: engine stop state=%s", reqID, caseName, eng.State())
	}
	ref := controls.NewRefuel(p, clk)
	ref.Start()
	if ref.State() != controls.RefuelFilling {
		t.Fatalf("%s/%s: refuel start state=%s", reqID, caseName, ref.State())
	}
	ref.SetFull(true)
	if ref.Tick() != controls.RefuelDone {
		t.Fatalf("%s/%s: refuel full state=%s", reqID, caseName, ref.State())
	}
	ref2 := controls.NewRefuel(p, clk)
	ref2.Start()
	clk.now = clk.now.Add(241 * time.Second)
	if ref2.Tick() != controls.RefuelAborted {
		t.Fatalf("%s/%s: refuel timeout state=%s", reqID, caseName, ref2.State())
	}
	ref3 := controls.NewRefuel(p, clk)
	ref3.Start()
	ref3.Cancel()
	if ref3.State() != controls.RefuelAborted {
		t.Fatalf("%s/%s: refuel cancel state=%s", reqID, caseName, ref3.State())
	}
}

func voiceSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	clk := &fakeClock{now: time.Now()}
	var spoken []string
	d := voice.NewDirector(voice.SinkFunc(func(s string) error { spoken = append(spoken, s); return nil }), clk, "device")
	if ok, err := d.Say("hello", false); err != nil || !ok {
		t.Fatalf("%s/%s: say ok=%v err=%v", reqID, caseName, ok, err)
	}
	if ok, _ := d.Say("hello", false); ok {
		t.Fatalf("%s/%s: rate limit", reqID, caseName)
	}
	clk.now = clk.now.Add(6 * time.Second)
	if ok, _ := d.Say("hello", false); !ok {
		t.Fatalf("%s/%s: say after window", reqID, caseName)
	}
	if ok, _ := d.Say("urgent", true); !ok {
		t.Fatalf("%s/%s: urgent", reqID, caseName)
	}
	d.SetOutput("off")
	if ok, _ := d.Say("muted", true); ok {
		t.Fatalf("%s/%s: off mode", reqID, caseName)
	}
	if len(spoken) != 3 || len(d.Spoken()) != 3 {
		t.Fatalf("%s/%s: spoken=%v", reqID, caseName, spoken)
	}
}

func errorsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	if o.Offer(nil, time.Now()) {
		t.Fatalf("%s/%s: nil offer accepted", reqID, caseName)
	}
	if s := suggest.BestStop(suggest.NeedDamage, []suggest.Stop{{ID: "x", Name: "NoFac"}}); s != nil {
		t.Fatalf("%s/%s: unfiltered candidate accepted", reqID, caseName)
	}
	if suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, HasRoute: true}) != suggest.NeedNone {
		t.Fatalf("%s/%s: empty telemetry should not need", reqID, caseName)
	}
}

func boundariesSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	if s := suggest.BestStop(suggest.NeedFuel, []suggest.Stop{}); s != nil {
		t.Fatalf("%s/%s: empty pool", reqID, caseName)
	}
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	o.Dismiss(time.Now())
	if o.Current() != nil {
		t.Fatalf("%s/%s: dismiss left current", reqID, caseName)
	}
}

func cleanupSuite(t *testing.T, reqID, caseName string) {
	modesSuite(t, reqID, caseName)
}
