package web

import (
	"testing"
)

// REQ: REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Methods(t *testing.T) {
	rr := doStatic(t, "HEAD", "/")
	if rr.Code != 200 {
		t.Fatalf("HEAD / status=%d want 200", rr.Code)
	}
	if rr.Body.Len() != 0 {
		t.Fatalf("HEAD / body len=%d want 0", rr.Body.Len())
	}
	for _, method := range []string{"POST", "PUT", "DELETE"} {
		rr := doStatic(t, method, "/")
		if rr.Code == 405 {
			t.Fatalf("%s / returned 405; P1 static handler has no method dispatch", method)
		}
	}
}
