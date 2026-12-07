// Package sys is the P6 architecture-v2 platform capability layer (ADR-026).
// Business packages depend on these ports; platform-specific implementations
// live in files selected by build tags (unix vs windows).
package sys

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Kind is the explicit host platform.
type Kind string

const (
	KindDarwin  Kind = "darwin"
	KindWindows Kind = "windows"
	KindLinux   Kind = "linux"
	KindUnknown Kind = "unknown"
)

// ErrUnsupported reports a capability not implemented on the current platform.
var ErrUnsupported = errors.New("sys: capability unsupported on this platform")

// Env is the environment capability port.
type Env interface {
	Getenv(string) string
	Environ() []string
	HomeDir() (string, error)
	TempDir() string
}

// Paths resolves application/platform paths.
type Paths interface {
	UserDataDir() (string, error)
	DocumentsDir() (string, error)
	GameDocsDir() (string, error)
	ProgramDir() (string, error)
	Executable() (string, error)
	Join(...string) string
}

// FileSystem is the file-tree capability port.
type FileSystem interface {
	ReadFile(string) ([]byte, error)
	WriteFile(string, []byte, os.FileMode) error
	MkdirAll(string, os.FileMode) error
	Stat(string) (os.FileInfo, error)
	ReadDir(string) ([]os.DirEntry, error)
	Remove(string) error
	RemoveAll(string) error
	Rename(string, string) error
}

// Result is one finished command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// Spec describes a child process to start.
type Spec struct {
	Name string
	Args []string
	Env  []string
	Dir  string
	// Stdout/Stderr, when set, receive the child output (required for
	// supervisor-started children; StdoutPipe cannot be used after Start).
	Stdout io.Writer
	Stderr io.Writer
	// Stdin, when set, is the child's standard input. The supervisor passes the
	// read end of a lifeline pipe together with CODRIVER_LIFELINE=1 so the child
	// shuts down when the supervisor dies (ADR-037).
	Stdin io.Reader
	// HideWindow asks the platform to start the child without flashing a
	// console window (Windows: CREATE_NO_WINDOW; POSIX: no-op).
	HideWindow bool
}

// Process is a started child.
type Process interface {
	PID() int
	StdoutPipe() (io.ReadCloser, error)
	StderrPipe() (io.ReadCloser, error)
	Start() error
	Wait() error
	Signal(os.Signal) error
	Kill() error
}

// CommandRunner runs short-lived commands and starts supervised children.
type CommandRunner interface {
	Run(ctx context.Context, spec Spec) Result
	Start(ctx context.Context, spec Spec) (Process, error)
}

// Supervisor manages server/launcher child lifecycles (ADR-026 D-P6-02).
type Supervisor interface {
	Start(ctx context.Context, spec Spec) (Process, error)
	// Stop sends a graceful termination (SIGTERM / console ctrl), waits up to
	// timeout, then force-kills; it returns nil when the child exited in time.
	Stop(p Process, timeout time.Duration) error
}

// IPC is the plugin/launcher local transport port (UDS on unix, named pipe on
// Windows; the Windows implementation lands in W2).
type IPC interface {
	ListenUnix(path string) (net.Listener, error)
	DialUnix(path string) (net.Conn, error)
}

// Network is the loopback port/probe capability port.
type Network interface {
	FreePort() (int, error)
	ListenLoopback(port int) (net.Listener, error)
	ProbeHTTP(ctx context.Context, url string) (int, []byte, error)
}

// Registry is the Windows registry capability port (unix returns ErrUnsupported).
type Registry interface {
	LookupString(root, path, value string) (string, bool, error)
}

// System is the default capability implementation for the running host.
type System struct {
	kind Kind
	env  map[string]string
	exec CommandRunner
}

// New returns the host System.
func New() *System { return &System{kind: HostKind(), env: map[string]string{}, exec: execRunner{}} }

