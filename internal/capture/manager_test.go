package capture

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestNewManagerValidation(t *testing.T) {
	if _, err := NewManager(Config{}); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil backend err = %v", err)
	}
	bad := Config{Backend: newFakeBackend(), Options: Options{FPS: 999}}
	if _, err := NewManager(bad); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("bad options err = %v", err)
	}
}

func TestNewManagerDefaultsAndClock(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if m.Options() != DefaultOptions() {
		t.Fatalf("options = %+v", m.Options())
	}
	if m.Enabled() {
		t.Fatal("capture must default to disabled")
	}
	if m.Backend() != backend {
		t.Fatal("Backend() must return the configured backend")
	}
	if got := backend.counts0(); got != 0 {
		t.Fatalf("construction touched the backend %d times (privacy default)", got)
	}
}

// counts0 reports total backend interactions (init/start/stop).
func (f *fakeBackend) counts0() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.initCalls + f.starts + f.stops
}

func TestManagerSetEnabledStartsAndStops(t *testing.T) {
	backend := newFakeBackend()
	clock := newFakeClock()
	m := mustManager(t, Config{Backend: backend, Clock: clock})

	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled(true): %v", err)
	}
	starts, stops := backend.counts()
	if starts != 1 || stops != 0 {
		t.Fatalf("starts=%d stops=%d", starts, stops)
	}
	st := m.Status()
	if !st.Enabled || !st.Running || !st.Supported || st.Platform != "fake" {
		t.Fatalf("status = %+v", st)
	}
	if !st.StartedAt.Equal(clock.Now()) {
		t.Fatalf("StartedAt = %v want %v", st.StartedAt, clock.Now())
	}

	// idempotent enable does not touch the backend again
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("second enable: %v", err)
	}
	if starts, _ = backend.counts(); starts != 1 {
		t.Fatalf("starts = %d want 1", starts)
	}

	if err := m.SetEnabled(false); err != nil {
		t.Fatalf("SetEnabled(false): %v", err)
	}
	_, stops = backend.counts()
	if stops != 1 {
		t.Fatalf("stops = %d want 1", stops)
	}
	st = m.Status()
	if st.Enabled || st.Running {
		t.Fatalf("status after disable = %+v", st)
	}
	// idempotent disable does not call Stop again
	if err := m.SetEnabled(false); err != nil {
		t.Fatalf("second disable: %v", err)
	}
	if _, stops = backend.counts(); stops != 1 {
		t.Fatalf("stops = %d want 1", stops)
	}
}

func TestManagerEnableUnsupported(t *testing.T) {
	backend := newFakeBackend()
	backend.available = false
	m := mustManager(t, Config{Backend: backend})
	err := m.SetEnabled(true)
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err = %v want ErrUnsupported", err)
	}
	st := m.Status()
	if st.Enabled || st.Running || st.Supported {
		t.Fatalf("status = %+v", st)
	}
	if st.Error == "" {
		t.Fatal("Status.Error must report the failure")
	}
	if starts, _ := backend.counts(); starts != 0 {
		t.Fatalf("unsupported backend must not be started (starts=%d)", starts)
	}
	// retrying while unsupported keeps returning the same error
	if err := m.SetEnabled(true); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("retry err = %v", err)
	}
}

func TestManagerEnableStartError(t *testing.T) {
	backend := newFakeBackend()
	backend.startErr = errBoom
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	st := m.Status()
	if st.Enabled || st.Running {
		t.Fatalf("status = %+v", st)
	}
	if st.Error != errBoom.Error() {
		t.Fatalf("Error = %q", st.Error)
	}
	// A later successful enable clears the stored error.
	backend.mu.Lock()
	backend.startErr = nil
	backend.mu.Unlock()
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if st := m.Status(); st.Error != "" || !st.Running {
		t.Fatalf("status = %+v", st)
	}
}

func TestManagerDisableStopError(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.mu.Lock()
	backend.stopErr = errBoom
	backend.mu.Unlock()
	if err := m.SetEnabled(false); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	st := m.Status()
	if st.Error != errBoom.Error() {
		t.Fatalf("Error = %q", st.Error)
	}
}

func TestManagerSetOptions(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})

	if err := m.SetOptions(Options{FPS: 15, TargetWidth: 320, Quality: 80}); err != nil {
		t.Fatalf("SetOptions: %v", err)
	}
	want := Options{FPS: 15, TargetWidth: 320, Quality: 80}
	if got := m.Options(); got != want {
		t.Fatalf("options = %+v", got)
	}
	if starts, _ := backend.counts(); starts != 0 {
		t.Fatalf("options change while stopped must not start (starts=%d)", starts)
	}

	if err := m.SetOptions(Options{FPS: 999}); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("invalid options err = %v", err)
	}
	if got := m.Options(); got != want {
		t.Fatalf("options changed on error: %+v", got)
	}
}

