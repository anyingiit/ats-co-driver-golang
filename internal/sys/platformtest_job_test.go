package sys

// Kill-on-close Job Object coverage: the decision logic is platform-neutral and
// tested with injected hooks on every host; the Windows kernel32 calls only need
// to compile on the windows cross-build.

import (
	"errors"
	"os"
	"runtime"
	"testing"
)

func TestNewKillOnCloseJobNoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		// The Windows constructor creates a real kernel job object; assigning
		// an arbitrary pid is not portable here, so that lane only proves the
		// object is created and closes cleanly (see TestNewKillOnCloseJobWindows).
		job, err := NewKillOnCloseJob()
		if err != nil {
			t.Fatalf("NewKillOnCloseJob: %v", err)
		}
		if job == nil {
			t.Fatal("job must not be nil")
		}
		if err := job.Assign(0); err == nil {
			t.Fatal("pid 0 must be rejected")
		}
		if err := job.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
		if err := job.Close(); err != nil {
			t.Fatalf("second close must be nil: %v", err)
		}
		return
	}
	// On non-Windows the constructor must hand back a usable no-op job.
	job, err := NewKillOnCloseJob()
	if err != nil {
		t.Fatalf("NewKillOnCloseJob: %v", err)
	}
	if job == nil {
		t.Fatal("job must not be nil")
	}
	if err := job.Assign(1234); err != nil {
		t.Fatalf("noop assign: %v", err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("noop close: %v", err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("noop close must be idempotent: %v", err)
	}
}

// TestNewKillOnCloseJobWindows exercises the real job object on the Windows
// lane: create, reject pid 0, assign the current process (job assignment of a
// live, accessible process) and close twice.
func TestNewKillOnCloseJobWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows-only kernel object")
	}
	job, err := NewKillOnCloseJob()
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := job.Assign(os.Getpid()); err != nil {
		_ = job.Close()
		t.Skipf("assign current process (already in a job?): %v", err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("close twice: %v", err)
	}
}

func TestNoopKillOnCloseJob(t *testing.T) {
	job := newNoopKillOnCloseJob()
	if job == nil {
		t.Fatal("noop job")
	}
	if job.Assign(0) != nil || job.Assign(-1) != nil {
		t.Fatal("noop assign always succeeds")
	}
	if job.Close() != nil {
		t.Fatal("noop close always succeeds")
	}
}

func TestNewKillOnCloseJobCreateError(t *testing.T) {
	createErr := errors.New("create")
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return nil, createErr },
		assign: func(any, int) error { t.Error("assign must not run"); return nil },
		close:  func(any) error { t.Error("close must not run"); return nil },
	})
	if job != nil || !errors.Is(err, createErr) {
		t.Fatalf("create error: job=%v err=%v", job, err)
	}
}

func TestKillOnCloseJobAssign(t *testing.T) {
	var gotJob any
	var gotPID int
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(h any, pid int) error { gotJob, gotPID = h, pid; return nil },
		close:  func(any) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Assign(4321); err != nil {
		t.Fatalf("assign: %v", err)
	}
	if gotJob != "H" || gotPID != 4321 {
		t.Fatalf("assign args: job=%v pid=%d", gotJob, gotPID)
	}
}

func TestKillOnCloseJobAssignInvalidPID(t *testing.T) {
	assigned := false
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(any, int) error { assigned = true; return nil },
		close:  func(any) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pid := range []int{0, -1} {
		if err := job.Assign(pid); err == nil {
			t.Fatalf("pid %d must be rejected", pid)
		}
	}
	if assigned {
		t.Fatal("invalid pids must never reach the OS hook")
	}
}

func TestKillOnCloseJobAssignError(t *testing.T) {
	assignErr := errors.New("assign")
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(any, int) error { return assignErr },
		close:  func(any) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Assign(7); !errors.Is(err, assignErr) {
		t.Fatalf("assign error not propagated: %v", err)
	}
}

func TestKillOnCloseJobClose(t *testing.T) {
	closed := 0
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(any, int) error { return nil },
		close:  func(any) error { closed++; return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Close(); err != nil {
		t.Fatal(err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("second close must be nil: %v", err)
	}
	if closed != 1 {
		t.Fatalf("close hook ran %d times, want 1", closed)
	}
}

func TestKillOnCloseJobCloseError(t *testing.T) {
	closeErr := errors.New("close")
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(any, int) error { return nil },
		close:  func(any) error { return closeErr },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("close error not propagated: %v", err)
	}
}

func TestKillOnCloseJobAssignAfterClose(t *testing.T) {
	job, err := newKillOnCloseJob(jobHooks{
		create: func() (any, error) { return "H", nil },
		assign: func(any, int) error { t.Error("assign after close must not reach the OS"); return nil },
		close:  func(any) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Close(); err != nil {
		t.Fatal(err)
	}
	if err := job.Assign(7); !errors.Is(err, errJobClosed) {
		t.Fatalf("assign after close: %v", err)
	}
}

// fakeJobHooks builds hooks over an in-memory job value.
func fakeJobHooks(job any) jobHooks {
	return jobHooks{
		create: func() (any, error) { return job, nil },
		assign: func(any, int) error { return nil },
		close:  func(any) error { return nil },
	}
}

func TestNewKillOnCloseJobWithHooks(t *testing.T) {
	job, err := newKillOnCloseJob(fakeJobHooks("H"))
	if err != nil {
		t.Fatal(err)
	}
	if job == nil {
		t.Fatal("job")
	}
}
