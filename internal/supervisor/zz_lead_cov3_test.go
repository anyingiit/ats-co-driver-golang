package supervisor

// Coverage hardening for the production spawner (ADR-037): the execChild
// lifecycle (reaper, ready marker, Stop escalation) and the ExecSpawner start
// error paths. A local fake sys.Process drives every branch without ever
// starting a real child.

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

// fakeProc is a sys.Process with scripted behaviour.
type fakeProc struct {
	mu        sync.Mutex
	pid       int
	waitCh    chan error
	signals   int
	kills     int
	signalErr error
	killErr   error
}

// newFakeProc returns a process whose Wait blocks until exit is called.
func newFakeProc(pid int) *fakeProc {
	return &fakeProc{pid: pid, waitCh: make(chan error, 1)}
}

// PID implements sys.Process.
func (p *fakeProc) PID() int { return p.pid }

// StdoutPipe implements sys.Process.
func (p *fakeProc) StdoutPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }

// StderrPipe implements sys.Process.
func (p *fakeProc) StderrPipe() (io.ReadCloser, error) { return nil, errors.New("no pipe") }

// Start implements sys.Process.
func (p *fakeProc) Start() error { return nil }

// Wait implements sys.Process.
func (p *fakeProc) Wait() error { return <-p.waitCh }

// Signal implements sys.Process.
func (p *fakeProc) Signal(os.Signal) error {
	p.mu.Lock()
	p.signals++
	err := p.signalErr
	p.mu.Unlock()
	return err
}

// Kill implements sys.Process.
func (p *fakeProc) Kill() error {
	p.mu.Lock()
	p.kills++
	err := p.killErr
	p.mu.Unlock()
	return err
}

// exit finishes the process with err.
func (p *fakeProc) exit(err error) {
	select {
	case p.waitCh <- err:
	default:
	}
}

// counters returns the signal/kill counts.
func (p *fakeProc) counters() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.signals, p.kills
}

// stubSignals replaces the process-group seams for one test and restores them
// afterwards. It returns a pointer to the recorded signal/kill counts.
func stubSignals(t *testing.T, signalErr, killErr error) *int {
	t.Helper()
	oldSignal, oldKill := signalGroup, killGroup
	counts := new(int)
	signalGroup = func(p sys.Process, _ os.Signal) error {
		*counts++
		return signalErr
	}
	killGroup = func(sys.Process) error {
		return killErr
	}
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	return counts
}

// newTestExecChild builds an execChild around a fake process.
func newTestExecChild(proc *fakeProc) *execChild {
	c := &execChild{
		proc:     proc,
		stdout:   nil,
		lifeline: nil,
		ready:    make(chan struct{}),
		exited:   make(chan struct{}),
	}
	return c
}

func TestExecChildExitedAndMarkerSeen(t *testing.T) {
	proc := newFakeProc(11)
	c := newTestExecChild(proc)
	select {
	case <-c.Exited():
		t.Fatal("a fresh child has not exited")
	default:
	}
	if c.MarkerSeen() {
		t.Fatal("no marker seen yet")
	}
	c.seenMu.Lock()
	c.seen = true
	c.seenMu.Unlock()
	if !c.MarkerSeen() {
		t.Fatal("marker must be reported after it was seen")
	}
	close(c.exited)
	select {
	case <-c.Exited():
	default:
		t.Fatal("Exited must expose the exit channel")
	}
}

func TestExecChildStopAlreadyExited(t *testing.T) {
	signals := stubSignals(t, nil, nil)
	proc := newFakeProc(12)
	c := newTestExecChild(proc)
	close(c.exited)
	if err := c.Stop(time.Second); err != nil {
		t.Fatalf("stop after exit: %v", err)
	}
	if *signals != 0 {
		t.Fatalf("an exited child must not be signalled, got %d", *signals)
	}
}

func TestExecChildStopGraceful(t *testing.T) {
	signals := stubSignals(t, nil, nil)
	proc := newFakeProc(13)
	c := newTestExecChild(proc)
	// The graceful signal takes the child down within the grace period.
	go func() {
		time.Sleep(5 * time.Millisecond)
		close(c.exited)
	}()
	if err := c.Stop(time.Second); err != nil {
		t.Fatalf("graceful stop: %v", err)
	}
	if *signals != 1 {
		t.Fatalf("expected one graceful signal, got %d", *signals)
	}
}

func TestExecChildStopSignalErrorAfterExit(t *testing.T) {
	stubSignals(t, errors.New("signal: process already finished"), nil)
	proc := newFakeProc(14)
	c := newTestExecChild(proc)
	// The exit lands between the check and the failed signal: Stop succeeds.
	go func() {
		time.Sleep(2 * time.Millisecond)
		close(c.exited)
	}()
	if err := c.Stop(time.Second); err != nil {
		t.Fatalf("stop after a failed signal: %v", err)
	}
}

func TestExecChildStopSignalErrorStays(t *testing.T) {
	// A signal error with a live child escalates to the kill path.
	killed := new(bool)
	oldKill := killGroup
	oldSignal := signalGroup
	c := newTestExecChild(newFakeProc(15))
	signalGroup = func(sys.Process, os.Signal) error { return errors.New("signal denied") }
	killGroup = func(sys.Process) error {
		*killed = true
		close(c.exited)
		return nil
	}
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	if err := c.Stop(5 * time.Millisecond); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if !*killed {
		t.Fatal("expected the kill escalation")
	}
}

