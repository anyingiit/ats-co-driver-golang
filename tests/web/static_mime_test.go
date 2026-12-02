package web

import (
	"testing"
)

// REQ: REQ-UIAPI-026,REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_MIME(t *testing.T) {
	cases := []struct{ path, want string }{
		{"/", "text/html; charset=utf-8"},
		{"/connect", "text/html; charset=utf-8"},
		{"/setup", "text/html; charset=utf-8"},
		{"/app.js", "text/javascript; charset=utf-8"},
		{"/app.css", "text/css"},
		{"/manifest.webmanifest", "application/manifest+json"},
		{"/icon.svg", "image/svg+xml"},
		{"/maplibre/maplibre-gl.js", "text/javascript; charset=utf-8"},
		{"/maplibre/maplibre-gl.css", "text/css"},
	}
	for _, tc := range cases {
		rr := doStatic(t, "GET", tc.path)
		if rr.Code != 200 {
			t.Fatalf("GET %s status=%d", tc.path, rr.Code)
		}
		assertHeader(t, rr.Header(), "Content-Type", tc.want)
	}
	if rr := doStatic(t, "GET", "/nope.bin"); rr.Code != 404 {
		t.Fatalf("unknown file status=%d want 404", rr.Code)
	}
}
