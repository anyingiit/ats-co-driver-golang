package web

import (
	"bytes"
	"encoding/json"
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPWA_Manifest(t *testing.T) {
	rr := doStatic(t, "GET", "/manifest.webmanifest")
	if rr.Code != 200 {
		t.Fatalf("GET /manifest.webmanifest status=%d", rr.Code)
	}
	assertHeader(t, rr.Header(), "Content-Type", "application/manifest+json")
	assertNoCache(t, rr.Header())
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "manifest.webmanifest")) {
		t.Fatal("manifest body differs from sealed manifest.webmanifest")
	}
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("manifest JSON: %v", err)
	}
	for _, key := range []string{"name", "short_name", "start_url", "display", "orientation", "background_color", "theme_color", "icons"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("manifest missing %q", key)
		}
	}
	icons, ok := m["icons"].([]any)
	if !ok || len(icons) == 0 {
		t.Fatalf("manifest icons=%v, want non-empty array", m["icons"])
	}
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPWA_Icon(t *testing.T) {
	rr := doStatic(t, "GET", "/icon.svg")
	if rr.Code != 200 {
		t.Fatalf("GET /icon.svg status=%d", rr.Code)
	}
	assertHeader(t, rr.Header(), "Content-Type", "image/svg+xml")
	assertNoCache(t, rr.Header())
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "icon.svg")) {
		t.Fatal("icon.svg body differs from sealed icon.svg")
	}
	if !bytes.HasPrefix(bytes.TrimSpace(rr.Body.Bytes()), []byte("<svg")) {
		t.Fatal("icon.svg does not start with <svg")
	}
}
