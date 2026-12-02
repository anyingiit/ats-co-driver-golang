// Package routing implements route request orchestration with the ADR-007
// serial queue: concurrent route/replan requests are queued and each caller
// receives a result computed from the latest state (no stale/empty 200 route).
package routing

import (
	"context"
	"errors"
	"sync"
)

// Stop is one route stop.
type Stop struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// Request is one queued route computation.
type Request struct {
	Kind  string `json:"kind"` // route | add | remove | clear | job
	Stops []Stop `json:"stops,omitempty"`
	Final string `json:"final,omitempty"`
}

// Result is the computed route result.
type Result struct {
	Kind   string
	Stops  []Stop
	Final  string
	Detail map[string]any
}

// Executor computes a route; the test/dev runtime injects a fake executor.
type Executor func(ctx context.Context, req Request) (Result, error)

type item struct {
	ctx  context.Context
	req  Request
	done chan result
}

type result struct {
	res Result
	err error
}

// Manager owns the route state and the serial execution queue.
type Manager struct {
	mu        sync.Mutex
	exec      Executor
	queue     chan item
	state     Result
	active    int
	maxActive int
	processed int
	closed    bool
}

// ErrQueueClosed is returned after Close.
var ErrQueueClosed = errors.New("routing: queue closed")

// New starts a Manager with one serial worker.
func New(exec Executor) *Manager {
	m := &Manager{exec: exec, queue: make(chan item, 64)}
	go m.worker()
	return m
}

func (m *Manager) worker() {
	for it := range m.queue {
		m.mu.Lock()
		m.active++
		if m.active > m.maxActive {
			m.maxActive = m.active
		}
		m.mu.Unlock()
		res, err := m.exec(it.ctx, it.req)
		m.mu.Lock()
		m.active--
		m.processed++
		if err == nil {
			m.state = res
		}
		m.mu.Unlock()
		select {
		case it.done <- result{res: res, err: err}:
		case <-it.ctx.Done():
		}
	}
}

// Submit queues a request and waits for its result (ADR-007).
func (m *Manager) Submit(ctx context.Context, req Request) (Result, error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return Result{}, ErrQueueClosed
	}
	m.mu.Unlock()
	it := item{ctx: ctx, req: req, done: make(chan result, 1)}
	select {
	case m.queue <- it:
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
	select {
	case r := <-it.done:
		return r.res, r.err
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}

// Route returns the latest committed route state.
func (m *Manager) Route() Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// Stats returns queue statistics (tests/debug): max concurrent executors and
// processed request count.
func (m *Manager) Stats() (maxActive, processed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxActive, m.processed
}

// Close stops the worker; queued requests observe ErrQueueClosed.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	m.mu.Unlock()
	close(m.queue)
}
