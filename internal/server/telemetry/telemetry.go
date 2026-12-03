// Package telemetry implements plugin frame ingest, derived truck/job state
// and the 10 Hz dashboard snapshot/pos payloads (REQ-TEL).
package telemetry

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"

	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
)

// Store is the telemetry state owner. P4-W6 uses a mutex-protected store; the
// public API is safe for concurrent use and mirrors the single-writer contract.
type Store struct {
	mu       sync.RWMutex
	frame    protocol.Frame
	hasFrame bool
	seq      uint64
	posKey   string
	lastPos  protocol.Position
	hasPos   bool
}

// New returns an empty telemetry store.
func New() *Store { return &Store{} }

// Ingest replaces the whole telemetry state with one frame (REQ-TEL-002).
func (s *Store) Ingest(data []byte) error {
	f, err := protocol.ParseFrame(data)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.frame = f
	s.hasFrame = true
	s.seq++
	s.mu.Unlock()
	return nil
}

// Frame returns the current frame.
func (s *Store) Frame() protocol.Frame {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.frame
}

// HasFrame reports whether at least one frame has been ingested.
func (s *Store) HasFrame() bool { s.mu.RLock(); defer s.mu.RUnlock(); return s.hasFrame }

// Seq returns the ingest sequence number.
func (s *Store) Seq() uint64 { s.mu.RLock(); defer s.mu.RUnlock(); return s.seq }

// Paused reports the plugin paused flag.
func (s *Store) Paused() bool { s.mu.RLock(); defer s.mu.RUnlock(); return s.frame.Paused }

// Game returns the game string from the last frame.
func (s *Store) Game() string { s.mu.RLock(); defer s.mu.RUnlock(); return s.frame.Game }

// Speed returns truck.speed in m/s.
func (s *Store) Speed() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, _ := s.frame.Number("truck.speed")
	return v
}

// FuelAmount returns litres when present.
func (s *Store) FuelAmount() (float64, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.frame.Number("truck.fuel.amount")
}

// FuelPct derives a 0..100 fuel percentage; a nominal 900 l tank is used until
// the cfg.truck capacity is available (REQ-TEL-030).
func (s *Store) FuelPct() float64 {
	amount, ok := s.FuelAmount()
	if !ok {
		return 0
	}
	capacity := 900.0
	s.mu.RLock()
	if raw, ok := s.frame.Cfg["truck"]; ok {
		var cfg struct {
			FuelCapacity float64 `json:"fuelCapacity"`
		}
		if json.Unmarshal(raw, &cfg) == nil && cfg.FuelCapacity > 0 {
			capacity = cfg.FuelCapacity
		}
	}
	s.mu.RUnlock()
	return protocol.Clamp(amount/capacity*100, 0, 100)
}

// Damage derives the damage/wear view (REQ-TEL-031).
func (s *Store) Damage() protocol.Damage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	get := func(name string) float64 {
		v, _ := s.frame.Number(name)
		return protocol.Clamp(v, 0, 1)
	}
	return protocol.Damage{
		Engine: get("truck.wear.engine"), Transmission: get("truck.wear.transmission"),
		Cabin: get("truck.wear.cabin"), Chassis: get("truck.wear.chassis"),
		Wheels: get("truck.wear.wheels"), Cargo: get("job.cargo.damage"),
	}
}

// JobInfo derives the job view from cfg.job + channels (REQ-TEL-032).
func (s *Store) JobInfo() protocol.JobInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	info := protocol.JobInfo{}
	if raw, ok := s.frame.Cfg["job"]; ok {
		var cfg map[string]any
		if json.Unmarshal(raw, &cfg) == nil {
			if v, ok := cfg["cargo"].(string); ok {
				info.Cargo = v
			}
			if v, ok := cfg["income"].(float64); ok {
				info.Income = v
			}
		}
	}
	if v, ok := s.frame.Number("job.cargo.damage"); ok {
		info.CargoDamage = protocol.Clamp(v, 0, 1)
	}
	return info
}

// ClockMinute returns game.time (absolute game minute; REQ-TEL-034).
func (s *Store) ClockMinute() (float64, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.frame.Number("game.time")
}

// Position projects truck placement to lngLat + grid heading (REQ-TEL-037/ADR-006).
func (s *Store) Position() (protocol.Position, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.frame.Placement()
	if !ok {
		return protocol.Position{}, false
	}
	ll := nav.ToLngLatGame(nav.GameXZ{X: p.Pos[0], Y: p.Pos[2]}, nav.MapUSA)
	grid := nav.UnitHeadingToGridBearing(nav.UnitHeading(p.Rot[0]))
	trueBearing := nav.GridBearingToTrueBearing(grid, ll)
	v, _ := s.frame.Number("truck.speed")
	return protocol.Position{Type: "pos", P: [2]float64{ll.Lng, ll.Lat}, H: round(float64(grid), 2), B: round(float64(trueBearing), 2), V: round(v, 2)}, true
}

