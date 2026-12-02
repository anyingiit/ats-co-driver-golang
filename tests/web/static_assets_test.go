package web

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/server/dashboard"
)

// REQ: REQ-WEB-004,REQ-WEB-002,REQ-WEB-005,REQ-WEB-008
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Assets(t *testing.T) {
	cases := []struct {
		path string
		file string
		ct   string
	}{
		{"/app.js", "app.js", "text/javascript; charset=utf-8"},
		{"/widgets.js", "widgets.js", "text/javascript; charset=utf-8"},
		{"/demo.js", "demo.js", "text/javascript; charset=utf-8"},
		{"/app.css", "app.css", "text/css"},
		{"/icon.svg", "icon.svg", "image/svg+xml"},
		{"/manifest.webmanifest", "manifest.webmanifest", "application/manifest+json"},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			rr := doStatic(t, "GET", tc.path)
			if rr.Code != 200 {
				t.Fatalf("GET %s status=%d", tc.path, rr.Code)
			}
			assertHeader(t, rr.Header(), "Content-Type", tc.ct)
			assertNoCache(t, rr.Header())
			if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, tc.file)) {
				t.Fatalf("GET %s body differs from sealed %s", tc.path, tc.file)
			}
		})
	}
}

// REQ: REQ-WEB-008,REQ-WEB-014
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Maplibre(t *testing.T) {
	for _, tc := range []struct{ path, ct string }{
		{"/maplibre/maplibre-gl.js", "text/javascript; charset=utf-8"},
		{"/maplibre/maplibre-gl.css", "text/css"},
	} {
		rr := doStatic(t, "GET", tc.path)
		if rr.Code != 200 {
			t.Fatalf("GET %s status=%d", tc.path, rr.Code)
		}
		assertHeader(t, rr.Header(), "Content-Type", tc.ct)
		assertNoCache(t, rr.Header())
		rel := filepath.Base(tc.path)
		b, err := os.ReadFile(filepath.Join(webRepoRoot(t), "assets", "maplibre", rel))
		if err != nil {
			t.Fatalf("read sealed maplibre/%s: %v", rel, err)
		}
		if !bytes.Equal(rr.Body.Bytes(), b) {
			t.Fatalf("GET %s body differs from sealed maplibre/%s", tc.path, rel)
		}
	}
}

// REQ: REQ-UIAPI-024,REQ-WEB-013
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Sprites(t *testing.T) {
	dir := t.TempDir()
	jsonBody := []byte("{\"gas_ico\":{\"x\":0,\"y\":0,\"width\":32,\"height\":32,\"pixelRatio\":2}}")
	pngBody := []byte("\x89PNG\r\n\x1a\n")
	if err := os.WriteFile(filepath.Join(dir, "sprites.json"), jsonBody, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.png"), pngBody, 0o600); err != nil {
		t.Fatal(err)
	}
	h := dashboard.NewStatic(dashboard.StaticConfig{SpriteDir: dir})
	for _, tc := range []struct {
		path string
		ct   string
		want []byte
	}{
		{"/sprites.json", "application/json", jsonBody},
		{"/sprites.png", "image/png", pngBody},
	} {
		rr := doStaticHandler(t, h, "GET", tc.path)
		if rr.Code != 200 {
			t.Fatalf("GET %s status=%d want 200", tc.path, rr.Code)
		}
		assertHeader(t, rr.Header(), "Content-Type", tc.ct)
		if !bytes.Equal(rr.Body.Bytes(), tc.want) {
			t.Fatalf("GET %s body mismatch", tc.path)
		}
	}
	// Missing sprites dir must degrade to 404, not 500.
	rr := doStatic(t, "GET", "/sprites.json")
	if rr.Code != 404 {
		t.Fatalf("sprites without SpriteDir status=%d want 404", rr.Code)
	}
}
