package dashboard

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- fake net plumbing ----

type fakeAddr string

func (a fakeAddr) Network() string { return "fake" }
func (a fakeAddr) String() string  { return string(a) }

// memConn is a net.Conn whose writes are captured and whose reads come from a
// fixed stream. It drives the hub handshake/readLoop deterministically.
type memConn struct {
	mu     sync.Mutex
	writes bytes.Buffer
	reader io.Reader
	closed bool
	werr   error
}

func (c *memConn) Read(p []byte) (int, error) {
	if c.reader == nil {
		return 0, io.EOF
	}
	return c.reader.Read(p)
}

func (c *memConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.werr != nil {
		return 0, c.werr
	}
	if c.closed {
		return 0, net.ErrClosed
	}
	return c.writes.Write(p)
}

func (c *memConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	return nil
}

func (c *memConn) LocalAddr() net.Addr              { return fakeAddr("local") }
func (c *memConn) RemoteAddr() net.Addr             { return fakeAddr("remote") }
func (c *memConn) SetDeadline(time.Time) error      { return nil }
func (c *memConn) SetReadDeadline(time.Time) error  { return nil }
func (c *memConn) SetWriteDeadline(time.Time) error { return nil }
func (c *memConn) written() string                  { c.mu.Lock(); defer c.mu.Unlock(); return c.writes.String() }

// hijackWriter is a minimal http.ResponseWriter implementing http.Hijacker.
type hijackWriter struct {
	header  http.Header
	conn    net.Conn
	reader  io.Reader
	code    int
	body    bytes.Buffer
	hijack  bytes.Buffer
	hjError error
}

func newHijackWriter(conn net.Conn, reader io.Reader) *hijackWriter {
	return &hijackWriter{header: http.Header{}, conn: conn, reader: reader}
}

func (h *hijackWriter) Header() http.Header         { return h.header }
func (h *hijackWriter) Write(p []byte) (int, error) { return h.body.Write(p) }
func (h *hijackWriter) WriteHeader(code int)        { h.code = code }
func (h *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h.hjError != nil {
		return nil, nil, h.hjError
	}
	rw := bufio.NewReadWriter(bufio.NewReader(h.reader), bufio.NewWriter(&h.hijack))
	return h.conn, rw, nil
}

func wsFrame(opcode byte, payload []byte) []byte {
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
		binary.BigEndian.PutUint64(raw[:], uint64(n))
		b = append(b, raw[:]...)
	}
	return append(b, payload...)
}

func wsUpgradeRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/ws", nil)
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Key", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef")))
	return req
}

func waitClients(t *testing.T, h *Hub, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if h.ClientCount() == want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("client count = %d, want %d", h.ClientCount(), want)
}

// ---- ServeHTTP handshake / readLoop ----

