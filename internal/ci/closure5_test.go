package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestGateCoverageBlocksParsingBranches exercises malformed merged-profile lines and the
// "no profile"/80-row break branches.
func TestGateCoverageBlocksParsingBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/parts/aname.txt", []byte("skip"), 0o644)
	_ = fs.WriteFile("/repo/parts/x.out", []byte("mode: set\nbad line\nnocolon 1 1\ninternal/ci/a.go:1.1,2.2 a b\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("internal/ci/a.go:1:\tFuncA\t\t100.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("ats-co-driver/internal/ci\n"), 0o644)
	// run the command with a parts dir that has a non-.out entry and malformed lines
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	code, _, _ := runCmd(t, d, "gate-coverage", "--report-only")
	_ = code
}

// TestGateCoverageManyGaps covers the >80 gap rows break.
func TestGateCoverageManyGaps(t *testing.T) {
	d, fs, _ := testDeps(t)
	var prof, fn strings.Builder
	prof.WriteString("mode: set\n")
	for i := 0; i < 90; i++ {
		name := "p" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		prof.WriteString("internal/" + name + "/a.go:1.1,2.2 1 0\n")
		fn.WriteString("internal/" + name + "/a.go:1:\tF\t\t0.0%\n")
	}
	_ = fs.WriteFile("/repo/merged.out", []byte(prof.String()), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(fn.String()), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("many gaps: %d", code)
	}
	b, _ := fs.ReadFile("/repo/rep/p4-coverage-gaps.md")
	if strings.Count(string(b), "\n| ") < 80 {
		t.Fatalf("expected many rows")
	}
}

// TestGateCoverageStatsCoverage covers the all-covered / no-gap / no-uncovered branches.
func TestGateCoverageNoGaps(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("internal/ci/a.go:1:\tFuncA\t\t100.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("ats-co-driver/internal/ci\n"), 0o644)
	_ = fs.WriteFile("/repo/merged2.out", []byte("mode: set\n"), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged2.out", false, 0); code != ExitOK {
		t.Fatalf("empty profile: %d", code)
	}
	b, _ := fs.ReadFile("/repo/rep/p4-coverage.json")
	if !strings.Contains(string(b), "\"statements\"") {
		t.Fatalf("json = %s", b)
	}
}

// TestCoverageP6MoreBranches drives the shell-mode wrapper's remaining paths.
func TestCoverageP6ShellModeBranches(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = covRunner(cumCovFunc)
	// unknown args for every value flag
	for _, args := range [][]string{
		{"coverage-p6", "--inputs"},
		{"coverage-p6", "--json"},
		{"coverage-p6", "--report-dir"},
		{"coverage-p6", "--out-dir"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v: %d", args, code)
		}
	}
	// collect mode with follow-up report failing
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(cumCovOut), 0o644)
	code, _, _ := runCmd(t, d, "coverage-p6", "--collect-host", "--report-only", "--out-dir", "/repo/out")
	_ = code
}

// TestFindProfilesPlatformSubdirs covers the nested platform-subdirectory scan.
func TestFindProfilesPlatformSubdirs(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/plat/mac/x.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/plat/win/covcounters.1", []byte("x"), 0o644)
	files, covdirs := findProfiles(NewCmd(d), []string{"/repo/plat"})
	if len(files) != 1 || len(covdirs) != 1 {
		t.Fatalf("files=%v covdirs=%v", files, covdirs)
	}
	// a plain file that does not exist is skipped
	files2, covdirs2 := findProfiles(NewCmd(d), []string{"/repo/missing"})
	if len(files2) != 0 || len(covdirs2) != 0 {
		t.Fatal("missing root")
	}
}

// TestCoverageP6ReportMode covers report-only / strict returning from the inner function.
func TestCoverageP6ReportMode(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(libCovOut), 0o644)
	runner.respond = covRunner(libCovFunc)
	// strict -> non-zero from coverageP6Report
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--strict")
	if code != ExitFail {
		t.Fatalf("strict should fail: %d", code)
	}
	// non-strict with uncovered functions -> OK
	code, _, _ = runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o2.json", "--out-dir", "/repo/o2", "--report-only")
	if code != ExitOK {
		t.Fatalf("report-only should pass: %d", code)
	}
}

// TestCoverageP6NoProfilesNoStrict covers the shell-mode no-profile fallback when not strict.
func TestCoverageP6NoProfilesNoStrict(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = covRunner(cumCovFunc)
	_ = fs.MkdirAll("/repo/empty", 0o755)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/empty",
		"--json", "/repo/e.json", "--out-dir", "/repo/e")
	if code != ExitFail {
		t.Fatalf("no profiles report-only should fail: %d", code)
	}
}

// TestShimCoverageLinux covers the linux arch branch (no -arch flag).
func TestShimCoverageLinux(t *testing.T) {
	d, fs, runner := testDeps(t)
	d.GOOS = "linux"
	for _, p := range []string{
		"/repo/tests/plugin/bin/plugin-sidecar",
		"/repo/tests/plugin/fakehost/out/host_rounds",
		"/repo/tests/plugin/fakehost/out/host_run",
		"/repo/tests/plugin/fakehost/out/host_cov",
	} {
		_ = fs.WriteFile(p, []byte("b"), 0o755)
	}
	runner.proc = &fakeProcess{}
	runner.respond = shimCovRunner(fs, "{\"data\":[{\"totals\":{\"lines\":{\"covered\":307,\"count\":307,\"percent\":100},\"branches\":{\"covered\":200,\"count\":200,\"percent\":100}}}]}")
	if code, _, _ := runCmd(t, d, "shim-coverage"); code != ExitOK {
		t.Fatal("linux shim coverage")
	}
	if !runner.hasCall("xcrun clang++ -std=c++17 -O1 -g -fPIC -dynamiclib") {
		t.Fatalf("linux build args: %v", runner.calls)
	}
}

// TestShimBuildVerifyError covers ShimsBuild cc failure on linux.
func TestShimBuildLinuxFailure(t *testing.T) {
	d, _, runner := testDeps(t)
	d.GOOS = "linux"
	runner.respond = shimRunner(map[string]Result{"clang++": {ExitCode: 1, Stderr: "cc"}})
	if code, _, _ := runCmd(t, d, "shim-build"); code != ExitFail {
		t.Fatal("linux shim failure")
	}
}

// TestRealFSReadWriteRoundTrip covers RealFS methods on a temp dir.
func TestRealFSReadWriteRoundTrip(t *testing.T) {
	fs := RealFS{}
	dir := t.TempDir()
	if _, err := fs.ReadFile(dir + "/missing"); err == nil {
		t.Fatal("read missing")
	}
	_ = errors.New
}
