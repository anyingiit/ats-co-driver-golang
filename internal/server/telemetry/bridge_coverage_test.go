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

const handshakeOK = "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"

// captureConn is a net.Conn that captures writes and invalidates reads.
type captureConn struct {
	mu   sync.Mutex
	w    bytes.Buffer
	werr error
}

func (c *captureConn) Read([]byte) (int, error) { return 0, io.EOF }
func (c *captureConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.werr != nil {
		return 0, c.werr
	}
	return c.w.Write(p)
}
func (c *captureConn) Close() error                     { return nil }
func (c *captureConn) LocalAddr() net.Addr              { return fakeAddr("local") }
func (c *captureConn) RemoteAddr() net.Addr             { return fakeAddr("remote") }
func (c *captureConn) SetDeadline(time.Time) error      { return nil }
func (c *captureConn) SetReadDeadline(time.Time) error  { return nil }
func (c *captureConn) SetWriteDeadline(time.Time) error { return nil }
func (c *captureConn) written() string                  { c.mu.Lock(); defer c.mu.Unlock(); return c.w.String() }

type fakeAddr string

func (a fakeAddr) Network() string { return "fake" }
func (a fakeAddr) String() string  { return string(a) }

type errWriter struct{ writes int }

func (w *errWriter) Write(p []byte) (int, error) { w.writes++; return 0, errors.New("write failed") }

// serverFrame builds an unmasked server->client WebSocket frame.
func serverFrame(opcode byte, payload []byte) []byte {
	b := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n < 126:
		b = append(b, byte(n))
	case n < 65536:
		b = append(b, 126, byte(n>>8), byte(n))
	default:
		b = append(b, 127)
		var raw [8]byte
		for i := 7; i >= 0; i-- {
			raw[i] = byte(n)
			n >>= 8
		}
		b = append(b, raw[:]...)
	}
	return append(b, payload...)
}

// listenStub starts a one-connection TCP server; handler runs after the client
// handshake request headers have been consumed.
func listenStub(t *testing.T, handler func(net.Conn, *bufio.Reader)) string {
	t.Helper()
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
		handler(conn, br)
	}()
	return ln.Addr().String()
}

func TestNewBridgeAndURLBranches(t *testing.T) {
	b := NewBridge("://bad")
	if b.url != "://bad" {
		t.Fatalf("url = %q", b.url)
	}
	if err := b.serveOnce(context.Background()); err == nil {
		t.Fatal("invalid URL accepted")
	}
	ok := NewBridge("ws://127.0.0.1:25555/ws")
	if ok.url != "ws://127.0.0.1:25555/ws" {
		t.Fatalf("url = %q", ok.url)
	}
}

func TestClientHandshakeSuccess(t *testing.T) {
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })
	go func() {
		br := bufio.NewReader(server)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_, _ = io.WriteString(server, handshakeOK)
	}()
	br, err := clientHandshake(client, "127.0.0.1:1", "/ws")
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	if br == nil {
		t.Fatal("nil reader")
	}
}

func TestClientHandshakeErrors(t *testing.T) {
	// Bad status line.
	client, server := net.Pipe()
	go func() {
		br := bufio.NewReader(server)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_, _ = io.WriteString(server, "HTTP/1.1 400 Bad Request\r\n\r\n")
		_ = server.Close()
	}()
	if _, err := clientHandshake(client, "h", "/"); err == nil {
		t.Fatal("bad status accepted")
	}
	_ = client.Close()

	// EOF before the status line.
	client2, server2 := net.Pipe()
	go func() {
		br := bufio.NewReader(server2)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_ = server2.Close()
	}()
	if _, err := clientHandshake(client2, "h", "/"); err == nil {
		t.Fatal("EOF before status accepted")
	}
	_ = client2.Close()

	// EOF inside the response headers.
	client3, server3 := net.Pipe()
	go func() {
		br := bufio.NewReader(server3)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_, _ = io.WriteString(server3, "HTTP/1.1 101 Switching Protocols\r\n")
		_ = server3.Close()
	}()
	if _, err := clientHandshake(client3, "h", "/"); err == nil {
		t.Fatal("truncated headers accepted")
	}
	_ = client3.Close()

	// Request write failure.
	writeFail := &captureConn{werr: errors.New("write failed")}
	if _, err := clientHandshake(writeFail, "h", "/"); err == nil {
		t.Fatal("write failure accepted")
	}

	// Random source failure.
	orig := randRead
	randRead = func([]byte) (int, error) { return 0, errors.New("rand failed") }
	t.Cleanup(func() { randRead = orig })
	if _, err := clientHandshake(&captureConn{}, "h", "/"); err == nil {
		t.Fatal("rand failure accepted")
	}
}

