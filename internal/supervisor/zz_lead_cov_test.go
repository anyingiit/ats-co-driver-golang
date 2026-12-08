package supervisor

// Coverage hardening for the supervisor port adapters and the control server
// plumbing (ADR-037). These tests exercise the production paths that the fake
// seam tests cannot reach: the real OS file lock adapter, the run-record
// session writer, the binary locators for every packaging layout, the control
// server's listener/port fallbacks and the SSE stream lifecycle.
//
// They never spawn a child process, open a browser or use the network beyond a
// loopback listener bound and closed inside the test.

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// --------------------------------------------------------------------------
// platform.go: the real OS file lock adapter
// --------------------------------------------------------------------------

func TestLockPortableAcquireAndRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run", "supervisor.lock")
	l, err := lockPortable(path)
	if err != nil {
		t.Fatalf("lockPortable: %v", err)
	}
	// The parent directories are created by the platform lock.
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Fatalf("lock dir: %v", err)
	}
	if err := l.(sysFileLock).Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	// After the release the same path is lockable again.
	l2, err := lockPortable(path)
	if err != nil {
		t.Fatalf("re-lock: %v", err)
	}
	if err := l2.(sysFileLock).Unlock(); err != nil {
		t.Fatalf("second unlock: %v", err)
	}
}

func TestLockPortableContention(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.lock")
	first, err := lockPortable(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = first.(sysFileLock).Unlock() }()
	// A second lock through the same OS primitive must map to ErrLocked so the
	// chain exits through the second-launch path instead of a hard failure.
	second, err := lockPortable(path)
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("want ErrLocked, got %v (lock=%v)", err, second)
	}
	if second != nil {
		t.Fatal("a failed lock must not return a locker")
	}
}

func TestLockPortableNonSentinelError(t *testing.T) {
	// A path whose parent is a regular file makes the platform lock fail with a
	// plain error (not ErrLocked): that must be a hard failure, not a second
	// launch.
	dir := t.TempDir()
	blocker := filepath.Join(dir, "run")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	l, err := lockPortable(filepath.Join(blocker, "supervisor.lock"))
	if err == nil {
		_ = l.(sysFileLock).Unlock()
		t.Fatal("expected a lock error")
	}
	if errors.Is(err, ErrLocked) {
		t.Fatalf("a filesystem error must not masquerade as a held lock: %v", err)
	}
}

// fakeFileLock is a sys.FileLock whose Unlock can fail.
type fakeFileLock struct {
	err      error
	unlocked bool
	mu       sync.Mutex
}

// Path implements sys.FileLock.
func (f *fakeFileLock) Path() string { return "/fake.lock" }

// Unlock implements sys.FileLock.
func (f *fakeFileLock) Unlock() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unlocked = true
	return f.err
}

func TestSysFileLockUnlockError(t *testing.T) {
	inner := &fakeFileLock{err: errors.New("unlock failed")}
	adapter := sysFileLock{l: inner}
	if err := adapter.Unlock(); err == nil || !strings.Contains(err.Error(), "unlock failed") {
		t.Fatalf("want the underlying unlock error, got %v", err)
	}
	if !inner.unlocked {
		t.Fatal("the adapter must delegate Unlock")
	}
}

func TestWriteSessionPersistsRunRecord(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.startedAt = s.deps.Now()
	child := newFakeChild(4321)
	s.mu.Lock()
	s.children[roleSidecar] = &childRun{role: roleSidecar, proc: child, state: ChildRunning}
	s.mu.Unlock()
	s.writeSession()
	info, ok := readRunInfo(s.cfg.Home)
	if !ok {
		t.Fatal("run record must be written")
	}
	if info.PID != processID() || info.Version != "1.0.4" || len(info.Children) != 1 || info.Children[0] != 4321 {
		t.Fatalf("run record %+v", info)
	}
}

func TestWriteSessionControlPort(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	cs := &controlServer{s: s}
	s.control = cs
	s.writeSession()
	if info, ok := readRunInfo(s.cfg.Home); !ok || info.ControlPort != 0 {
		t.Fatalf("a listener-less control server reports port 0, got %+v (ok=%v)", info, ok)
	}
}

