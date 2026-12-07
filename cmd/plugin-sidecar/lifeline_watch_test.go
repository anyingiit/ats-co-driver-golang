package main

// Child-side lifeline coverage for the plugin sidecar (ADR-037 §6). The
// production wrapper reads os.Getenv/os.Stdin and sys.WatchLifeline; these tests
// inject the env function, the stdin reader and the watcher, so nothing is
// started and no real pipe is needed.

import (
	"io"
	"sync/atomic"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

// withSidecarLifelineSeams swaps the sidecar lifeline seams (nil leaves the
// production value in place).
func withSidecarLifelineSeams(t *testing.T, getenv func(string) string, stdin io.Reader, watch func(io.Reader) <-chan struct{}) {
	t.Helper()
	oldGetenv, oldStdin, oldWatch := lifelineGetenv, lifelineStdin, lifelineWatch
	if getenv != nil {
		lifelineGetenv = getenv
	}
	if stdin != nil {
		lifelineStdin = stdin
	}
	if watch != nil {
		lifelineWatch = watch
	}
	t.Cleanup(func() { lifelineGetenv, lifelineStdin, lifelineWatch = oldGetenv, oldStdin, oldWatch })
}

func TestSidecarWatchLifelineDisabled(t *testing.T) {
	for _, value := range []string{"", "0", "false", "no"} {
		watchCalls := 0
		withSidecarLifelineSeams(t,
			func(string) string { return value },
			io.LimitReader(nil, 0),
			func(io.Reader) <-chan struct{} { watchCalls++; return make(chan struct{}) },
		)
		var stopped atomic.Bool
		watchLifelineWith(func() { stopped.Store(true) }, func(string) string { return value }, io.LimitReader(nil, 0))
		if stopped.Load() {
			t.Fatalf("%q: stop must not be called without the opt-in", value)
		}
		if watchCalls != 0 {
			t.Fatalf("%q: watcher must not start without the opt-in", value)
		}
	}
}

func TestSidecarWatchLifelineNilCancel(t *testing.T) {
	watchCalls := 0
	withSidecarLifelineSeams(t, nil, io.LimitReader(nil, 0), func(io.Reader) <-chan struct{} {
		watchCalls++
		return make(chan struct{})
	})
	watchLifelineWith(nil, func(string) string { return "1" }, io.LimitReader(nil, 0))
	if watchCalls != 0 {
		t.Fatal("nil cancel must be a no-op")
	}
}

func TestSidecarWatchLifelineNilStdin(t *testing.T) {
	watchCalls := 0
	var stopped atomic.Bool
	watchLifelineWith(func() { stopped.Store(true) },
		func(string) string { return "1" },
		nil)
	if watchCalls != 0 || stopped.Load() {
		t.Fatal("nil stdin must be a no-op")
	}
}

func TestSidecarWatchLifelineEOFCancels(t *testing.T) {
	done := make(chan struct{})
	close(done)
	withSidecarLifelineSeams(t, nil, io.LimitReader(nil, 0), func(io.Reader) <-chan struct{} { return done })
	stopped := make(chan struct{})
	watchLifelineWith(func() { close(stopped) },
		func(string) string { return "1" },
		io.LimitReader(nil, 0))
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("stdin EOF must cancel the sidecar signal context")
	}
}

func TestSidecarWatchLifelineStaysOpenUntilEOF(t *testing.T) {
	watchDone := make(chan struct{})
	watchCalls := 0
	withSidecarLifelineSeams(t, nil, nil, func(io.Reader) <-chan struct{} {
		watchCalls++
		return watchDone
	})
	var stopped atomic.Bool
	watchLifelineWith(func() { stopped.Store(true) },
		func(string) string { return "1" },
		io.LimitReader(nil, 0))
	if watchCalls != 1 {
		t.Fatalf("watch calls = %d", watchCalls)
	}
	select {
	case <-time.After(50 * time.Millisecond):
	}
	if stopped.Load() {
		t.Fatal("stop must wait for the lifeline to end")
	}
	close(watchDone)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !stopped.Load() {
		time.Sleep(time.Millisecond)
	}
	if !stopped.Load() {
		t.Fatal("lifeline close must call stop")
	}
}

func TestSidecarWatchLifelineProductionWrapper(t *testing.T) {
	// The production wrapper must forward the injected seams (env + stdin) and
	// not touch the real process stdin.
	t.Setenv(sys.LifelineEnv, "")
	watchDone := make(chan struct{})
	close(watchDone)
	watchCalls := 0
	withSidecarLifelineSeams(t,
		func(string) string { return "1" },
		io.LimitReader(nil, 0),
		func(io.Reader) <-chan struct{} { watchCalls++; return watchDone },
	)
	stopped := make(chan struct{})
	watchLifeline(func() { close(stopped) })
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("production wrapper must cancel on lifeline EOF")
	}
	if watchCalls != 1 {
		t.Fatalf("watch calls = %d", watchCalls)
	}
}

func TestSidecarWatchLifelineUsesSysOptIn(t *testing.T) {
	// The opt-in decision is delegated to sys.LifelineEnabled: every accepted
	// spelling must start the watch.
	for _, value := range []string{"1", "true", "TRUE", "yes"} {
		done := make(chan struct{})
		close(done)
		watchCalls := 0
		withSidecarLifelineSeams(t, nil, io.LimitReader(nil, 0), func(io.Reader) <-chan struct{} {
			watchCalls++
			return done
		})
		stopped := make(chan struct{})
		watchLifelineWith(func() { close(stopped) },
			func(string) string { return value },
			io.LimitReader(nil, 0))
		select {
		case <-stopped:
		case <-time.After(2 * time.Second):
			t.Fatalf("%q: stop was not called", value)
		}
		if watchCalls != 1 {
			t.Fatalf("%q: watch calls = %d", value, watchCalls)
		}
	}
}
