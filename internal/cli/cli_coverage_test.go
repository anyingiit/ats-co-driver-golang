//go:build !windows

package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

func captureDeps() (Deps, *bytes.Buffer, *bytes.Buffer) {
	out := &bytes.Buffer{}
	errb := &bytes.Buffer{}
	return Deps{Version: "1.0.4", Stdout: out, Stderr: errb}, out, errb
}

func TestParseMatrix(t *testing.T) {
	cases := []struct {
		args    []string
		command string
		wantErr bool
		check   func(Parsed) bool
	}{
		{nil, "launcher", false, func(p Parsed) bool { return len(p.Flags) == 0 }},
		{[]string{"--help"}, "launcher", false, func(p Parsed) bool { return p.Help }},
		{[]string{"-h", "server"}, "server", false, func(p Parsed) bool { return p.Help }},
		{[]string{"--version"}, "launcher", false, func(p Parsed) bool { return p.Version }},
		{[]string{"version"}, "version", false, nil},
		{[]string{"help"}, "help", false, nil},
		{[]string{"launcher"}, "launcher", false, nil},
		{[]string{"--port=9000", "--headless", "launcher"}, "launcher", false, func(p Parsed) bool { return p.Flags["port"] == "9000" && p.Flags["headless"] == "1" }},
		{[]string{"--legacy-launcher"}, "launcher", false, func(p Parsed) bool { return p.Flags["legacy-launcher"] == "1" }},
		{[]string{"--legacy-launcher", "launcher"}, "launcher", false, func(p Parsed) bool { return p.Flags["legacy-launcher"] == "1" }},
		{[]string{"--home", "/tmp/x", "--data-dir=/tmp/y", "launcher"}, "launcher", false, func(p Parsed) bool { return p.Flags["home"] == "/tmp/x" && p.Flags["data-dir"] == "/tmp/y" }},
		{[]string{"--flag"}, "launcher", false, func(p Parsed) bool { return p.Flags["flag"] == "" }},
		{[]string{"--flag", "--other", "server"}, "launcher", false, func(p Parsed) bool { return p.Flags["flag"] == "" && p.Flags["other"] == "server" }},
		{[]string{"tools", "parser", "-i", "x"}, "tools", false, func(p Parsed) bool { return p.Tool == "parser" && len(p.Args) == 2 }},
		{[]string{"tools"}, "", true, nil},
		{[]string{"bogus"}, "", true, nil},
		{[]string{"--", "launcher"}, "", true, nil},
	}
	for _, tc := range cases {
		p, err := Parse(tc.args)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("args %v: expected error", tc.args)
			}
			continue
		}
		if err != nil {
			t.Fatalf("args %v: %v", tc.args, err)
		}
		if p.Command != tc.command {
			t.Fatalf("args %v: command %q != %q", tc.args, p.Command, tc.command)
		}
		if tc.check != nil && !tc.check(p) {
			t.Fatalf("args %v: parsed %+v", tc.args, p)
		}
	}
}

func TestHelpText(t *testing.T) {
	help := HelpText()
	// The default entry point is the single switch, and the pre-supervisor
	// flow stays reachable through the explicit escape hatch (ADR-037).
	for _, want := range []string{
		"launcher", "launcher (default)", "supervise", "--legacy-launcher",
		"server", "tools parser|generator", "version", "help", "Usage: ats-co-driver",
		"close the window/terminal to stop",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help text %q missing %q", help, want)
		}
	}
}

func TestIndexByte(t *testing.T) {
	if indexByte("a=b", '=') != 1 {
		t.Fatal("found")
	}
	if indexByte("abc", '=') != -1 {
		t.Fatal("not found")
	}
}

