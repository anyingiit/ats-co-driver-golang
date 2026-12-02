package state

import "sync"

type Store struct {
	mu   sync.RWMutex
	raw  []byte
	seq  uint64
	subs []func([]byte)
}

func New() *Store { return &Store{} }

func (s *Store) SetTelemetry(b []byte) {
	cp := make([]byte, len(b))
	copy(cp, b)
	s.mu.Lock()
	s.raw = cp
	s.seq++
	s.mu.Unlock()
	for _, f := range s.subs {
		f(cp)
	}
}
func (s *Store) Snapshot() ([]byte, uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.raw, s.seq
}
func (s *Store) Subscribe(f func([]byte)) {
	s.mu.Lock()
	s.subs = append(s.subs, f)
	s.mu.Unlock()
}
