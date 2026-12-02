package dashboard

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func serveStatic(h http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestNewStaticDirOverrides(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>dir-index</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	mapDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(mapDir, "maplibre-gl.js"), []byte("maplibre"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := NewStatic(StaticConfig{WebDir: webDir, MaplibreDir: mapDir})
	if rec := serveStatic(h, http.MethodGet, "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "dir-index") {
		t.Fatalf("web dir index: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec := serveStatic(h, http.MethodGet, "/app.js"); rec.Code != 200 {
		t.Fatalf("web dir asset: code=%d", rec.Code)
	}
	if rec := serveStatic(h, http.MethodGet, "/maplibre/maplibre-gl.js"); rec.Code != 200 || rec.Body.String() != "maplibre" {
		t.Fatalf("maplibre dir asset: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestStaticHandlerBranches(t *testing.T) {
	webFS := fstest.MapFS{
		"index.html":   &fstest.MapFile{Data: []byte("<html>idx</html>")},
		"app.js":       &fstest.MapFile{Data: []byte("js")},
		"setup.html":   &fstest.MapFile{Data: []byte("setup")},
		"connect.html": &fstest.MapFile{Data: []byte("connect")},
	}
	mapFS := fstest.MapFS{"maplibre-gl.js": &fstest.MapFile{Data: []byte("map")}}
	h := NewStatic(StaticConfig{WebFS: webFS, MaplibreFS: mapFS})

	// Empty URL path falls back to "/".
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.Path = ""
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "idx") {
		t.Fatalf("empty path: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// Non-GET/HEAD falls through to 404.
	if rec := serveStatic(h, http.MethodPost, "/"); rec.Code != http.StatusNotFound {
		t.Fatalf("POST: code=%d", rec.Code)
	}

	// HEAD json endpoint has headers but no body.
	rec = serveStatic(h, http.MethodHead, "/api/meta")
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") == "" {
		t.Fatalf("HEAD /api/meta: code=%d len=%d", rec.Code, rec.Body.Len())
	}
	if rec := serveStatic(h, http.MethodGet, "/api/meta"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "mapMPerGameM") {
		t.Fatalf("GET /api/meta: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec := serveStatic(h, http.MethodGet, "/api/connect"); rec.Code != 200 {
		t.Fatalf("GET /api/connect: code=%d", rec.Code)
	}
	for _, p := range []string{"/connect", "/connect/", "/setup", "/setup/"} {
		if rec := serveStatic(h, http.MethodGet, p); rec.Code != 200 {
			t.Fatalf("%s: code=%d", p, rec.Code)
		}
	}
	if rec := serveStatic(h, http.MethodGet, "/app.js"); rec.Code != 200 || rec.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("/app.js: code=%d ctype=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := serveStatic(h, http.MethodGet, "/missing.html"); rec.Code != http.StatusNotFound {
		t.Fatalf("missing: code=%d", rec.Code)
	}
	if rec := serveStatic(h, http.MethodGet, "/maplibre/maplibre-gl.js"); rec.Code != 200 {
		t.Fatalf("maplibre: code=%d", rec.Code)
	}
	if rec := serveStatic(h, http.MethodGet, "/maplibre/nope.js"); rec.Code != http.StatusNotFound {
		t.Fatalf("maplibre missing: code=%d", rec.Code)
	}

	// Traversal and bad escapes.
	for _, p := range []string{"/../etc/passwd", "/a\\b", "/a\x00b"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.Path = p
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("traversal %q: code=%d", p, rec.Code)
		}
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.Path = "%zz"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("bad escape: code=%d", rec.Code)
	}
}

func TestStaticServeFSAndSpriteBranches(t *testing.T) {
	sh := NewStatic(StaticConfig{WebFS: fstest.MapFS{}, MaplibreFS: fstest.MapFS{}}).(*staticHandler)

	// serveWeb with empty name defaults to index.html.
	rec := httptest.NewRecorder()
	sh.serveWeb(rec, httptest.NewRequest(http.MethodGet, "/", nil), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("serveWeb empty name: code=%d", rec.Code)
	}

	// Invalid asset names are rejected before touching the FS.
	for _, name := range []string{"", "/abs", "a\x00b", "a/../b", ".", "..", "a/./b"} {
		rec := httptest.NewRecorder()
		sh.serveFS(rec, httptest.NewRequest(http.MethodGet, "/", nil), fstest.MapFS{}, name)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("invalid asset %q: code=%d", name, rec.Code)
		}
	}

	// Stat errors and read errors.
	rec = httptest.NewRecorder()
	sh.serveFS(rec, httptest.NewRequest(http.MethodGet, "/", nil), errFS{}, "x.js")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("stat error: code=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	sh.serveFS(rec, httptest.NewRequest(http.MethodGet, "/", nil), badReadFS{}, "x.js")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("read error: code=%d", rec.Code)
	}

	// Sprites: unavailable without a dir, then files from a temp dir.
	emptySprite := NewStatic(StaticConfig{WebFS: fstest.MapFS{}, MaplibreFS: fstest.MapFS{}})
	if rec := serveStatic(emptySprite, http.MethodGet, "/sprites.json"); rec.Code != http.StatusNotFound {
		t.Fatalf("sprites without dir: code=%d", rec.Code)
	}
	spriteDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(spriteDir, "sprites.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spriteDir, "sprites.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(spriteDir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	spriteHandler := NewStatic(StaticConfig{WebFS: fstest.MapFS{}, MaplibreFS: fstest.MapFS{}, SpriteDir: spriteDir})
	if rec := serveStatic(spriteHandler, http.MethodGet, "/sprites.json"); rec.Code != 200 || rec.Body.String() != "{}" {
		t.Fatalf("sprites.json: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec := serveStatic(spriteHandler, http.MethodGet, "/sprites.png"); rec.Code != 200 {
		t.Fatalf("sprites.png: code=%d", rec.Code)
	}
	if rec := serveStatic(spriteHandler, http.MethodGet, "/sprites.json?x=1"); rec.Code != 200 {
		t.Fatalf("sprites.json query: code=%d", rec.Code)
	}
	shSprite := spriteHandler.(*staticHandler)
	rec = httptest.NewRecorder()
	shSprite.serveSprite(rec, httptest.NewRequest(http.MethodGet, "/", nil), "sub")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sprite dir entry: code=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	shSprite.serveSprite(rec, httptest.NewRequest(http.MethodGet, "/", nil), "nope.png")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sprite missing: code=%d", rec.Code)
	}
	unreadable := filepath.Join(spriteDir, "secret.json")
	if err := os.WriteFile(unreadable, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		rec = httptest.NewRecorder()
		shSprite.serveSprite(rec, httptest.NewRequest(http.MethodGet, "/", nil), "secret.json")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("sprite unreadable: code=%d", rec.Code)
		}
	}
}

type errFS struct{}

func (errFS) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

type badReadFS struct{}

func (badReadFS) Open(string) (fs.File, error) { return badFile{}, nil }

type badFile struct{}

func (badFile) Stat() (fs.FileInfo, error) { return fakeFileInfo{}, nil }
func (badFile) Read([]byte) (int, error)   { return 0, errors.New("read failed") }
func (badFile) Close() error               { return nil }

type fakeFileInfo struct{}

func (fakeFileInfo) Name() string       { return "x.js" }
func (fakeFileInfo) Size() int64        { return 1 }
func (fakeFileInfo) Mode() fs.FileMode  { return 0o644 }
func (fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (fakeFileInfo) IsDir() bool        { return false }
func (fakeFileInfo) Sys() any           { return nil }

func TestContentTypeFor(t *testing.T) {
	cases := map[string]string{
		"a.html":        "text/html; charset=utf-8",
		"a.htm":         "text/html; charset=utf-8",
		"a.js":          "text/javascript; charset=utf-8",
		"a.mjs":         "text/javascript; charset=utf-8",
		"a.css":         "text/css",
		"a.json":        "application/json",
		"a.webmanifest": "application/manifest+json",
		"a.svg":         "image/svg+xml",
		"a.png":         "image/png",
		"a.txt":         "text/plain; charset=utf-8",
		"a.bin":         "application/octet-stream",
	}
	for name, want := range cases {
		if got := contentTypeFor(name); got != want {
			t.Fatalf("contentTypeFor(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestWriteHelpers(t *testing.T) {
	// writeJSON marshal failure.
	rec := httptest.NewRecorder()
	writeJSON(rec, httptest.NewRequest(http.MethodGet, "/", nil), make(chan int))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("writeJSON marshal error: code=%d", rec.Code)
	}
	// writeJSON HEAD returns without body.
	rec = httptest.NewRecorder()
	writeJSON(rec, httptest.NewRequest(http.MethodHead, "/", nil), map[string]any{"a": 1})
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") == "" {
		t.Fatalf("writeJSON HEAD: code=%d len=%d", rec.Code, rec.Body.Len())
	}
	// writeBytes without content type.
	rec = httptest.NewRecorder()
	writeBytes(rec, httptest.NewRequest(http.MethodGet, "/", nil), "", []byte("x"), false)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "" || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("writeBytes no-ctype: code=%d ctype=%q cache=%q", rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Cache-Control"))
	}
	// writeBytes HEAD.
	rec = httptest.NewRecorder()
	writeBytes(rec, httptest.NewRequest(http.MethodHead, "/", nil), "text/plain", []byte("x"), true)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("writeBytes HEAD: code=%d len=%d", rec.Code, rec.Body.Len())
	}
	// writeNotFound HEAD.
	rec = httptest.NewRecorder()
	writeNotFound(rec, httptest.NewRequest(http.MethodHead, "/", nil))
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("writeNotFound HEAD: code=%d len=%d", rec.Code, rec.Body.Len())
	}
	// intToString(0).
	if got := intToString(0); got != "0" {
		t.Fatalf("intToString(0) = %q", got)
	}
	if got := intToString(12345); got != "12345" {
		t.Fatalf("intToString(12345) = %q", got)
	}
}

func TestContainsTraversalAndValidAssetName(t *testing.T) {
	if !containsTraversal("a/../b") || !containsTraversal("a\\b") || !containsTraversal("a\x00b") {
		t.Fatal("containsTraversal missed a case")
	}
	if containsTraversal("a/b/c") || containsTraversal("") {
		t.Fatal("containsTraversal false positive")
	}
	if validAssetName("..") || validAssetName(".") || validAssetName("") || validAssetName("/a") || validAssetName("a\x00") || validAssetName("a/../b") {
		t.Fatal("validAssetName accepted bad name")
	}
	if !validAssetName("a/b.js") {
		t.Fatal("validAssetName rejected good name")
	}
}

var _ = io.EOF