func TestMainDispatch(t *testing.T) {
	deps, out, errb := captureDeps()
	if code := Main(context.Background(), []string{"--help"}, deps); code != 0 || !strings.Contains(out.String(), "Usage") {
		t.Fatalf("help: %d %q", code, out.String())
	}
	deps, out, _ = captureDeps()
	if code := Main(context.Background(), []string{"version"}, deps); code != 0 || !strings.Contains(out.String(), "1.0.4") {
		t.Fatalf("version: %d", code)
	}
	deps, out, _ = captureDeps()
	if code := Main(context.Background(), []string{"help"}, deps); code != 0 || !strings.Contains(out.String(), "Usage") {
		t.Fatalf("help cmd: %d", code)
	}
	deps, _, errb = captureDeps()
	if code := Main(context.Background(), []string{"bogus"}, deps); code != 1 || errb.Len() == 0 {
		t.Fatalf("parse error: %d %q", code, errb.String())
	}

	deps, _, errb = captureDeps()
	if code := Main(context.Background(), []string{"launcher"}, deps); code != 1 {
		t.Fatalf("nil launcher: %d", code)
	}
	deps, _, _ = captureDeps()
	deps.RunLauncher = func(context.Context, Parsed) (int, error) { return 7, nil }
	if code := Main(context.Background(), []string{"launcher"}, deps); code != 7 {
		t.Fatalf("launcher code: %d", code)
	}
	deps, _, errb = captureDeps()
	deps.RunLauncher = func(context.Context, Parsed) (int, error) { return 2, errors.New("boom") }
	if code := Main(context.Background(), []string{"launcher"}, deps); code != 1 || !strings.Contains(errb.String(), "boom") {
		t.Fatalf("launcher err: %d %q", code, errb.String())
	}

	deps, _, _ = captureDeps()
	if code := Main(context.Background(), []string{"server"}, deps); code != 1 {
		t.Fatalf("nil server: %d", code)
	}
	deps, _, _ = captureDeps()
	deps.RunServer = func(context.Context, Parsed) (int, error) { return 3, nil }
	if code := Main(context.Background(), []string{"server"}, deps); code != 3 {
		t.Fatalf("server code: %d", code)
	}
	deps, _, _ = captureDeps()
	if code := Main(context.Background(), []string{"supervise"}, deps); code != 1 {
		t.Fatalf("nil supervise: %d", code)
	}
	deps, _, _ = captureDeps()
	deps.RunSupervise = func(context.Context, Parsed) (int, error) { return 5, nil }
	if code := Main(context.Background(), []string{"supervise"}, deps); code != 5 {
		t.Fatalf("supervise code: %d", code)
	}
	deps, _, errb = captureDeps()
	deps.RunSupervise = func(context.Context, Parsed) (int, error) { return 6, errors.New("supervise boom") }
	if code := Main(context.Background(), []string{"supervise"}, deps); code != 1 || !strings.Contains(errb.String(), "supervise boom") {
		t.Fatalf("supervise err: %d %q", code, errb.String())
	}
	deps, _, _ = captureDeps()
	if code := Main(context.Background(), []string{"tools", "parser"}, deps); code != 1 {
		t.Fatalf("nil tools: %d", code)
	}
	deps, _, _ = captureDeps()
	deps.RunTools = func(context.Context, Parsed) (int, error) { return 4, nil }
	if code := Main(context.Background(), []string{"tools", "parser"}, deps); code != 4 {
		t.Fatalf("tools code: %d", code)
	}
}

func TestMainPanicRecovered(t *testing.T) {
	deps, _, errb := captureDeps()
	deps.RunLauncher = func(context.Context, Parsed) (int, error) { panic("kaboom") }
	if code := Main(context.Background(), []string{"launcher"}, deps); code != 1 || !strings.Contains(errb.String(), "panic") {
		t.Fatalf("panic: %d %q", code, errb.String())
	}
}

func TestParsePort(t *testing.T) {
	env := func(v string) func(string) string { return func(string) string { return v } }
	if p, err := ParsePort(nil, env("")); err != nil || p != 8080 {
		t.Fatalf("default: %d %v", p, err)
	}
	if p, err := ParsePort(map[string]string{"port": "9000"}, env("")); err != nil || p != 9000 {
		t.Fatalf("valid: %d %v", p, err)
	}
	for _, v := range []string{"abc", "-1", "70000"} {
		if _, err := ParsePort(map[string]string{"port": v}, env("")); err == nil {
			t.Fatalf("invalid %q accepted", v)
		}
	}
	if _, err := ParsePort(map[string]string{"port": "0"}, env("")); err == nil {
		t.Fatal("port 0 without TEST_MODE accepted")
	}
	if p, err := ParsePort(map[string]string{"port": "0"}, env("1")); err != nil || p != -1 {
		t.Fatalf("port 0 test mode: %d %v", p, err)
	}
}

func TestRunWithSignalsNormal(t *testing.T) {
	var out bytes.Buffer
	if code := RunWithSignals([]string{"--version"}, Deps{Version: "1.0.4", Stdout: &out}); code != 0 || !strings.Contains(out.String(), "1.0.4") {
		t.Fatalf("normal: %d", code)
	}
}

func runSignalTest(t *testing.T, sig os.Signal) {
	t.Helper()
	started := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		code := RunWithSignals([]string{"launcher"}, Deps{
			Version: "1.0.4",
			RunLauncher: func(ctx context.Context, _ Parsed) (int, error) {
				close(started)
				<-ctx.Done()
				return 0, nil
			},
		})
		done <- code
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("launcher did not start")
	}
	time.Sleep(20 * time.Millisecond)
	if err := syscall.Kill(os.Getpid(), sig.(syscall.Signal)); err != nil {
		t.Fatalf("kill: %v", err)
	}
	select {
	case code := <-done:
		if code != 130 {
			t.Fatalf("signal %v: code %d", sig, code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("signal run did not return")
	}
}

func TestRunWithSignalsSIGTERM(t *testing.T) {
	runSignalTest(t, syscall.SIGTERM)
}

func TestRunWithSignalsSIGINT(t *testing.T) {
	runSignalTest(t, os.Interrupt)
}