func TestManagerSetOptionsRestartsWhenRunning(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if err := m.SetOptions(Options{FPS: 10, TargetWidth: 480, Quality: 50}); err != nil {
		t.Fatalf("SetOptions: %v", err)
	}
	starts, stops := backend.counts()
	if starts != 2 || stops != 1 {
		t.Fatalf("starts=%d stops=%d want 2/1", starts, stops)
	}
	backend.mu.Lock()
	last := backend.startOpts[len(backend.startOpts)-1]
	backend.mu.Unlock()
	if last.FPS != 10 || last.TargetWidth != 480 {
		t.Fatalf("restart options = %+v", last)
	}
	if st := m.Status(); !st.Running || st.Options.FPS != 10 {
		t.Fatalf("status = %+v", st)
	}
}

func TestManagerSetOptionsRestartError(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.mu.Lock()
	backend.startErr = errBoom
	backend.mu.Unlock()
	if err := m.SetOptions(Options{FPS: 10}); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	if st := m.Status(); st.Running {
		t.Fatalf("status must report stopped after restart failure: %+v", st)
	}
	if st := m.Status(); st.Error != errBoom.Error() {
		t.Fatalf("Error = %q", st.Error)
	}
}

func TestManagerSetOptionsStopError(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.mu.Lock()
	backend.stopErr = errBoom
	backend.mu.Unlock()
	if err := m.SetOptions(Options{FPS: 10}); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
	if st := m.Status(); st.Error != errBoom.Error() {
		t.Fatalf("Error = %q", st.Error)
	}
}

func TestManagerClose(t *testing.T) {
	backend := newFakeBackend()
	m, err := NewManager(Config{Backend: backend, Clock: newFakeClock()})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	sub := m.Subscribe(1)
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, stops := backend.counts(); stops != 1 {
		t.Fatalf("stops = %d want 1", stops)
	}
	if st := m.Status(); st.Running || st.Enabled {
		t.Fatalf("status after Close = %+v", st)
	}
	if _, open := <-sub.C(); open {
		t.Fatal("subscription channel must be closed by Manager.Close")
	}
	// idempotent
	if err := m.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	// operations after Close
	if err := m.SetEnabled(true); !errors.Is(err, ErrClosed) {
		t.Fatalf("SetEnabled after close err = %v", err)
	}
	if err := m.SetOptions(DefaultOptions()); !errors.Is(err, ErrClosed) {
		t.Fatalf("SetOptions after close err = %v", err)
	}
}

func TestManagerCloseWithoutCapture(t *testing.T) {
	backend := newFakeBackend()
	m, err := NewManager(Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, stops := backend.counts(); stops != 0 {
		t.Fatalf("stops = %d want 0 (never started)", stops)
	}
}

func TestManagerCloseStopError(t *testing.T) {
	backend := newFakeBackend()
	m, err := NewManager(Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.mu.Lock()
	backend.stopErr = errBoom
	backend.mu.Unlock()
	if err := m.Close(); !errors.Is(err, errBoom) {
		t.Fatalf("Close err = %v", err)
	}
}

func TestManagerNewWithEnabled(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend, Enabled: true})
	if !m.Enabled() || !m.Status().Running {
		t.Fatalf("enabled construction must start capture: %+v", m.Status())
	}
	if starts, _ := backend.counts(); starts != 1 {
		t.Fatalf("starts = %d", starts)
	}
}

