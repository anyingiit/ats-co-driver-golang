package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ats-co-driver/internal/server/telemetry"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("probe listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestNewDefaultsAndAccessors(t *testing.T) {
	rt := New(Config{})
	// ADR-013: the CLI defaults to 8080; the runtime keeps 0 = ephemeral.
	if rt.cfg.Port != 0 {
		t.Fatalf("runtime port = %d", rt.cfg.Port)
	}
	if rt.cfg.StateInterval != 100*time.Millisecond {
		t.Fatalf("default state interval = %v", rt.cfg.StateInterval)
	}
	if rt.cfg.ReadyWriter == nil {
		t.Fatal("default ready writer nil")
	}
	if got := rt.Addr(); got != "127.0.0.1:0" {
		t.Fatalf("addr before start = %q", got)
	}
	if rt.Started() {
		t.Fatal("runtime should not be started")
	}
	if rt.ReadyLine() != "" {
		t.Fatalf("ready line = %q", rt.ReadyLine())
	}
	if rt.Version() != "" || rt.PluginWSURL() != "" {
		t.Fatalf("version=%q pluginWS=%q", rt.Version(), rt.PluginWSURL())
	}
	if got := rt.BridgeMetrics(); got != (telemetry.BridgeMetrics{}) {
		t.Fatalf("bridge metrics without bridge = %+v", got)
	}
	if rt.MapData() != nil {
		t.Fatal("map data without parser dir should be nil")
	}
}

func TestStartListenError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	rt := New(Config{Port: port, Home: t.TempDir()})
	if err := rt.Start(context.Background()); err == nil {
		t.Fatal("listen conflict accepted")
	}
	if rt.Started() {
		t.Fatal("runtime marked started after listen error")
	}
}

func TestStartBridgeDLCFeedAndShutdown(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "game.log.txt")
	if err := os.WriteFile(logPath, []byte("mounted: base.scs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	rt := New(Config{
		Version:       "test",
		Home:          t.TempDir(),
		Port:          port,
		StateInterval: 5 * time.Millisecond,
		PluginWS:      "ws://127.0.0.1:1/ws",
		GameLogPath:   logPath, // DLCInterval 0 exercises the 30s default
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	if !rt.Started() {
		t.Fatal("runtime not started")
	}
	if rt.ReadyLine() == "" {
		t.Fatal("ready line empty")
	}
	if rt.Addr() != "127.0.0.1:"+covItoa(port) {
		t.Fatalf("addr = %q", rt.Addr())
	}
	if rt.PluginWSURL() != "ws://127.0.0.1:1/ws" {
		t.Fatalf("plugin ws = %q", rt.PluginWSURL())
	}
	if rt.Version() != "test" {
		t.Fatalf("version = %q", rt.Version())
	}
	_ = rt.BridgeMetrics() // non-nil bridge branch

	if err := rt.FeedFrame([]byte("{bad")); err == nil {
		t.Fatal("bad frame accepted")
	}
	valid := []byte("{\"game\":\"ats\",\"ch\":{\"truck.world.placement\":{\"pos\":[1,2,3],\"rot\":[0,0,0]},\"truck.speed\":5}}")
	if err := rt.FeedFrame(valid); err != nil {
		t.Fatalf("valid frame: %v", err)
	}
	rt.BroadcastStateNow()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rt.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if rt.Started() {
		t.Fatal("runtime still started")
	}
	// Shutdown is idempotent.
	if err := rt.Shutdown(ctx); err != nil {
		t.Fatalf("second shutdown: %v", err)
	}
}

func TestShutdownErrorWithActiveConnection(t *testing.T) {
	port := freePort(t)
	rt := New(Config{Port: port, Home: t.TempDir(), StateInterval: 5 * time.Millisecond})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	conn, err := net.Dial("tcp", rt.Addr())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	// Send request headers with a pending body so the connection stays active
	// (idle connections would be closed and Shutdown would succeed).
	if _, err := fmt.Fprintf(conn, "POST /api/route HTTP/1.1\r\nHost: test\r\nContent-Type: application/json\r\nContent-Length: 10\r\n\r\n"); err != nil {
		t.Fatalf("write headers: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	err = rt.Shutdown(expired)
	cancel()
	_ = conn.Close()
	if err == nil {
		t.Fatal("shutdown with expired context and active connection should fail")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown error = %v", err)
	}
	_ = rt.Shutdown(context.Background())
}

// TestBridgeFeedsFrames starts the runtime with a bridge pointed at a local
// stub plugin WebSocket, proving the frame-handler closure wires into FeedFrame.
func TestBridgeFeedsFrames(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
		payload := []byte("{\"game\":\"ats\",\"ch\":{\"truck.speed\":7.5}}")
		frame := []byte{0x81, byte(len(payload))}
		_, _ = conn.Write(append(frame, payload...))
		_, _ = io.Copy(io.Discard, conn)
	}()
	rt := New(Config{
		Version:       "test",
		Home:          t.TempDir(),
		Port:          freePort(t),
		StateInterval: 5 * time.Millisecond,
		PluginWS:      "ws://" + ln.Addr().String() + "/ws",
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = rt.Shutdown(ctx)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for !rt.API.Tel.HasFrame() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !rt.API.Tel.HasFrame() {
		t.Fatal("bridge frame was not ingested")
	}
	if got := rt.BridgeMetrics().Frames; got == 0 {
		t.Fatalf("bridge frames metric = %d", got)
	}
}

func TestValidate(t *testing.T) {
	if err := New(Config{}).Validate(); err == nil {
		t.Fatal("empty Home accepted")
	}
	if err := New(Config{Home: t.TempDir(), Port: 99999}).Validate(); err == nil {
		t.Fatal("invalid port accepted")
	}
	if err := New(Config{Home: t.TempDir(), Port: 8080, PluginWS: "http://127.0.0.1"}).Validate(); err == nil {
		t.Fatal("invalid plugin ws accepted")
	}
	if err := New(Config{Home: t.TempDir(), Port: 8080, PluginWS: "ws://127.0.0.1:25555/ws"}).Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func covItoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
