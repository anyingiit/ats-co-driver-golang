package ci

import (
	"errors"
	"strings"
	"testing"
)

func shimRunner(over map[string]Result) func(string) Result {
	return func(line string) Result {
		for prefix, res := range over {
			if strings.HasPrefix(line, prefix) {
				return res
			}
		}
		return Result{ExitCode: 0}
	}
}

func TestShimBuildLinux(t *testing.T) {
	d, fs, runner := testDeps(t)
	d.GOOS = "linux"
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "shim-build")
	if code != ExitOK || !strings.Contains(out, "built /repo/plugin-shim/out/libats_codriver_shim.so") {
		t.Fatalf("linux shim: %d %s", code, out)
	}
	if !runner.hasCall("clang++ -std=c++17 -O2 -fPIC -shared -pthread -I /repo/assets/plugin-sdk/include") {
		t.Fatalf("calls = %v", runner.calls)
	}
	_ = fs
}

func TestShimBuildDarwinAndUnsupported(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "shim-build")
	if code != ExitOK || !strings.Contains(out, "libats_codriver_shim.dylib") {
		t.Fatalf("darwin shim: %d %s", code, out)
	}
	if !runner.hasCall("clang++ -std=c++17 -O2 -fPIC -dynamiclib -arch x86_64") {
		t.Fatalf("calls = %v", runner.calls)
	}
	d2, _, _ := testDeps(t)
	d2.GOOS = "plan9"
	code, _, errOut := runCmd(t, d2, "shim-build")
	if code != ExitFail || !strings.Contains(errOut, "unsupported build host: plan9") {
		t.Fatalf("unsupported: %d %s", code, errOut)
	}
	d3, _, r3 := testDeps(t)
	r3.respond = shimRunner(map[string]Result{"clang++": {ExitCode: 1, Stderr: "cc boom"}})
	if code, _, _ := runCmd(t, d3, "shim-build"); code != ExitFail {
		t.Fatal("cc failure")
	}
	if code, _, _ := runCmd(t, d3, "shim-build", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestShimBuildWindows(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "shim-build-windows")
	if code != ExitOK || !strings.Contains(out, "ats_codriver_shim.dll") {
		t.Fatalf("windows shim: %d %s", code, out)
	}
	if !runner.hasCall("x86_64-w64-mingw32-g++") {
		t.Fatalf("calls = %v", runner.calls)
	}
	d2, _, r2 := testDeps(t)
	r2.respond = shimRunner(map[string]Result{"x86_64-w64-mingw32-g++": {ExitCode: 1, Stderr: "mingw boom"}})
	if code, _, _ := runCmd(t, d2, "shim-build-windows"); code != ExitFail {
		t.Fatal("mingw failure")
	}
	if code, _, _ := runCmd(t, d2, "shim-build-windows", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestFakehostBuild(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "fakehost-build")
	if code != ExitOK || strings.TrimSpace(out) != "built" {
		t.Fatalf("fakehost: %d %q", code, out)
	}
	if !runner.hasCall("clang++ -std=c++17 -O1 -arch x86_64 -fvisibility=hidden -dynamiclib") {
		t.Fatalf("missing stub call: %v", runner.calls)
	}
	d2, _, r2 := testDeps(t)
	d2.GOOS = "linux"
	r2.respond = shimRunner(nil)
	if code, _, _ := runCmd(t, d2, "fakehost-build"); code != ExitOK {
		t.Fatal("linux fakehost")
	}
	d3, _, _ := testDeps(t)
	d3.GOOS = "windows"
	if code, _, errOut := runCmd(t, d3, "fakehost-build"); code != ExitFail || !strings.Contains(errOut, "unsupported host windows") {
		t.Fatalf("unsupported: %d %s", code, errOut)
	}
	d4, _, r4 := testDeps(t)
	r4.respond = shimRunner(map[string]Result{"clang++": {ExitCode: 1, Stderr: "cc boom"}})
	if code, _, _ := runCmd(t, d4, "fakehost-build"); code != ExitFail {
		t.Fatal("fakehost failure")
	}
	if code, _, _ := runCmd(t, d4, "fakehost-build", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestP7HostBuild(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "p7-host-build")
	if code != ExitOK || !strings.Contains(out, "realplugin_host") {
		t.Fatalf("p7 host: %d %s", code, out)
	}
	d2, _, _ := testDeps(t)
	d2.GOOS = "linux"
	if code, _, _ := runCmd(t, d2, "p7-host-build"); code != ExitOK {
		t.Fatal("linux p7 host")
	}
	d3, _, r3 := testDeps(t)
	r3.respond = shimRunner(map[string]Result{"clang++": {ExitCode: 1, Stderr: "cc boom"}})
	if code, _, _ := runCmd(t, d3, "p7-host-build"); code != ExitFail {
		t.Fatal("p7 host failure")
	}
	if code, _, _ := runCmd(t, d3, "p7-host-build", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestP7CI(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = shimRunner(nil)
	code, out, _ := runCmd(t, d, "p7-ci")
	if code != ExitOK || !strings.Contains(out, "[p7] OK") {
		t.Fatalf("p7 ci: %d %s", code, out)
	}
	d2, _, r2 := testDeps(t)
	r2.respond = shimRunner(map[string]Result{"go test -v": {ExitCode: 1, Stdout: "FAIL"}})
	if code, _, _ := runCmd(t, d2, "p7-ci"); code != ExitFail {
		t.Fatal("p7 ci test failure")
	}
	d3, _, r3 := testDeps(t)
	r3.respond = shimRunner(map[string]Result{"go build -o tests/plugin/bin/plugin-sidecar": {ExitCode: 1}})
	if code, _, _ := runCmd(t, d3, "p7-ci"); code != ExitFail {
		t.Fatal("p7 ci build failure")
	}
	d4, _, r4 := testDeps(t)
	r4.respond = shimRunner(map[string]Result{"clang++": {ExitCode: 1}})
	if code, _, _ := runCmd(t, d4, "p7-ci"); code != ExitFail {
		t.Fatal("p7 ci shim failure")
	}
	d5, _, r5 := testDeps(t)
	call := 0
	r5.respond = func(line string) Result {
		if strings.HasPrefix(line, "clang++") {
			call++
			if call > 1 {
				return Result{ExitCode: 1}
			}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d5, "p7-ci"); code != ExitFail {
		t.Fatal("p7 ci host failure")
	}
	if code, _, _ := runCmd(t, d5, "p7-ci", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

// shimCovRunner returns a fake runner that writes the profraw files the real drivers
// would produce, so the merge step sees collected data.
func shimCovRunner(fs *memFS, exported string) func(string) Result {
	return func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-cov export") {
			return Result{ExitCode: 0, Stdout: exported}
		}
		if strings.HasPrefix(line, "xcrun llvm-profdata") {
			return Result{ExitCode: 0}
		}
		_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
}

func TestShimCoverage(t *testing.T) {
	d, fs, runner := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/bin/plugin-sidecar",
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs.WriteFile(p, []byte("bin"), 0o755)
	}
	// 100% lines/branches -> gate passes
	exported := "{\"data\":[{\"totals\":{\"lines\":{\"covered\":307,\"count\":307,\"percent\":100}," +
		"\"branches\":{\"covered\":200,\"count\":200,\"percent\":100}}}]}"
	runner.respond = shimCovRunner(fs, exported)
	runner.proc = &fakeProcess{}
	code, out, _ := runCmd(t, d, "shim-coverage")
	if code != ExitOK || !strings.Contains(out, "coverage: gate passed") {
		t.Fatalf("shim coverage: %d %s", code, out)
	}
	if !strings.Contains(out, "GATE lines: 100.00% (min 95%) ok") || !strings.Contains(out, "GATE branches: 100.00% (min 85%) ok") {
		t.Fatalf("gate verdict missing: %s", out)
	}
	b, err := fs.ReadFile("/repo/tests/reports/shim-coverage-summary.json")
	if err != nil || strings.HasSuffix(string(b), "\n") {
		t.Fatalf("summary: %q %v", b, err)
	}
	if !strings.Contains(string(b), "\"gate\"") || !strings.Contains(string(b), "\"exempt\"") {
		t.Fatalf("summary fields: %s", b)
	}
	for _, p := range []string{"shim-coverage.txt", "shim-coverage.json", "shim-coverage-lines.txt"} {
		if _, err := fs.ReadFile("/repo/tests/reports/" + p); err != nil {
			t.Fatalf("missing %s", p)
		}
	}
	// the fault-injection host must be exercised
	if !runner.hasCall("xcrun clang++ -std=c++17 -O1 -g -arch x86_64 -DSHIM_TEST_FAULTS") {
		t.Fatalf("missing host_cov build: %v", runner.calls)
	}
	if !runner.hasCall("xcrun llvm-cov show /repo/tests/reports/host_cov-cov") {
		t.Fatalf("missing llvm-cov show: %v", runner.calls)
	}
	// below-threshold gate -> ExitFail
	low := "{\"data\":[{\"totals\":{\"lines\":{\"covered\":10,\"count\":20,\"percent\":50}," +
		"\"branches\":{\"covered\":5,\"count\":20,\"percent\":25}}}]}"
	runner.respond = shimCovRunner(fs, low)
	code, out, errOut := runCmd(t, d, "shim-coverage")
	if code != ExitFail || !strings.Contains(errOut, "coverage: gate failed") {
		t.Fatalf("low gate: %d %s / %s", code, out, errOut)
	}
	if !strings.Contains(out, "GATE lines: 50.00% (min 95%) FAIL") {
		t.Fatalf("low verdict: %s", out)
	}
	// dylib build failure
	d2, _, r2 := testDeps(t)
	r2.respond = shimRunner(map[string]Result{"xcrun clang++": {ExitCode: 1, Stderr: "cc boom"}})
	if code, _, errOut := runCmd(t, d2, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "build cov dylib failed") {
		t.Fatalf("build failure: %d %s", code, errOut)
	}
	// missing driver binaries
	d3, _, r3 := testDeps(t)
	r3.respond = shimRunner(nil)
	if code, _, errOut := runCmd(t, d3, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "missing ") {
		t.Fatalf("missing drivers: %d %s", code, errOut)
	}
	// profdata merge failure
	d4, fs4, r4 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs4.WriteFile(p, []byte("bin"), 0o755)
	}
	r4.respond = func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-profdata") {
			return Result{ExitCode: 1}
		}
		_ = fs4.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
	r4.proc = &fakeProcess{}
	if code, _, errOut := runCmd(t, d4, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "profdata merge failed") {
		t.Fatalf("merge failure: %d %s", code, errOut)
	}
	// no profraw collected
	d5, fs5, r5 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs5.WriteFile(p, []byte("bin"), 0o755)
	}
	r5.respond = shimRunner(nil)
	r5.proc = &fakeProcess{}
	fs5.errs["glob"] = nil
	if code, _, _ := runCmd(t, d5, "shim-coverage"); code != ExitFail {
		t.Fatal("no profraw should fail")
	}
	// sidecar start failure
	d6, fs6, r6 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs6.WriteFile(p, []byte("bin"), 0o755)
	}
	r6.respond = shimRunner(nil)
	r6.startErr = errors.New("start boom")
	if code, _, _ := runCmd(t, d6, "shim-coverage"); code != ExitFail {
		t.Fatal("sidecar start failure")
	}
	// host_rounds failure
	d7, fs7, r7 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs7.WriteFile(p, []byte("bin"), 0o755)
	}
	r7.respond = func(line string) Result {
		if strings.Contains(line, "host_rounds") {
			return Result{ExitCode: 1}
		}
		_ = fs7.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
	r7.proc = &fakeProcess{}
	if code, _, errOut := runCmd(t, d7, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "host_rounds failed") {
		t.Fatalf("host_rounds failure: %d %s", code, errOut)
	}
	// host_cov failure
	d8, fs8, r8 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs8.WriteFile(p, []byte("bin"), 0o755)
	}
	r8.respond = func(line string) Result {
		if strings.Contains(line, "host_cov-cov") {
			return Result{ExitCode: 1, Stdout: "HOST_COV fail"}
		}
		_ = fs8.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
	r8.proc = &fakeProcess{}
	if code, _, errOut := runCmd(t, d8, "shim-coverage"); code != ExitFail || !strings.Contains(errOut, "host_cov failed") {
		t.Fatalf("host_cov failure: %d %s", code, errOut)
	}
	// bad export json
	d9, fs9, r9 := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs9.WriteFile(p, []byte("bin"), 0o755)
	}
	r9.respond = shimRunner(map[string]Result{"xcrun llvm-cov export": {ExitCode: 0, Stdout: "not json"}})
	r9.proc = &fakeProcess{}
	if code, _, _ := runCmd(t, d9, "shim-coverage"); code != ExitFail {
		t.Fatal("bad export json")
	}
	// unknown arg
	if code, _, _ := runCmd(t, d9, "shim-coverage", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

// TestShimCoverageExemptGate covers the exemption cap and bad-exemption branches.
func TestShimCoverageExemptGate(t *testing.T) {
	oldList, oldMax := shimCoverageExempt, shimCoverageExemptMax
	defer func() { shimCoverageExempt, shimCoverageExemptMax = oldList, oldMax }()
	d, fs, runner := testDeps(t)
	for _, p := range []string{
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs.WriteFile(p, []byte("bin"), 0o755)
	}
	exported := "{\"data\":[{\"totals\":{\"lines\":{\"covered\":307,\"count\":307,\"percent\":100}," +
		"\"branches\":{\"covered\":200,\"count\":200,\"percent\":100}}}]}"
	runner.respond = shimCovRunner(fs, exported)
	runner.proc = &fakeProcess{}
	// exemption over the cap fails the gate
	shimCoverageExempt = []string{"42:Windows-only body"}
	shimCoverageExemptMax = 0
	code, out, _ := runCmd(t, d, "shim-coverage")
	if code != ExitFail || !strings.Contains(out, "GATE FAIL: 1 exemptions listed, at most 0 allowed") {
		t.Fatalf("exempt cap: %d %s", code, out)
	}
	// within cap passes and records the exemption
	shimCoverageExemptMax = 1
	code, out, _ = runCmd(t, d, "shim-coverage")
	if code != ExitOK {
		t.Fatalf("exempt within cap: %d %s", code, out)
	}
	b, _ := fs.ReadFile("/repo/tests/reports/shim-coverage-summary.json")
	if !strings.Contains(string(b), "Windows-only body") {
		t.Fatalf("exempt not recorded: %s", b)
	}
	// malformed exemption entry
	shimCoverageExempt = []string{"not-a-line"}
	code, _, errOut := runCmd(t, d, "shim-coverage")
	if code != ExitFail || !strings.Contains(errOut, "bad EXEMPT entry") {
		t.Fatalf("bad exempt: %d %s", code, errOut)
	}
}
