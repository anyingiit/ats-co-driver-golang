package web

import (
	"bytes"
	"testing"
)

// REQ: REQ-WEB-004,REQ-WEB-100
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Connect(t *testing.T) {
	rr := doStatic(t, "GET", "/connect")
	if rr.Code != 200 {
		t.Fatalf("GET /connect status=%d want 200", rr.Code)
	}
	assertHeader(t, rr.Header(), "Content-Type", "text/html; charset=utf-8")
	assertNoCache(t, rr.Header())
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "connect.html")) {
		t.Fatal("GET /connect body differs from sealed connect.html")
	}
	for _, id := range []string{"qr", "url", "url2", "portTxt", "gameDot", "gameTxt"} {
		if !bytes.Contains(rr.Body.Bytes(), []byte("id=\""+id+"\"")) {
			t.Fatalf("connect.html missing id=%s", id)
		}
	}
}

// REQ: REQ-WEB-004,REQ-WEB-101
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Setup(t *testing.T) {
	rr := doStatic(t, "GET", "/setup")
	if rr.Code != 200 {
		t.Fatalf("GET /setup status=%d want 200", rr.Code)
	}
	assertHeader(t, rr.Header(), "Content-Type", "text/html; charset=utf-8")
	assertNoCache(t, rr.Header())
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "setup.html")) {
		t.Fatal("GET /setup body differs from sealed setup.html")
	}
	for _, id := range []string{"steps", "err", "errText", "retry", "logs", "report", "hint", "gdir", "gbtn"} {
		if !bytes.Contains(rr.Body.Bytes(), []byte("id=\""+id+"\"")) {
			t.Fatalf("setup.html missing id=%s", id)
		}
	}
}
