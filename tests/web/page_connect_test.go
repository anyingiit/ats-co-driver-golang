package web

import (
	"bytes"
	"strings"
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_ConnectStructure(t *testing.T) {
	rr := doStatic(t, "GET", "/connect")
	if rr.Code != 200 {
		t.Fatalf("GET /connect status=%d", rr.Code)
	}
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "connect.html")) {
		t.Fatal("GET /connect body differs from sealed connect.html")
	}
	body := rr.Body.String()
	wants := []string{
		"<title>ATS Co-Driver: connect your phone or tablet</title>",
		"id=\"qr\"",
		"api/qr.svg",
		"id=\"url\"",
		"id=\"url2\"",
		"id=\"portTxt\"",
		"id=\"gameDot\"",
		"id=\"gameTxt\"",
	}
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Fatalf("connect.html missing %q", want)
		}
	}
}
