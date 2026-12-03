package cli

import "testing"

func TestExpandHome(t *testing.T) {
	cases := []struct {
		path, home, want string
	}{
		{"~", "/home/u", "/home/u"},
		{"~/games", "/home/u", "/home/u/games"},
		{"/abs/path", "/home/u", "/abs/path"},
		{"~other", "/home/u", "~other"},
		{"~\\games", "/home/u", "/home/u\\games"},
		{"~/games", "", "~/games"},
		{"", "/home/u", ""},
	}
	for _, c := range cases {
		if got := ExpandHome(c.path, c.home); got != c.want {
			t.Fatalf("ExpandHome(%q, %q) = %q want %q", c.path, c.home, got, c.want)
		}
	}
}

func TestParseOptionsAndExitCode(t *testing.T) {
	opts, errs := ParseOptions([]string{"-i", "in", "-o", "out"})
	if len(errs) != 0 || opts.InputDir != "in" || opts.OutputDir != "out" || opts.Mode != ModeAll || !opts.IncludeDlc {
		t.Fatalf("defaults: %+v %v", opts, errs)
	}
	opts, errs = ParseOptions([]string{"-i", "in", "-o", "out", "-m", "defs", "--no-includeDlc", "--dryRun"})
	if len(errs) != 0 || opts.Mode != ModeDefs || opts.IncludeDlc || !opts.DryRun {
		t.Fatalf("defs: %+v %v", opts, errs)
	}
	if _, errs := ParseOptions(nil); len(errs) == 0 || ExitCode(errs) != 1 {
		t.Fatalf("missing required: %v", errs)
	}
	if ExitCode(nil) != 0 {
		t.Fatal("exit code")
	}
}
