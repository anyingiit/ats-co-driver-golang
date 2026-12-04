package ci

import (
	"errors"
	"strings"
	"testing"
)

func TestRedBaselineEventVariants(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/assets/golden/MANIFEST.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/tests/libs/base/x_test.go", []byte("package base\n\nfunc TestGoTestLibsA(t *testing.T) {}\nfunc TestGoTestLibsB(t *testing.T) {}\nfunc TestGoTestLibsC(t *testing.T) {}\n"), 0o644)
	lines := []string{
		"not json",
		"{}",
		"{\"Action\":\"run\",\"Test\":\"\"}",
		"{\"Action\":\"output\",\"Test\":\"TestGoTestLibsA\",\"Output\":\"P3-RED-GOLDEN-MISSING: x\"}",
		"{\"Action\":\"fail\",\"Test\":\"TestGoTestLibsA\"}",
		"{\"Action\":\"output\",\"Test\":\"TestGoTestLibsB\",\"Output\":\"P3-RED-GOLDEN-INVALID: y\"}",
		"{\"Action\":\"fail\",\"Test\":\"TestGoTestLibsB\"}",
		"{\"Action\":\"pass\",\"Test\":\"TestGoTestLibsC\"}",
		"{\"Action\":\"skip\",\"Test\":\"TestGoTestLibsD\"}",
		"{\"Action\":\"fail\",\"Test\":\"TestGoTestLibsE\"}",
	}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test ./tests/libs/") {
			return Result{ExitCode: 1, Stdout: strings.Join(lines, "\n") + "\n"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "red-baseline")
	if code != ExitFail {
		t.Fatalf("should not be red: %d %s", code, out)
	}
	b, _ := fs.ReadFile("/repo/tests/reports/red-baseline-libs.json")
	if !strings.Contains(string(b), "P3-RED-GOLDEN") {
		t.Fatalf("classes: %s", b)
	}
	if !strings.Contains(string(b), "OTHER") {
		t.Fatalf("OTHER class missing: %s", b)
	}
	long := strings.Repeat("z", 300)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test ./tests/libs/") {
			return Result{ExitCode: 1, Stdout: "{\"Action\":\"output\",\"Test\":\"T\",\"Output\":\"P3-RED-UNIMPLEMENTED " + long + "\"}\n{\"Action\":\"fail\",\"Test\":\"T\"}\n"}
		}
		return Result{ExitCode: 0}
	}
	_, _, _ = runCmd(t, d, "red-baseline")
	if _, err := fs.ReadFile("/repo/tests/reports/red-baseline-libs.txt"); err != nil {
		t.Fatal("txt missing")
	}
}

func TestGateCoveragePartsFromEnv(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/customparts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/customparts/x.out", []byte("mode: set\nbadline\ninternal/a.go:1.1,2.2 a b\ninternal/a.go:1.1,2.2 1 1\n"), 0o644)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go test -p 1 ./tests/go/parser"):
			return Result{ExitCode: 1, Stderr: "parser boom"}
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: "total:\t\t(statements)\t\t0.0%\n"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "gate-coverage", "--report-only", "--json")
	if code != ExitUsage && code != ExitOK {
		t.Fatalf("gate-coverage: %d %s", code, out)
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-dir"); code != ExitUsage {
		t.Fatal("usage")
	}
}

func TestReadDirEntriesSticky(t *testing.T) {
	d, _, _ := testDeps(t)
	c := NewCmd(d)
	c.fail(errors.New("boom"))
	if c.ReadDirEntries("/x") != nil {
		t.Fatal("sticky ReadDirEntries")
	}
}

func TestCopyTreeError(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/src/a/f1", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/src/b/f2", []byte("x"), 0o644)
	fs.failOp("write", "/repo/dst/a/f1", errors.New("write boom"))
	c := NewCmd(d)
	c.CopyTree("/repo/src", "/repo/dst")
	if !c.Failed() {
		t.Fatal("copytree should record write failure")
	}
}

func TestGlobRecursiveStatFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/d/f", []byte("x"), 0o644)
	fs.failOp("stat", "/repo/d/f", errors.New("stat boom"))
	if got := NewCmd(d).GlobRecursive("/repo/d", ".go"); len(got) != 0 {
		t.Fatalf("glob = %v", got)
	}
}
