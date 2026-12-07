package supervisor

import (
	"encoding/json"
	"time"
)

// State is the supervisor-wide health state shown on the control page and in
// GET /api/health (ADR-037).
type State string

const (
	// StateStarting covers preflight, sidecar startup and the first-run flow.
	StateStarting State = "starting"
	// StateWaitingForGame means sidecar and dashboard are healthy but no fresh
	// telemetry frames arrive yet: the game is simply not running.
	StateWaitingForGame State = "waiting-for-game"
	// StateServing is the end-to-end healthy state.
	StateServing State = "serving"
	// StateRecovering means at least one child is being restarted.
	StateRecovering State = "recovering"
	// StateDegraded means a child is up but a probe is failing.
	StateDegraded State = "degraded"
	// StateFailed means the restart budget is exhausted; the page offers Retry.
	StateFailed State = "failed"
	// StateStopping is the graceful shutdown window.
	StateStopping State = "stopping"
	// StateStopped is the terminal state.
	StateStopped State = "stopped"
)

// ChildState is the lifecycle state of one supervised child.
type ChildState string

const (
	ChildStarting   ChildState = "starting"
	ChildRunning    ChildState = "running"
	ChildRestarting ChildState = "restarting"
	ChildFailed     ChildState = "failed"
	ChildStopped    ChildState = "stopped"
)

// ChildStatus is the observable status of one child process.
type ChildStatus struct {
	Name  string     `json:"name"`
	State ChildState `json:"state"`
	PID   int        `json:"pid,omitempty"`
	// UptimeMS is the time since the current process start (0 when not running).
	UptimeMS  int64  `json:"uptimeMs"`
	Restarts  int    `json:"restarts"`
	LastError string `json:"lastError,omitempty"`
}

// Health is the GET /api/health document (control API contract, ADR-037).
type Health struct {
	Schema    string `json:"schema"`
	Version   string `json:"version"`
	State     State  `json:"state"`
	StartedAt string `json:"startedAt"`
	UpdatedAt string `json:"updatedAt"`
	PID       int    `json:"pid"`
	// Ports are the resolved loopback ports the chain uses.
	ControlPort int  `json:"controlPort"`
	ServerPort  int  `json:"serverPort"`
	SidecarPort int  `json:"sidecarPort"`
	ServerReady bool `json:"serverReady"`
	// WaitingForGame reports that the sidecar is healthy but no telemetry
	// frame arrived recently (game not started yet). This is not an error.
	WaitingForGame bool          `json:"waitingForGame"`
	Children       []ChildStatus `json:"children"`
	// Notes are user-facing warnings (for example: the sidecar restarted and
	// the plugin's in-memory config/events are lost). Empty when all is well.
	Notes []string `json:"notes,omitempty"`
}

// schemaHealth is the frozen control-API schema tag.
const schemaHealth = "codriver/health/v1"

// JSON renders the health document.
func (h Health) JSON() []byte {
	b, _ := json.Marshal(h)
	return b
}

// nowString formats a timestamp for the wire documents.
func nowString(t time.Time) string { return t.UTC().Format(time.RFC3339) }
