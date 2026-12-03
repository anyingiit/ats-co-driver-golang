package dashboard

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/protocol"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return New(Config{Version: "test", Home: t.TempDir(), ParserDir: "../../../assets/golden/fixtures/mini-map/parser", GeoJSONPath: "../../../assets/golden/fixtures/mini-map/gen/usa-map.geojson"})
}

func TestLegacyWhitebox(t *testing.T) {
	s := newTestServer(t)
	if s.legacy == nil {
		t.Fatal("legacy nil")
	}
	l := s.legacy
	l.setConnected(true)
	l.onSettingsChanged(protocol.DefaultSettings())
	for _, raw := range []string{"bad", `{"paused":true}`, `{"game":"ats","paused":false,"ch":{"game.time":100,"truck.speed":20,"truck.fuel.amount":100,"truck.fuel.range":200,"job.cargo.damage":0.1,"truck.wear.engine":0.2,"truck.world.placement":{"pos":[-111504.5,10,8978.2],"rot":[0.159,0,0]},"local.scale":20},"cfg":{"job":{"cargo":"c"},"truck":{"fuelCapacity":900}}}`} {
		l.ingest([]byte(raw))
	}
	l.mu.Lock()
	if _, ok := l.posMessageLocked(); !ok {
		t.Fatal("pos missing")
	}
	_ = l.fuelPctLocked()
	_ = l.damageLocked()
	_ = l.clockTzLocked()
	_ = l.jobInfoLocked()
	_ = l.jobKeyLocked()
	_ = l.nearestStartNodeLocked()
	_ = l.nodeForLngLat([2]float64{-118, 35})
	_ = l.routeModeLocked()
	l.mu.Unlock()
	if _, ok := l.channelNumber("nope"); ok {
		t.Fatal("bad channel")
	}
	if _, ok := l.channelRaw("nope"); ok {
		t.Fatal("bad raw")
	}
	_ = strOr("x", map[string]any{"x": "y"})
	_ = numOr("x", map[string]any{"x": 1})
	_ = firstNonEmpty("", "b")
	_ = joinComma("a", "b")
	_ = trimFloat(1.5)
	if _, ok := l.truckLngLatLocked(); ok {
		t.Fatal("no truck")
	}
}

func TestHubWhitebox(t *testing.T) {
	h := NewHub(func() map[string]any { return protocol.Hello(map[string]any{"a": 1}, nil, nil) }, func(m map[string]any) {})
	h.Broadcast(protocol.Message("state", map[string]any{}))
	if !headerContains(http.Header{"Connection": {"Upgrade"}}, "Connection", "upgrade") || containsFold("abc", "zz") || !equalFold("ABC", "abc") {
		t.Fatal("helpers")
	}
	if len(sha1Sum("x")) != 20 {
		t.Fatal("sha1")
	}
	// bad handshake
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/ws", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad handshake=%d", rec.Code)
	}
	// frame codec over pipe
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()
	go func() { _ = (&wsClient{conn: c1}).writeFrame(0x1, []byte("hi")) }()
	if op, payload, err := readFrame(bufioReader(c2)); err != nil || op != 1 || string(payload) != "hi" {
		t.Fatalf("frame op=%d payload=%s err=%v", op, payload, err)
	}
	// real handshake via httptest
	ts := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
	defer ts.Close()
	conn, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	_, _ = conn.Write([]byte("GET /ws HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Key: " + key + "\r\nSec-WebSocket-Version: 13\r\n\r\n"))
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil || !strings.Contains(string(buf[:n]), "101") {
		t.Fatalf("handshake resp=%q err=%v", buf[:n], err)
	}
	// send a masked client text frame
	mask := []byte{1, 2, 3, 4}
	payload := []byte(`{"type":"press","key":"enter","hold":5}`)
	frame := []byte{0x81, 0x80 | byte(len(payload))}
	frame = append(frame, mask...)
	for i := range payload {
		frame = append(frame, payload[i]^mask[i%4])
	}
	_, _ = conn.Write(frame)
	time.Sleep(20 * time.Millisecond)
}

func TestAPIWhitebox(t *testing.T) {
	s := newTestServer(t)
	s.AddCity(City{Name: "Testville", Rank: 1, Capital: 0, LngLat: [2]float64{1, 2}})
	if len(s.Cities()) == 0 || len(s.VoiceSink()) != 0 {
		t.Fatal("cities")
	}
	ds := t.TempDir()
	s2 := New(Config{Version: "t", Home: t.TempDir(), SpriteDir: ds})
	h := s2.Handler()
	for _, tc := range []struct{ m, p string }{{"GET", "/api/search?q=test"}, {"DELETE", "/api/route/stop/x"}, {"POST", "/api/suggestion/dismiss"}, {"GET", "/sprites"}, {"GET", "/tiles/0/0/0.pbf"}, {"GET", "/api/connect"}} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.m, tc.p, nil))
		_ = rec.Code
	}
	if !parseIPv4Fail("999.1.1.1") {
		t.Fatal("parse ipv4")
	}
	if !isPrivateIPv4Fail("8.8.8.8") {
		t.Fatal("private ipv4")
	}
}

func parseIPv4Fail(s string) bool          { _, ok := parseIPv4(s); return !ok }
func isPrivateIPv4Fail(s string) bool      { return !isPrivateIPv4(s) }
func bufioReader(c net.Conn) *bufio.Reader { return bufio.NewReader(c) }

var _ = bytes.MinRead
var _ = json.Marshal
