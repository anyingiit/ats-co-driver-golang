package build_test

import "testing"

// requireImpl is the local P3-RED helper for WP8. It mirrors tests/requireImpl
// (the shared helper was not present in the clean-room checkout at WP8 time).
// Every test fails here until P4 implements the behaviour and removes the call.
func requireImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (P3-WP8 build/CI skeleton; see docs/refactor/reports/p3-wp8-build-ci.md)", id)
}
