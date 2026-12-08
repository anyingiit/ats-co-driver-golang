package main

import (
	"context"
	"testing"
	"time"

	"ats-co-driver/internal/cli"
)

func TestCmdHelpersCoverage(t *testing.T) {
	t.Setenv("CODRIVER_HOME", "/tmp/codriver-test-home")
	if got := defaultHome(); got != "/tmp/codriver-test-home" {
		t.Fatalf("home %q", got)
	}
	if got := envOr("CODRIVER_NOPE_X", "def"); got != "def" {
		t.Fatal(got)
	}
	if got := flagOr(cli.Parsed{Flags: map[string]string{"port": "9"}}, "port", "1"); got != "9" {
		t.Fatal(got)
	}
	if p, err := freePort(); err != nil || p == 0 {
		t.Fatalf("free port %d %v", p, err)
	}
}

func TestRunToolsCoverage(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		p    cli.Parsed
		code int
	}{
		{cli.Parsed{Tool: "parser", Args: []string{"--help"}}, 0},
		{cli.Parsed{Tool: "parser", Args: []string{"-i", "x"}}, 1},
		// Real pipeline now reports a missing input directory (exit 1); the old
		// "pipeline integration pending" stub returned 2.
		{cli.Parsed{Tool: "parser", Args: []string{"-i", "x", "-o", "y"}}, 1},
		{cli.Parsed{Tool: "generator", Args: []string{"--help"}}, 0},
		{cli.Parsed{Tool: "bogus"}, 2},
	}
	for _, c := range cases {
		code, err := runTools(ctx, c.p)
		if err != nil || code != c.code {
			t.Fatalf("tool %q: code=%d want %d err=%v", c.p.Tool, code, c.code, err)
		}
	}
}

func TestRunServerCoverage(t *testing.T) {
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "bad"}}); code != 2 || err == nil {
		t.Fatalf("bad port code=%d err=%v", code, err)
	}
	t.Setenv("CODRIVER_TEST_MODE", "")
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "0"}}); code != 2 || err == nil {
		t.Fatalf("port0 guard code=%d err=%v", code, err)
	}
}

func TestRunLauncherSetupCoverage(t *testing.T) {
	// Isolate the platform home (Steam lookup) and skip browser/plugin side
	// effects: the launcher flow must wait for a game dir and stop cleanly.
	// Since ADR-037 the no-arg entry point is the supervisor, so this legacy
	// flow test opts in explicitly with --legacy-launcher.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	t.Setenv("CODRIVER_NO_PLUGIN", "1")
	ctx, cancel := context.WithCancel(context.Background())
	code := make(chan int, 1)
	go func() {
		c, _ := runLauncher(ctx, cli.Parsed{Flags: map[string]string{"port": "0", "home": t.TempDir(), "legacy-launcher": "1"}})
		code <- c
	}()
	cancel()
	select {
	case c := <-code:
		if c != 0 {
			t.Fatalf("launcher exit %d", c)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("launcher did not stop")
	}
}
