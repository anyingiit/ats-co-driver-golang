package web

import (
	"bytes"
	"testing"

	"ats-co-driver/internal/assets"
)

// REQ: REQ-WEB-004,REQ-WEB-001,REQ-WEB-002
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Root(t *testing.T) {
	if err := assets.Verify(); err != nil {
		t.Fatalf("embedded assets registry: %v", err)
	}
	rr := doStatic(t, "GET", "/")
	if rr.Code != 200 {
		t.Fatalf("GET / status=%d want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	assertHeader(t, rr.Header(), "Content-Type", "text/html; charset=utf-8")
	assertNoCache(t, rr.Header())
	want := sealedWebBytes(t, "index.html")
	if !bytes.Equal(rr.Body.Bytes(), want) {
		t.Fatalf("GET / body differs from sealed index.html: got %d bytes want %d", rr.Body.Len(), len(want))
	}
	if got := rr.Body.String(); !bytes.Contains([]byte(got), []byte("id=\"app\"")) || !bytes.Contains([]byte(got), []byte("id=\"map\"")) {
		t.Fatal("index.html missing required app/map DOM ids")
	}
}
