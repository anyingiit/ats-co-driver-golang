package build

import "testing"

func TestW1eDefaultBuildConstants(t *testing.T) {
	c := DefaultBuildConstants()
	if c["module"] != "ats-co-driver" || c["binary"] != "ats-co-driver" {
		t.Fatalf("constants=%v", c)
	}
}
