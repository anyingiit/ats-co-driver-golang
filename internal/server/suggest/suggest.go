// Package suggest implements needs detection, best-stop ranking, suggestion
// lifecycle/actions and voice trigger text (REQ-SUG).
package suggest

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// Mode is the suggestion mode (REQ-SUG-001).
type Mode string

const (
	ModeOff  Mode = "off"
	ModeAsk  Mode = "ask"
	ModeAuto Mode = "auto"
)

// Need is one detected need.
type Need string

const (
	NeedNone   Need = ""
	NeedFuel   Need = "fuel"
	NeedDamage Need = "damage"
	NeedRest   Need = "rest"
)

// Input is the periodic needs-check input.
type Input struct {
	Mode       Mode
	FuelPct    float64
	DamageMax  float64
	RestRemain float64 // game minutes
	SpeedMPS   float64
	Paused     bool
	HasRoute   bool
}

// CheckNeeds applies the gate order fuel → damage → rest (REQ-SUG-002..005).
func CheckNeeds(in Input) Need {
	if in.Mode == ModeOff || in.Paused || !in.HasRoute {
		return NeedNone
	}
	if in.FuelPct > 0 && in.FuelPct < 25 {
		return NeedFuel
	}
	if in.DamageMax >= 5 {
		return NeedDamage
	}
	if in.RestRemain > 0 && in.RestRemain < 30 {
		return NeedRest
	}
	return NeedNone
}

// Stop is a candidate stop.
type Stop struct {
	ID         string
	Name       string
	X, Y       float64
	Facilities []string
	OnRoute    bool
	DistanceM  float64
	DetourS    float64
}

// Suggestion is one offer.
type Suggestion struct {
	ID        string  `json:"id"`
	Reason    string  `json:"reason"`
	Stop      *Stop   `json:"-"`
	StopName  string  `json:"stopName"`
	DistanceM float64 `json:"distance"`
	DurationS float64 `json:"duration"`
	DetourS   float64 `json:"detour"`
	Mode      Mode    `json:"mode,omitempty"`
}

func facilitiesFor(n Need) string {
	switch n {
	case NeedFuel:
		return "gas_ico"
	case NeedRest:
		return "parking_ico"
	case NeedDamage:
		return "service_ico"
	}
	return ""
}

// BestStop filters candidates by facility and ranks by on-route then detour
// (REQ-SUG-010..018). It returns nil when no candidate matches.
func BestStop(n Need, stops []Stop) *Suggestion {
	fac := facilitiesFor(n)
	cands := make([]Stop, 0, len(stops))
	for _, s := range stops {
		if n == NeedNone {
			continue
		}
		ok := false
		for _, f := range s.Facilities {
			if f == fac {
				ok = true
				break
			}
		}
		if ok {
			cands = append(cands, s)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].OnRoute != cands[j].OnRoute {
			return cands[i].OnRoute
		}
		if cands[i].DetourS != cands[j].DetourS {
			return cands[i].DetourS < cands[j].DetourS
		}
		return cands[i].ID < cands[j].ID
	})
	best := cands[0]
	reason := map[Need]string{NeedFuel: "fuel", NeedDamage: "damage", NeedRest: "rest"}[n]
	return &Suggestion{
		ID: fmt.Sprintf("sug-%s-%s", reason, best.ID), Reason: reason,
		Stop: &best, StopName: best.Name, DistanceM: best.DistanceM,
		DurationS: math.Round(best.DistanceM / 22.0), DetourS: best.DetourS,
	}
}

// Orchestrator owns the current suggestion and the accept/dismiss/quiet state
// machine (REQ-SUG-025/030..036).
type Orchestrator struct {
	mu             sync.Mutex
	mode           Mode
	current        *Suggestion
	dismissedUntil time.Time
	autoAccepted   int
	nextID         int
}

// NewOrchestrator returns an orchestrator for the given mode.
func NewOrchestrator(mode Mode) *Orchestrator { return &Orchestrator{mode: mode} }

// SetMode updates the mode.
func (o *Orchestrator) SetMode(m Mode) { o.mu.Lock(); o.mode = m; o.mu.Unlock() }

// Mode returns the current mode.
func (o *Orchestrator) Mode() Mode { o.mu.Lock(); defer o.mu.Unlock(); return o.mode }

// Offer presents a suggestion and reports whether it is visible.
func (o *Orchestrator) Offer(s *Suggestion, now time.Time) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.mode == ModeOff || s == nil || now.Before(o.dismissedUntil) {
		return false
	}
	o.nextID++
	s.ID = fmt.Sprintf("%s-%d", s.Reason, o.nextID)
	s.Mode = o.mode
	o.current = s
	if o.mode == ModeAuto {
		o.autoAccepted++
	}
	return true
}

// Current returns the current suggestion.
func (o *Orchestrator) Current() *Suggestion { o.mu.Lock(); defer o.mu.Unlock(); return o.current }

// Accept clears the current suggestion and reports it.
func (o *Orchestrator) Accept() *Suggestion {
	o.mu.Lock()
	defer o.mu.Unlock()
	cur := o.current
	o.current = nil
	return cur
}

// Dismiss clears the current suggestion and suppresses offers until now+15min.
func (o *Orchestrator) Dismiss(now time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.current = nil
	o.dismissedUntil = now.Add(15 * time.Minute)
}

// AutoAccepted reports how many suggestions were auto-accepted.
func (o *Orchestrator) AutoAccepted() int { o.mu.Lock(); defer o.mu.Unlock(); return o.autoAccepted }

// VoiceText renders the suggestion voice phrase (REQ-SUG-023).
func VoiceText(s *Suggestion) string {
	if s == nil {
		return ""
	}
	mins := int(math.Round(s.DetourS / 60))
	if mins < 1 {
		mins = 1
	}
	return fmt.Sprintf("%s stop at %s, %d minutes detour", s.Reason, s.StopName, mins)
}