func TestExecChildStopForceKill(t *testing.T) {
	killed := new(bool)
	oldKill, oldSignal := killGroup, signalGroup
	c := newTestExecChild(newFakeProc(16))
	signalGroup = func(sys.Process, os.Signal) error { return nil }
	killGroup = func(sys.Process) error {
		*killed = true
		close(c.exited)
		return nil
	}
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	if err := c.Stop(5 * time.Millisecond); err != nil {
		t.Fatalf("force stop: %v", err)
	}
	if !*killed {
		t.Fatal("expected the forced kill after the grace period")
	}
}

func TestExecChildStopKillErrorAfterExit(t *testing.T) {
	// The kill syscall fails because the child exited meanwhile: that is success.
	c := newTestExecChild(newFakeProc(17))
	oldKill, oldSignal := killGroup, signalGroup
	signalGroup = func(sys.Process, os.Signal) error { return nil }
	killGroup = func(sys.Process) error {
		close(c.exited)
		return errors.New("no such process")
	}
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	if err := c.Stop(2 * time.Millisecond); err != nil {
		t.Fatalf("stop with a failed kill after exit: %v", err)
	}
}

func TestExecChildStopKillErrorStays(t *testing.T) {
	stubSignals(t, nil, errors.New("kill denied"))
	proc := newFakeProc(18)
	c := newTestExecChild(proc)
	err := c.Stop(time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "kill denied") {
		t.Fatalf("want the kill error, got %v", err)
	}
}

func TestExecChildStopTimeout(t *testing.T) {
	// A child that survives the signal and the kill trips the last-resort
	// timeout instead of hanging the shutdown forever.
	stubSignals(t, nil, nil)
	proc := newFakeProc(19)
	c := newTestExecChild(proc)
	start := time.Now()
	err := c.Stop(2 * time.Millisecond)
	if !errors.Is(err, errStopTimeout) {
		t.Fatalf("want errStopTimeout, got %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("stop must not hang, took %v", time.Since(start))
	}
}

func TestExecChildStopZeroGrace(t *testing.T) {
	// A zero grace selects the frozen default instead of signalling forever.
	stubSignals(t, nil, nil)
	proc := newFakeProc(20)
	c := newTestExecChild(proc)
	go func() {
		time.Sleep(5 * time.Millisecond)
		close(c.exited)
	}()
	if err := c.Stop(0); err != nil {
		t.Fatalf("stop with zero grace: %v", err)
	}
}

func TestExecChildWaitReturnsReaperResult(t *testing.T) {
	proc := newFakeProc(21)
	c := newTestExecChild(proc)
	go func() {
		time.Sleep(2 * time.Millisecond)
		c.exitMu.Lock()
		c.exitErr = errors.New("exit 3")
		c.exitMu.Unlock()
		close(c.exited)
	}()
	err := c.Wait()
	if err == nil || !strings.Contains(err.Error(), "exit 3") {
		t.Fatalf("wait: %v", err)
	}
}

func TestExecChildPIDAndReady(t *testing.T) {
	proc := newFakeProc(22)
	c := newTestExecChild(proc)
	if c.PID() != 22 {
		t.Fatalf("pid %d", c.PID())
	}
	select {
	case <-c.Ready():
		t.Fatal("ready must stay open until the marker")
	default:
	}
}

// flakyRunner is a CommandRunner whose Start fails (spawn error path).
type flakyRunner struct{ err error }

// Run implements sys.CommandRunner.
func (f flakyRunner) Run(context.Context, sys.Spec) sys.Result {
	return sys.Result{Err: f.err}
}

// Start implements sys.CommandRunner.
func (f flakyRunner) Start(context.Context, sys.Spec) (sys.Process, error) { return nil, f.err }

func TestExecSpawnerStartFailure(t *testing.T) {
	spawner := &ExecSpawner{
		Stdout: io.Discard,
		System: sys.NewForTest(sys.KindDarwin, nil, flakyRunner{err: errors.New("spawn failed")}),
	}
	_, err := spawner.Start(context.Background(), ChildSpec{Role: roleSidecar, Name: "/x"})
	if err == nil || !strings.Contains(err.Error(), "spawn failed") {
		t.Fatalf("start error %v", err)
	}
}

func TestExecSpawnerNilSystemUsesHost(t *testing.T) {
	// A zero-value spawner must still work against the host system (no panic).
	spawner := &ExecSpawner{}
	if spawner.System != nil {
		t.Fatal("the zero value has no system configured")
	}
	// Starting a binary that does not exist fails, which exercises the lazy
	// host-system path without spawning anything useful.
	_, err := spawner.Start(context.Background(), ChildSpec{Role: roleServer, Name: "/definitely/not/a/binary"})
	if err == nil {
		t.Fatal("a missing binary must fail to start")
	}
}

func TestExecSpawnerCloseWithoutJob(t *testing.T) {
	spawner := &ExecSpawner{}
	if err := spawner.Close(); err != nil {
		t.Fatalf("close without a job: %v", err)
	}
}

func TestKillOnCloseJobAssignNilWhenUnavailable(t *testing.T) {
	// The platform job is created lazily; on this host it always exists, and a
	// closed spawner must not keep a dangling job.
	spawner := NewExecSpawner(io.Discard, io.Discard)
	job, err := spawner.killOnCloseJob()
	if err != nil || job == nil {
		t.Fatalf("job: %v %v", job, err)
	}
	// Assigning an invalid pid is rejected by the port (no process to open).
	if err := job.Assign(0); err != nil {
		t.Fatalf("assign(0) must be a no-op or clear error, got %v", err)
	}
	if err := spawner.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}
