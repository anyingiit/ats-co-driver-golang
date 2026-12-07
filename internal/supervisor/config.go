package supervisor

import (
	"context"
	"errors"
	"io"
	"net"
	"time"
)

// Default loopback ports and timings of the startup chain (ADR-037). The
// dashboard port keeps the frozen ADR-002 default (8080); the control API owns
// its own port so no dashboard endpoint is added (ADR-013 forbids /health).
const (
	DefaultServerPort  = 8080
	DefaultControlPort = 8081
	DefaultSidecarPort = 25555

	DefaultProbeInterval = time.Second
	DefaultProbeTimeout  = 800 * time.Millisecond
	// DefaultUnhealthyThreshold is how many consecutive probe failures mark a
	// child unhealthy; three avoids killing a child during map-loading jitter.
	DefaultUnhealthyThreshold  = 3
	DefaultReadyTimeout        = 30 * time.Second
	DefaultSidecarReadyTimeout = 5 * time.Second
	DefaultShutdownGrace       = 5 * time.Second
	// DefaultTelemetryFresh is the age after which a sidecar without new
	// frames is reported as waiting-for-game (not an error).
	DefaultTelemetryFresh = 3 * time.Second
)

// Restart backoff policy (ADR-037): 0.5s, 1s, 2s, 4s, 8s and at most
// MaxRestartsPerWindow restarts inside Window, after which the child moves to
// the failed state and waits for a manual retry.
const (
	DefaultRestartBase   = 500 * time.Millisecond
	DefaultRestartMax    = 8 * time.Second
	DefaultRestartWindow = 5 * time.Minute
	DefaultMaxRestarts   = 5
)

// Config is the startup-chain configuration. The zero value plus
// withDefaults is the production configuration; tests override ports, timings
// and every dependency through Deps.
type Config struct {
	Version string
	// Home is the user-data root (launcher.log, map/, run/ ...).
	Home string
	// ProgramDir is the directory that holds the binary and the plugin/ dir.
	ProgramDir string
	// GameDocs is the game's user-data folder (logs/profiles), when known.
	GameDocs string
	// WebDir/MapLibreDir optionally override the dashboard's static assets;
	// empty means "use the embedded copies" (the normal installed case).
	WebDir      string
	MapLibreDir string

	ServerPort  int
	ControlPort int
	SidecarPort int
	// SidecarIPC is the explicit IPC endpoint handed to the sidecar
	// (unix:/path on POSIX, pipe:/tcp: on Windows). Empty selects the
	// platform default in the spawner.
	SidecarIPC string
	// PluginWS is the dashboard server's plugin WebSocket (default
	// ws://127.0.0.1:<sidecar port>/ws).
	PluginWS string

	// NoBrowser suppresses the browser launch (CI, headless hosts).
	NoBrowser bool
	// NoPlugin skips the game-plugin step (test runs).
	NoPlugin bool
	// SkipPrepare skips the first-run steps entirely (already-prepared homes
	// and tests); the server starts as soon as the sidecar is ready.
	SkipPrepare bool

	Stdout io.Writer
	Stderr io.Writer

	ProbeInterval       time.Duration
	ProbeTimeout        time.Duration
	UnhealthyThreshold  int
	ReadyTimeout        time.Duration
	SidecarReadyTimeout time.Duration
	ShutdownGrace       time.Duration
	TelemetryFresh      time.Duration

	RestartBase   time.Duration
	RestartMax    time.Duration
	RestartWindow time.Duration
	MaxRestarts   int
}

// withDefaults fills every unset field with the frozen default.
func (c Config) withDefaults() Config {
	if c.ServerPort == 0 {
		c.ServerPort = DefaultServerPort
	}
	if c.ControlPort == 0 {
		c.ControlPort = DefaultControlPort
	}
	if c.SidecarPort == 0 {
		c.SidecarPort = DefaultSidecarPort
	}
	if c.PluginWS == "" {
		c.PluginWS = "ws://127.0.0.1:" + itoa(c.SidecarPort) + "/ws"
	}
	if c.ProbeInterval <= 0 {
		c.ProbeInterval = DefaultProbeInterval
	}
	if c.ProbeTimeout <= 0 {
		c.ProbeTimeout = DefaultProbeTimeout
	}
	if c.UnhealthyThreshold <= 0 {
		c.UnhealthyThreshold = DefaultUnhealthyThreshold
	}
	if c.ReadyTimeout <= 0 {
		c.ReadyTimeout = DefaultReadyTimeout
	}
	if c.SidecarReadyTimeout <= 0 {
		c.SidecarReadyTimeout = DefaultSidecarReadyTimeout
	}
	if c.ShutdownGrace <= 0 {
		c.ShutdownGrace = DefaultShutdownGrace
	}
	if c.TelemetryFresh <= 0 {
		c.TelemetryFresh = DefaultTelemetryFresh
	}
	if c.RestartBase <= 0 {
		c.RestartBase = DefaultRestartBase
	}
	if c.RestartMax <= 0 {
		c.RestartMax = DefaultRestartMax
	}
	if c.RestartWindow <= 0 {
		c.RestartWindow = DefaultRestartWindow
	}
	if c.MaxRestarts <= 0 {
		c.MaxRestarts = DefaultMaxRestarts
	}
	return c
}

