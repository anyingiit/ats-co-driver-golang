package capture

import (
	"fmt"
	"sync"
	"time"
)

// Clock is the injectable time source.
type Clock interface{ Now() time.Time }

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

// Config configures a Manager.
type Config struct {
	// Backend is the platform capture port; required.
	Backend Backend
	// Options are the capture parameters; zero values use the defaults.
	Options Options
	// RingSize is the frame ring capacity (minimum 1; default 8).
	RingSize int
	// Clock is the injectable clock (nil = wall clock).
	Clock Clock
	// Enabled is the persisted opt-in switch. Capture always starts disabled:
	// construction never touches the platform backend.
	Enabled bool
}

// Manager owns the camera capture lifecycle, the frame ring and fan-out.
type Manager struct {
	backend Backend
	clock   Clock
	ring    *ring
	enc     *encoder

	mu        sync.Mutex
	opts      Options
	enabled   bool // user opt-in (persisted)
	running   bool // native stream active
	closed    bool
	lastErr   error
	started   time.Time
	lastFrame Frame
	lastAt    time.Time

	countsMu     sync.Mutex
	captured     uint64
	encoded      uint64
	encodeErrors uint64

	rateMu    sync.Mutex
	rateTimes []time.Time

	subMu sync.Mutex
	subs  map[*Subscription]struct{}
}

// NewManager builds a Manager. Capture stays off until SetEnabled(true).
func NewManager(cfg Config) (*Manager, error) {
	if cfg.Backend == nil {
		return nil, fmt.Errorf("%w: nil backend", ErrInvalidOptions)
	}
	opts := cfg.Options.Normalized()
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	clock := cfg.Clock
	if clock == nil {
		clock = wallClock{}
	}
	m := &Manager{
		backend: cfg.Backend,
		clock:   clock,
		ring:    newRing(cfg.RingSize),
		enc:     newEncoder(opts.Quality),
		opts:    opts,
		enabled: cfg.Enabled,
		subs:    map[*Subscription]struct{}{},
	}
	if cfg.Enabled {
		// Explicit opt-in at construction (CODRIVER_CAMERA_ENABLED=1): start
		// immediately so the persisted switch survives a restart.
		if err := m.SetEnabled(true); err != nil {
			m.Close()
			return nil, err
		}
	}
	return m, nil
}

// Options returns the active options.
func (m *Manager) Options() Options {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.opts
}

// Enabled reports whether the user opted in.
func (m *Manager) Enabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.enabled
}

// Backend returns the platform port (used by the HTTP layer for enumeration).
func (m *Manager) Backend() Backend { return m.backend }

// SetEnabled turns capture on or off. Enabling starts the native stream and
// returns its error; disabling stops it. It is idempotent and safe to call
// concurrently. Capture is never started implicitly.
func (m *Manager) SetEnabled(v bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setEnabledLocked(v)
}

func (m *Manager) setEnabledLocked(v bool) error {
	if m.closed {
		return ErrClosed
	}
	if m.enabled == v && m.running == v {
		return nil
	}
	if !v {
		if err := m.backend.Stop(); err != nil {
			m.lastErr = err
			return err
		}
		m.enabled = false
		m.running = false
		return nil
	}
	if !m.backend.Available() {
		m.lastErr = ErrUnsupported
		return ErrUnsupported
	}
	if err := m.backend.Start(m.opts, combinedSink(m.publish, m.streamError)); err != nil {
		m.lastErr = err
		return err
	}
	m.enabled = true
	m.running = true
	m.lastErr = nil
	m.started = m.clock.Now()
	return nil
}

// SetOptions swaps capture parameters. When the stream is running it is
// restarted so the new parameters take effect; on a restart error the manager
// reports the error and leaves capture stopped so Status stays truthful.
func (m *Manager) SetOptions(opts Options) error {
	opts = opts.Normalized()
	if err := opts.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrClosed
	}
	wasRunning := m.running
	if wasRunning {
		if err := m.backend.Stop(); err != nil {
			m.lastErr = err
			return err
		}
		m.running = false
	}
	m.opts = opts
	m.enc = newEncoder(opts.Quality)
	if wasRunning {
		if err := m.backend.Start(m.opts, combinedSink(m.publish, m.streamError)); err != nil {
			m.lastErr = err
			return err
		}
		m.running = true
		m.lastErr = nil
		m.started = m.clock.Now()
	}
	return nil
}

// Status returns a consistent snapshot of the camera state.
func (m *Manager) Status() Status {
	m.mu.Lock()
	st := Status{
		Enabled:   m.enabled,
		Running:   m.running,
		Supported: m.backend.Available(),
		Platform:  m.backend.Name(),
		Options:   m.opts,
		StartedAt: m.started,
	}
	if m.lastErr != nil {
		st.Error = m.lastErr.Error()
	}
	last := m.lastFrame
	lastAt := m.lastAt
	m.mu.Unlock()

	m.countsMu.Lock()
	st.Captured = m.captured
	st.Encoded = m.encoded
	st.EncodeErrors = m.encodeErrors
	m.countsMu.Unlock()

	if len(last.JPEG) > 0 {
		st.FrameBytes = len(last.JPEG)
		st.FrameWidth = last.Width
		st.FrameHeight = last.Height
		st.LastFrameAt = lastAt
	}
	st.FPS = m.rate()
	st.Dropped = m.ring.dropped()
	return st
}

