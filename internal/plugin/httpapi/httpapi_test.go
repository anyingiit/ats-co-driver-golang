package httpapi

import (
	"bufio"
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/plugin/metrics"
	"ats-co-driver/internal/plugin/state"
)

func newTestServer(t *testing.T) (*Server, *state.Store, *metrics.Metrics, string) {
	t.Helper()
	home := t.TempDir()
	web := filepath.Join(home, "web")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(web, "index.html"), []byte("<html>index</html>"), 0o644)
	os.WriteFile(filepath.Join(web, "app.js"), []byte("console.log(1)"), 0o644)
	os.WriteFile(filepath.Join(web, "a.css"), []byte("body{}"), 0o644)
	os.WriteFile(filepath.Join(web, "m.webmanifest"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(web, "i.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(web, "p.png"), []byte("png"), 0o644)
	os.WriteFile(filepath.Join(web, "g.geojson"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(web, "x.bin"), []byte("bin"), 0o644)
	st := state.New()
	m := &metrics.Metrics{}
	s := New("127.0.0.1:0", st, m, home, func(b []byte) { m.Presses.Add(1) })
	return s, st, m, home
}

func TestHandlers(t *testing.T) {
	s, st, m, _ := newTestServer(t)
	// /state nil
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/state", nil)
	s.handleState(rr, req)
	if rr.Code != 200 || strings.TrimSpace(rr.Body.String()) != "{}" {
		t.Fatalf("nil state: %d %s", rr.Code, rr.Body.String())
	}
	st.SetTelemetry([]byte(`{"a":1}`))
	rr = httptest.NewRecorder()
	s.handleState(rr, httptest.NewRequest("GET", "/state", nil))
	rr = httptest.NewRecorder()
	s.handleState(rr, httptest.NewRequest("POST", "/state", nil))
	if rr.Code != 405 {
		t.Fatal("405")
	}
	rr = httptest.NewRecorder()
	s.handleStats(rr, httptest.NewRequest("GET", "/stats", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "received") {
		t.Fatalf("stats %s", rr.Body.String())
	}
	_ = m
}

func TestStatic(t *testing.T) {
	s, _, _, _ := newTestServer(t)
	cases := []struct {
		path         string
		code         int
		ctype, cache string
	}{
		{"/", 200, "text/html", "no-cache"},
		{"/app.js", 200, "application/javascript", "public, max-age=3600"},
		{"/a.css", 200, "text/css", "public"},
		{"/m.webmanifest", 200, "application/json", "public"},
		{"/i.svg", 200, "image/svg+xml", "public"},
		{"/p.png", 200, "image/png", "public"},
		{"/g.geojson", 200, "application/json", "public"},
		{"/x.bin", 200, "application/octet-stream", "public"},
		{"/missing", 404, "", ""},
	}
	for _, c := range cases {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest("GET", c.path, nil)
		s.handleStatic(rr, req)
		if rr.Code != c.code {
			t.Fatalf("%s code %d want %d", c.path, rr.Code, c.code)
		}
		if c.ctype != "" && !strings.Contains(rr.Header().Get("Content-Type"), c.ctype) {
			t.Fatalf("%s ctype %s", c.path, rr.Header().Get("Content-Type"))
		}
		if c.code == 200 && !strings.Contains(rr.Header().Get("Cache-Control"), c.cache) {
			t.Fatalf("%s cache %s", c.path, rr.Header().Get("Cache-Control"))
		}
		if c.code == 200 {
			etag := rr.Header().Get("ETag")
			req2 := httptest.NewRequest("GET", c.path, nil)
			req2.Header.Set("If-None-Match", etag)
			rr2 := httptest.NewRecorder()
			s.handleStatic(rr2, req2)
			if rr2.Code != 304 {
				t.Fatalf("%s 304 got %d", c.path, rr2.Code)
			}
		}
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/%2e%2e/etc/passwd", nil)
	req.URL.Path = "/../etc/passwd"
	s.handleStatic(rr, req)
	if rr.Code != 403 {
		t.Fatalf("traversal %d", rr.Code)
	}
}

func TestWriteTextAndDecode(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() { _ = writeText(a, []byte(strings.Repeat("x", 130))) }()
	buf := make([]byte, 200)
	n, _ := b.Read(buf)
	if n < 130 {
		t.Fatal("writeText 126")
	}
	_ = writeText(a, []byte(strings.Repeat("y", 70000))) // error, but a may block; use closed conn instead
	a2, _ := net.Pipe()
	a2.Close()
	if err := writeText(a2, make([]byte, 70000)); err == nil {
		t.Fatal("expected large frame error")
	}
	if _, ok := decodeFrame([]byte{0x81}); ok {
		t.Fatal("short")
	}
	if _, ok := decodeFrame([]byte{0x82, 1, 'x'}); ok {
		t.Fatal("nontext")
	}
	if _, ok := decodeFrame([]byte{0x81, 126, 0, 1, 'x'}); !ok {
		t.Fatal("126 decode")
	}
	if _, ok := decodeFrame([]byte{0x81, 127}); ok {
		t.Fatal("127")
	}
	// masked frame
	payload := []byte("hi")
	key := []byte{1, 2, 3, 4}
	frame := []byte{0x81, 0x80 | byte(len(payload))}
	frame = append(frame, key...)
	for i := range payload {
		frame = append(frame, payload[i]^key[i%4])
	}
	if got, ok := decodeFrame(frame); !ok || string(got) != "hi" {
		t.Fatal("masked decode")
	}
	if _, ok := decodeFrame([]byte{0x81, 0x80 | 5, 1, 2, 3, 4, 'a'}); ok {
		t.Fatal("truncated masked")
	}
	if mixIndex("light") != 5 || mixIndex("nope") != -1 {
		t.Fatal("mixIndex")
	}
	if cacheControl("x.html") != "no-cache" || !strings.Contains(cacheControl("x.js"), "max-age") {
		t.Fatal("cacheControl")
	}
}

func TestWSAndPress(t *testing.T) {
	s, st, m, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	addr := "127.0.0.1:0"
	// use explicit listener not exposed; Run binds addr. Start with free port.
	l, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	s.addr = "127.0.0.1:" + itoa(port)
	go s.Run(ctx)
	time.Sleep(100 * time.Millisecond)
	c, err := net.Dial("tcp", s.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	req := "GET /ws HTTP/1.1" + crlf() + "Host: x" + crlf() + "Upgrade: websocket" + crlf() + "Connection: Upgrade" + crlf() + "Sec-WebSocket-Key: " + key + crlf() + "Sec-WebSocket-Version: 13" + crlf() + crlf()
	c.Write([]byte(req))
	br := bufio.NewReader(c)
	line, _ := br.ReadString(10)
	if !strings.Contains(line, "101") {
		t.Fatalf("handshake %q", line)
	}
	for {
		h, err := br.ReadString(10)
		if err != nil || strings.TrimSpace(h) == "" {
			break
		}
	}
	frame := readServerFrame(t, br)
	if !strings.Contains(string(frame), "hello") {
		t.Fatalf("hello %s", frame)
	}
	// press frame
	payload := []byte(`{"press":"light","hold":200}`)
	mask := []byte{1, 2, 3, 4}
	hdr := []byte{0x81, 0x80 | byte(len(payload))}
	out := append(hdr, mask...)
	for i := range payload {
		out = append(out, payload[i]^mask[i%4])
	}
	c.Write(out)
	deadline := time.Now().Add(2 * time.Second)
	for m.Presses.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if m.Presses.Load() == 0 {
		t.Fatal("press not forwarded")
	}
	st.SetTelemetry([]byte(`{"a":2}`))
	frame = readServerFrame(t, br)
	if !strings.Contains(string(frame), `"a":2`) {
		t.Fatalf("state broadcast %s", frame)
	}
	c.Close()
	cancel()
	// Run shutdown path
	time.Sleep(50 * time.Millisecond)
}

func readServerFrame(t *testing.T, br *bufio.Reader) []byte {
	t.Helper()
	h, err := br.ReadByte()
	if err != nil {
		t.Fatal(err)
	}
	if h&0x0f != 1 {
		t.Fatal("not text")
	}
	l, err := br.ReadByte()
	if err != nil {
		t.Fatal(err)
	}
	n := int(l & 0x7f)
	if n == 126 {
		var x [2]byte
		io.ReadFull(br, x[:])
		n = int(x[0])<<8 | int(x[1])
	}
	b := make([]byte, n)
	io.ReadFull(br, b)
	return b
}

func crlf() string      { return string([]byte{13, 10}) }
func itoa(n int) string { return strconv.Itoa(n) }

func TestCoverageEdges(t *testing.T) {
	// handleWS non-hijack
	s, _, _, _ := newTestServer(t)
	rr := httptest.NewRecorder()
	s.handleWS(rr, httptest.NewRequest("GET", "/ws", nil))
	if rr.Code != 500 {
		t.Fatalf("non hijack %d", rr.Code)
	}
	// broadcast error to closed conn
	a, b := net.Pipe()
	b.Close()
	s.mu.Lock()
	s.ws[a] = true
	s.mu.Unlock()
	s.broadcast([]byte("x"))
	// static with empty home
	s2 := New("127.0.0.1:0", state.New(), &metrics.Metrics{}, "", nil)
	rr = httptest.NewRecorder()
	s2.handleStatic(rr, httptest.NewRequest("GET", "/x", nil))
	if rr.Code != 404 {
		t.Fatalf("empty home %d", rr.Code)
	}
	// Run invalid addr error path
	s3 := New("bad-addr", state.New(), &metrics.Metrics{}, "", nil)
	s3.Run(context.Background())
	// Run cancelled ctx shutdown goroutine
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s4 := New(addr, state.New(), &metrics.Metrics{}, "", nil)
	s4.Run(ctx)
}

func TestDecodeFrameEdges(t *testing.T) {
	if _, ok := decodeFrame([]byte{0x81, 126, 0}); ok {
		t.Fatal("short 126")
	}
	if _, ok := decodeFrame([]byte{0x81, 0x80 | 1, 1, 2}); ok {
		t.Fatal("short mask")
	}
	if _, ok := decodeFrame([]byte{0x81, 0x80 | 3, 1, 2, 3, 4, 'a'}); ok {
		t.Fatal("short masked payload")
	}
}

type badHijacker struct{ h http.Header }

func (b *badHijacker) Header() http.Header {
	if b.h == nil {
		b.h = http.Header{}
	}
	return b.h
}
func (b *badHijacker) Write([]byte) (int, error) { return 0, nil }
func (b *badHijacker) WriteHeader(int)           {}
func (b *badHijacker) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, io.ErrClosedPipe
}

func TestWSHijackError(t *testing.T) {
	s, _, _, _ := newTestServer(t)
	req := httptest.NewRequest("GET", "/ws", nil)
	req.Header.Set("Sec-WebSocket-Key", "x")
	s.handleWS(&badHijacker{}, req)
}

func TestWSInvalidFrames(t *testing.T) {
	s, _, _, _ := newTestServer(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	s.addr = addr
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)
	time.Sleep(100 * time.Millisecond)
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	c.Write([]byte("GET /ws HTTP/1.1" + crlf() + "Host: x" + crlf() + "Upgrade: websocket" + crlf() + "Connection: Upgrade" + crlf() + "Sec-WebSocket-Key: " + key + crlf() + "Sec-WebSocket-Version: 13" + crlf() + crlf()))
	for {
		h, err := br.ReadString(10)
		if err != nil || strings.TrimSpace(h) == "" {
			break
		}
	}
	_ = readServerFrame(t, br)
	// binary frame (decodeFrame continue)
	c.Write([]byte{0x82, 0x03, 'a', 'b', 'c'})
	time.Sleep(50 * time.Millisecond)
	// text non-JSON (json unmarshal continue)
	c.Write([]byte{0x81, 0x03, 'x', 'y', 'z'})
	time.Sleep(100 * time.Millisecond)
	c.Close()
	time.Sleep(50 * time.Millisecond)
}
