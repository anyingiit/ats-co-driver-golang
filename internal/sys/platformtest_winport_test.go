package sys

// Windows-specific supervisor/registry helpers coverage. These run on every
// host: the helpers are platform-neutral and the windows build tag files
// delegate to them, so 100% statement coverage of the Windows orchestration no
// longer depends on a Windows VM (P6 W2: platform port injection).
//
// NOTE: the file name must NOT end in _windows_test.go — Go treats that suffix
// as a GOOS build constraint, which would hide these tests on the unix lane.

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

type hookProc struct{}

func (p *hookProc) PID() int                           { return 42 }
func (p *hookProc) StdoutPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }
func (p *hookProc) StderrPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }
func (p *hookProc) Start() error                       { return nil }
func (p *hookProc) Wait() error                        { return nil }
func (p *hookProc) Signal(os.Signal) error             { return nil }
func (p *hookProc) Kill() error                        { return nil }

func TestWindowsStopNilProcess(t *testing.T) {
	if err := windowsStop(nil, time.Second, windowsStopHooks{}); err != nil {
		t.Fatalf("nil stop: %v", err)
	}
}

func TestWindowsStopGraceful(t *testing.T) {
	signaled := false
	h := windowsStopHooks{
		signal: func(p Process) error { signaled = p != nil; return nil },
		wait:   func(Process) error { return nil },
		kill:   func(Process) error { t.Error("kill must not run on graceful exit"); return nil },
	}
	if err := windowsStop(&hookProc{}, time.Second, h); err != nil {
		t.Fatalf("graceful stop: %v", err)
	}
	if !signaled {
		t.Fatal("signal hook not invoked")
	}
}

func TestWindowsStopTimeoutKills(t *testing.T) {
	killWait := make(chan struct{})
	killed := false
	h := windowsStopHooks{
		signal: func(Process) error { return nil },
		wait:   func(Process) error { <-killWait; return nil },
		kill:   func(Process) error { killed = true; close(killWait); return nil },
	}
	if err := windowsStop(&hookProc{}, 20*time.Millisecond, h); err != nil {
		t.Fatalf("timeout stop: %v", err)
	}
	if !killed {
		t.Fatal("kill not called after timeout")
	}
}

func TestWindowsStopReturnsAfterKillWait(t *testing.T) {
	released := make(chan struct{})
	h := windowsStopHooks{
		signal: func(Process) error { return nil },
		wait:   func(Process) error { <-released; return nil },
		kill:   func(Process) error { close(released); return nil },
	}
	start := time.Now()
	if err := windowsStop(&hookProc{}, 10*time.Millisecond, h); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("windowsStop did not return promptly")
	}
}

func TestWindowsPIDAlive(t *testing.T) {
	if windowsPIDAlive(0, os.FindProcess, nil) || windowsPIDAlive(-3, os.FindProcess, nil) {
		t.Fatal("non-positive pid must be dead")
	}
	findErr := func(int) (*os.Process, error) { return nil, errors.New("find") }
	if windowsPIDAlive(7, findErr, nil) {
		t.Fatal("find error must be dead")
	}
	findOK := func(int) (*os.Process, error) { return &os.Process{Pid: 7}, nil }
	if windowsPIDAlive(7, findOK, func(*os.Process, os.Signal) error { return errors.New("signal") }) {
		t.Fatal("signal error must be dead")
	}
	if !windowsPIDAlive(7, findOK, func(*os.Process, os.Signal) error { return nil }) {
		t.Fatal("live pid must be alive")
	}
}

func TestParseRegQueryOutput(t *testing.T) {
	stdout := strings.Join([]string{
		"",
		"HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\User Shell Folders",
		"    (Default)    REG_EXPAND_SZ    %USERPROFILE%\\Documents",
		"    Personal    REG_EXPAND_SZ    C:\\Users\\u\\Documents",
		"",
	}, "\n")
	if _, ok := parseRegQueryOutput(stdout, "Preference"); ok {
		t.Fatal("unexpected match")
	}
	v, ok := parseRegQueryOutput(stdout, "personal")
	if !ok || v != "C:\\Users\\u\\Documents" {
		t.Fatalf("parse reg: %q %v", v, ok)
	}
	if v, ok := parseRegQueryOutput("", "Personal"); ok || v != "" {
		t.Fatal("empty output")
	}
}

func TestExecProcessSignalKillPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh not available on Windows; the execProcess wrapper is shared")
	}
	cmd := exec.Command("sh", "-c", "sleep 5")
	p := &execProcess{cmd: cmd}
	if err := p.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	_ = p.Signal(os.Interrupt)
	_ = p.Kill()
	_ = p.Wait()
}