// Pos returns a pos payload only when the position/heading changed
// (REQ-TEL-046 de-duplication).
func (s *Store) Pos() (protocol.Position, bool) {
	pos, ok := s.Position()
	if !ok {
		return protocol.Position{}, false
	}
	key := fmt.Sprintf("%.6f/%.6f/%.3f", pos.P[0], pos.P[1], pos.H)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hasPos && s.posKey == key {
		return protocol.Position{}, false
	}
	s.hasPos = true
	s.posKey = key
	s.lastPos = pos
	return pos, true
}

// Snapshot builds the 10 Hz dashboard state payload (REQ-TEL-045/UIAPI §2.4).
func (s *Store) Snapshot(settings map[string]any) protocol.DashboardState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := protocol.DashboardState{Type: "state", Settings: settings}
	if s.hasFrame {
		game := s.frame.Game
		paused := s.frame.Paused
		st.Game = game
		st.Paused = &paused
		if len(s.frame.Ch) > 0 {
			if b, err := json.Marshal(s.frame.Ch); err == nil {
				st.Ch = b
			}
		}
		speed, _ := s.frame.Number("truck.speed")
		engineOn, _ := s.frame.Number("truck.engine.enabled")
		electricOn, _ := s.frame.Number("truck.electric.enabled")
		odo, _ := s.frame.Number("truck.odometer")
		st.Truck = &protocol.TruckState{SpeedMPS: speed, EngineOn: engineOn > 0, ElectricOn: electricOn > 0, Odometer: odo}
		amount, okAmount := s.frame.Number("truck.fuel.amount")
		fuelRange, _ := s.frame.Number("truck.fuel.range")
		st.Fuel = &protocol.FuelState{Amount: amount, Range: fuelRange, Pct: fuelPctLocked(&s.frame)}
		if !okAmount {
			st.Fuel = nil
		}
		d := damageLocked(&s.frame)
		st.Damage = &d
		j := jobLocked(&s.frame)
		st.Job = &j
		if minute, ok := s.frame.Number("game.time"); ok {
			st.Clock = map[string]any{"gameMinute": minute}
		}
		if p, ok := placementLocked(&s.frame); ok {
			ll := nav.ToLngLatGame(nav.GameXZ{X: p.Pos[0], Y: p.Pos[2]}, nav.MapUSA)
			grid := nav.UnitHeadingToGridBearing(nav.UnitHeading(p.Rot[0]))
			tb := round(float64(nav.GridBearingToTrueBearing(grid, ll)), 2)
			st.PosBearing = &tb
		}
	}
	return st
}

// LegacyStateMessage builds the legacy WS state frame (P5 evidence parity).
func (s *Store) LegacyStateMessage(connected bool) map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	game := ""
	paused := false
	ch := map[string]json.RawMessage{}
	if s.hasFrame {
		game = s.frame.Game
		paused = s.frame.Paused
		ch = s.frame.Ch
	}
	return protocol.LegacyState(connected, game, paused, ch, map[string]any{}, nil, nil, nil)
}

// Events returns the most recent 5 gameplay events (REQ-TEL-022).
func (s *Store) Events() []json.RawMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ev := s.frame.Events
	if len(ev) > 5 {
		ev = ev[len(ev)-5:]
	}
	out := make([]json.RawMessage, len(ev))
	copy(out, ev)
	return out
}

// Channels returns the sorted channel names present in the last frame.
func (s *Store) Channels() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return protocol.SortedKeys(s.frame.Ch)
}

func round(v float64, digits int) float64 {
	k := math.Pow10(digits)
	return math.Round(v*k) / k
}

func placementLocked(f *protocol.Frame) (protocol.Placement, bool) { return f.Placement() }

func damageLocked(f *protocol.Frame) protocol.Damage {
	get := func(n string) float64 { v, _ := f.Number(n); return protocol.Clamp(v, 0, 1) }
	return protocol.Damage{Engine: get("truck.wear.engine"), Transmission: get("truck.wear.transmission"),
		Cabin: get("truck.wear.cabin"), Chassis: get("truck.wear.chassis"), Wheels: get("truck.wear.wheels"),
		Cargo: get("job.cargo.damage")}
}

func jobLocked(f *protocol.Frame) protocol.JobInfo {
	info := protocol.JobInfo{}
	if raw, ok := f.Cfg["job"]; ok {
		var cfg map[string]any
		if json.Unmarshal(raw, &cfg) == nil {
			if v, ok := cfg["cargo"].(string); ok {
				info.Cargo = v
			}
			if v, ok := cfg["income"].(float64); ok {
				info.Income = v
			}
		}
	}
	if v, ok := f.Number("job.cargo.damage"); ok {
		info.CargoDamage = protocol.Clamp(v, 0, 1)
	}
	return info
}

func fuelPctLocked(f *protocol.Frame) float64 {
	amount, ok := f.Number("truck.fuel.amount")
	if !ok {
		return 0
	}
	return protocol.Clamp(amount/900*100, 0, 100)
}
