package ci

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestGateCoverageFullCommand drives runGateCoverage end-to-end with a parts dir
// containing a real profile so the merge/parse/report body executes.
func TestGateCoverageFullCommand(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/parts/libs.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/parts/notes.txt", []byte("skip"), 0o644)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go test -p 1 ./tests/go/parser"):
			return Result{ExitCode: 1, Stderr: "parser boom"}
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: "internal/ci/a.go:1:\tFuncA\t\t100.0%\n"}
		case strings.HasPrefix(line, "go list"):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/internal/ci\n"}
		}
		return Result{ExitCode: 0}
	}
	code, _, _ := runCmd(t, d, "gate-coverage", "--report-dir", "/repo/tests/reports", "--report-only", "--json")
	if code != ExitOK {
		t.Fatalf("full command: %d", code)
	}
	if _, err := fs.ReadFile("/repo/tests/reports/coverage.out"); err != nil {
		t.Fatal("merged profile missing")
	}
	if _, err := fs.ReadFile("/repo/tests/reports/p4-coverage.json"); err != nil {
		t.Fatal("coverage json missing")
	}
	// strict run with a failing group must exit non-zero
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-dir", "/repo/tests/reports", "--strict"); code != ExitFail {
		t.Fatal("strict failure")
	}
}

// TestCoverageP6RelativeInputsRoot covers relative input roots and the empty-inputs fallback.
func TestCoverageP6RelativeInputsRoot(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(cumCovOut), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "cov/host",
		"--json", "o.json", "--out-dir", "o", "--report-only")
	if code != ExitOK {
		t.Fatalf("relative inputs: %d", code)
	}
	// empty --inputs falls back to the out dir
	_ = fs.WriteFile("/repo/fallback/merged.out", []byte(cumCovOut), 0o644)
	code, _, _ = runCmd(t, d, "coverage-p6", "--merge", "--inputs", "", "--out-dir", "fallback",
		"--json", "o2.json", "--report-only")
	_ = code
}

// TestCoverageP6PlatformSubdirs covers the platform-subdirectory discovery branch.
func TestCoverageP6PlatformSubdirs(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plat/mac/x.out", []byte(cumCovOut), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/plat",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("platform subdirs: %d %s", code, out)
	}
}

// TestFindProfilesSymlinkEntry covers the non-regular/non-dir continue.
func TestFindProfilesSymlinkEntry(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.Symlink("/nowhere", "/repo/link")
	files, covdirs := findProfiles(NewCmd(d), []string{"/repo/link"})
	if len(files) != 0 || len(covdirs) != 0 {
		t.Fatalf("symlink entry: %v %v", files, covdirs)
	}
}

// TestGateP6FailBranchesForGates covers G5/G6/G8/G9 failing.
func TestGateP6FailBranchesForGates(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go run ./cmd/codriver-build") {
			return Result{ExitCode: 1, Stderr: "handoff boom"}
		}
		return Result{ExitCode: 0}
	}
	_, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if !strings.Contains(out, "[G9]") {
		t.Fatalf("missing G9: %s", out)
	}
}

// TestDispatchVersionRun covers runVersion directly.
func TestDispatchVersionRun(t *testing.T) {
	d, _, _ := testDeps(t)
	var b strings.Builder
	d.Stdout = &b
	if code := runVersion(NewCmd(d), nil); code != ExitOK {
		t.Fatalf("runVersion: %d", code)
	}
	if !strings.Contains(b.String(), ToolVersion) {
		t.Fatalf("version output: %q", b.String())
	}
}

// TestRealProcessExited covers Exited true after Wait.
func TestRealProcessExited(t *testing.T) {
	r := RealRunner{}
	proc, err := r.Start(context.Background(), "sh", []string{"-c", "true"}, "", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if proc.Exited() {
		t.Fatal("should not be exited before Wait")
	}
	if _, err := proc.Wait(); err != nil {
		t.Fatal(err)
	}
	if !proc.Exited() {
		t.Fatal("should be exited after Wait")
	}
}

// TestPyJSONFileUnterminated covers the unterminated-string EOF branch.
func TestPyJSONFileUnterminated(t *testing.T) {
	for _, src := range []string{"\"abc", "\"a\\", "{\"a\":\"x"} {
		if _, err := PyLoad([]byte(src)); err == nil {
			t.Fatalf("PyLoad(%q) expected error", src)
		}
	}
	// asInt/asFloat other-type fallback
	if asInt(struct{}{}) != 0 || asFloat(struct{}{}) != 0 {
		t.Fatal("fallbacks")
	}
}

// TestPythonPortsPathBranches covers ledger json path errors and ws usage.
func TestPythonPortsPathBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	// relative json path -> joined with root
	_ = fs.WriteFile("/repo/led.json", []byte("{\"unregistered\":0,\"entries\":[]}"), 0o644)
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "rel/out.json"); code != ExitFail {
		// entries empty -> FINAL-VERIFY error, still exercises the path join
		t.Fatal("ledger path")
	}
	if _, err := fs.ReadFile("/repo/rel/out.json"); err != nil {
		t.Fatal("relative ledger json not written")
	}
	// malformed ledger with relative json
	_ = fs.WriteFile("/repo/bad.json", []byte("{oops"), 0o644)
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/bad.json", "--json", "rel/bad.json"); code != ExitFail {
		t.Fatal("malformed ledger")
	}
}

// TestShimCoverageExportSummaryMissing covers the no-data branch again for stability.
func TestShimCoverageExportMissingTotals(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/tests/plugin/bin/plugin-sidecar", []byte("b"), 0o755)
	runner.proc = &fakeProcess{}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-cov export") {
			return Result{ExitCode: 0, Stdout: "{\"data\":[{}]}"}
		}
		return Result{ExitCode: 0}
	}
	code, _, _ := runCmd(t, d, "shim-coverage")
	_ = code
}

var _ = errors.New
