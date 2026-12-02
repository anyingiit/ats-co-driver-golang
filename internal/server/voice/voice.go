// Package voice implements the TTS director queue/rate-limit/sink contract
// (REQ-NAV/SUG/PLAT; output = device | pc | off).
package voice

import (
	"sync"
	"time"
)

// Sink receives spoken phrases (device broadcast or PC TTS).
type Sink interface {
	Speak(text string) error
}

// SinkFunc adapts a function to Sink.
type SinkFunc func(string) error

// Speak implements Sink.
func (f SinkFunc) Speak(text string) error { return f(text) }

// Clock is the injectable clock.
type Clock interface{ Now() time.Time }

// Director serialises phrases, applies the 5 s duplicate rate limit and the
// off/device/pc output selection (REQ-SUG-070..073).
type Director struct {
	mu       sync.Mutex
	sink     Sink
	clock    Clock
	output   string
	lastText string
	lastAt   time.Time
	spoken   []string
	queued   int
}

// NewDirector returns a director with the given output mode.
func NewDirector(sink Sink, clock Clock, output string) *Director {
	if output == "" {
		output = "device"
	}
	return &Director{sink: sink, clock: clock, output: output}
}

// SetOutput switches output (device/pc/off).
func (d *Director) SetOutput(mode string) { d.mu.Lock(); d.output = mode; d.mu.Unlock() }

// Output returns the current output mode.
func (d *Director) Output() string { d.mu.Lock(); defer d.mu.Unlock(); return d.output }

// Say speaks a phrase; returns speak=false when suppressed by mode/rate limit.
func (d *Director) Say(text string, urgent bool) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.output == "off" || text == "" {
		return false, nil
	}
	now := d.clock.Now()
	if !urgent && text == d.lastText && now.Sub(d.lastAt) < 5*time.Second {
		return false, nil
	}
	if d.sink != nil {
		if err := d.sink.Speak(text); err != nil {
			return false, err
		}
	}
	d.lastText = text
	d.lastAt = now
	d.spoken = append(d.spoken, text)
	return true, nil
}

// Spoken returns the phrases sent to the sink.
func (d *Director) Spoken() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, len(d.spoken))
	copy(out, d.spoken)
	return out
}
