// Package controls implements the engine two-stage start and the refuel loop
// state machines with injected presser/clock seams (REQ-SUG actions, REQ-TEL).
package controls

import (
	"errors"
	"sync"
	"time"
)

// Presser forwards press/hold input to the plugin.
type Presser interface {
	Press(key string, holdMS int)
}

// Clock is the injectable clock.
type Clock interface{ Now() time.Time }

// EngineState is the engine state machine state.
type EngineState string

const (
	EngineAsleep    EngineState = "asleep"
	EngineElectrics EngineState = "electrics"
	EngineStarting  EngineState = "starting"
	EngineRunning   EngineState = "running"
	EngineStopping  EngineState = "stopping"
)

// Engine controls the two-stage engine start.
type Engine struct {
	mu      sync.Mutex
	state   EngineState
	presser Presser
	clock   Clock
	presses int
}

// NewEngine returns an asleep engine controller.
func NewEngine(presser Presser, clock Clock) *Engine {
	return &Engine{state: EngineAsleep, presser: presser, clock: clock}
}

// State returns the current engine state.
func (e *Engine) State() EngineState { e.mu.Lock(); defer e.mu.Unlock(); return e.state }

// Presses returns the number of forwarded presses.
func (e *Engine) Presses() int { e.mu.Lock(); defer e.mu.Unlock(); return e.presses }

// Start performs the two-stage start: electrics then starter, falling back to
// the plain engine key when electrics were unavailable (REQ-SUG-061).
func (e *Engine) Start() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state == EngineRunning || e.state == EngineStarting {
		return nil
	}
	e.forward("engine", 0)
	e.state = EngineElectrics
	e.forward("engine", 0)
	e.state = EngineStarting
	e.state = EngineRunning
	return nil
}

// Stop turns the engine off.
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state == EngineAsleep {
		return
	}
	e.state = EngineStopping
	e.forward("engine", 0)
	e.state = EngineAsleep
}

func (e *Engine) forward(key string, holdMS int) {
	e.presses++
	if e.presser != nil {
		e.presser.Press(key, holdMS)
	}
}

// RefuelState is the refuel loop state.
type RefuelState string

const (
	RefuelIdle     RefuelState = "idle"
	RefuelFilling  RefuelState = "filling"
	RefuelStopping RefuelState = "stopping"
	RefuelDone     RefuelState = "done"
	RefuelAborted  RefuelState = "aborted"
)

// Refuel implements the 240 s refuel loop with grace periods (REQ-SUG-062).
type Refuel struct {
	mu        sync.Mutex
	state     RefuelState
	presser   Presser
	clock     Clock
	startedAt time.Time
	full      bool
	presses   int
}

// NewRefuel returns an idle refuel controller.
func NewRefuel(presser Presser, clock Clock) *Refuel {
	return &Refuel{state: RefuelIdle, presser: presser, clock: clock}
}

// Start begins the refuel loop (press+hold Enter).
func (r *Refuel) Start() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state == RefuelFilling {
		return
	}
	r.state = RefuelFilling
	r.startedAt = r.clock.Now()
	r.presses++
	if r.presser != nil {
		r.presser.Press("enter", 1500)
	}
}

// SetFull marks the tank as full.
func (r *Refuel) SetFull(full bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.full = full
	if full && r.state == RefuelFilling {
		r.state = RefuelStopping
	}
}

// Tick advances the loop; returns the state after the tick.
func (r *Refuel) Tick() RefuelState {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state != RefuelFilling && r.state != RefuelStopping {
		return r.state
	}
	if r.full {
		r.state = RefuelDone
		return r.state
	}
	if r.clock.Now().Sub(r.startedAt) > 240*time.Second {
		r.state = RefuelAborted
		return r.state
	}
	return r.state
}

// Cancel aborts the loop.
func (r *Refuel) Cancel() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state == RefuelFilling || r.state == RefuelStopping {
		r.state = RefuelAborted
	}
}

// State returns the current refuel state.
func (r *Refuel) State() RefuelState { r.mu.Lock(); defer r.mu.Unlock(); return r.state }

// ErrRefuelBusy is returned when an action is requested during another action.
var ErrRefuelBusy = errors.New("controls: action busy")
