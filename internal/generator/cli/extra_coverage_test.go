package cli

import (
	"bytes"
	"testing"
)

func TestInternalCLIExtraCoverage(t *testing.T) {
	var out, errOut bytes.Buffer
	r := New(&out, &errOut)
	if code := r.Run([]string{"map", "--help"}); code != 0 {
		t.Fatalf("help branch")
	}
	if code := r.Run([]string{"map", "--"}); code != 2 {
		t.Fatalf("parse error branch=%d", code)
	}
	fixture := "/Users/user_laptop/Workspace/ats-co-driver-golang/assets/golden/fixtures/mini-map/parser"
	if code := r.Run([]string{"map", "--input", fixture, "--output", t.TempDir()}); code != 0 {
		t.Fatalf("success=%d err=%s", code, errOut.String())
	}
}
