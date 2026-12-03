// Package platform implements OS-specific capabilities for the launcher:
// user/game paths, Steam discovery, plugin installation, process detection,
// controls patching, browser/folder opening and PC voice helpers (REQ-PLAT).
package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Kind is the explicit platform selection (never inferred from "not darwin").
type Kind string

const (
	KindDarwin  Kind = "darwin"
	KindWindows Kind = "windows"
	KindLinux   Kind = "linux"
	KindUnknown Kind = "unknown"
)

// KindFromGOOS maps a GOOS value to the explicit platform kind.
func KindFromGOOS(goos string) Kind {
	switch goos {
	case "darwin":
		return KindDarwin
	case "windows":
		return KindWindows
	case "linux":
		return KindLinux
	default:
		return KindUnknown
	}
}

// NativeKind returns the host platform kind.
func NativeKind() Kind { return KindFromGOOS(runtime.GOOS) }

// UnsupportedPolicy decides how unsupported platforms behave.
type UnsupportedPolicy string

const (
	PolicyReject                UnsupportedPolicy = "reject"
	PolicyLegacyWindowsFallback UnsupportedPolicy = "legacy-windows-fallback"
)

// Exec runs an external command. The default implementation uses os/exec.
type Exec interface {
	Run(name string, args ...string) (stdout string, exitCode int, err error)
}

type osExec struct{}

func (osExec) Run(name string, args ...string) (string, int, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	code := 0
	if err != nil {
		code = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
	}
	return strings.TrimSpace(string(out)), code, err
}

// Config controls a Runtime. Tests inject Kind/Env/Home/Exec to simulate
// darwin/windows/linux and external commands without touching the host.
type Config struct {
	Kind       Kind
	Home       string
	Env        map[string]string
	Exec       Exec
	TempDir    string
	ProgramDir string
}

// Runtime is a platform capability set.
type Runtime struct {
	kind   Kind
	home   string
	env    map[string]string
	ex     Exec
	temp   string
	prog   string
	policy UnsupportedPolicy
}

// New creates a Runtime with explicit platform selection.
func New(cfg Config) *Runtime {
	k := cfg.Kind
	if k == "" {
		k = NativeKind()
	}
	ex := cfg.Exec
	if ex == nil {
		ex = osExec{}
	}
	home := cfg.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	env := map[string]string{}
	for k, v := range cfg.Env {
		env[k] = v
	}
	tmp := cfg.TempDir
	if tmp == "" {
		tmp = os.TempDir()
	}
	return &Runtime{kind: k, home: home, env: env, ex: ex, temp: tmp, prog: cfg.ProgramDir, policy: PolicyReject}
}

// osExecutable is a test seam for the fallback branch.
var osExecutable = os.Executable

// WithUnsupportedPolicy sets the behavior for unsupported platforms.
func (r *Runtime) WithUnsupportedPolicy(p UnsupportedPolicy) *Runtime { r.policy = p; return r }

// Kind returns the selected platform kind.
func (r *Runtime) Kind() Kind { return r.kind }

// IsMac/IsWindows expose the explicit flags.
func (r *Runtime) IsMac() bool     { return r.kind == KindDarwin }
func (r *Runtime) IsWindows() bool { return r.kind == KindWindows }

// Supported reports whether the runtime is a P4/P5 target (darwin or windows).
func (r *Runtime) Supported() bool { return r.IsMac() || r.IsWindows() || r.kind == KindLinux }

// EnsureSupported returns ErrUnsupported for P4/P5-unsupported platforms
// unless the legacy fallback policy is explicitly selected.
func (r *Runtime) EnsureSupported(capability string) error {
	if r.Supported() {
		return nil
	}
	if r.policy == PolicyLegacyWindowsFallback {
		return nil
	}
	return fmt.Errorf("%w: %s on %s", ErrUnsupported, capability, r.kind)
}

// ErrUnsupported is returned for linux/unknown platform capabilities before P6.
var ErrUnsupported = errors.New("platform: unsupported capability")

// Getenv reads the injected environment first, then the process environment.
func (r *Runtime) Getenv(key string) string {
	if v, ok := r.env[key]; ok {
		return v
	}
	return os.Getenv(key)
}

// HomeDir returns the configured home directory.
func (r *Runtime) HomeDir() string { return r.home }

// Exec returns the injected command runner.
func (r *Runtime) Exec() Exec { return r.ex }

// TempDir returns the configured temporary directory.
func (r *Runtime) TempDir() string { return r.temp }

// ProgramDir returns the configured program directory.
func (r *Runtime) ProgramDir() string {
	if r.prog != "" {
		return r.prog
	}
	if exe, err := osExecutable(); err == nil {
		return filepath.Dir(exe)
	}
	return "."
}

// Capabilities mirrors platform.ts PlatformCapabilities.
type Capabilities struct {
	OpenBrowser       bool
	OpenFolder        bool
	GameProcessProbe  bool
	SteamLocator      bool
	PluginFinalize    string
	ArtifactExtension string
	ListNewline       string
	SystemVoice       string
	UnsupportedReason string
}

// Capabilities returns the explicit capability matrix for this runtime.
func (r *Runtime) Capabilities() Capabilities {
	c := Capabilities{PluginFinalize: "none", SystemVoice: "none"}
	switch r.kind {
	case KindDarwin:
		c.OpenBrowser, c.OpenFolder, c.GameProcessProbe, c.SteamLocator = true, true, true, true
		c.PluginFinalize, c.ArtifactExtension, c.ListNewline, c.SystemVoice = "quarantine-codesign", ".dylib", "\n", "macos-say"
	case KindWindows:
		c.OpenBrowser, c.OpenFolder, c.GameProcessProbe, c.SteamLocator = true, true, true, true
		c.ArtifactExtension, c.ListNewline, c.SystemVoice = ".dll", "\r\n", "windows-powershell"
	case KindLinux:
		c.OpenBrowser, c.OpenFolder, c.GameProcessProbe, c.SteamLocator = true, true, true, true
		c.PluginFinalize, c.ArtifactExtension, c.SystemVoice = "chmod-0755", ".so", "linux-piper"
		c.ListNewline = string([]byte{10})
	default:
		c.UnsupportedReason = "unsupported platform"
	}
	return c
}
