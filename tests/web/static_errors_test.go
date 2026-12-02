package web

import (
	"strings"
	"testing"
)

// REQ: REQ-UIAPI-026,REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Unknown404(t *testing.T) {
	for _, path := range []string{"/nope", "/nope.js", "/api/nope", "/maplibre/nope.js"} {
		rr := doStatic(t, "GET", path)
		if rr.Code != 404 {
			t.Fatalf("GET %s status=%d want 404", path, rr.Code)
		}
		if strings.Contains(rr.Body.String(), "secret") {
			t.Fatalf("GET %s leaked secret content", path)
		}
	}
}

// REQ: REQ-UIAPI-026,REQ-UIAPI-131
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Traversal403(t *testing.T) {
	for _, path := range []string{"/../secret", "/%2e%2e/secret", "/a/../../b"} {
		rr := doStaticRawPath(t, path)
		if rr.Code != 403 {
			t.Fatalf("GET %s status=%d want 403", path, rr.Code)
		}
		if rr.Body.Len() != 0 {
			t.Fatalf("GET %s body=%q, want empty body", path, rr.Body.String())
		}
	}
}
