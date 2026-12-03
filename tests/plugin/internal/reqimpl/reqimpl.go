package reqimpl

import "testing"

// RequireImpl marks a TBD-PLUG test whose implementation (P4) is not available yet.
// P3 red baseline: every skeleton test fails with this marker so the red gate can
// verify the full TBD inventory. P4 removes the call when the behaviour lands.
func RequireImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (implementation pending; see docs/refactor/phase-3-plugin-tests.md)", id)
}
