package sys

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	startErr error
	proc     Process
}

func (f fakeRunner) Run(context.Context, Spec) Result { return Result{} }
func (f fakeRunner) Start(context.Context, Spec) (Process, error) {
	if f.startErr != nil {
		return nil, f.startErr
	}
	return f.proc, nil
}

type fakeProc struct {
	startErr error
	waitErr  error
}

func (p fakeProc) PID() int                           { return 1 }
func (p fakeProc) StdoutPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }
func (p fakeProc) StderrPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }
func (p fakeProc) Start() error                       { return p.startErr }
func (p fakeProc) Wait() error                        { return p.waitErr }
func (p fakeProc) Signal(os.Signal) error             { return nil }
func (p fakeProc) Kill() error                        { return nil }

func TestKindFromGOOS(t *testing.T) {
	if kindFromGOOS("darwin") != KindDarwin || kindFromGOOS("windows") != KindWindows || kindFromGOOS("linux") != KindLinux || kindFromGOOS("freebsd") != KindUnknown {
		t.Fatal("kind mapping")
	}
}

func TestPathErrorBranches(t *testing.T) {
	oldHome := homeDirFunc
	defer func() { homeDirFunc = oldHome }()
	homeDirFunc = func() (string, error) { return "", errors.New("home") }
	s := NewForTest(KindDarwin, nil, nil)
	if _, err := s.UserDataDir(); err == nil {
		t.Fatal("user data home error")
	}
	if _, err := s.DocumentsDir(); err == nil {
		t.Fatal("documents home error")
	}
	if _, err := s.GameDocsDir(); err == nil {
		t.Fatal("game docs home error")
	}
	homeDirFunc = func() (string, error) { return "/home/u", nil }
	// Windows registry branch + env expansion.
	oldLookup := lookupStringFunc
	defer func() { lookupStringFunc = oldLookup }()
	lookupStringFunc = func(*System, string, string, string) (string, bool, error) {
		return "%USERPROFILE%\\Documents", true, nil
	}
	win := NewForTest(KindWindows, map[string]string{"USERPROFILE": "C:/U"}, nil)
	if dir, err := win.DocumentsDir(); err != nil || !strings.HasPrefix(dir, "C:/U") || !strings.Contains(dir, "Documents") {
		t.Fatalf("win docs: %q %v", dir, err)
	}
	lookupStringFunc = func(*System, string, string, string) (string, bool, error) { return "", false, nil }
	lookupStringFunc = oldLookup
	// Linux XDG + tilde expansion.
	lin := NewForTest(KindLinux, map[string]string{"XDG_DOCUMENTS_DIR": "~/Docs"}, nil)
	if dir, err := lin.DocumentsDir(); err != nil || dir != "/home/u/Docs" {
		t.Fatalf("linux xdg: %q %v", dir, err)
	}
	linAbs := NewForTest(KindLinux, map[string]string{"XDG_DOCUMENTS_DIR": "/abs/Docs"}, nil)
	if dir, _ := linAbs.DocumentsDir(); dir != "/abs/Docs" {
		t.Fatal("linux xdg abs")
	}
	if dir, err := lin.GameDocsDir(); err != nil || !filepath.IsAbs(dir) {
		t.Fatalf("linux game docs: %q %v", dir, err)
	}
	winEmpty := NewForTest(KindWindows, nil, nil)
	if dir, err := winEmpty.UserDataDir(); err != nil || dir == "" {
		t.Fatalf("win empty localappdata: %q %v", dir, err)
	}
	winLA := NewForTest(KindWindows, map[string]string{"LOCALAPPDATA": "C:/L"}, nil)
	if dir, _ := winLA.UserDataDir(); dir != "C:/L/ATS Co-Driver" {
		t.Fatalf("win localappdata: %q", dir)
	}
	// GameDocs DocumentsDir error branch via seam.
	oldDocs := gameDocsDocumentsDir
	defer func() { gameDocsDocumentsDir = oldDocs }()
	gameDocsDocumentsDir = func(*System) (string, error) { return "", errors.New("docs") }
	if _, err := NewForTest(KindWindows, nil, nil).GameDocsDir(); err == nil {
		t.Fatal("game docs documents error")
	}
	// ProgramDir executable error.
	oldExe := executableFunc
	defer func() { executableFunc = oldExe }()
	executableFunc = func() (string, error) { return "", errors.New("exe") }
	if _, err := NewForTest(KindDarwin, nil, nil).ProgramDir(); err == nil {
		t.Fatal("program dir exe error")
	}
	// Unknown kind errors.
	unknown := NewForTest(KindUnknown, nil, nil)
	if _, err := unknown.UserDataDir(); err == nil {
		t.Fatal("unknown user data")
	}
	if _, err := unknown.GameDocsDir(); err == nil {
		t.Fatal("unknown game docs")
	}
	if err := expandHome("x", "/h"); err != "x" {
		t.Fatal("expand home plain")
	}
}