// Latest returns the newest encoded frame, preferring the ring and falling
// back to the most recent published frame.
func (m *Manager) Latest() (Frame, error) {
	if f, ok := m.ring.latest(); ok {
		return f, nil
	}
	m.mu.Lock()
	last := m.lastFrame
	m.mu.Unlock()
	if len(last.JPEG) > 0 {
		return last, nil
	}
	return Frame{}, ErrNoFrame
}

// Close stops capture and releases subscribers. It is idempotent.
func (m *Manager) Close() error {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	wasRunning := m.running
	m.running = false
	m.enabled = false
	m.mu.Unlock()

	var err error
	if wasRunning {
		err = m.backend.Stop()
	}
	m.subMu.Lock()
	subs := make([]*Subscription, 0, len(m.subs))
	for s := range m.subs {
		subs = append(subs, s)
	}
	m.subs = map[*Subscription]struct{}{}
	m.subMu.Unlock()
	for _, s := range subs {
		s.Close()
	}
	return err
}

// publish handles one native frame: encode, count, ring push, fan-out.
func (m *Manager) publish(raw RawFrame) {
	m.countsMu.Lock()
	m.captured++
	m.countsMu.Unlock()

	enc, err := m.enc.encodeFrame(raw)
	if err != nil {
		m.countsMu.Lock()
		m.encodeErrors++
		m.countsMu.Unlock()
		return
	}
	now := m.clock.Now()
	at := raw.At
	if at.IsZero() {
		at = now
	}

	m.mu.Lock()
	seq := m.lastFrame.Seq + 1
	frame := Frame{Seq: seq, JPEG: enc.JPEG, Width: enc.Width, Height: enc.Height, At: at}
	m.lastFrame = frame
	m.lastAt = now
	m.mu.Unlock()

	// Ring overflow is backpressure and surfaces as Status.Dropped.
	m.ring.push(frame)

	m.countsMu.Lock()
	m.encoded++
	m.countsMu.Unlock()
	m.recordRate(now)
	m.broadcast(frame)
}

// streamError records an asynchronous native stream failure.
func (m *Manager) streamError(err error) {
	m.mu.Lock()
	m.lastErr = err
	m.mu.Unlock()
}

const rateWindow = 60

func (m *Manager) recordRate(now time.Time) {
	m.rateMu.Lock()
	defer m.rateMu.Unlock()
	m.rateTimes = append(m.rateTimes, now)
	if len(m.rateTimes) > rateWindow {
		m.rateTimes = append(m.rateTimes[:0], m.rateTimes[len(m.rateTimes)-rateWindow:]...)
	}
}

func (m *Manager) rate() float64 {
	m.rateMu.Lock()
	defer m.rateMu.Unlock()
	if len(m.rateTimes) < 2 {
		return 0
	}
	span := m.rateTimes[len(m.rateTimes)-1].Sub(m.rateTimes[0]).Seconds()
	if span <= 0 {
		return 0
	}
	return float64(len(m.rateTimes)-1) / span
}

func (m *Manager) broadcast(f Frame) {
	m.subMu.Lock()
	subs := make([]*Subscription, 0, len(m.subs))
	for s := range m.subs {
		subs = append(subs, s)
	}
	m.subMu.Unlock()
	for _, s := range subs {
		s.push(f)
	}
}

// Subscribe returns a frame subscription. The caller must Close it. When the
// consumer is slow, older frames are dropped (drop-oldest backpressure).
func (m *Manager) Subscribe(buffer int) *Subscription {
	if buffer < 1 {
		buffer = 1
	}
	s := &Subscription{
		m:      m,
		ch:     make(chan Frame, buffer),
		closed: make(chan struct{}),
	}
	m.subMu.Lock()
	m.subs[s] = struct{}{}
	m.subMu.Unlock()
	return s
}

func (m *Manager) removeSub(s *Subscription) {
	m.subMu.Lock()
	delete(m.subs, s)
	m.subMu.Unlock()
}

// combinedSink merges frame and error callbacks into one FrameSink.
func combinedSink(onFrame func(RawFrame), onError func(error)) FrameSink {
	return &callbackSink{onFrame: onFrame, onError: onError}
}

type callbackSink struct {
	onFrame func(RawFrame)
	onError func(error)
}

func (c *callbackSink) Frame(raw RawFrame) { c.onFrame(raw) }
func (c *callbackSink) Error(err error)    { c.onError(err) }

// Subscription is one frame consumer.
type Subscription struct {
	m      *Manager
	ch     chan Frame
	closed chan struct{}
	once   sync.Once
	mu     sync.Mutex
	drops  uint64
}

// push enqueues a frame, dropping the oldest buffered frame when full.
func (s *Subscription) push(f Frame) {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.closed:
		return
	default:
	}
	select {
	case s.ch <- f:
		return
	default:
	}
	// Buffer full: drop the oldest buffered frame and take the newest.
	select {
	case <-s.ch:
	default:
	}
	s.drops++
	select {
	case s.ch <- f:
	default:
	}
}

// C returns the receive channel.
func (s *Subscription) C() <-chan Frame { return s.ch }

// Drops returns the number of frames dropped for this subscriber.
func (s *Subscription) Drops() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.drops
}

// Close unsubscribes the consumer (idempotent) and closes the frame channel so
// blocked readers (the MJPEG handler) observe the end of the stream. push and
// Close are both serialized by mu, so the channel is never sent on after close.
func (s *Subscription) Close() {
	s.once.Do(func() {
		s.m.removeSub(s)
		s.mu.Lock()
		close(s.closed)
		close(s.ch)
		s.mu.Unlock()
	})
}
