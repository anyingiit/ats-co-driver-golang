package main

// Child-side lifeline coverage (ADR-037 §6): `ats-co-driver server` must shut
// down when its parent closes the child's stdin, but only when the supervisor
// opted in via CODRIVER_LIFELINE=1. The stdin reader and the watcher are
// injected, so no real pipe/process is involved.

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

// withLifelineSeams swaps the stdin reader and watcher seams; nil leaves a seam
// at its production value.
func withLifelineSeams(t *testing.T, stdin io.Reader, watch func(io.Reader) <-chan struct{}) {
	t.Helper()
	oldStdin, oldWatch := stdinR, lifelineWatch
	if stdin != nil {
		stdinR = stdin
	}
	if watch != nil {
		lifelineWatch = watch
	}
	t.Cleanup(func() { stdinR, lifelineWatch = oldStdin, oldWatch })
}

// neverClosing returns a watcher channel that stays open (parent alive case).
func neverClosing(io.Reader) <-chan struct{} { return make(chan struct{}) }

func TestWatchParentLifelineDisabled(t *testing.T) {
	for _, value := range []string{"", "0", "false", "no"} {
		t.Setenv(sys.LifelineEnv, value)
		watchCalls := 0
		withLifelineSeams(t, bytes.NewBufferString("x"), func(io.Reader) <-chan struct{} {
			watchCalls++
			return make(chan struct{})
		})
		ctx := context.Background()
		got, stop := watchParentLifeline(ctx)
		if got != ctx {
			t.Fatalf("%q: context must be returned unchanged", value)
		}
		if stop == nil {
			t.Fatalf("%q: stop must never be nil", value)
		}
		stop() // the no-op stop must be safe
		if watchCalls != 0 {
			t.Fatalf("%q: watcher must not start without the opt-in", value)
		}
	}
}

func TestWatchParentLifelineNilReader(t *testing.T) {
	t.Setenv(sys.LifelineEnv, "1")
	withLifelineSeams(t, nil, nil)
	oldStdin := stdinR
	stdinR = nil
	t.Cleanup(func() { stdinR = oldStdin })
	ctx := context.Background()
	got, stop := watchParentLifeline(ctx)
	if got != ctx {
		t.Fatal("nil stdin must keep the original context")
	}
	stop()
}

func TestWatchParentLifelineEOFCancels(t *testing.T) {
	t.Setenv(sys.LifelineEnv, "1")
	withLifelineSeams(t, nil, sys.WatchLifeline)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	withLifelineSeams(t, r, nil)
	got, stop := watchParentLifeline(context.Background())
	defer stop()
	select {
	case <-got.Done():
		t.Fatal("lifeline must not cancel while the parent end is open")
	case <-time.After(50 * time.Millisecond):
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("stdin EOF must cancel the server run context")
	}
}

func TestWatchParentLifelineParentCancelReleasesWatcher(t *testing.T) {
	t.Setenv(sys.LifelineEnv, "1")
	withLifelineSeams(t, bytes.NewBufferString(""), neverClosing)
	ctx, cancel := context.WithCancel(context.Background())
	got, stop := watchParentLifeline(ctx)
	defer stop()
	if got == ctx {
		t.Fatal("enabled lifeline must derive a cancellable context")
	}
	cancel()
	select {
	case <-got.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("parent cancellation must cancel the derived context")
	}
	stop() // idempotent
}

func TestWatchParentLifelineImmediateEOF(t *testing.T) {
	t.Setenv(sys.LifelineEnv, "1")
	withLifelineSeams(t, bytes.NewBufferString(""), sys.WatchLifeline)
	ctx, stop := watchParentLifeline(context.Background())
	defer stop()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("immediate EOF must cancel the derived context")
	}
}

func TestWatchParentLifelineGetenvSeam(t *testing.T) {
	// The package getenv seam is shared with the rest of the command package;
	// an injected env function proves the helper does not read os.Getenv itself.
	t.Setenv(sys.LifelineEnv, "")
	oldGetenv := getenv
	getenv = func(key string) string {
		if key == sys.LifelineEnv {
			return "yes"
		}
		return ""
	}
	t.Cleanup(func() { getenv = oldGetenv })
	watchCalls := 0
	withLifelineSeams(t, bytes.NewBufferString(""), func(io.Reader) <-chan struct{} {
		watchCalls++
		done := make(chan struct{})
		close(done)
		return done
	})
	ctx, stop := watchParentLifeline(context.Background())
	defer stop()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("watch result must cancel the derived context")
	}
	if watchCalls != 1 {
		t.Fatalf("watch calls = %d", watchCalls)
	}
}