func TestWriteWSFrameSizes(t *testing.T) {
	orig := randRead
	t.Cleanup(func() { randRead = orig })

	var buf bytes.Buffer
	for _, n := range []int{5, 200, 70000} {
		if err := writeWSFrame(&buf, 0x1, bytes.Repeat([]byte("x"), n)); err != nil {
			t.Fatalf("writeWSFrame(%d): %v", n, err)
		}
	}
	if buf.Len() == 0 {
		t.Fatal("no frame bytes")
	}

	randRead = func([]byte) (int, error) { return 0, errors.New("rand failed") }
	if err := writeWSFrame(&bytes.Buffer{}, 0x1, []byte("x")); err == nil {
		t.Fatal("rand failure accepted")
	}
	randRead = orig

	failing := &errWriter{}
	if err := writeWSFrame(failing, 0x1, []byte("x")); err == nil {
		t.Fatal("header write failure accepted")
	}
}

type failSecondWriter struct{ writes int }

func (w *failSecondWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == 1 {
		return len(p), nil
	}
	return 0, errors.New("payload write failed")
}

func TestWriteWSFramePayloadError(t *testing.T) {
	if err := writeWSFrame(&failSecondWriter{}, 0x1, []byte("x")); err == nil {
		t.Fatal("payload write failure accepted")
	}
}

