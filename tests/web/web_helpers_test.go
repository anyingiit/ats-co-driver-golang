package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"ats-co-driver/internal/server/dashboard"
)

// webRepoRoot resolves the clean-room root from a tests/web source file.
func webRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// sealedWebBytes reads a file from the sealed clean-room assets/web directory.
func sealedWebBytes(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(webRepoRoot(t), "assets", "web", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read sealed web/%s: %v", rel, err)
	}
	return b
}

// newStaticHandler is the P3-PREP-WEB-01 seam under test.
func newStaticHandler() http.Handler {
	return dashboard.NewStatic(dashboard.StaticConfig{})
}

// doStatic sends a normal request through the static handler.
func doStatic(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	return doStaticHandler(t, newStaticHandler(), method, target)
}

func doStaticHandler(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// doStaticRawPath bypasses client-side URL normalisation so traversal cases
// reach the handler with the exact Path that a malicious client could send.
func doStaticRawPath(t *testing.T, targetPath string) *httptest.ResponseRecorder {
	t.Helper()
	u, err := url.Parse(targetPath)
	if err != nil {
		t.Fatalf("parse raw target %q: %v", targetPath, err)
	}
	req := &http.Request{
		Method: http.MethodGet,
		URL:    u,
		Header: make(http.Header),
	}
	rr := httptest.NewRecorder()
	newStaticHandler().ServeHTTP(rr, req)
	return rr
}

func assertNoCache(t *testing.T, h http.Header) {
	t.Helper()
	if got := h.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control=%q, want no-cache", got)
	}
}

func assertHeader(t *testing.T, h http.Header, key, want string) {
	t.Helper()
	if got := h.Get(key); got != want {
		t.Fatalf("%s=%q, want %q", key, got, want)
	}
}
