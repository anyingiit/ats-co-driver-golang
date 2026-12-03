package main

import (
	"bytes"
	"testing"
	"time"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/ioutil"
)

// REQ: REQ-LIB-036
// IFACE: docs/05-interfaces/libs.ts#logger
func TestGoTestTrace_LoggerInstance(t *testing.T) {
	var buf bytes.Buffer
	l := ioutil.NewLineLogger(&buf)
	if l == nil || l.Out != &buf {
		t.Fatal("NewLineLogger must expose the configured writer")
	}
	l.Level = ioutil.LevelInfo
	l.Now = func() time.Time { return time.Date(2026, 12, 3, 1, 2, 3, 0, time.UTC) }
	l.Warn("warning:", uint64(255), "from:", "trace")
	if buf.Len() == 0 {
		t.Fatal("logger must write one line per call to its writer")
	}
	if got := buf.String(); got == "" || got[len(got)-1] != '\n' {
		t.Fatalf("logger output must be newline terminated: %q", got)
	}
}

// REQ: REQ-LIB-063
// IFACE: docs/05-interfaces/libs.ts#Map
func TestGoTestTrace_DuplicateKeyOrder(t *testing.T) {
	om := base.NewOrderedMap[string, int]()
	om.Set("1a", 1)
	om.Set("2b", 2)
	om.Set("1a", 3) // duplicate key: overwrite value, keep first insertion position
	if got := om.Keys(); len(got) != 2 || got[0] != "1a" || got[1] != "2b" {
		t.Fatalf("duplicate key order=%v, want [1a 2b]", got)
	}
	if v, ok := om.Get("1a"); !ok || v != 3 {
		t.Fatalf("duplicate key value=%v,%v want 3,true", v, ok)
	}
}
