package supervisor

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/sys"
)

// ExecSpawner is the production Spawner: it starts children through the
// internal/sys supervisor (process group on POSIX, Job Object/console group on
// Windows), tees their output to the supervisor stdout, and closes a stdin
// lifeline when the supervisor exits so children never outlive it.
type ExecSpawner struct {
	Stdout io.Writer
	Stderr io.Writer
	// System is the capability layer (nil = sys.New()).
	System *sys.System
	// Job groups children so the OS kills them if the supervisor dies
	// (Windows). On other platforms it is a no-op.
	job sys.KillOnCloseJob
	// mu guards job creation (lazy, one per process).
	mu sync.Mutex
}

// NewExecSpawner returns the production spawner.
func NewExecSpawner(stdout, stderr io.Writer) *ExecSpawner {
	return &ExecSpawner{Stdout: stdout, Stderr: stderr, System: sys.New()}
}

// Start implements Spawner.
func (e *ExecSpawner) Start(ctx context.Context, spec ChildSpec) (Child, error) {
	system := e.System
	if system == nil {
		system = sys.New()
	}
	lifelineR, lifelineW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	pr, pw := io.Pipe()
	sysSpec := sys.Spec{
		Name:       spec.Name,
		Args:       spec.Args,
		Env:        append(append([]string(nil), spec.Env...), sys.LifelineEnv+"=1"),
		Dir:        spec.Dir,
		Stdin:      lifelineR,
		Stdout:     pw,
		Stderr:     pw,
		HideWindow: spec.Hide,
	}
	proc, err := system.Ports().Supervisor.Start(ctx, sysSpec)
	if err != nil {
		_ = lifelineR.Close()
		_ = lifelineW.Close()
		_ = pw.Close()
		_ = pr.Close()
		return nil, err
	}
	_ = lifelineR.Close()
	// Assign to the kill-on-close job (Windows) so an abrupt supervisor death
	// cannot leave children behind.
	if job, jerr := e.killOnCloseJob(); jerr == nil && job != nil {
		_ = job.Assign(proc.PID())
	}
	child := &execChild{
		proc:     proc,
		stdout:   pw,
		lifeline: lifelineW,
		ready:    make(chan struct{}),
		exited:   make(chan struct{}),
		out:      e.Stdout,
	}
	child.startReaper()
	go child.pump(pr, spec.ReadyMarker)
	return child, nil
}

// newKillOnCloseJob is the test seam over the platform job factory.
var newKillOnCloseJob = sys.NewKillOnCloseJob

// killOnCloseJob lazily creates the platform job object.
func (e *ExecSpawner) killOnCloseJob() (sys.KillOnCloseJob, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.job != nil {
		return e.job, nil
	}
	job, err := newKillOnCloseJob()
	if err != nil {
		return nil, err
	}
	e.job = job
	return job, nil
}

// Close releases the job object (children assigned to it die with it).
func (e *ExecSpawner) Close() error {
	e.mu.Lock()
	job := e.job
	e.job = nil
	e.mu.Unlock()
	if job == nil {
		return nil
	}
	return job.Close()
}

// execChild is one spawned child with a ready handshake and a lifeline.
//
// A single reaper goroutine owns Wait; Wait/Stop only observe its result, so the
// process is reaped exactly once no matter how many callers stop or wait.
type execChild struct {
	proc     sys.Process
	stdout   *io.PipeWriter
	lifeline *os.File
	ready    chan struct{}
	exited   chan struct{}
	out      io.Writer
	readyOne sync.Once
	seenMu   sync.Mutex
	seen     bool
	exitMu   sync.Mutex
	exitErr  error
}

// startReaper reaps the process once and publishes the result.
func (c *execChild) startReaper() {
	go func() {
		err := c.proc.Wait()
		c.exitMu.Lock()
		c.exitErr = err
		c.exitMu.Unlock()
		// Publish the exit before closing our pipe ends: an observer that sees
		// ready closed at output EOF is then guaranteed to see exited closed.
		close(c.exited)
		_ = c.stdout.Close()
		_ = c.lifeline.Close()
	}()
}

// PID implements Child.
func (c *execChild) PID() int { return c.proc.PID() }

// Ready implements Child.
func (c *execChild) Ready() <-chan struct{} { return c.ready }

// Exited implements Child.
func (c *execChild) Exited() <-chan struct{} { return c.exited }

// MarkerSeen implements Child.
func (c *execChild) MarkerSeen() bool {
	c.seenMu.Lock()
	defer c.seenMu.Unlock()
	return c.seen
}

// Wait implements Child: it waits for the reaper and returns the exit error.
func (c *execChild) Wait() error {
	<-c.exited
	c.exitMu.Lock()
	defer c.exitMu.Unlock()
	return c.exitErr
}

// Stop implements Child: graceful signal, then force-kill after grace.
func (c *execChild) Stop(grace time.Duration) error {
	if grace <= 0 {
		grace = DefaultShutdownGrace
	}
	select {
	case <-c.exited:
		return nil
	default:
	}
	if err := signalGroup(c.proc, sys.TerminateSignal()); err != nil {
		// The child may have exited between the check and the signal.
		select {
		case <-c.exited:
			return nil
		default:
		}
	}
	select {
	case <-c.exited:
		return nil
	case <-time.After(grace):
	}
	if err := killGroup(c.proc); err != nil {
		select {
		case <-c.exited:
			return nil
		default:
		}
		return err
	}
	select {
	case <-c.exited:
		return nil
	case <-time.After(grace):
		return errStopTimeout
	}
}

// errStopTimeout reports a child that survived both a graceful signal and the
// force-kill budget.
var errStopTimeout = errors.New("supervisor: child did not exit after force-kill")

// pump scans the child's combined output: it tees lines to the supervisor
// stdout, closes ready on the marker and keeps draining until EOF.
func (c *execChild) pump(r *io.PipeReader, marker string) {
	defer r.Close()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if c.out != nil {
			_, _ = io.WriteString(c.out, line+string(rune(10)))
		}
		if marker != "" && strings.Contains(line, marker) {
			c.seenMu.Lock()
			c.seen = true
			c.seenMu.Unlock()
			c.readyOne.Do(func() { close(c.ready) })
		}
	}
	// EOF without the marker: unblock a waiting startChild (it observes the
	// exit itself). Closing ready here keeps the handshake total-order safe.
	c.readyOne.Do(func() { close(c.ready) })
}

// execSpawnerForTests lets tests build the spawner without a System.
func execSpawnerForTests(stdout io.Writer) *ExecSpawner {
	return &ExecSpawner{Stdout: stdout, System: sys.New()}
}

// sidecarPathCandidates is the ordered layout search list for tests.
func sidecarPathCandidates(programDir string) []string {
	names := sidecarBinaryNames(goosForBinary())
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, filepath.Join(programDir, filepath.FromSlash(n)))
	}
	return out
}
