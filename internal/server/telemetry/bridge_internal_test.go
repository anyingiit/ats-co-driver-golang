package telemetry

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type scriptConn struct {
	mu     sync.Mutex
	in     *bytes.Reader
	out    bytes.Buffer
	closed bool
}

func newScriptConn(data []byte) *scriptConn { return &scriptConn{in: bytes.NewReader(data)} }

func (c *scriptConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.in.Read(p)
}
func (c *scriptConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.Write(p)
}
func (c *scriptConn) Close() error                     { c.mu.Lock(); defer c.mu.Unlock(); c.closed = true; return nil }
func (c *scriptConn) String() string                   { c.mu.Lock(); defer c.mu.Unlock(); return c.out.String() }
func (c *scriptConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *scriptConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *scriptConn) SetDeadline(time.Time) error      { return nil }
func (c *scriptConn) SetReadDeadline(time.Time) error  { return nil }
func (c *scriptConn) SetWriteDeadline(time.Time) error { return nil }

type scriptDialer struct {
	conn  *scriptConn
	err   error
	calls int
	mu    sync.Mutex
}

func (d *scriptDialer) DialTCP(context.Context, string) (net.Conn, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls++
	if d.err != nil {
		return nil, d.err
	}
	return d.conn, nil
}

func handshakeResponse() []byte {
	return []byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n\r\n")
}

func wsFrame(opcode byte, payload []byte) []byte {
	out := []byte{0x80 | opcode}
	switch n := len(payload); {
	case n < 126:
		out = append(out, byte(n))
	case n < 65536:
		out = append(out, 126, byte(n>>8), byte(n))
	default:
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		out = append(out, 127)
		out = append(out, b[:]...)
	}
	return append(out, payload...)
}

func TestBridgeServeOnceFrames(t *testing.T) {
	conn := newScriptConn(append(handshakeResponse(), append(wsFrame(0x1, []byte(`{"t":1}`)), wsFrame(0x8, []byte("bye"))...)...))
	b := NewBridge("ws://127.0.0.1:1/ws")
	b.SetNetwork(&scriptDialer{conn: conn})
	var frames [][]byte
	var states []bool
	b.SetFrameHandler(func(p []byte) { frames = append(frames, append([]byte(nil), p...)) })
	b.SetStateHandler(func(v bool) { states = append(states, v) })
	if err := b.serveOnce(context.Background()); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("serveOnce = %v", err)
	}
	if len(frames) != 1 || string(frames[0]) != `{"t":1}` {
		t.Fatalf("frames = %q", frames)
	}
	if len(states) != 2 || !states[0] || states[1] {
		t.Fatalf("states = %v", states)
	}
	m := b.Metrics()
	if m.Frames != 1 || m.Reconnects != 1 {
		t.Fatalf("metrics = %+v", m)
	}
	if !conn.closed {
		t.Fatal("connection not closed")
	}
}

func TestBridgePingAndNoHandlers(t *testing.T) {
	conn := newScriptConn(append(handshakeResponse(), wsFrame(0x9, []byte("p"))...))
	b := NewBridge("ws://host/ws")
	b.SetNetwork(&scriptDialer{conn: conn})
	err := b.serveOnce(context.Background())
	if err == nil || !errors.Is(err, io.EOF) {
		t.Fatalf("serveOnce = %v", err)
	}
	if !strings.Contains(conn.String(), "GET /ws HTTP/1.1") || !strings.Contains(conn.String(), "Host: host") {
		t.Fatalf("request = %s", conn.String())
	}
}

func TestBridgeHandshakeFailures(t *testing.T) {
	b := NewBridge("ws://host")
	b.SetNetwork(&scriptDialer{err: errors.New("dial")})
	if err := b.serveOnce(context.Background()); err == nil {
		t.Fatal("dial error = nil")
	}
	b = NewBridge("ws://host")
	bad := newScriptConn([]byte("HTTP/1.1 400 Bad\r\n\r\n"))
	b.SetNetwork(&scriptDialer{conn: bad})
	if err := b.serveOnce(context.Background()); err == nil || !strings.Contains(err.Error(), "handshake failed") {
		t.Fatalf("bad handshake = %v", err)
	}
	if _, err := clientHandshake(newScriptConn(nil), "h", "/"); err == nil {
		t.Fatal("empty handshake = nil")
	}
	truncated := newScriptConn([]byte("HTTP/1.1 101 OK\r\nUpgrade: websocket\r\n"))
	if _, err := clientHandshake(truncated, "h", "/"); err == nil {
		t.Fatal("truncated handshake = nil")
	}
	old := randRead
	t.Cleanup(func() { randRead = old })
	randRead = func([]byte) (int, error) { return 0, errors.New("rand") }
	if _, err := clientHandshake(newScriptConn(handshakeResponse()), "h", "/"); err == nil {
		t.Fatal("rand error = nil")
	}
	if err := writeWSFrame(io.Discard, 0x1, []byte("x")); err == nil {
		t.Fatal("write rand error = nil")
	}
}

