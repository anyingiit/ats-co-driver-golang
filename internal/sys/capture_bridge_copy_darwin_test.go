//go:build darwin && cgo

package sys

import "testing"

// TestCgoCopyBytesDrivesNativeCopy checks the C.GoBytes path through the tag-gated probe. Without
// the codriver_cgoprobe tag the probe is nil and the test skips; the gate builds with the tag so
// the statement is covered on a headless host (no Screen Recording permission needed).
func TestCgoCopyBytesDrivesNativeCopy(t *testing.T) {
	if testCgoCopyBytesProbe == nil {
		t.Skip("built without -tags codriver_cgoprobe")
	}
	got := testCgoCopyBytesProbe(16)
	if len(got) != 16 {
		t.Fatalf("len = %d want 16", len(got))
	}
	for i, b := range got {
		if b != byte(i+1) {
			t.Fatalf("byte[%d] = %d want %d", i, b, i+1)
		}
	}
	if out := testCgoCopyBytesProbe(0); len(out) != 0 {
		t.Fatalf("zero-length = %v", out)
	}
}
