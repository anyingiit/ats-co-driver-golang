package ci

import (
	"errors"
	"strings"
	"testing"
)

// shimCovPrep seeds a repo with the driver binaries and 100% export output.
func shimCovPrep(t *testing.T) (*Deps, *memFS, *fakeRunner) {
	t.Helper()
	d, fs, runner := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/bin/plugin-sidecar",
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs.WriteFile(p, []byte("bin"), 0o755)
	}
	runner.proc = &fakeProcess{}
	return d, fs, runner
}

const shimFullExport = "{\"data\":[{\"totals\":{\"lines\":{\"covered\":307,\"count\":307,\"percent\":100}," +
	"\"branches\":{\"covered\":200,\"count\":200,\"percent\":100}}}]}"

// okShimRunner always succeeds and materialises a profraw.
func okShimRunner(fs *memFS) func(string) Result {
	return func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-cov export") {
			return Result{ExitCode: 0, Stdout: shimFullExport}
		}
		_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
}

// TestShimCoverageStepFailures covers every cfail branch in runShimCoverage.
func TestShimCoverageStepFailures(t *testing.T) {
	cases := []struct {
		name    string
		over    map[string]Result
		wantErr string
	}{
		{"host_rounds", map[string]Result{"host_rounds": {ExitCode: 1}}, "host_rounds failed"},
		{"host_run", map[string]Result{"host_run /repo/tests/reports/libshim-cov.dylib --run 1": {ExitCode: 1}}, "host_run failed"},
		{"host_run_connected", map[string]Result{"host_run /repo/tests/reports/libshim-cov.dylib --run 2": {ExitCode: 1}}, "host_run (connected) failed"},
		{"host_cov", map[string]Result{"/repo/tests/reports/host_cov-cov": {ExitCode: 1}}, "host_cov failed"},
		{"export", map[string]Result{"xcrun llvm-cov export": {ExitCode: 1}}, "llvm-cov export failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, fs, runner := shimCovPrep(t)
			runner.respond = func(line string) Result {
				for prefix, res := range c.over {
					if strings.Contains(line, prefix) || strings.HasPrefix(line, prefix) {
						return res
					}
				}
				_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
				return Result{ExitCode: 0}
			}
			code, _, errOut := runCmd(t, d, "shim-coverage")
			if code != ExitFail || !strings.Contains(errOut, c.wantErr) {
				t.Fatalf("%s: %d %s", c.name, code, errOut)
			}
		})
	}
	// sidecar start failure
	d, fs2, runner := shimCovPrep(t)
	runner.respond = okShimRunner(fs2)
	runner.startErr = errors.New("start boom")
	if code, _, errOut := runCmd(t, d, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "sidecar start") {
		t.Fatalf("sidecar start: %d %s", code, errOut)
	}
}

// TestShimCoverageGateShapeFailures covers the JSON-shape failures in shimCoverageGate.
func TestShimCoverageGateShapeFailures(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"bad-json", "not json", "bad llvm-cov json"},
		{"no-data", "{\"data\":[]}", "has no data"},
		{"data-scalar", "{\"data\":[1]}", "has no data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, fs, runner := shimCovPrep(t)
			runner.respond = func(line string) Result {
				if strings.HasPrefix(line, "xcrun llvm-cov export") {
					return Result{ExitCode: 0, Stdout: tc.body}
				}
				_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
				return Result{ExitCode: 0}
			}
			code, _, errOut := runCmd(t, d, "shim-coverage")
			if code != ExitFail || !strings.Contains(errOut, tc.want) {
				t.Fatalf("%s: %d %s", tc.name, code, errOut)
			}
		})
	}
	// totals missing -> zero sections, gate fails but does not panic
	d, fs, runner := shimCovPrep(t)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-cov export") {
			return Result{ExitCode: 0, Stdout: "{\"data\":[{}]}"}
		}
		_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
	if code, out, _ := runCmd(t, d, "shim-coverage"); code != ExitFail || !strings.Contains(out, "GATE lines: 0.00%") {
		t.Fatalf("missing totals: %d %s", code, out)
	}
}

// TestShimCoverageBuildFailure covers the host_cov build failure.
func TestShimCoverageBuildFailure(t *testing.T) {
	d, _, runner := testDeps(t)
	calls := 0
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "xcrun clang++") {
			calls++
			if calls > 1 {
				return Result{ExitCode: 1, Stderr: "host_cov cc boom"}
			}
		}
		return Result{ExitCode: 0}
	}
	if code, _, errOut := runCmd(t, d, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "build cov host_cov failed") {
		t.Fatalf("host_cov build: %d %s", code, errOut)
	}
}

// TestFakehostHostCovFailure covers the host_cov compile failure in runFakehostBuild.
func TestFakehostHostCovFailure(t *testing.T) {
	d, _, runner := testDeps(t)
	calls := 0
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "clang++") && strings.Contains(line, "host_cov") {
			return Result{ExitCode: 1, Stderr: "cc boom"}
		}
		calls++
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "fakehost-build"); code != ExitFail {
		t.Fatalf("host_cov build failure: %d", code)
	}
	if !runner.hasCall("clang++ -std=c++17 -O1 -arch x86_64 -DSHIM_TEST_FAULTS") {
		t.Fatalf("missing host_cov call: %v", runner.calls)
	}
}

// TestLastLines covers the truncation helper.
func TestLastLines(t *testing.T) {
	if got := lastLines("a\nb\nc\n", 2); len(got) != 2 || got[1] != "c" {
		t.Fatalf("lastLines = %v", got)
	}
	if got := lastLines("a", 5); len(got) != 1 {
		t.Fatalf("lastLines short = %v", got)
	}
}