func TestBridgeRunAndClose(t *testing.T) {
	dialer := &scriptDialer{err: errors.New("dial")}
	b := NewBridge("ws://host")
	b.SetNetwork(dialer)
	b.SetReconnect(time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { b.Run(ctx); close(done) }()
	time.Sleep(15 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
	if b.Metrics().Errors == 0 || dialer.calls == 0 {
		t.Fatalf("metrics = %+v calls = %d", b.Metrics(), dialer.calls)
	}

	conn := newScriptConn(append(handshakeResponse(), wsFrame(0x8, nil)...))
	b2 := NewBridge("ws://host")
	b2.SetNetwork(&scriptDialer{conn: conn})
	b2.SetReconnect(time.Millisecond)
	go b2.Run(context.Background())
	deadline := time.Now().Add(time.Second)
	for b2.Metrics().Frames == 0 && !strings.Contains(conn.String(), "GET") {
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	b2.Close()
	b2.Close()
	time.Sleep(5 * time.Millisecond)

	cancelled, cancel2 := context.WithCancel(context.Background())
	cancel2()
	cancelledBridge := NewBridge("ws://host")
	cancelledBridge.SetNetwork(&scriptDialer{err: errors.New("dial")})
	cancelledBridge.Run(cancelled)
}

func TestBridgeSendPressAndFrames(t *testing.T) {
	b := NewBridge("ws://host")
	if err := b.SendPress("x", 1); err == nil {
		t.Fatal("disconnected press = nil")
	}
	conn := newScriptConn(nil)
	b.conn = conn
	if err := b.SendPress("a", -1); err != nil {
		t.Fatal(err)
	}
	if err := b.SendPress("b", 99999); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(bytes.NewReader(conn.out.Bytes()))
	_, first, err := readWSFrame(reader, conn)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := readWSFrame(reader, conn)
	if err != nil {
		t.Fatal(err)
	}
	if b.Metrics().Presses != 2 || !strings.Contains(string(first), `"hold":0`) || !strings.Contains(string(second), `"hold":6000`) {
		t.Fatalf("press wire = %s %s metrics = %+v", first, second, b.Metrics())
	}
	for n := range map[int]int{5: 5, 200: 200, 70000: 70000} {
		var buf bytes.Buffer
		randRead = func(p []byte) (int, error) {
			for i := range p {
				p[i] = 1
			}
			return len(p), nil
		}
		if err := writeWSFrame(&buf, 0x1, make([]byte, n)); err != nil {
			t.Fatal(err)
		}
		if buf.Len() <= n {
			t.Fatalf("frame %d too short", n)
		}
	}
	loaded := newScriptConn(append(append(wsFrame(0x1, make([]byte, 200)), wsFrame(0x1, []byte("x"))...), wsFrame(0x1, nil)...))
	br := bufio.NewReader(loaded)
	for _, want := range []int{200, 1, 0} {
		_, payload, err := readWSFrame(br, loaded)
		if err != nil || len(payload) != want {
			t.Fatalf("read %d = %d %v", want, len(payload), err)
		}
	}
	masked := &scriptConn{in: bytes.NewReader(func() []byte {
		p := []byte{0x81, 0x80 | 2, 1, 1, 1, 1, 'a' ^ 1, 'b' ^ 1}
		return p
	}())}
	if _, p, err := readWSFrame(bufio.NewReader(masked), masked); err != nil || string(p) != "ab" {
		t.Fatalf("masked frame = %q %v", p, err)
	}
	for _, bad := range [][]byte{{0x81}, {0x81, 126, 0}, {0x81, 126, 0, 2, 'a'}, {0x81, 127, 0, 0, 0, 0, 0, 0, 0, 2, 'a'}, {0x81, 0x82, 1}} {
		c := &scriptConn{in: bytes.NewReader(bad)}
		if _, _, err := readWSFrame(bufio.NewReader(c), c); err == nil {
			t.Errorf("truncated frame %v = nil", bad)
		}
	}
}
