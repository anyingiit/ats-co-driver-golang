package state

import (
	"bytes"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	s := New()
	if b, seq := s.Snapshot(); b != nil || seq != 0 {
		t.Fatal("initial snapshot")
	}
	s.Subscribe(func(b []byte) {})
	s.SetTelemetry([]byte("{}"))
	if b, _ := s.Snapshot(); !bytes.Contains(b, []byte("cfg")) {
		t.Fatalf("raw %s", b)
	}
	s.SetConfig([]byte(`{"kind":"config","items":[{"id":"truck"}]}`))
	s.AddEvent([]byte(`{"kind":"event","name":"x"}`))
	if b, _ := s.Snapshot(); !bytes.Contains(b, []byte("cfg")) || !bytes.Contains(b, []byte("events")) {
		t.Fatalf("merged %s", b)
	}
	for i := 0; i < 30; i++ {
		s.AddEvent([]byte(`{"kind":"event","name":"x"}`))
	}
	if b, _ := s.Snapshot(); bytes.Count(b, []byte("name")) > 20 {
		t.Fatalf("events cap: %s", b)
	}
}

func TestStoreCfgNil(t *testing.T) {
	s := New()
	s.Subscribe(func(b []byte) {})
	s.SetTelemetry([]byte(`{"a":1}`))
	if b, _ := s.Snapshot(); !bytes.Contains(b, []byte(`"cfg":{}`)) {
		t.Fatalf("cfg nil branch: %s", b)
	}
}

func TestSetConfigInvalid(t *testing.T) {
	s := New()
	s.SetConfig([]byte("no-brackets"))
	if b, _ := s.Snapshot(); b != nil {
		t.Fatal("raw should stay nil")
	}
	s.SetTelemetry([]byte("{"))
	if b, _ := s.Snapshot(); string(b) != "{" {
		t.Fatalf("non-object raw %s", b)
	}
	s.SetTelemetry([]byte(`{"a":1}`))
	s.SetConfig([]byte(`{"items":[1]}`))
	if b, _ := s.Snapshot(); !bytes.Contains(b, []byte("cfg")) {
		t.Fatalf("cfg not merged %s", b)
	}
}

func TestBroadcast(t *testing.T) {
	s := New()
	got := 0
	s.Subscribe(func(b []byte) { got++ })
	s.Broadcast([]byte("x"))
	if got != 1 {
		t.Fatalf("broadcast=%d", got)
	}
}
