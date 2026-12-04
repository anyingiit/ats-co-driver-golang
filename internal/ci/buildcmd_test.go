package ci

import (
	"strings"
	"testing"
)

func okRunner() func(string) Result {
	return func(string) Result { return Result{ExitCode: 0} }
}

func buildRunner(overrides map[string]Result) func(string) Result {
	return func(line string) Result {
		for prefix, res := range overrides {
			if strings.HasPrefix(line, prefix) {
				return res
			}
		}
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		if strings.HasPrefix(line, "git rev-parse") {
			return Result{ExitCode: 0, Stdout: "abc1234\n"}
		}
		return Result{ExitCode: 0}
	}
}

func TestRunBuildHost(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = buildRunner(nil)
	code, out, _ := runCmd(t, d, "build", "--targets", "host", "--out", "/repo/bin")
	if code != ExitOK || !strings.Contains(out, "[build] OK -> /repo/bin") {
		t.Fatalf("build: %d %s", code, out)
	}
	if !runner.hasCall("go build -trimpath -buildvcs=false") {
		t.Fatalf("calls = %v", runner.calls)
	}
	if !runner.hasCall("go run ./scripts/verify_assets.go") {
		t.Fatal("missing verify_assets")
	}
}

func TestRunBuildTargets(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/ats_codriver_shim.dll", []byte("dll"), 0o644)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("dylib"), 0o644)
	_ = fs.MkdirAll("/repo/bin/ATS Co-Driver.app", 0o755)
	runner.respond = buildRunner(nil)
	code, out, _ := runCmd(t, d, "build", "--targets", "windows-portable", "--out", "/repo/bin", "--version", "1.2.3", "--commit", "c")
	if code != ExitOK || !strings.Contains(out, "Windows portable ZIP") {
		t.Fatalf("windows-portable: %d %s", code, out)
	}
	code, out, _ = runCmd(t, d, "build", "--targets", "windows-iss", "--out", "/repo/bin", "--version", "1.2.3", "--commit", "c")
	if code != ExitOK || !strings.Contains(out, "Inno .iss") {
		t.Fatalf("windows-iss: %d %s", code, out)
	}
	code, out, _ = runCmd(t, d, "build", "--targets", "all", "--out", "/repo/bin", "--version", "1.2.3", "--commit", "c")
	if code != ExitOK || !strings.Contains(out, "linux/amd64") {
		t.Fatalf("all: %d %s", code, out)
	}
}

func TestRunBuildUsage(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = buildRunner(nil)
	for _, args := range [][]string{
		{"build", "--targets"},
		{"build", "--out"},
		{"build", "--version"},
		{"build", "--commit"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
	if code, _, _ := runCmd(t, d, "build", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestRunBuildFailures(t *testing.T) {
	cases := []struct {
		name    string
		over    map[string]Result
		wantErr string
	}{
		{"tests", map[string]Result{"go test ./tests/build": {ExitCode: 1, Stderr: "tests failed"}}, "tests failed"},
		{"assets", map[string]Result{"go run ./scripts/verify_assets.go": {ExitCode: 1, Stderr: "assets boom"}}, "assets boom"},
		{"hostbuild", map[string]Result{"go build -trimpath": {ExitCode: 1, Stderr: "build boom"}}, "build boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d2, fs2, r2 := testDeps(t)
			seedRepo(fs2)
			r2.respond = buildRunner(tc.over)
			code, _, errOut := runCmd(t, d2, "build", "--out", "/repo/bin")
			if code != ExitFail || !strings.Contains(errOut, tc.wantErr) {
				t.Fatalf("%s: %d %s", tc.name, code, errOut)
			}
		})
	}
}

func TestRunBuildWindowsFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = buildRunner(map[string]Result{
		"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.4-dev -X main.commit=abc1234 -o /repo/bin/ats-co-driver-windows-amd64.exe": {ExitCode: 1, Stderr: "win boom"},
	})
	code, _, errOut := runCmd(t, d, "build", "--targets", "windows", "--out", "/repo/bin")
	if code != ExitFail || !strings.Contains(errOut, "win boom") {
		t.Fatalf("windows build failure: %d %s", code, errOut)
	}
}

/// placeholder
