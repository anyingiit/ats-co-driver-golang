package server

// P6-W1b-5 white-box coverage tests for the internal/sys seams and port helper
// (added tests only; task-206).

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestW1b5NewGeoJSONCandidate(t *testing.T) {
	home := t.TempDir()
	candidate := filepath.Join(home, "map", "gen", "usa-map.geojson")
	if err := os.MkdirAll(filepath.Dir(candidate), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(candidate, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt := New(Config{Home: home, Port: 0})
	if rt.cfg.GeoJSONPath != candidate {
		t.Fatalf("geoJSON candidate = %q want %q", rt.cfg.GeoJSONPath, candidate)
	}
	// Missing candidate keeps the empty path.
	if other := New(Config{Home: t.TempDir()}); other.cfg.GeoJSONPath != "" {
		t.Fatalf("unexpected geoJSON path %q", other.cfg.GeoJSONPath)
	}
}

func TestW1b5StartWithoutSystem(t *testing.T) {
	var ready bytes.Buffer
	rt := New(Config{Home: t.TempDir(), Port: 0, ReadyWriter: &ready})
	rt.system = nil // Start must fall back to sys.New().
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	if rt.Addr() == "" || !bytes.Contains(ready.Bytes(), []byte("ready: open http://")) {
		t.Fatalf("addr=%q ready=%q", rt.Addr(), ready.String())
	}
	if err := rt.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestW1b5WatchDLCStatOverride(t *testing.T) {
	home := t.TempDir()
	logPath := filepath.Join(home, "game.log")
	if err := os.WriteFile(logPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls int32
	stat := func(string) (os.FileInfo, error) {
		atomic.AddInt32(&calls, 1)
		return os.Stat(logPath)
	}
	rt := New(Config{Home: home, GameLogPath: logPath, DLCInterval: time.Millisecond, Stat: stat})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		rt.watchDLC(ctx, time.Millisecond, nil)
	}()
	time.Sleep(40 * time.Millisecond)
	cancel()
	<-done
	if atomic.LoadInt32(&calls) == 0 {
		t.Fatal("injected stat not called")
	}
}

func TestW1b5PortOf(t *testing.T) {
	cases := []struct {
		addr string
		port int
		ok   bool
	}{
		{"127.0.0.1:8080", 8080, true},
		{"[::1]:0", 0, true},
		{"bad", 0, false},
		{"host:", 0, false},
		{"host:x", 0, false},
		{"host:70000", 0, false},
	}
	for _, tc := range cases {
		port, ok := portOf(tc.addr)
		if ok != tc.ok || (ok && port != tc.port) {
			t.Fatalf("portOf(%q) = %d %v want %d %v", tc.addr, port, ok, tc.port, tc.ok)
		}
	}
}
