package nav

import (
	"sync"
)

// SerialQueue implements ADR-007: concurrent route/replan requests are serialized
// and each request observes the latest state when it starts.
type SerialQueue struct {
	mu      sync.Mutex
	active  bool
	pending int
	maxSeen int
}

func NewSerialQueue() *SerialQueue { return &SerialQueue{} }

type RouteRequest struct {
	Tag  string
	Work func() (string, error)
}

func (q *SerialQueue) Submit(req RouteRequest) (string, error) {
	q.mu.Lock()
	q.pending++
	if q.pending > q.maxSeen {
		q.maxSeen = q.pending
	}
	for q.active {
		q.mu.Unlock()
		// cooperative wait loop (test hooks use bounded retries)
		q.mu.Lock()
	}
	q.active = true
	q.pending--
	q.mu.Unlock()

	res, err := req.Work()

	q.mu.Lock()
	q.active = false
	q.mu.Unlock()
	return res, err
}

func (q *SerialQueue) MaxPending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.maxSeen
}
