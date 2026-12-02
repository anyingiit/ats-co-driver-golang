package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

func runSUGREQ(t *testing.T, reqID string, goldenIDs, cases []string) {
	t.Helper()
	for _, gid := range goldenIDs {
		apptest.ResolveServerGolden(t, gid)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			sugSuite(t, reqID, name)
		})
	}
}