// NewForTest returns a System with explicit kind/env/runner overrides.
func NewForTest(kind Kind, env map[string]string, runner CommandRunner) *System {
	if runner == nil {
		runner = execRunner{}
	}
	return &System{kind: kind, env: env, exec: runner}
}

// HostKind maps runtime.GOOS to Kind.
func HostKind() Kind { return kindFromGOOS(runtime.GOOS) }

func kindFromGOOS(goos string) Kind {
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

// Test seams for host-specific branches.
var (
	homeDirFunc          = os.UserHomeDir
	executableFunc       = os.Executable
	gameDocsDocumentsDir = func(s *System) (string, error) { return s.DocumentsDir() }
	lookupStringFunc     = func(s *System, root, path, value string) (string, bool, error) {
		return s.LookupString(root, path, value)
	}
	netListenFunc      = net.Listen
	httpDoFunc         = func(req *http.Request) (*http.Response, error) { return http.DefaultClient.Do(req) }
	netInterfacesFunc  = net.Interfaces
	interfaceAddrsFunc = func(iface net.Interface) ([]net.Addr, error) { return iface.Addrs() }
)

// Kind returns the system kind.
func (s *System) Kind() Kind { return s.kind }

// PlatformPorts returns the capability ports of this system.
type Ports struct {
	Kind       Kind
	Env        Env
	Paths      Paths
	FS         FileSystem
	Exec       CommandRunner
	Supervisor Supervisor
	IPC        IPC
	Network    Network
	Registry   Registry
}

// Ports returns all capability ports backed by s.
func (s *System) Ports() Ports {
	return Ports{Kind: s.kind, Env: s, Paths: s, FS: s, Exec: s.exec, Supervisor: newSupervisor(s.exec), IPC: s, Network: s, Registry: s}
}

// --- Env ---

func (s *System) Getenv(key string) string {
	if v, ok := s.env[key]; ok {
		return v
	}
	return os.Getenv(key)
}
func (s *System) Environ() []string        { return os.Environ() }
func (s *System) HomeDir() (string, error) { return homeDirFunc() }
func (s *System) TempDir() string          { return os.TempDir() }

// --- Paths ---

func (s *System) appDirName() string { return "ATS Co-Driver" }

// UserDataDir resolves the launcher data root; CODRIVER_HOME wins.
func (s *System) UserDataDir() (string, error) {
	if v := s.Getenv("CODRIVER_HOME"); v != "" {
		return v, nil
	}
	home, err := s.HomeDir()
	if err != nil {
		return "", err
	}
	switch s.kind {
	case KindDarwin:
		return filepath.Join(home, "Library", "Application Support", s.appDirName()), nil
	case KindWindows:
		base := s.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, s.appDirName()), nil
	case KindLinux:
		base := s.Getenv("XDG_DATA_HOME")
		if base == "" {
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, "ats-co-driver"), nil
	default:
		return "", ErrUnsupported
	}
}

// DocumentsDir resolves the user's Documents folder.
func (s *System) DocumentsDir() (string, error) {
	home, err := s.HomeDir()
	if err != nil {
		return "", err
	}
	if s.kind == KindWindows {
		if out, ok, _ := lookupStringFunc(s, "HKCU", "Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\User Shell Folders", "Personal"); ok {
			return expandWinEnv(s, out), nil
		}
	}
	if s.kind == KindLinux {
		if v := s.Getenv("XDG_DOCUMENTS_DIR"); v != "" {
			return expandHome(v, home), nil
		}
	}
	return filepath.Join(home, "Documents"), nil
}

// GameDocsDir resolves the game's own user-data folder.
func (s *System) GameDocsDir() (string, error) {
	home, err := s.HomeDir()
	if err != nil {
		return "", err
	}
	switch s.kind {
	case KindDarwin:
		return filepath.Join(home, "Library", "Application Support", "American Truck Simulator"), nil
	case KindWindows, KindLinux:
		docs, err := gameDocsDocumentsDir(s)
		if err != nil {
			return "", err
		}
		return filepath.Join(docs, "American Truck Simulator"), nil
	default:
		return "", ErrUnsupported
	}
}

