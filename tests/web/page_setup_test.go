package web

import (
	"bytes"
	"strings"
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_SetupStructure(t *testing.T) {
	rr := doStatic(t, "GET", "/setup")
	if rr.Code != 200 {
		t.Fatalf("GET /setup status=%d", rr.Code)
	}
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "setup.html")) {
		t.Fatal("GET /setup body differs from sealed setup.html")
	}
	body := rr.Body.String()
	wants := []string{
		"<title>ATS Co-Driver: getting ready</title>",
		"id=\"steps\"",
		"id=\"err\"",
		"id=\"errText\"",
		"id=\"retry\"",
		"id=\"logs\"",
		"id=\"report\"",
		"id=\"hint\"",
		"id=\"gdir\"",
		"id=\"gbtn\"",
	}
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Fatalf("setup.html missing %q", want)
		}
	}
}
