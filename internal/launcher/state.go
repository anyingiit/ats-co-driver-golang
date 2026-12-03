// Package launcher implements the Co-Driver launcher: setup HTTP page, the
// five-step first-run flow, map building, voice download, server handoff and
// single-instance behavior (REQ-LAUNCH).
package launcher

import (
	"encoding/json"
	"sync"
)

// StepState values (REQ-LAUNCH-STATE).
type StepState string

const (
	StepWait StepState = "wait"
	StepRun  StepState = "run"
	StepOK   StepState = "ok"
	StepSkip StepState = "skip"
	StepWarn StepState = "warn"
	StepFail StepState = "fail"
)

// Step is one setup-page step.
type Step struct {
	ID       string
	Label    string
	State    StepState
	Detail   string
	Progress *float64
}

func (s Step) json() map[string]any {
	m := map[string]any{"id": s.ID, "label": s.Label, "state": string(s.State), "detail": s.Detail}
	if s.Progress != nil {
		m["progress"] = *s.Progress
	}
	return m
}

// Status is the setup status JSON (REQ-LAUNCH-STATE-001..004).
type Status struct {
	mu           sync.Mutex
	Version      string
	Steps        []Step
	Error        *string
	ReportURL    *string
	ReportURLSet bool
	Done         bool
	NeedGameDir  bool
}

// NewStatus creates the initial five-step status.
func NewStatus(version string) *Status {
	return &Status{Version: version, Steps: []Step{
		{ID: "game", Label: "Find American Truck Simulator", State: StepWait},
		{ID: "plugin", Label: "Install the game plugin", State: StepWait},
		{ID: "map", Label: "Build the map from your game", State: StepWait},
		{ID: "voice", Label: "Download the voice (Amy)", State: StepWait},
		{ID: "server", Label: "Start Co-Driver", State: StepWait},
	}}
}

// SetStep updates one step.
func (s *Status) SetStep(id string, state StepState, detail string, progress *float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Steps {
		if s.Steps[i].ID == id {
			s.Steps[i].State = state
			s.Steps[i].Detail = detail
			s.Steps[i].Progress = progress
		}
	}
}

// SetError stores a failure reason plus report URL.
func (s *Status) SetError(reason, reportURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Error = &reason
	s.ReportURL = &reportURL
	s.ReportURLSet = true
}

// SetErrorText stores a failure reason without touching the report URL
// (the legacy main().catch path only set status.error).
func (s *Status) SetErrorText(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Error = &reason
}

// ClearError removes error/report URL (after retry).
func (s *Status) ClearError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Error = nil
	s.ReportURL = nil
	s.ReportURLSet = true
}

// SetNeedGameDir toggles the manual game-dir input.
func (s *Status) SetNeedGameDir(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.NeedGameDir = v
}

// Snapshot returns a consistent copy (wire field names from REQ-LAUNCH §11.3).
func (s *Status) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	steps := make([]map[string]any, 0, len(s.Steps))
	for _, st := range s.Steps {
		steps = append(steps, st.json())
	}
	out := map[string]any{"version": s.Version, "steps": steps, "done": s.Done, "needGameDir": s.NeedGameDir}
	if s.Error != nil {
		out["error"] = *s.Error
	} else {
		out["error"] = ""
	}
	if s.ReportURLSet {
		if s.ReportURL == nil {
			out["reportUrl"] = nil
		} else {
			out["reportUrl"] = *s.ReportURL
		}
	}
	return out
}

// JSON returns the status document.
func (s *Status) JSON() []byte {
	b, _ := json.Marshal(s.Snapshot())
	return b
}