// ProgramDir returns the directory of the executable.
func (s *System) ProgramDir() (string, error) {
	if v := s.Getenv("CODRIVER_PROGRAM_DIR"); v != "" {
		return v, nil
	}
	exe, err := s.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}
func (s *System) Executable() (string, error) { return executableFunc() }
func (s *System) Join(elem ...string) string  { return filepath.Join(elem...) }

func expandHome(p, home string) string {
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

func expandWinEnv(s *System, p string) string {
	return winEnvRe.ReplaceAllStringFunc(p, func(m string) string {
		return s.Getenv(strings.Trim(m, "%"))
	})
}

var winEnvRe = regexp.MustCompile("%([^%]+)%")

// --- FileSystem ---
func (s *System) ReadFile(p string) ([]byte, error)                 { return os.ReadFile(p) }
func (s *System) WriteFile(p string, b []byte, m os.FileMode) error { return os.WriteFile(p, b, m) }
func (s *System) MkdirAll(p string, m os.FileMode) error            { return os.MkdirAll(p, m) }
func (s *System) Stat(p string) (os.FileInfo, error)                { return os.Stat(p) }
func (s *System) ReadDir(p string) ([]os.DirEntry, error)           { return os.ReadDir(p) }
func (s *System) Remove(p string) error                             { return os.Remove(p) }
func (s *System) RemoveAll(p string) error                          { return os.RemoveAll(p) }
func (s *System) Rename(a, b string) error                          { return os.Rename(a, b) }
func (s *System) Registry() Registry                                { return s }

// --- CommandRunner ---

type execRunner struct{}

type execProcess struct{ cmd *exec.Cmd }

func (p *execProcess) PID() int                           { return p.cmd.Process.Pid }
func (p *execProcess) StdoutPipe() (io.ReadCloser, error) { return p.cmd.StdoutPipe() }
func (p *execProcess) StderrPipe() (io.ReadCloser, error) { return p.cmd.StderrPipe() }
func (p *execProcess) Start() error                       { return p.cmd.Start() }
func (p *execProcess) Wait() error                        { return p.cmd.Wait() }
func (p *execProcess) Signal(sig os.Signal) error         { return p.cmd.Process.Signal(sig) }
func (p *execProcess) Kill() error                        { return p.cmd.Process.Kill() }

func (execRunner) Run(ctx context.Context, spec Spec) Result {
	cmd := exec.CommandContext(ctx, spec.Name, spec.Args...)
	cmd.Env = spec.Env
	cmd.Dir = spec.Dir
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := Result{Stdout: strings.TrimSpace(out.String()), Stderr: strings.TrimSpace(errb.String()), Err: err}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	} else if err != nil {
		res.ExitCode = -1
	}
	return res
}

func (e execRunner) Start(_ context.Context, spec Spec) (Process, error) {
	cmd := exec.Command(spec.Name, spec.Args...)
	cmd.Env, cmd.Dir = spec.Env, spec.Dir
	cmd.Stdout, cmd.Stderr = spec.Stdout, spec.Stderr
	cmd.Stdin = spec.Stdin
	setSysProcAttr(cmd, spec.HideWindow)
	return &execProcess{cmd: cmd}, nil
}

// ExitCode extracts a process exit code from Wait/Run errors.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// --- Network ---

func (s *System) FreePort() (int, error) {
	ln, err := netListenFunc("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func (s *System) ListenLoopback(port int) (net.Listener, error) {
	return netListenFunc("tcp", "127.0.0.1:"+strconv.Itoa(port))
}

func (s *System) ProbeHTTP(ctx context.Context, url string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, err
	}
	res, err := httpDoFunc(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	return res.StatusCode, b, nil
}

var _ = sort.Strings
var _ = sync.Mutex{}