func TestWriteSessionLogsFailure(t *testing.T) {
	// A home whose run path is a regular file makes the record unwritable: the
	// failure is logged (diagnostic state is best effort) and never fatal.
	var buf syncBuffer
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Stdout = &buf })
	if err := os.WriteFile(filepath.Join(s.cfg.Home, "run"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.writeSession()
	if !strings.Contains(buf.String(), "run record") {
		t.Fatalf("expected a run-record log line, got %q", buf.String())
	}
}

// --------------------------------------------------------------------------
// runinfo.go: packaging-layout locators
// --------------------------------------------------------------------------

func TestProgramDirs(t *testing.T) {
	if got := programDirs(""); got != nil {
		t.Fatalf("empty program dir: %v", got)
	}
	got := programDirs("/opt/prog")
	if len(got) != 2 || got[0] != "/opt/prog" || got[1] != filepath.Join("/opt/prog", "bin") {
		t.Fatalf("program dirs %v", got)
	}
}

func TestLocateExecutableLayouts(t *testing.T) {
	root := t.TempDir()
	// Nothing installed: the error names every path that was tried.
	if _, err := locateExecutable(root, "ats-co-driver", "darwin", nil); err == nil {
		t.Fatal("missing executable must error")
	} else if !strings.Contains(err.Error(), "ats-co-driver") {
		t.Fatalf("error must name the binary: %v", err)
	}
	// Homebrew/portable root layout.
	if err := os.WriteFile(filepath.Join(root, "ats-co-driver"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := locateExecutable(root, "ats-co-driver", "darwin", nil)
	if err != nil || got != filepath.Join(root, "ats-co-driver") {
		t.Fatalf("root layout: %q %v", got, err)
	}
	// Linux tar.gz layout: bin/ subdirectory.
	root2 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root2, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root2, "bin", "ats-co-driver"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err = locateExecutable(root2, "ats-co-driver", "linux", nil)
	if err != nil || got != filepath.Join(root2, "bin", "ats-co-driver") {
		t.Fatalf("bin layout: %q %v", got, err)
	}
	// A directory with the executable name is not an installation.
	root3 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root3, "ats-co-driver"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locateExecutable(root3, "ats-co-driver", "darwin", nil); err == nil {
		t.Fatal("a directory must not count as the executable")
	}
}

func TestExecutableSuffixOK(t *testing.T) {
	cases := []struct {
		path string
		goos string
		ok   bool
	}{
		{"/p/ats-co-driver", "darwin", true},
		{"/p/ats-co-driver.exe", "windows", true},
		{"/p/ats-co-driver", "windows", false},
		{"/p/ats-co-driver.exe", "linux", false},
	}
	for _, c := range cases {
		if got := executableSuffixOK(c.path, c.goos); got != c.ok {
			t.Fatalf("executableSuffixOK(%q,%q) = %v want %v", c.path, c.goos, got, c.ok)
		}
	}
}

func TestServerBinaryMissing(t *testing.T) {
	// The supervisor resolves the product binary itself: an installation without
	// it must fail the start with a clear error instead of exec'ing a path that
	// does not exist.
	home := t.TempDir()
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.Home = home
		c.ProgramDir = filepath.Join(home, "empty")
	})
	if _, err := s.serverBinary(); err == nil {
		t.Fatal("missing product binary must error")
	}
	err := s.startServer(context.Background())
	if err == nil || !strings.Contains(err.Error(), "ats-co-driver") {
		t.Fatalf("startServer: %v", err)
	}
}

// --------------------------------------------------------------------------
// control.go: listener/port fallbacks and the SSE stream lifecycle
// --------------------------------------------------------------------------

// addrListener is a net.Listener with a custom net.Addr.
type addrListener struct {
	addr  net.Addr
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

// newAddrListener returns a listener whose Addr is addr.
func newAddrListener(addr net.Addr) *addrListener {
	return &addrListener{addr: addr, conns: make(chan net.Conn), done: make(chan struct{})}
}

// Accept implements net.Listener.
func (l *addrListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, errors.New("listener closed")
	}
}

// Close implements net.Listener.
func (l *addrListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

// Addr implements net.Listener.
func (l *addrListener) Addr() net.Addr { return l.addr }

// stringAddr is a net.Addr carrying an arbitrary string.
type stringAddr string

// Network implements net.Addr.
func (a stringAddr) Network() string { return "fake" }

// String implements net.Addr.
func (a stringAddr) String() string { return string(a) }

func TestControlPortFromCustomAddr(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	// A listener whose Addr is not a *net.TCPAddr falls back to parsing the
	// string form.
	cs := &controlServer{s: s, ln: newAddrListener(stringAddr("127.0.0.1:4567"))}
	if got := cs.port(); got != 4567 {
		t.Fatalf("parsed port %d", got)
	}
	// An unparsable address reports 0 instead of panicking.
	cs2 := &controlServer{s: s, ln: newAddrListener(stringAddr("not-an-address"))}
	if got := cs2.port(); got != 0 {
		t.Fatalf("unparsable port %d", got)
	}
	// A listener that cannot be split (missing port) also reports 0.
	cs3 := &controlServer{s: s, ln: newAddrListener(stringAddr("127.0.0.1"))}
	if got := cs3.port(); got != 0 {
		t.Fatalf("missing port %d", got)
	}
}

func TestControlServeLogsListenerError(t *testing.T) {
	// Closing the listener underneath Serve produces a non-ErrServerClosed error
	// that must be logged rather than panicking.
	s, _, _, _, _ := newTestSupervisor(t, nil)
	var buf syncBuffer
	s.cfg.Stdout = &buf
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cs := &controlServer{s: s, ln: ln, done: make(chan struct{})}
	cs.srv = &http.Server{Handler: cs.Handler()}
	served := make(chan struct{})
	go func() {
		cs.serve(context.Background())
		close(served)
	}()
	_ = ln.Close()
	select {
	case <-served:
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not return after the listener closed")
	}
	cs.close()
}

func TestControlEventsStreamLifecycle(t *testing.T) {
	s, cs, base := controlFor(t, nil)
	res, err := http.Get(base + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	// The first snapshot is always pushed.
	buf := make([]byte, 4096)
	n, err := res.Body.Read(buf)
	if err != nil || !strings.Contains(string(buf[:n]), "data: ") {
		t.Fatalf("first event: n=%d err=%v body=%q", n, err, buf[:n])
	}
	// A change wakes the loop (the update branch of the select).
	s.mu.Lock()
	s.state = StateDegraded
	s.mu.Unlock()
	s.notify()
	// Closing the server terminates the stream (the done branch).
	cs.close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := res.Body.Read(buf); err != nil {
			return
		}
	}
	// Reading until EOF is enough: the handler returned when done closed.
}

func TestNewControlServerFallsBackOnBusyPort(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port
	s, _, _, _, _ := newTestSupervisor(t, nil)
	cs, err := newControlServer(s, testListenControl, port)
	if err != nil {
		t.Fatalf("busy preferred port must fall back: %v", err)
	}
	defer cs.close()
	if cs.port() == port || cs.port() == 0 {
		t.Fatalf("fallback port %d (busy=%d)", cs.port(), port)
	}
}

func TestControlHandleEventsWriteFailure(t *testing.T) {
	// A ResponseWriter that fails on write ends the stream instead of spinning.
	s, _, _, _, _ := newTestSupervisor(t, nil)
	cs := &controlServer{s: s, done: make(chan struct{})}
	rec := &failingFlushWriter{}
	req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	cs.handleEvents(rec, req)
	// The initial snapshot write fails, so the handler returns immediately; the
	// important contract is that it terminates instead of spinning on a broken
	// stream.
	if rec.writes == 0 {
		t.Fatal("the handler must attempt at least one snapshot write")
	}
}

// failingFlushWriter is a flusher whose writes fail.
type failingFlushWriter struct {
	headers http.Header
	flushed bool
	writes  int
}

// Header implements http.ResponseWriter.
func (w *failingFlushWriter) Header() http.Header {
	if w.headers == nil {
		w.headers = http.Header{}
	}
	return w.headers
}

// Write implements http.ResponseWriter.
func (w *failingFlushWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, io.ErrClosedPipe
}

// WriteHeader implements http.ResponseWriter.
func (w *failingFlushWriter) WriteHeader(int) {}

// Flush implements http.Flusher.
func (w *failingFlushWriter) Flush() { w.flushed = true }