func TestReadWSFrameVariants(t *testing.T) {
	ext64 := append([]byte{0x81, 127}, 0, 0, 0, 0, 0, 0, 0, 3)
	ext64 = append(ext64, 'x', 'y', 'z')
	masked := []byte{0x81, 0x80 | 3, 1, 2, 3, 4, 'a' ^ 1, 'b' ^ 2, 'c' ^ 3}
	cases := []struct {
		name   string
		data   []byte
		wantN  int
		wantEr bool
	}{
		{"empty", nil, 0, true},
		{"ext16", append([]byte{0x81, 126, 0, 5}, []byte("abcde")...), 5, false},
		{"trunc-ext16", []byte{0x81, 126, 0}, 0, true},
		{"ext64", ext64, 3, false},
		{"trunc-ext64", []byte{0x81, 127, 0, 0, 0}, 0, true},
		{"masked", masked, 3, false},
		{"trunc-mask", []byte{0x81, 0x80 | 3, 1, 2}, 0, true},
		{"trunc-payload", []byte{0x81, 4, 'a'}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, payload, err := readWSFrame(bufio.NewReader(bytes.NewReader(tc.data)), nil)
			if tc.wantEr {
				if err == nil {
					t.Fatalf("want error, got %d bytes", len(payload))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(payload) != tc.wantN {
				t.Fatalf("payload = %d, want %d", len(payload), tc.wantN)
			}
		})
	}
}

func decodeMaskedFrames(t *testing.T, data []byte) [][]byte {
	t.Helper()
	var out [][]byte
	for len(data) > 0 {
		if len(data) < 2 {
			t.Fatalf("truncated frame header: %x", data)
		}
		n := int(data[1] & 0x7F)
		off := 2
		switch n {
		case 126:
			if len(data) < 4 {
				t.Fatalf("truncated ext16 length")
			}
			n = int(binary.BigEndian.Uint16(data[2:4]))
			off = 4
		case 127:
			if len(data) < 10 {
				t.Fatalf("truncated ext64 length")
			}
			n = int(binary.BigEndian.Uint64(data[2:10]))
			off = 10
		}
		if len(data) < off+4+n {
			t.Fatalf("truncated masked frame: want %d have %d", off+4+n, len(data))
		}
		mask := data[off : off+4]
		off += 4
		payload := make([]byte, n)
		for i := 0; i < n; i++ {
			payload[i] = data[off+i] ^ mask[i%4]
		}
		out = append(out, payload)
		data = data[off+n:]
	}
	return out
}

func TestSendPress(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	if err := b.SendPress("enter", 10); err == nil {
		t.Fatal("not-connected press accepted")
	}
	conn := &captureConn{}
	b.mu.Lock()
	b.conn = conn
	b.mu.Unlock()
	if err := b.SendPress("enter", -5); err != nil {
		t.Fatalf("press negative hold: %v", err)
	}
	if err := b.SendPress("enter", 99999); err != nil {
		t.Fatalf("press huge hold: %v", err)
	}
	frames := decodeMaskedFrames(t, []byte(conn.written()))
	if len(frames) != 2 || !strings.Contains(string(frames[0]), "\"hold\":0") || !strings.Contains(string(frames[1]), "\"hold\":6000") {
		t.Fatalf("press frames = %v", frames)
	}
	if got := b.Metrics().Presses; got != 2 {
		t.Fatalf("presses = %d", got)
	}
	conn.werr = errors.New("write failed")
	if err := b.SendPress("enter", 10); err == nil {
		t.Fatal("write failure accepted")
	}
}

func TestServeOnceCloseFrame(t *testing.T) {
	addr := listenStub(t, func(conn net.Conn, br *bufio.Reader) {
		_, _ = io.WriteString(conn, handshakeOK)
		_, _ = conn.Write(serverFrame(0x1, []byte("hello")))
		_, _ = conn.Write(serverFrame(0x9, []byte("ping")))
		_, _ = conn.Write(serverFrame(0x8, nil))
	})
	frames := make(chan string, 4)
	b := NewBridge("ws://" + addr + "/ws")
	b.SetFrameHandler(func(raw []byte) { frames <- string(raw) })
	err := b.serveOnce(context.Background())
	if err == nil {
		t.Fatal("close frame should end serveOnce with error")
	}
	select {
	case got := <-frames:
		if got != "hello" {
			t.Fatalf("frame = %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("frame handler not called")
	}
	if got := b.Metrics().Frames; got != 1 {
		t.Fatalf("frames metric = %d", got)
	}
	if got := b.Metrics().Reconnects; got != 1 {
		t.Fatalf("reconnects metric = %d", got)
	}
}

func TestServeOnceDefaultPathAndHandshakeError(t *testing.T) {
	addr := listenStub(t, func(conn net.Conn, br *bufio.Reader) {
		_, _ = io.WriteString(conn, handshakeOK)
	})
	// URL without a path exercises the default "/ws".
	b := NewBridge("ws://" + addr)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.serveOnce(ctx); err != nil {
		t.Fatalf("canceled serveOnce: %v", err)
	}

	badAddr := listenStub(t, func(conn net.Conn, br *bufio.Reader) {
		_, _ = io.WriteString(conn, "HTTP/1.1 500 Nope\r\n\r\n")
	})
	if err := NewBridge("ws://" + badAddr + "/ws").serveOnce(context.Background()); err == nil {
		t.Fatal("bad handshake accepted")
	}
}

func TestServeOnceClosedBridge(t *testing.T) {
	addr := listenStub(t, func(conn net.Conn, br *bufio.Reader) {
		_, _ = io.WriteString(conn, handshakeOK)
	})
	b := NewBridge("ws://" + addr + "/ws")
	b.Close()
	if err := b.serveOnce(context.Background()); err != nil {
		t.Fatalf("closed bridge serveOnce: %v", err)
	}
}

func TestServeOnceDialError(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	if err := b.serveOnce(context.Background()); err == nil {
		t.Fatal("dial error accepted")
	}
}

func TestRunCancelAndClosed(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b.Run(ctx)

	closed := NewBridge("ws://127.0.0.1:1/ws")
	closed.Close()
	closed.Run(context.Background())
}

func TestRunReconnectsUntilCanceled(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	b.SetReconnect(5 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { b.Run(ctx); close(done) }()
	deadline := time.Now().Add(2 * time.Second)
	for b.Metrics().Errors < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
	if b.Metrics().Errors < 2 {
		t.Fatalf("errors = %d", b.Metrics().Errors)
	}
}

func TestRunReturnsOnCleanExit(t *testing.T) {
	stop := make(chan struct{})
	addr := listenStub(t, func(conn net.Conn, br *bufio.Reader) {
		_, _ = io.WriteString(conn, handshakeOK)
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if _, err := conn.Write(serverFrame(0x1, []byte("tick"))); err != nil {
					return
				}
			}
		}
	})
	t.Cleanup(func() { close(stop) })
	b := NewBridge("ws://" + addr + "/ws")
	b.SetReconnect(5 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { b.Run(ctx); close(done) }()
	deadline := time.Now().Add(2 * time.Second)
	for b.Metrics().Reconnects < 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after clean serveOnce exit")
	}
}

func TestBridgeSettersAndClose(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	called := false
	b.SetFrameHandler(func([]byte) { called = true })
	b.SetReconnect(time.Millisecond)
	b.Close()
	b.Close() // idempotent
	if called {
		t.Fatal("frame handler called without a connection")
	}
}
