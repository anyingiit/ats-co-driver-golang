package capture

import "sync"

// ring is a fixed-capacity frame ring buffer. When full it overwrites the
// oldest frame and reports the drop so backpressure is observable.
type ring struct {
	mu     sync.Mutex
	buf    []Frame
	head   int // index of the oldest frame
	size   int
	drops  uint64
	pushed uint64
}

// newRing returns a ring holding up to capacity frames (minimum 1).
func newRing(capacity int) *ring {
	if capacity < 1 {
		capacity = 1
	}
	return &ring{buf: make([]Frame, capacity)}
}

// push stores f and returns the number of frames dropped to make room.
func (r *ring) push(f Frame) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pushed++
	dropped := uint64(0)
	if r.size == len(r.buf) {
		r.buf[r.head] = Frame{}
		r.head = (r.head + 1) % len(r.buf)
		r.size--
		dropped = 1
		r.drops++
	}
	r.buf[(r.head+r.size)%len(r.buf)] = f
	r.size++
	return dropped
}

// latest returns the newest frame.
func (r *ring) latest() (Frame, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.size == 0 {
		return Frame{}, false
	}
	return r.buf[(r.head+r.size-1)%len(r.buf)], true
}

// snapshot returns the buffered frames oldest first.
func (r *ring) snapshot() []Frame {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Frame, r.size)
	for i := 0; i < r.size; i++ {
		out[i] = r.buf[(r.head+i)%len(r.buf)]
	}
	return out
}

// dropped returns the number of frames the ring overwrote.
func (r *ring) dropped() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.drops
}

// count returns the number of buffered frames.
func (r *ring) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.size
}
