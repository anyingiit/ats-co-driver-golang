package state

import (
	"bytes"
	"encoding/json"
	"sync"
)

type Store struct {
	mu     sync.RWMutex
	raw    []byte
	cfgID  []string
	cfg    map[string]json.RawMessage
	events [][]byte
	seq    uint64
	subs   []func([]byte)
}

func New() *Store { return &Store{cfg: map[string]json.RawMessage{}} }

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

// SetConfig accepts an official SDK configuration frame:
// {"kind":"config","id":"truck","attrs":{...}} (one config id per event).
func (s *Store) SetConfig(payload []byte) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(payload, &m); err != nil {
		return
	}
	var id string
	if b, ok := m["id"]; ok {
		_ = json.Unmarshal(b, &id)
	}
	if id == "" {
		return
	}
	attrs := m["attrs"]
	if len(attrs) == 0 {
		attrs = json.RawMessage("{}")
	}
	s.mu.Lock()
	if _, ok := s.cfg[id]; !ok {
		s.cfgID = append(s.cfgID, id)
	}
	s.cfg[id] = attrs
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

func q(sv string) string { b, _ := json.Marshal(sv); return string(b) }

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
		out.WriteString(q("cfg") + ":")
	} else {
		out.WriteString("," + q("cfg") + ":")
	}
	out.WriteByte('{')
	for i, id := range s.cfgID {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(q(id))
		out.WriteByte(':')
		out.Write(s.cfg[id])
	}
	out.WriteByte('}')
	out.WriteString("," + q("events") + ":")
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
