package io

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/libs/ioutil"
)

func newTestLogger(level ioutil.LogLevel) (*ioutil.LineLogger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	l := ioutil.NewLineLogger(buf)
	l.Level = level
	l.Now = func() time.Time { return time.Date(2026, 12, 3, 1, 2, 3, 0, time.UTC) }
	return l, buf
}

// REQ: REQ-LIB-037
// IFACE: docs/05-interfaces/libs.ts#LogLevel
// TBD: TBD-LIB-010
func TestGoTestLibs_IO_Logger_Levels(t *testing.T) {
	if !(ioutil.LevelDebug > ioutil.LevelInfo && ioutil.LevelInfo > ioutil.LevelWarn && ioutil.LevelWarn > ioutil.LevelError) {
		t.Fatalf("level ordering must be error<warn<info<debug")
	}
	l, buf := newTestLogger(ioutil.LevelWarn)
	l.Info("hidden")
	if buf.Len() != 0 {
		t.Fatalf("info must be filtered at warn level, got %q", buf.String())
	}
	l.Warn("shown")
	if !strings.Contains(buf.String(), "warn") || !strings.Contains(buf.String(), "shown") {
		t.Fatalf("warn must be emitted, got %q", buf.String())
	}
}

// REQ: REQ-LIB-038
// IFACE: docs/05-interfaces/libs.ts#formatLogArg
// TBD: TBD-LIB-010
func TestGoTestLibs_IO_Logger_Formatting(t *testing.T) {
	l, buf := newTestLogger(ioutil.LevelDebug)
	l.Info("n", "s", 42, 3.5, uint64(255))
	out := buf.String()
	if !strings.Contains(out, "[01:02:03] info n") {
		t.Fatalf("missing timestamp/level/msg prefix: %q", out)
	}
	for _, want := range []string{" s", " 42", " 3.5", " 0xff"} {
		if !strings.Contains(out, want) {
			t.Fatalf("formatted args missing %q in %q", want, out)
		}
	}
	l.Error("bad")
	if !strings.Contains(buf.String(), "error bad") {
		t.Fatalf("error line missing: %q", buf.String())
	}
}

// REQ: REQ-LIB-039
// IFACE: docs/05-interfaces/libs.ts#Logger
// TBD: TBD-LIB-010
func TestGoTestLibs_IO_Logger_OutputTarget(t *testing.T) {
	l, buf := newTestLogger(ioutil.LevelDebug)
	var w ioutil.Logger = l
	w.Debug("d")
	w.Info("i")
	w.Warn("w")
	w.Error("e")
	if got := strings.Count(buf.String(), "\n"); got != 4 {
		t.Fatalf("logger must write one line per call to its writer, lines=%d out=%q", got, buf.String())
	}
	l.Log("plain", 1)
	if !strings.HasSuffix(buf.String(), "plain 1\n") {
		t.Fatalf("Log must write raw args, out=%q", buf.String())
	}
}

// REQ: REQ-LIB-040
// IFACE: docs/05-interfaces/libs.ts#Logger
// TBD: TBD-LIB-010
func TestGoTestLibs_IO_Logger_PublicAPI(t *testing.T) {
	l, buf := newTestLogger(ioutil.LevelInfo)
	l.Debug("debug")
	if buf.Len() != 0 {
		t.Fatalf("debug filtered at info level")
	}
	l.Info("info")
	l.Warn("warn")
	l.Error("error")
	if strings.Count(buf.String(), "\n") != 3 {
		t.Fatalf("info/warn/error should all print at info level: %q", buf.String())
	}
}