func TestManagerNewWithEnabledFails(t *testing.T) {
	backend := newFakeBackend()
	backend.startErr = errBoom
	if _, err := NewManager(Config{Backend: backend, Enabled: true}); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestManagerPublishCountsAndRing(t *testing.T) {
	backend := newFakeBackend()
	clock := newFakeClock()
	m := mustManager(t, Config{Backend: backend, Clock: clock, RingSize: 2})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	raw := testFrame(32, 18)
	for i := 0; i < 4; i++ {
		clock.advance(time.Second)
		backend.deliver(raw)
	}
	st := m.Status()
	if st.Captured != 4 || st.Encoded != 4 || st.EncodeErrors != 0 {
		t.Fatalf("status = %+v", st)
	}
	if st.Dropped != 2 {
		t.Fatalf("Dropped = %d want 2 (ring capacity 2)", st.Dropped)
	}
	if st.FrameBytes == 0 || st.FrameWidth != 32 || st.FrameHeight != 18 {
		t.Fatalf("frame stats = %+v", st)
	}
	if st.FPS <= 0 {
		t.Fatalf("FPS = %v", st.FPS)
	}
	if !st.LastFrameAt.Equal(clock.Now()) {
		t.Fatalf("LastFrameAt = %v", st.LastFrameAt)
	}
	last, err := m.Latest()
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if last.Seq != 4 {
		t.Fatalf("Latest seq = %d want 4", last.Seq)
	}
}

func TestManagerPublishEncodeError(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.deliver(RawFrame{Data: []byte{1, 2, 3}, Width: 0, Height: 0, Stride: 4})
	st := m.Status()
	if st.Captured != 1 || st.Encoded != 0 || st.EncodeErrors != 1 {
		t.Fatalf("status = %+v", st)
	}
	if _, err := m.Latest(); !errors.Is(err, ErrNoFrame) {
		t.Fatalf("Latest err = %v want ErrNoFrame", err)
	}
}

func TestManagerPublishUsesRawTimestamp(t *testing.T) {
	backend := newFakeBackend()
	clock := newFakeClock()
	m := mustManager(t, Config{Backend: backend, Clock: clock})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	raw := testFrame(8, 8)
	raw.At = at
	backend.deliver(raw)
	latest, err := m.Latest()
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if !latest.At.Equal(at) {
		t.Fatalf("At = %v want %v", latest.At, at)
	}
}

func TestManagerStreamError(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.fail(errBoom)
	if st := m.Status(); st.Error != errBoom.Error() {
		t.Fatalf("Error = %q", st.Error)
	}
}

func TestManagerSubscriptionDelivery(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	sub := m.Subscribe(4)
	defer sub.Close()
	raw := testFrame(16, 16)
	backend.deliver(raw)
	select {
	case f := <-sub.C():
		if f.Seq != 1 {
			t.Fatalf("seq = %d", f.Seq)
		}
	case <-time.After(time.Second):
		t.Fatal("no frame delivered")
	}
	if sub.Drops() != 0 {
		t.Fatalf("drops = %d", sub.Drops())
	}
}

func TestManagerSubscriptionBackpressure(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	sub := m.Subscribe(1)
	defer sub.Close()
	raw := testFrame(8, 8)
	for i := 0; i < 5; i++ {
		backend.deliver(raw)
	}
	if got := sub.Drops(); got != 4 {
		t.Fatalf("drops = %d want 4", got)
	}
	// The buffered frame must be the newest one.
	if f := <-sub.C(); f.Seq != 5 {
		t.Fatalf("buffered seq = %d want 5", f.Seq)
	}
}

func TestManagerSubscribeBufferFloor(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	sub := m.Subscribe(0)
	defer sub.Close()
	if cap(sub.ch) != 1 {
		t.Fatalf("capacity = %d want 1", cap(sub.ch))
	}
}

func TestManagerSubscriptionCloseIdempotent(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	sub := m.Subscribe(2)
	sub.Close()
	sub.Close()
	m.subMu.Lock()
	n := len(m.subs)
	m.subMu.Unlock()
	if n != 0 {
		t.Fatalf("subscriptions = %d", n)
	}
	// pushing into a closed subscription is a no-op
	sub.push(Frame{Seq: 1})
	if _, open := <-sub.C(); open {
		t.Fatal("closed subscription must not receive frames")
	}
}

func TestManagerBroadcastAfterSubscriberClose(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	sub := m.Subscribe(1)
	sub.Close()
	// publish must not panic with a stale subscriber in the set
	backend.deliver(testFrame(8, 8))
}

func TestManagerConcurrentEnableDisable(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = m.SetEnabled(true) }()
		go func() { defer wg.Done(); _ = m.SetEnabled(false) }()
	}
	wg.Wait()
	st := m.Status()
	if st.Enabled != st.Running {
		t.Fatalf("status inconsistent: %+v", st)
	}
	if _, err := m.Latest(); err != nil && !errors.Is(err, ErrNoFrame) {
		t.Fatalf("Latest err = %v", err)
	}
}

func TestManagerRateWindow(t *testing.T) {
	m := mustManager(t, Config{Backend: newFakeBackend()})
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < rateWindow+10; i++ {
		m.recordRate(base.Add(time.Duration(i) * 10 * time.Millisecond))
	}
	if len(m.rateTimes) != rateWindow {
		t.Fatalf("rate window = %d want %d", len(m.rateTimes), rateWindow)
	}
	got := m.rate()
	if got < 99 || got > 101 {
		t.Fatalf("rate = %v want ~100 (10ms spacing)", got)
	}
}

func TestManagerRateEdgeCases(t *testing.T) {
	m := mustManager(t, Config{Backend: newFakeBackend()})
	if got := m.rate(); got != 0 {
		t.Fatalf("empty rate = %v", got)
	}
	m.recordRate(time.Unix(100, 0))
	if got := m.rate(); got != 0 {
		t.Fatalf("single-sample rate = %v", got)
	}
	m.recordRate(time.Unix(100, 0))
	if got := m.rate(); got != 0 {
		t.Fatalf("zero-span rate = %v", got)
	}
}

func TestManagerLatestWithoutRingButWithLastFrame(t *testing.T) {
	backend := newFakeBackend()
	m := mustManager(t, Config{Backend: backend})
	if err := m.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.deliver(testFrame(8, 8))
	// Drop the ring contents while keeping the last published frame.
	m.ring.mu.Lock()
	m.ring.size = 0
	m.ring.head = 0
	m.ring.mu.Unlock()
	got, err := m.Latest()
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if got.Seq != 1 || len(got.JPEG) == 0 {
		t.Fatalf("latest = %+v", got)
	}
}

func TestManagerStatusBeforeAnyFrame(t *testing.T) {
	m := mustManager(t, Config{Backend: newFakeBackend()})
	st := m.Status()
	if st.FrameBytes != 0 || !st.LastFrameAt.IsZero() {
		t.Fatalf("status = %+v", st)
	}
	if st.Platform != "fake" || !st.Supported {
		t.Fatalf("status = %+v", st)
	}
}
