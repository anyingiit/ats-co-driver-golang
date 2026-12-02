package state

import (
	"bytes"
	"sync"
)

type Store struct {
	mu     sync.RWMutex
	raw    []byte
	cfg    []byte
	events [][]byte
	seq    uint64
	subs   []func([]byte)
}

func New() *Store { return &Store{} }

func (s *Store) SetTelemetry(b []byte) {
	cp := make([]byte, len(b))
	copy(cp, b)
	s.mu.Lock()
	s.raw = cp
	s.seq++
	out := s.snapshotLocked()
	s.mu.Unlock()
	for _, f := range s.subs {
		f(out)
	}
}

func (s *Store) SetConfig(payload []byte) {
	start := bytes.IndexByte(payload, '[')
	end := bytes.LastIndexByte(payload, ']')
	if start < 0 || end <= start {
		return
	}
	cfg := make([]byte, end-start+1)
	copy(cfg, payload[start:end+1])
	s.mu.Lock()
	s.cfg = cfg
	s.seq++
	s.mu.Unlock()
}

func (s *Store) AddEvent(payload []byte) {
	cp := make([]byte, len(payload))
	copy(cp, payload)
	s.mu.Lock()
	s.events = append(s.events, cp)
	if len(s.events) > 20 {
		s.events = s.events[len(s.events)-20:]
	}
	s.seq++
	s.mu.Unlock()
}

func (s *Store) Snapshot() ([]byte, uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked(), s.seq
}

func (s *Store) snapshotLocked() []byte {
	if s.raw == nil {
		return nil
	}
	if len(s.raw) == 0 || s.raw[len(s.raw)-1] != '}' {
		return s.raw
	}
	var out bytes.Buffer
	prefix := s.raw[:len(s.raw)-1]
	out.Write(prefix)
	if bytes.HasSuffix(prefix, []byte("{")) {
		out.WriteString(`"cfg":`)
	} else {
		out.WriteString(`,"cfg":`)
	}
	if s.cfg != nil {
		out.Write(s.cfg)
	} else {
		out.WriteString("{}")
	}
	out.WriteString(`,"events":`)
	if n := len(s.events); n > 0 {
		if n > 5 {
			n = 5
		}
		out.WriteByte('[')
		for i := len(s.events) - n; i < len(s.events); i++ {
			if i > len(s.events)-n {
				out.WriteByte(',')
			}
			out.Write(s.events[i])
		}
		out.WriteByte(']')
	} else {
		out.WriteString("[]")
	}
	out.WriteByte('}')
	return out.Bytes()
}

func (s *Store) Subscribe(f func([]byte)) { s.mu.Lock(); s.subs = append(s.subs, f); s.mu.Unlock() }

func (s *Store) Broadcast(b []byte) {
	cp := make([]byte, len(b))
	copy(cp, b)
	s.mu.Lock()
	subs := s.subs
	s.mu.Unlock()
	for _, f := range subs {
		f(cp)
	}
}
