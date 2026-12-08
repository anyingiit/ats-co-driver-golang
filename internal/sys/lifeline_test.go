package sys

// Parent lifeline coverage: the opt-in env switch and the stdin watcher that
// turns a closed pipe (supervisor died) into a shutdown signal.

import (
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// blockingReader never returns until released; it is the "parent still alive"
// case where the lifeline channel must stay open.
type blockingReader struct {
	release chan struct{}
	once    sync.Once
}

func newBlockingReader() *blockingReader { return &blockingReader{release: make(chan struct{})} }

func (r *blockingReader) Read([]byte) (int, error) {
	<-r.release
	return 0, io.EOF
}

func (r *blockingReader) Release() { r.once.Do(func() { close(r.release) }) }

func TestLifelineEnabled(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"True", true},
		{"yes", true},
		{"YES", true},
		{" yes ", false},
		{"0", false},
		{"false", false},
		{"no", false},
		{"", false},
		{"2", false},
		{"on", false},
		{"enabled", false},
	}
	for _, c := range cases {
		getenv := func(key string) string {
			if key != LifelineEnv {
				t.Fatalf("unexpected env key %q", key)
			}
			return c.value
		}
		if got := LifelineEnabled(getenv); got != c.want {
			t.Errorf("LifelineEnabled(%q) = %v, want %v", c.value, got, c.want)
		}
	}
	if LifelineEnabled(nil) {
		t.Error("nil getenv must disable the lifeline")
	}
	if LifelineEnv != "CODRIVER_LIFELINE" {
		t.Fatalf("LifelineEnv = %q", LifelineEnv)
	}
}

func TestWatchLifelineImmediateEOF(t *testing.T) {
	done := WatchLifeline(strings.NewReader(""))
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("empty reader must close the lifeline immediately")
	}
}

func TestWatchLifelineNilReader(t *testing.T) {
	done := WatchLifeline(nil)
	select {
	case <-done:
	default:
		t.Fatal("nil reader must close the lifeline synchronously")
	}
}

func TestWatchLifelinePipeClosed(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	done := WatchLifeline(r)
	defer r.Close()
	select {
	case <-done:
		t.Fatal("lifeline must stay open while the write end is open")
	case <-time.After(50 * time.Millisecond):
	}
	if _, err := io.WriteString(w, "ping"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("closed write end must close the lifeline channel")
	}
}

// TestWatchLifelineNeverEOF pins the "parent still alive" case: the channel must
// remain open until the reader reaches EOF, and then close exactly once.
func TestWatchLifelineNeverEOF(t *testing.T) {
	r := newBlockingReader()
	done := WatchLifeline(r)
	select {
	case <-done:
		t.Fatal("lifeline must not close before EOF")
	case <-time.After(50 * time.Millisecond):
	}
	r.Release()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("lifeline must close after EOF")
	}
}

// TestWatchLifelineReadError covers the non-EOF error path: io.Copy stops and
// the channel closes.
func TestWatchLifelineReadError(t *testing.T) {
	done := WatchLifeline(errReader{})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("read error must close the lifeline")
	}
}

// errReader always fails with a non-EOF error.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, os.ErrClosed }

// TestWatchLifelineBuffered makes sure a late observer still sees the closure
// (the buffer holds the signal even after the sender goroutine has finished).
func TestWatchLifelineBuffered(t *testing.T) {
	done := WatchLifeline(strings.NewReader(""))
	// Give the goroutine time to close the channel before the only receive.
	time.Sleep(20 * time.Millisecond)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("buffered channel must retain the close signal")
	}
}
