package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// runServerREQ runs the P4-W6 real assertions for one REQ. The P3 case names are
// preserved as subtests; each case exercises the component suite selected by the
// REQ range (see suites_test.go). Golden references are validated first.
func runServerREQ(t *testing.T, reqID string, goldenIDs, cases []string) {
	t.Helper()
	for _, gid := range goldenIDs {
		apptest.ResolveServerGolden(t, gid)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			serverSuite(t, reqID, name)
		})
	}
}