func TestEnvAndExecHelpers(t *testing.T) {
	s := NewForTest(KindDarwin, map[string]string{"A": "1"}, nil)
	if s.Join("a", "b") != "a/b" || s.Registry() == nil {
		t.Fatal("helpers")
	}
	if got := expandWinEnv(s, "v=%A%"); got != "v=1" {
		t.Fatalf("expand win env: %q", got)
	}
	// execProcess pipe accessors and ExitCode.
	cmd := exec.Command("sh", "-c", "exit 0")
	p := &execProcess{cmd: cmd}
	if _, err := p.StdoutPipe(); err != nil {
		t.Fatal(err)
	}
	if _, err := p.StderrPipe(); err != nil {
		t.Fatal(err)
	}
	if ExitCode(nil) != 0 {
		t.Fatal("exit nil")
	}
	if ExitCode(errors.New("x")) != -1 {
		t.Fatal("exit generic")
	}
	res := NewForTest(KindDarwin, nil, nil).Ports().Exec.Run(context.Background(), Spec{Name: "sh", Args: []string{"-c", "exit 5"}})
	if ExitCode(res.Err) != 5 {
		t.Fatalf("exit code: %d %v", ExitCode(res.Err), res.Err)
	}
}

func TestNetworkAndLANErrors(t *testing.T) {
	s := NewForTest(KindDarwin, nil, nil)
	oldListen := netListenFunc
	defer func() { netListenFunc = oldListen }()
	netListenFunc = func(string, string) (net.Listener, error) { return nil, errors.New("listen") }
	if _, err := s.FreePort(); err == nil {
		t.Fatal("free port error")
	}
	if _, err := s.ListenLoopback(1); err == nil {
		t.Fatal("listen loopback error")
	}
	netListenFunc = oldListen
	oldDo := httpDoFunc
	defer func() { httpDoFunc = oldDo }()
	httpDoFunc = func(*http.Request) (*http.Response, error) { return nil, errors.New("do") }
	if _, _, err := s.ProbeHTTP(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Fatal("probe do error")
	}
	if _, _, err := s.ProbeHTTP(context.Background(), "http://%zz"); err == nil {
		t.Fatal("probe request error")
	}
	httpDoFunc = oldDo
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer ts.Close()
	if code, body, err := s.ProbeHTTP(context.Background(), ts.URL); err != nil || code != 200 || string(body) != "ok" {
		t.Fatalf("probe ok: %d %q %v", code, body, err)
	}
	// LAN seams.
	oldIfaces, oldAddrs := netInterfacesFunc, interfaceAddrsFunc
	defer func() { netInterfacesFunc, interfaceAddrsFunc = oldIfaces, oldAddrs }()
	netInterfacesFunc = func() ([]net.Interface, error) { return nil, errors.New("ifaces") }
	if _, err := s.LocalIPv4s(); err == nil {
		t.Fatal("lan ifaces error")
	}
	netInterfacesFunc = func() ([]net.Interface, error) { return []net.Interface{{Index: 1, Name: "lo"}}, nil }
	interfaceAddrsFunc = func(net.Interface) ([]net.Addr, error) { return nil, errors.New("addrs") }
	if out, err := s.LocalIPv4s(); err != nil || len(out) != 0 {
		t.Fatalf("lan addrs error: %v %v", out, err)
	}
	interfaceAddrsFunc = oldAddrs
	_, _ = s.registryLookupString("HKCU", "x", "y")
}

