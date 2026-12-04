//go:build darwin && cgo

package sys

import "testing"

func TestCSessionToken(t *testing.T) {
	sess := &cSession{}
	// nativeSessionToken is the marker that lets *cSession satisfy nativeSession.
	var marker nativeSession = sess
	if got := marker.nativeSessionToken(); got != "screencapturekit" {
		t.Fatalf("token = %q", got)
	}
	if marker != nativeSession(sess) {
		t.Fatal("cSession must satisfy nativeSession")
	}
	if sess.ptr != nil {
		t.Fatal("zero cSession must hold a nil native pointer")
	}
}
