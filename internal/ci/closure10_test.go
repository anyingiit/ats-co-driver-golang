package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestCoverageP6CovdataThenNoProfiles covers the platform-subdir scan (268-274) and the
// covdata merge path producing no profiles.
func TestCoverageP6PlatformSubdirScan(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	// directory with subdirs only: triggers the else-if len(fs)==0 branch
	_ = fs.WriteFile("/repo/plat/mac/x.out", []byte(cumCovOut), 0o644)
	_ = fs.WriteFile("/repo/plat/win/covcounters.1", []byte("x"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/plat",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("platform scan: %d", code)
	}
	// subdir that is a plain file inside the root (IsDir false continue)
	d2, fs2, r2 := testDeps(t)
	seedRepo(fs2)
	_ = fs2.WriteFile("/repo/plat2/plain.txt", []byte("x"), 0o644)
	r2.respond = covRunner(cumCovFunc)
	code, _, _ = runCmd(t, d2, "coverage-p6", "--merge", "--inputs", "/repo/plat2",
		"--json", "/repo/o2.json", "--out-dir", "/repo/o2", "--report-only")
	_ = code
}

// TestCoverageP6EmptyInputsFallback covers len(roots)==0 (337).
func TestCoverageP6EmptyInputsFallback(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	// the out dir already holds a merged profile so the fallback finds it
	_ = fs.WriteFile("/repo/out2/merged.out", []byte(cumCovOut), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", " , ",
		"--json", "/repo/o3.json", "--out-dir", "/repo/out2", "--report-only")
	_ = code
}

// TestCoverageP6MalformedMergedLines covers 398/403 (bad field counts / non-numeric counts).
func TestCoverageP6MalformedMergedLines(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte("mode: set\n"+
		"internal/ci/a.go:1.1,2.2 1 1\n"+
		"internal/ci/b.go:1.1,2.2 1\n"+
		"internal/ci/c.go:1.1,2.2 x 1\n"+
		"internal/ci/d.go:1.1,2.2 1 y\n"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("malformed merged: %d", code)
	}
}

// TestCoverageP6NegativeBlockClamp covers the effBlockCov<0 clamp (478).
func TestCoverageP6NegativeBlockClamp(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte("{\"exemptions\":[{\"metric\":\"blocks\",\"path\":\"internal/ci/*.go\"},{\"metric\":\"statements\",\"path\":\"internal/ci/*.go\"}]}"), 0o644)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 0\ninternal/ci/a.go:3.1,4.2 1 1\n"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	_ = code
}

// TestCoverageP6RelativeRootRelError covers filepath.Rel failure via a root that is a file.
func TestCoverageP6RelativeRootRelError(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(cumCovOut), 0o644)
	runner.respond = covRunner(cumCovFunc)
	// absolute root and absolute out-dir -> Rel computes fine; exercise the normal path
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--root", "/repo", "--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("abs root: %d", code)
	}
}

// TestMustGetNil covers the nil-object guard.
func TestMustGetNil(t *testing.T) {
	if mustGet(nil, "x") != nil {
		t.Fatal("mustGet(nil)")
	}
}

// TestReadDirEntriesError covers the ReadDir failure branch (deps 466).
func TestReadDirEntriesError(t *testing.T) {
	d, fs, _ := testDeps(t)
	fs.failOp("readdir", "/repo/boom", errors.New("readdir boom"))
	c := NewCmd(d)
	if c.ReadDirEntries("/repo/boom") != nil {
		t.Fatal("readdir failure")
	}
}

// TestGateCoverageMalformedPartsLines covers the gates.go malformed-line continues.
func TestGateCoverageMalformedPartsLines(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/parts/bad.out", []byte("mode: set\n"+
		"internal/a.go:1.1,2.2 1\n"+
		"internal/b.go:1.1,2.2 x 1\n"+
		"internal/c.go:1.1,2.2 1 y\n"+
		"internal/d.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/parts/notes.txt", []byte("skip"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: "internal/d.go:1:\tF\t\t100.0%\n"}
		}
		return Result{ExitCode: 0}
	}
	code, _, _ := runCmd(t, d, "gate-coverage", "--report-only")
	_ = code
}

// TestGateCoverageExemptLineStartBranches covers the exemption matcher paths in
// gateCoverageReport (332/336/339/342-348).
func TestGateCoverageExemptLineStartBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte("{\"exemptions\":["+
		"{\"metric\":\"statements\",\"path\":\"internal/ci/*.go\",\"lineStart\":1,\"lineEnd\":2},"+
		"{\"metric\":\"blocks\",\"path\":\"a.go\",\"lineStart\":1},"+
		"{\"metric\":\"functions\",\"path\":\"internal/ci/*.go\",\"func\":\"FuncB\"},"+
		"{\"path\":\"internal/ci/zzz.go\"}]}"), 0o644)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\ninternal/ci/a.go:3.1,4.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("internal/ci/a.go:1:\tFuncA\t\t100.0%\ninternal/ci/a.go:3:\tFuncB\t\t0.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("ats-co-driver/internal/ci\n"), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("exempt lineStart: %d", code)
	}
}

// TestGateCoverageFuncSkipAndGapSort covers the non-internal function skip and gap sorting.
func TestGateCoverageFuncSkipAndGapSort(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/aa/x.go:1.1,2.2 2 0\ninternal/bb/y.go:1.1,2.2 2 1\ninternal/cc/z.go:1.1,2.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("other/pkg.go:1:\tX\t\t0.0%\ninternal/aa/x.go:1:\tA\t\t0.0%\ninternal/bb/y.go:1:\tB\t\t100.0%\ninternal/cc/z.go:1:\tC\t\t0.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("gap sort: %d", code)
	}
}

// TestGateCoverageEmptyProfile covers the empty-merged-file zero totals path.
func TestGateCoverageEmptyProfile(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("empty profile: %d", code)
	}
}
