package cli

import (
	"bytes"
	"testing"
)

func TestCanonicalizeShortFlags(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"graph", []string{"-c", "-d", "x"}, []string{"--check", "--demo", "x"}},
		{"map", []string{"-d", "-h", "x"}, []string{"--includeDebug", "--includeHidden", "x"}},
		{"roundabouts", []string{"-d"}, []string{"--debug"}},
		{"extra-labels", []string{"-t"}, []string{"--meta"}},
		{"other", []string{"-c", "-d"}, []string{"-c", "-d"}},
	}
	for _, c := range cases {
		got := canonicalizeArgs(c.name, c.in)
		if len(got) != len(c.want) {
			t.Fatalf("%s: %v", c.name, got)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%s: got %v want %v", c.name, got, c.want)
			}
		}
	}
}

func TestInternalCLIExtraCoverage(t *testing.T) {
	var out, errOut bytes.Buffer
	r := New(&out, &errOut)
	if code := r.Run([]string{"map", "--help"}); code != 0 {
		t.Fatalf("help branch")
	}
	if code := r.Run([]string{"map", "--"}); code != 1 {
		t.Fatalf("parse error branch=%d", code)
	}
	fixture := "/Users/user_laptop/Workspace/ats-co-driver-golang/assets/golden/fixtures/mini-map/parser"
	if code := r.Run([]string{"map", "--input", fixture, "--output", t.TempDir()}); code != 0 {
		t.Fatalf("success=%d err=%s", code, errOut.String())
	}
}
