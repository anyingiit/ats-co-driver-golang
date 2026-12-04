package capture

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeBackend is an injectable Backend covering every orchestration branch.
type fakeBackend struct {
	name      string
	available bool

	initErr  error
	winErr   error
	dispErr  error
	startErr error
	stopErr  error

	windows  []Window
	displays []Display

	mu        sync.Mutex
	initCalls int
	starts    int
	stops     int
	sink      FrameSink
	startOpts []Options
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{
		name:      "fake",
		available: true,
		windows:   []Window{{ID: 7, App: "ATS", Title: "American Truck Simulator", Width: 1440, Height: 900, OnScreen: true}},
		displays:  []Display{{ID: 1, Width: 3024, Height: 1964}},
	}
}

func (f *fakeBackend) Name() string    { return f.name }
func (f *fakeBackend) Available() bool { return f.available }
func (f *fakeBackend) Init() error     { f.mu.Lock(); defer f.mu.Unlock(); f.initCalls++; return f.initErr }
func (f *fakeBackend) Windows() ([]Window, error) {
	return f.windows, f.winErr
}
func (f *fakeBackend) Displays() ([]Display, error) { return f.displays, f.dispErr }

func (f *fakeBackend) Start(opts Options, sink FrameSink) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	f.startOpts = append(f.startOpts, opts)
	if f.startErr != nil {
		return f.startErr
	}
	f.sink = sink
	return nil
}

func (f *fakeBackend) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	if f.stopErr != nil {
		return f.stopErr
	}
	f.sink = nil
	return nil
}

func (f *fakeBackend) deliver(frame RawFrame) {
	f.mu.Lock()
	sink := f.sink
	f.mu.Unlock()
	if sink != nil {
		sink.Frame(frame)
	}
}

func (f *fakeBackend) fail(err error) {
	f.mu.Lock()
	sink := f.sink
	f.mu.Unlock()
	if sink != nil {
		sink.Error(err)
	}
}

func (f *fakeBackend) counts() (starts, stops int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts, f.stops
}

// testFrame builds a BGRA frame of the given size with a deterministic pattern.
func testFrame(width, height int) RawFrame {
	stride := width * 4
	data := make([]byte, stride*height)
	for i := 0; i < len(data); i += 4 {
		data[i] = byte(i)        // B
		data[i+1] = byte(i >> 8) // G
		data[i+2] = byte(i >> 16)
		data[i+3] = 0xFF
	}
	return RawFrame{Data: data, Width: width, Height: height, Stride: stride}
}

// fakeClock is a deterministic clock.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func mustManager(t *testing.T, cfg Config) *Manager {
	t.Helper()
	if cfg.Clock == nil {
		cfg.Clock = newFakeClock()
	}
	m, err := NewManager(cfg)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

var errBoom = errors.New("boom")
