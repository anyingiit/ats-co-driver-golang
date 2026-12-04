package ci

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// ---- ci-linux ----

func TestRunCILinux(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("so"), 0o644)
	runner.respond = func(line string) Result {
		if line == "go version" {
			return Result{ExitCode: 0, Stdout: "go version go1.27.4 linux/amd64\n"}
		}
		if strings.HasPrefix(line, "git rev-parse") {
			return Result{ExitCode: 0, Stdout: "deadbee\n"}
		}
		if strings.HasPrefix(line, "go list") || strings.HasPrefix(line, "go env") {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "ci-linux")
	if code != ExitOK || !strings.Contains(out, "[ci] OK") {
		t.Fatalf("ci-linux: %d %s", code, out)
	}
	if !strings.Contains(out, "[ci] go version: go version go1.27.4") {
		t.Fatalf("go version line: %s", out)
	}
	if !runner.hasCall("clang++ -std=c++17 -O2 -fPIC -dynamiclib") {
		t.Fatalf("missing shim build: %v", runner.calls)
	}
	if code, _, _ := runCmd(t, d, "ci-linux", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestRunCILinuxFailures(t *testing.T) {
	cases := []struct {
		name string
		over map[string]Result
	}{
		{"build", map[string]Result{"go build ./...": {ExitCode: 1, Stderr: "build boom"}}},
		{"vet", map[string]Result{"go vet ./...": {ExitCode: 1, Stderr: "vet boom"}}},
		{"test", map[string]Result{"go test ./...": {ExitCode: 1, Stderr: "test boom"}}},
		{"sidecar", map[string]Result{"go build -o tests/plugin/bin/plugin-sidecar": {ExitCode: 1, Stderr: "sidecar boom"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, fs, runner := testDeps(t)
			seedRepo(fs)
			runner.respond = func(line string) Result {
				if line == "go version" {
					return Result{ExitCode: 0, Stdout: "go version go1.27.4\n"}
				}
				for prefix, res := range tc.over {
					if strings.HasPrefix(line, prefix) {
						return res
					}
				}
				return Result{ExitCode: 0}
			}
			if code, _, _ := runCmd(t, d, "ci-linux"); code != ExitFail {
				t.Fatalf("%s should fail", tc.name)
			}
		})
	}
}

// ---- smoke ----

func TestRunSmoke(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/bin/ats-co-driver", []byte("bin"), 0o755)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.proc = &fakeProcess{}
	runner.startWrites = "server ready: open http://127.0.0.1:9999/\n"
	runner.respond = func(line string) Result {
		switch {
		case strings.HasSuffix(line, "--version"):
			return Result{ExitCode: 0, Stdout: "ATS Co-Driver 1.0.4\n"}
		case strings.Contains(line, "tools parser --help"):
			return Result{ExitCode: 0, Stdout: "parser Usage:"}
		case strings.HasSuffix(line, "--help"), strings.Contains(line, "tools generator --help"):
			return Result{ExitCode: 0, Stdout: "ats-co-driver Usage: commands:"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/ats-co-driver")
	if code != ExitOK || !strings.Contains(out, "smoke: pass=") {
		t.Fatalf("smoke: %d %s", code, out)
	}
	if !strings.Contains(out, "PASS server ready + /api/meta") {
		t.Fatalf("missing server pass: %s", out)
	}
}

func TestRunSmokeSkipAndFail(t *testing.T) {
	// server never becomes ready -> skip, all-OK exit
	d, fs, runner := testDeps(t)
	runner.proc = &fakeProcess{}
	runner.respond = func(line string) Result {
		if strings.Contains(line, "tools parser --help") {
			return Result{ExitCode: 0, Stdout: "parser Usage:"}
		}
		if strings.HasSuffix(line, "--version") {
			return Result{ExitCode: 0, Stdout: "ATS Co-Driver"}
		}
		return Result{ExitCode: 0, Stdout: "ats-co-driver Usage: commands:"}
	}
	_ = fs.MkdirAll("/tmp/test-tmp", 0o755)
	code, out, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x")
	if code != ExitOK || !strings.Contains(out, "SKIP server smoke") {
		t.Fatalf("smoke skip: %d %s", code, out)
	}
	// failing CLI checks
	d2, _, runner2 := testDeps(t)
	runner2.proc = &fakeProcess{}
	runner2.startWrites = "server ready: open http://127.0.0.1:9999/\n"
	runner2.respond = func(string) Result { return Result{ExitCode: 1} }
	code, out, _ = runCmd(t, d2, "smoke", "--bin", "/repo/bin/x")
	if code != ExitFail || !strings.Contains(out, "FAIL version") {
		t.Fatalf("smoke fail: %d %s", code, out)
	}
	// usage errors
	if code, _, _ := runCmd(t, d2, "smoke", "--bin"); code != ExitUsage {
		t.Fatal("usage bin")
	}
	if code, _, _ := runCmd(t, d2, "smoke", "--json"); code != ExitUsage {
		t.Fatal("usage json")
	}
	if code, _, _ := runCmd(t, d2, "smoke", "--bogus"); code != ExitUsage {
		t.Fatal("usage unknown")
	}
}

func TestRunSmokeStartFailureAndSIGTERM(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.startErr = errors.New("start boom")
	_ = fs.MkdirAll("/tmp/test-tmp", 0o755)
	if code, _, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x"); code != ExitFail {
		t.Fatal("start failure should fail")
	}
	// SIGTERM non-zero exit
	d2, fs2, r2 := testDeps(t)
	r2.proc = &fakeProcess{code: 2}
	r2.startWrites = "ready: open http://127.0.0.1:1/\n"
	r2.respond = func(line string) Result {
		if strings.HasSuffix(line, "--version") {
			return Result{ExitCode: 0, Stdout: "ATS Co-Driver"}
		}
		return Result{ExitCode: 0, Stdout: "ats-co-driver Usage: commands:"}
	}
	_ = fs2.MkdirAll("/tmp/test-tmp", 0o755)
	code, out, _ := runCmd(t, d2, "smoke", "--bin", "/repo/bin/x")
	if code != ExitFail || !strings.Contains(out, "FAIL SIGTERM exit 2") {
		t.Fatalf("sigterm: %d %s", code, out)
	}
}

func TestSmokeHelpers(t *testing.T) {
	if got := firstHTTPURL("x http://a/b y"); got != "http://a/b" {
		t.Fatalf("firstHTTPURL = %q", got)
	}
	if got := firstHTTPURL("none"); got != "" {
		t.Fatalf("firstHTTPURL none = %q", got)
	}
	d, fs, _ := testDeps(t)
	w := ioWriter{c: NewCmd(d), path: "/repo/out.log"}
	if n, err := w.Write([]byte("hi")); n != 2 || err != nil {
		t.Fatalf("ioWriter: %d %v", n, err)
	}
	if b, _ := fs.ReadFile("/repo/out.log"); string(b) != "hi" {
		t.Fatalf("ioWriter content = %q", b)
	}
	_ = time.Second
}