func TestHubServeHTTPRejectsBadHandshake(t *testing.T) {
	h := NewHub(nil, nil)
	cases := []struct {
		name   string
		mutate func(*http.Request)
	}{
		{"method", func(r *http.Request) { r.Method = http.MethodPost }},
		{"no-connection", func(r *http.Request) { r.Header.Del("Connection") }},
		{"no-upgrade", func(r *http.Request) { r.Header.Del("Upgrade") }},
		{"no-key", func(r *http.Request) { r.Header.Del("Sec-WebSocket-Key") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := wsUpgradeRequest()
			tc.mutate(req)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestHubServeHTTPNoHijacker(t *testing.T) {
	h := NewHub(nil, nil)
	rec := httptest.NewRecorder() // does not implement http.Hijacker
	h.ServeHTTP(rec, wsUpgradeRequest())
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestHubServeHTTPHijackError(t *testing.T) {
	h := NewHub(nil, nil)
	hw := newHijackWriter(&memConn{}, strings.NewReader(""))
	hw.hjError = errors.New("cannot hijack")
	h.ServeHTTP(hw, wsUpgradeRequest())
	if hw.code != 0 {
		t.Fatalf("unexpected status %d", hw.code)
	}
	if h.ClientCount() != 0 {
		t.Fatalf("clients = %d", h.ClientCount())
	}
}

func TestHubServeHTTPHandshakeReadLoop(t *testing.T) {
	var mu sync.Mutex
	var got []map[string]any
	h := NewHub(
		func() map[string]any { return map[string]any{"type": "hello"} },
		func(m map[string]any) { mu.Lock(); got = append(got, m); mu.Unlock() },
	)
	stream := append(wsFrame(0x1, []byte("{\"type\":\"press\",\"key\":\"enter\"}")),
		wsFrame(0x9, []byte("ping"))...)
	stream = append(stream, wsFrame(0x8, []byte{0x03, 0xE8})...)
	conn := &memConn{}
	hw := newHijackWriter(conn, bytes.NewReader(stream))
	h.ServeHTTP(hw, wsUpgradeRequest())
	if !strings.Contains(hw.hijack.String(), "101 Switching Protocols") {
		t.Fatalf("handshake response = %q", hw.hijack.String())
	}
	if !strings.Contains(conn.written(), "\"type\":\"hello\"") {
		t.Fatalf("hello frame missing: %q", conn.written())
	}
	waitClients(t, h, 0)
	mu.Lock()
	n := len(got)
	mu.Unlock()
	if n != 1 || got[0]["type"] != "press" {
		t.Fatalf("client messages = %v", got)
	}
	if !bytes.Contains([]byte(conn.written()), []byte{0x8A}) {
		t.Fatalf("pong not written: %q", conn.written())
	}
}

func TestHubServeHTTPNilHelloAndBadJSON(t *testing.T) {
	h := NewHub(nil, nil)
	stream := append(wsFrame(0x1, []byte("not json")), wsFrame(0x1, []byte("{\"type\":\"x\"}"))...)
	stream = append(stream, wsFrame(0x8, nil)...)
	conn := &memConn{}
	hw := newHijackWriter(conn, bytes.NewReader(stream))
	h.ServeHTTP(hw, wsUpgradeRequest())
	waitClients(t, h, 0)
	if strings.Contains(conn.written(), string([]byte{0x81})) {
		t.Fatalf("unexpected text frame with nil hello: %q", conn.written())
	}
}

func TestHubServeHTTPHelloMarshalError(t *testing.T) {
	h := NewHub(func() map[string]any { return map[string]any{"bad": make(chan int)} }, nil)
	conn := &memConn{}
	hw := newHijackWriter(conn, bytes.NewReader(wsFrame(0x8, nil)))
	h.ServeHTTP(hw, wsUpgradeRequest())
	waitClients(t, h, 0)
	if strings.Contains(conn.written(), string([]byte{0x81})) {
		t.Fatalf("unexpected hello write: %q", conn.written())
	}
}

func TestHubReadLoopEOF(t *testing.T) {
	h := NewHub(nil, nil)
	br := bufio.NewReader(bytes.NewReader(nil))
	h.readLoop(&wsClient{conn: &memConn{}}, br) // returns on EOF
}

// ---- frames ----

func TestReadFrameVariants(t *testing.T) {
	masked := []byte{0x81, 0x80 | 3, 0x01, 0x02, 0x03, 0x04, 'a' ^ 1, 'b' ^ 2, 'c' ^ 3}
	large := wsFrame(0x1, bytes.Repeat([]byte("x"), 200))
	huge := wsFrame(0x1, bytes.Repeat([]byte("y"), 70000))
	cases := []struct {
		name   string
		data   []byte
		wantOp byte
		wantN  int
		wantEr bool
	}{
		{"short-header", []byte{0x81}, 0, 0, true},
		{"ext16", large, 0x1, 200, false},
		{"ext64", huge, 0x1, 70000, false},
		{"masked", masked, 0x1, 3, false},
		{"trunc-ext16", []byte{0x81, 126, 0}, 0, 0, true},
		{"trunc-ext64", append([]byte{0x81, 127}, make([]byte, 3)...), 0, 0, true},
		{"trunc-mask", []byte{0x81, 0x80 | 2, 1, 2}, 0, 0, true},
		{"trunc-payload", []byte{0x81, 4, 'a'}, 0, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op, payload, err := readFrame(bufio.NewReader(bytes.NewReader(tc.data)))
			if tc.wantEr {
				if err == nil {
					t.Fatalf("want error, got op=%v payload=%d", op, len(payload))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if op != tc.wantOp || len(payload) != tc.wantN {
				t.Fatalf("op=%v n=%d, want %v/%d", op, len(payload), tc.wantOp, tc.wantN)
			}
		})
	}
}

func TestWSClientWriteFrameSizes(t *testing.T) {
	conn := &memConn{}
	c := &wsClient{conn: conn}
	if err := c.writeText(bytes.Repeat([]byte("a"), 10)); err != nil {
		t.Fatalf("small: %v", err)
	}
	if err := c.writeText(bytes.Repeat([]byte("b"), 200)); err != nil {
		t.Fatalf("medium: %v", err)
	}
	if err := c.writeText(bytes.Repeat([]byte("c"), 70000)); err != nil {
		t.Fatalf("large: %v", err)
	}
	if err := c.writeClose(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if len(conn.written()) < 70000 {
		t.Fatalf("writes too short: %d", len(conn.written()))
	}
	broken := &wsClient{conn: &memConn{werr: errors.New("write failed")}}
	if err := broken.writeText([]byte("x")); err == nil {
		t.Fatal("want write error")
	}
}

func TestHubBroadcast(t *testing.T) {
	h := NewHub(nil, nil)
	good := &memConn{}
	bad := &memConn{werr: errors.New("broken pipe")}
	h.clients[&wsClient{conn: good}] = struct{}{}
	h.clients[&wsClient{conn: bad}] = struct{}{}
	h.Broadcast(map[string]any{"type": "state"})
	if h.ClientCount() != 1 {
		t.Fatalf("clients = %d, want 1", h.ClientCount())
	}
	if !strings.Contains(good.written(), "\"type\":\"state\"") {
		t.Fatalf("good client did not receive broadcast: %q", good.written())
	}
	// Marshal failures are dropped without touching clients.
	h.Broadcast(map[string]any{"bad": make(chan int)})
	if h.ClientCount() != 1 {
		t.Fatalf("clients = %d after marshal failure", h.ClientCount())
	}
}

func TestHeaderHelpers(t *testing.T) {
	hdr := http.Header{}
	hdr.Add("Connection", "keep-alive, Upgrade")
	hdr.Add("X-Multi", "a")
	hdr.Add("X-Multi", "b")
	if !headerContains(hdr, "Connection", "upgrade") {
		t.Fatal("case-insensitive header match failed")
	}
	if !headerContains(hdr, "X-Multi", "b") {
		t.Fatal("multi-value header match failed")
	}
	if headerContains(hdr, "Missing", "x") || headerContains(hdr, "Connection", "websocket") {
		t.Fatal("unexpected header match")
	}
	if !containsFold("Connection: Upgrade", "upgrade") || containsFold("short", "a-longer-needle") {
		t.Fatal("containsFold mismatch")
	}
	if !equalFold("Upgrade", "uPgRaDe") || equalFold("a", "ab") || equalFold("a", "b") {
		t.Fatal("equalFold mismatch")
	}
	if len(sha1Sum("abc")) != 20 {
		t.Fatal("sha1Sum length")
	}
}

func TestHubHandleClientMessageAndClientCount(t *testing.T) {
	var got map[string]any
	h := NewHub(nil, func(m map[string]any) { got = m })
	if h.ClientCount() != 0 {
		t.Fatalf("clients = %d", h.ClientCount())
	}
	h.HandleClientMessage(map[string]any{"type": "press"})
	if got == nil || got["type"] != "press" {
		t.Fatalf("onMsg not dispatched: %v", got)
	}
}

var _ = json.Marshal