// ChildSpec describes one supervised child process.
type ChildSpec struct {
	// Role is "sidecar" or "server" (used for logs and the control API).
	Role string
	// Name is the executable path.
	Name string
	Args []string
	Env  []string
	Dir  string
	// ReadyMarker is scanned on the child's combined stdout/stderr; the first
	// matching line closes Child.Ready().
	ReadyMarker string
	// Hide requests a hidden window on platforms that create one (Windows).
	Hide bool
}

// Child is one started child process owned by the supervisor.
//
// Wait must be called exactly once by the supervisor; Stop must not call Wait
// again (the supervisor keeps the only reaper).
type Child interface {
	PID() int
	// Ready is closed when ReadyMarker was observed, or when the process exits
	// before becoming ready (the caller distinguishes via Wait).
	Ready() <-chan struct{}
	// Wait blocks until the process exits and returns its error (nil for 0).
	Wait() error
	// Exited is closed once the process is reaped (before the output pipe is
	// closed), so a ready handshake that ends in EOF can be recognised.
	Exited() <-chan struct{}
	// MarkerSeen reports whether the ready marker line was observed on the
	// child output (it distinguishes "never started" from "started then died").
	MarkerSeen() bool
	// Stop sends the graceful termination for the platform, waits up to grace
	// and force-kills the process group when it does not exit in time.
	Stop(grace time.Duration) error
}

// Spawner starts children (production: internal/supervisor/spawn over
// internal/sys; tests: fakes).
type Spawner interface {
	Start(ctx context.Context, spec ChildSpec) (Child, error)
}

// Prober performs one loopback HTTP GET (production: sys.Network.ProbeHTTP).
type Prober interface {
	Get(ctx context.Context, url string) (status int, body []byte, err error)
}

// Locker is an OS-held exclusive file lock; Unlock releases it.
type Locker interface {
	Unlock() error
}

// LockFunc takes a non-blocking exclusive OS file lock, returning ErrLocked
// when another process holds it.
type LockFunc func(path string) (Locker, error)

// Stepper runs the first-run preparation steps (find game, install plugin,
// build map, prepare voice) without starting the server. The supervisor starts
// the server only after Run returns nil.
type Stepper interface {
	Run(ctx context.Context) error
	// StatusJSON returns the five-step status document for the control page.
	StatusJSON() []byte
	// SetupAddr returns the first-run setup page address while it is served.
	SetupAddr() string
}

// Opener opens a URL in the user's browser.
type Opener func(url string) error

// ErrLocked is returned by LockFunc when another supervisor instance holds the
// single-instance lock.
var ErrLocked = errors.New("supervisor: another instance holds the lock")

// Deps are the injected dependencies of Run. Production wiring lives in
// cmd/ats-co-driver; tests inject fakes.
type Deps struct {
	Now   func() time.Time
	Sleep func(ctx context.Context, d time.Duration) error
	Spawn Spawner
	Probe Prober
	Lock  LockFunc
	// ListenControl creates the loopback listener of the control API. When nil
	// the control API is not served (tests, --no-control).
	ListenControl func(port int) (net.Listener, error)
	// Prepare runs the first-run steps; nil (or Config.SkipPrepare) skips them.
	Prepare Stepper
	Open    Opener
	// PickPort resolves the dashboard port; nil means "use the preferred port
	// as-is" (tests pin exact ports).
	PickPort PickPortFunc
}

// itoa is a tiny dependency-free integer formatter (keeps this file import
// free of strconv so the contract stays reviewable).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