func TestSupervisorErrorsAndTimeout(t *testing.T) {
	// runner.Start error.
	sup := newSupervisor(fakeRunner{startErr: errors.New("runner")})
	if _, err := sup.Start(context.Background(), Spec{Name: "x"}); err == nil {
		t.Fatal("runner start error")
	}
	// process.Start error.
	sup2 := newSupervisor(fakeRunner{proc: fakeProc{startErr: errors.New("proc")}})
	if _, err := sup2.Start(context.Background(), Spec{Name: "x"}); err == nil {
		t.Fatal("proc start error")
	}
	// Timeout -> SIGKILL branch (child ignores SIGTERM).
	// The marker file proves the trap is installed before we measure the timeout: a fixed sleep
	// raced on loaded CI runners (the child could still die on SIGTERM, making Stop() succeed).
	realSup := newSupervisor(execRunner{})
	marker := filepath.Join(t.TempDir(), "trap-ready")
	script := "trap '' TERM; : > " + marker + "; sleep 30"
	p, err := realSup.Start(context.Background(), Spec{Name: "sh", Args: []string{"-c", script}})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child never installed the SIGTERM trap")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := realSup.Stop(p, 100*time.Millisecond); err == nil {
		t.Fatal("expected timeout error")
	}
	// PIDAlive branches.
	if PIDAlive(0) || PIDAlive(-1) || !PIDAlive(os.Getpid()) {
		t.Fatal("pid alive")
	}
}

func TestSysRemainingBranches(t *testing.T) {
	// New / lookupStringFunc closure / interfaceAddrsFunc default.
	if New() == nil {
		t.Fatal("new")
	}
	s := NewForTest(KindDarwin, map[string]string{"CODRIVER_HOME": "/oh"}, nil)
	if dir, err := s.UserDataDir(); err != nil || dir != "/oh" {
		t.Fatalf("override: %q %v", dir, err)
	}
	if _, _, err := lookupStringFunc(s, "HKCU", "x", "y"); err == nil {
		t.Fatal("lookup closure expected unsupported")
	}
	_, _ = interfaceAddrsFunc(net.Interface{Index: 1})
	// DialTCP success + error.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, _ := ln.Accept()
		if c != nil {
			_ = c.Close()
		}
	}()
	if conn, err := s.DialTCP(context.Background(), ln.Addr().String()); err != nil {
		t.Fatal(err)
	} else {
		_ = conn.Close()
	}
	if _, err := s.DialTCP(context.Background(), "127.0.0.1:1"); err == nil {
		t.Fatal("dial error expected")
	}
	// LocalIPv4s filtering branches.
	oldIfaces, oldAddrs := netInterfacesFunc, interfaceAddrsFunc
	defer func() { netInterfacesFunc, interfaceAddrsFunc = oldIfaces, oldAddrs }()
	netInterfacesFunc = func() ([]net.Interface, error) {
		return []net.Interface{
			{Index: 1, Name: "down", Flags: 0},
			{Index: 2, Name: "lo", Flags: net.FlagUp | net.FlagLoopback},
			{Index: 3, Name: "eth0", Flags: net.FlagUp},
			{Index: 4, Name: "eth1", Flags: net.FlagUp},
		}, nil
	}
	interfaceAddrsFunc = func(iface net.Interface) ([]net.Addr, error) {
		if iface.Index == 2 || iface.Index == 4 {
			return nil, errors.New("skip")
		}
		return []net.Addr{
			&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1},
			&net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)},
			&net.IPNet{IP: net.ParseIP("192.0.2.1"), Mask: net.CIDRMask(24, 32)},
		}, nil
	}
	out, err := s.LocalIPv4s()
	if err != nil || len(out) != 1 || out[0].Name != "eth0" {
		t.Fatalf("local ipv4: %+v %v", out, err)
	}
}
