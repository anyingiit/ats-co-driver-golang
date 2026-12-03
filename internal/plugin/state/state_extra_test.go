package state

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

func TestSetConfigOfficialFrames(t *testing.T) {
	s := New()
	s.SetTelemetry([]byte(`{"game":"ats 1.8","paused":false,"ch":{}}`))
	s.SetConfig([]byte(`{"kind":"config","id":"truck","attrs":{"brand":"Kenworth"}}`))
	s.SetConfig([]byte(`{"kind":"config","id":"job"}`))
	s.SetConfig([]byte(`{"kind":"config","id":"truck","attrs":{"brand":"Peterbilt"}}`))
	s.SetConfig([]byte(`{"id":123}`))
	s.SetConfig([]byte(`{"id":"","attrs":{}}`))
	s.SetConfig([]byte(`{}`))
	b, seq := s.Snapshot()
	if seq != 4 {
		t.Fatalf("seq=%d want 4 (telemetry+truck+job+truck override)", seq)
	}
	if strings.Count(string(b), `"truck"`) != 1 {
		t.Fatalf("truck duplicated: %s", b)
	}
	if !bytes.Contains(b, []byte(`"truck":{"brand":"Peterbilt"}`)) {
		t.Fatalf("override failed: %s", b)
	}
	if !bytes.Contains(b, []byte(`"job":{}`)) {
		t.Fatalf("empty attrs default {}: %s", b)
	}
	// invalid frames must not advance seq
	s.SetConfig([]byte("not-json"))
	s.SetConfig([]byte(`{"id":123}`))
	if _, seq2 := s.Snapshot(); seq2 != 4 {
		t.Fatalf("invalid config advanced seq: %d", seq2)
	}
}

func TestSnapshotLockedBranches(t *testing.T) {
	s := New()
	if b, seq := s.Snapshot(); b != nil || seq != 0 {
		t.Fatalf("nil raw: %v %d", b, seq)
	}
	s.SetTelemetry([]byte{})
	if b, _ := s.Snapshot(); len(b) != 0 {
		t.Fatalf("empty raw: %q", b)
	}
	s.SetTelemetry([]byte("[]"))
	if b, _ := s.Snapshot(); string(b) != "[]" {
		t.Fatalf("non-object raw: %q", b)
	}
	s.SetTelemetry([]byte(`{}`))
	if b, _ := s.Snapshot(); string(b) != `{"cfg":{},"events":[]}` {
		t.Fatalf("empty object: %q", b)
	}
	s.SetTelemetry([]byte(`{"a":1}`))
	if b, _ := s.Snapshot(); !bytes.Contains(b, []byte(`,"cfg":{},"events":[]}`)) {
		t.Fatalf("comma branch: %s", b)
	}
	// multiple cfg ids exercises the comma inside cfg
	s.SetConfig([]byte(`{"id":"truck","attrs":{}}`))
	s.SetConfig([]byte(`{"id":"trailer","attrs":{"x":1}}`))
	// 1 event (no comma), then 6 events (cap 5, comma branch)
	s.AddEvent([]byte(`{"name":"one"}`))
	b, _ := s.Snapshot()
	if !bytes.Contains(b, []byte(`"events":[{"name":"one"}]`)) {
		t.Fatalf("single event: %s", b)
	}
	for i := 0; i < 6; i++ {
		s.AddEvent([]byte(`{"name":"e"}`))
	}
	b, _ = s.Snapshot()
	var wrap struct {
		Cfg    map[string]json.RawMessage
		Events []json.RawMessage
	}
	if err := json.Unmarshal(b, &wrap); err != nil {
		t.Fatalf("snapshot invalid json: %v: %s", err, b)
	}
	if len(wrap.Cfg) != 2 || len(wrap.Events) != 5 {
		t.Fatalf("cfg=%d events=%d", len(wrap.Cfg), len(wrap.Events))
	}
}

func TestSubscribeCallbacksAndBroadcastEmpty(t *testing.T) {
	s := New()
	var got []string
	s.Subscribe(func(b []byte) { got = append(got, string(b)) })
	s.Subscribe(func(b []byte) { got = append(got, string(b)) })
	s.SetTelemetry([]byte(`{"a":1}`))
	if len(got) != 2 {
		t.Fatalf("subscribers=%d", len(got))
	}
	s.Broadcast([]byte("y")) // no panic; callback copy path
	if !bytes.Contains([]byte(got[0]), []byte(`"cfg"`)) {
		t.Fatalf("subscriber payload: %s", got[0])
	}
	empty := New()
	empty.Broadcast([]byte("x"))
}

func TestConcurrentSnapshot(t *testing.T) {
	s := New()
	s.SetTelemetry([]byte(`{"game":"ats","ch":{}}`))
	s.SetConfig([]byte(`{"id":"truck","attrs":{"brand":"K"}}`))
	s.AddEvent([]byte(`{"name":"x"}`))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if b, _ := s.Snapshot(); len(b) == 0 {
					t.Errorf("empty snapshot")
				}
				s.SetConfig([]byte(`{"id":"trailer","attrs":{"i":1}}`))
				s.AddEvent([]byte(`{"name":"e"}`))
				s.SetTelemetry([]byte(`{"game":"ats","ch":{"n":1}}`))
			}
		}(i)
	}
	wg.Wait()
	b, _ := s.Snapshot()
	if len(b) == 0 {
		t.Fatal("final snapshot empty")
	}
}
