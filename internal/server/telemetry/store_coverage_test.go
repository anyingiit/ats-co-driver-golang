package telemetry

import (
	"encoding/json"
	"testing"
)

func TestStoreAccessorsAndDerivation(t *testing.T) {
	s := New()
	if s.HasFrame() || s.Seq() != 0 {
		t.Fatalf("initial store hasFrame=%v seq=%d", s.HasFrame(), s.Seq())
	}
	if got := s.Frame(); got.Game != "" {
		t.Fatalf("initial frame = %+v", got)
	}
	if _, ok := s.Pos(); ok {
		t.Fatal("pos without placement")
	}
	if s.FuelPct() != 0 {
		t.Fatalf("fuel pct without amount = %v", s.FuelPct())
	}
	if got := s.Events(); len(got) != 0 {
		t.Fatalf("empty events = %v", got)
	}
	if _, ok := s.ClockMinute(); ok {
		t.Fatal("clock minute without frame")
	}

	frame := []byte("{\"game\":\"ats\",\"paused\":true," +
		"\"ch\":{" +
		"\"truck.speed\":12.5," +
		"\"truck.fuel.amount\":450," +
		"\"truck.fuel.range\":800," +
		"\"truck.engine.enabled\":1," +
		"\"truck.electric.enabled\":0," +
		"\"truck.odometer\":1234," +
		"\"game.time\":100.5," +
		"\"job.cargo.damage\":0.25," +
		"\"truck.wear.engine\":0.1," +
		"\"truck.wear.transmission\":0.2," +
		"\"truck.world.placement\":{\"pos\":[1,2,3],\"rot\":[0,0,0]}" +
		"}," +
		"\"cfg\":{" +
		"\"truck\":{\"fuelCapacity\":600}," +
		"\"job\":{\"cargo\":\"steel\",\"income\":123.5}" +
		"}," +
		"\"events\":[{\"a\":1},{\"a\":2},{\"a\":3},{\"a\":4},{\"a\":5},{\"a\":6}]}")
	if err := s.Ingest(frame); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if !s.HasFrame() || s.Seq() != 1 {
		t.Fatalf("hasFrame=%v seq=%d", s.HasFrame(), s.Seq())
	}
	if s.Game() != "ats" || !s.Paused() {
		t.Fatalf("game=%q paused=%v", s.Game(), s.Paused())
	}
	if s.Speed() != 12.5 {
		t.Fatalf("speed = %v", s.Speed())
	}
	if amount, ok := s.FuelAmount(); !ok || amount != 450 {
		t.Fatalf("fuel amount = %v/%v", amount, ok)
	}
	if pct := s.FuelPct(); pct != 75 {
		t.Fatalf("fuel pct with capacity = %v", pct)
	}
	if _, ok := s.ClockMinute(); !ok {
		t.Fatal("clock minute missing")
	}
	if pos, ok := s.Position(); !ok || pos.Type != "pos" {
		t.Fatalf("position = %+v/%v", pos, ok)
	}
	if _, ok := s.Pos(); !ok {
		t.Fatal("first pos should be emitted")
	}
	if _, ok := s.Pos(); ok {
		t.Fatal("duplicate pos should be suppressed")
	}
	if got := s.Events(); len(got) != 5 {
		t.Fatalf("events trim = %d", len(got))
	}
	if got := s.Channels(); len(got) == 0 {
		t.Fatal("channels empty")
	}
	info := s.JobInfo()
	if info.Cargo != "steel" || info.Income != 123.5 || info.CargoDamage != 0.25 {
		t.Fatalf("job info = %+v", info)
	}
	dmg := s.Damage()
	if dmg.Engine != 0.1 || dmg.Transmission != 0.2 {
		t.Fatalf("damage = %+v", dmg)
	}
	st := s.Snapshot(map[string]any{"routeMode": "fastest"})
	if st.Type != "state" || st.Truck == nil || st.Fuel == nil || st.Fuel.Pct != 50 || st.Job == nil || st.Job.Cargo != "steel" {
		t.Fatalf("snapshot = %+v", st)
	}
	if st.PosBearing == nil {
		t.Fatal("snapshot missing pos bearing")
	}
	if got := s.Frame(); got.Game != "ats" {
		t.Fatalf("frame = %+v", got)
	}

	// No fuel amount: FuelPct falls back to 0 and Snapshot drops the fuel view.
	noFuel := New()
	if err := noFuel.Ingest([]byte("{\"game\":\"ats\",\"ch\":{\"truck.speed\":1}}")); err != nil {
		t.Fatal(err)
	}
	if noFuel.FuelPct() != 0 {
		t.Fatalf("fuel pct without amount = %v", noFuel.FuelPct())
	}
	if st := noFuel.Snapshot(nil); st.Fuel != nil {
		t.Fatalf("snapshot fuel = %+v", st.Fuel)
	}

	// Malformed cfg values exercise the decode fallbacks.
	badCfg := New()
	if err := badCfg.Ingest([]byte("{\"ch\":{\"truck.fuel.amount\":900},\"cfg\":{\"truck\":\"oops\",\"job\":\"oops\"}}")); err != nil {
		t.Fatal(err)
	}
	if pct := badCfg.FuelPct(); pct != 100 {
		t.Fatalf("fuel pct with bad cfg = %v", pct)
	}
	if info := badCfg.JobInfo(); info.Cargo != "" || info.Income != 0 {
		t.Fatalf("job info with bad cfg = %+v", info)
	}
	// Negative capacity falls back to the nominal tank.
	negCfg := New()
	if err := negCfg.Ingest([]byte("{\"ch\":{\"truck.fuel.amount\":90},\"cfg\":{\"truck\":{\"fuelCapacity\":-5}}}")); err != nil {
		t.Fatal(err)
	}
	if pct := negCfg.FuelPct(); pct != 10 {
		t.Fatalf("fuel pct with negative capacity = %v", pct)
	}
	// Zero capacity falls back as well.
	zeroCfg := New()
	if err := zeroCfg.Ingest([]byte("{\"ch\":{\"truck.fuel.amount\":90},\"cfg\":{\"truck\":{\"fuelCapacity\":0}}}")); err != nil {
		t.Fatal(err)
	}
	if pct := zeroCfg.FuelPct(); pct != 10 {
		t.Fatalf("fuel pct with zero capacity = %v", pct)
	}
	// Ingest errors leave the store untouched.
	if err := noFuel.Ingest([]byte("{bad")); err == nil {
		t.Fatal("bad frame accepted")
	}
	// Channel event values that are objects decode through Number.
	objFrame := New()
	if err := objFrame.Ingest([]byte("{\"ch\":{\"truck.speed\":{\"value\":3.5}}}")); err != nil {
		t.Fatal(err)
	}
	if got := objFrame.Speed(); got != 3.5 {
		t.Fatalf("object channel speed = %v", got)
	}
	if st := objFrame.Snapshot(nil); st.Ch != nil && len(st.Ch) == 0 {
		t.Fatalf("snapshot ch = %s", st.Ch)
	}
	_ = json.Marshal
}
