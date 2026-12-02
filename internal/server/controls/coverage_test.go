package controls

import (
	"testing"
	"time"
)

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }

type recorder struct{ presses []string }

func (r *recorder) Press(key string, holdMS int) { r.presses = append(r.presses, key) }

func TestEngineCoverage(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1700000000, 0)}
	rec := &recorder{}
	e := NewEngine(rec, clock)
	if e.State() != EngineAsleep {
		t.Fatalf("initial state = %q", e.State())
	}
	if err := e.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if e.State() != EngineRunning || e.Presses() != 2 {
		t.Fatalf("state=%q presses=%d", e.State(), e.Presses())
	}
	if err := e.Start(); err != nil {
		t.Fatalf("second start: %v", err)
	}
	if e.Presses() != 2 {
		t.Fatalf("second start presses = %d", e.Presses())
	}
	e.Stop()
	if e.State() != EngineAsleep || e.Presses() != 3 {
		t.Fatalf("stop state=%q presses=%d", e.State(), e.Presses())
	}
	e.Stop()
	if e.Presses() != 3 {
		t.Fatalf("second stop presses = %d", e.Presses())
	}
	nilEngine := NewEngine(nil, clock)
	if err := nilEngine.Start(); err != nil || nilEngine.Presses() != 2 {
		t.Fatalf("nil presser start = %v/%d", err, nilEngine.Presses())
	}
}

func TestRefuelCoverage(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1700000000, 0)}
	rec := &recorder{}
	r := NewRefuel(rec, clock)
	if r.State() != RefuelIdle {
		t.Fatalf("initial state = %q", r.State())
	}
	if got := r.Tick(); got != RefuelIdle {
		t.Fatalf("idle tick = %q", got)
	}
	r.Start()
	if r.State() != RefuelFilling || len(rec.presses) != 1 {
		t.Fatalf("start state=%q presses=%d", r.State(), len(rec.presses))
	}
	r.Start()
	if len(rec.presses) != 1 {
		t.Fatalf("second start presses = %d", len(rec.presses))
	}
	if got := r.Tick(); got != RefuelFilling {
		t.Fatalf("tick while filling = %q", got)
	}
	r.SetFull(true)
	if r.State() != RefuelStopping {
		t.Fatalf("set full state = %q", r.State())
	}
	if got := r.Tick(); got != RefuelDone {
		t.Fatalf("tick after full = %q", got)
	}
	r.Cancel()
	if r.State() != RefuelDone {
		t.Fatalf("cancel after done state = %q", r.State())
	}

	aborted := NewRefuel(rec, clock)
	aborted.Start()
	clock.now = clock.now.Add(241 * time.Second)
	if got := aborted.Tick(); got != RefuelAborted {
		t.Fatalf("timeout tick = %q", got)
	}
	aborted.Cancel()
	if aborted.State() != RefuelAborted {
		t.Fatalf("cancel state = %q", aborted.State())
	}

	canceled := NewRefuel(nil, clock)
	canceled.Start()
	canceled.Cancel()
	if got := canceled.Tick(); got != RefuelAborted {
		t.Fatalf("canceled tick = %q", got)
	}
	if ErrRefuelBusy == nil {
		t.Fatal("ErrRefuelBusy nil")
	}
}
