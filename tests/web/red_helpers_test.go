package web

import "testing"

// requireImpl marks a P3-Web red-baseline test whose static-handler seam
// (P3-PREP-WEB-01) is not implemented yet. P4 removes the call when it lands.
func requireImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (static handler seam pending)", id)
}
