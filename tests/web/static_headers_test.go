package web

import (
	"testing"
)

// REQ: REQ-UIAPI-027,REQ-UIAPI-140
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_CacheHeaders(t *testing.T) {
	for _, path := range []string{"/", "/connect", "/setup", "/app.js", "/app.css", "/maplibre/maplibre-gl.js"} {
		rr := doStatic(t, "GET", path)
		if rr.Code != 200 {
			t.Fatalf("GET %s status=%d", path, rr.Code)
		}
		assertNoCache(t, rr.Header())
	}
	// JSON endpoints must not inherit the static no-cache header.
	for _, path := range []string{"/api/meta", "/api/connect"} {
		rr := doStatic(t, "GET", path)
		if rr.Code != 200 {
			t.Fatalf("GET %s status=%d", path, rr.Code)
		}
		assertHeader(t, rr.Header(), "Content-Type", "application/json")
		if got := rr.Header().Get("Cache-Control"); got != "" {
			t.Fatalf("GET %s Cache-Control=%q, want empty", path, got)
		}
	}
}
