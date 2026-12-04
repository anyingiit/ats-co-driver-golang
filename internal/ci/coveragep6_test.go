package ci

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

const libCovOut = `mode: set
ats-co-driver/internal/ci/a.go:3.10,5.2 1 1
ats-co-driver/internal/ci/a.go:7.10,9.2 1 0
ats-co-driver/internal/ci/b.go:3.10,5.2 1 1`

const libCovFunc = `ats-co-driver/internal/ci/a.go:3:	FuncA		100.0%
ats-co-driver/internal/ci/a.go:7:	FuncB		0.0%
ats-co-driver/internal/ci/b.go:3:	FuncC		100.0%
total:			(statements)		66.7%`

const cumCovOut = `mode: set
ats-co-driver/internal/ci/a.go:3.10,5.2 1 1
ats-co-driver/internal/ci/b.go:3.10,5.2 1 1`

const cumCovFunc = `ats-co-driver/internal/ci/a.go:3:	FuncA		100.0%
ats-co-driver/internal/ci/b.go:3:	FuncC		100.0%
total:			(statements)		100.0%`

func seedCovRepo(fs *memFS, profile, fn string) {
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(profile), 0o644)
	_ = fs.WriteFile("/repo/cov/func.txt", []byte(fn), 0o644)
}

func covRunner(fn string) func(string) Result {
	return func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: fn}
		case strings.HasPrefix(line, "go list ./tests/..."):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/tests/a\nats-co-driver/tests/b\n"}
		case strings.HasPrefix(line, "go tool cover"):
			return Result{ExitCode: 0}
		case strings.HasPrefix(line, "go list ./internal/... ./cmd/..."):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/internal/ci\nats-co-driver/cmd/x\n"}
		case strings.HasPrefix(line, "go env"):
			return Result{ExitCode: 0, Stdout: "darwin\n"}
		}
		return Result{ExitCode: 0}
	}
}

func TestCoverageP6Merge(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedCovRepo(fs, cumCovOut, cumCovFunc)
	runner.respond = covRunner(cumCovFunc)
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "tests/reports/cov.json", "--out-dir", "tests/reports/covout", "--strict")
	if code != ExitOK {
		t.Fatalf("merge: %d %s", code, out)
	}
	if !strings.Contains(out, "\"ok\": true") {
		t.Fatalf("stdout = %s", out)
	}
	b, rerr := fs.ReadFile("/repo/tests/reports/cov.json")
	if rerr != nil || !strings.Contains(string(b), "p6-coverage/v1") {
		t.Fatalf("json: %s %v", b, rerr)
	}
	if _, rerr := fs.ReadFile("/repo/tests/reports/covout/merged.out"); rerr != nil {
		t.Fatal("merged missing")
	}
	if _, rerr := fs.ReadFile("/repo/tests/reports/covout/p6-coverage-gaps.md"); rerr != nil {
		t.Fatal("gaps md missing")
	}
}

func TestCoverageP6Uncovered(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedCovRepo(fs, libCovOut, libCovFunc)
	runner.respond = covRunner(libCovFunc)
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/tests/reports/c2.json", "--out-dir", "/repo/tests/reports/c2", "--strict")
	if code != ExitFail {
		t.Fatalf("strict uncovered should fail: %d %s", code, out)
	}
	if !strings.Contains(out, "statements") {
		t.Fatalf("stdout = %s", out)
	}
	code, out, _ = runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/tests/reports/c3.json", "--out-dir", "/repo/tests/reports/c3", "--report-only")
	if code != ExitOK {
		t.Fatalf("report-only: %d %s", code, out)
	}
}

func TestCoverageP6NoProfiles(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = covRunner(cumCovFunc)
	_ = fs.MkdirAll("/repo/empty", 0o755)
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/empty",
		"--json", "/repo/tests/reports/e.json", "--out-dir", "/repo/tests/reports/e")
	if code != ExitFail {
		t.Fatalf("no profiles: %d %s", code, out)
	}
	if !strings.Contains(out, "no coverage profiles/covdata found") {
		t.Fatalf("stdout = %s", out)
	}
}

func TestCoverageP6Usage(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = covRunner(cumCovFunc)
	if code, _, _ := runCmd(t, d, "coverage-p6"); code != ExitUsage {
		t.Fatal("no mode")
	}
	if code, _, _ := runCmd(t, d, "coverage-p6", "--merge"); code != ExitUsage {
		t.Fatal("merge without inputs")
	}
	for _, args := range [][]string{
		{"coverage-p6", "--inputs"},
		{"coverage-p6", "--json"},
		{"coverage-p6", "--out-dir"},
		{"coverage-p6", "--report-dir"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
	if code, _, _ := runCmd(t, d, "coverage-p6", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestCoverageP6Collect(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedCovRepo(fs, cumCovOut, cumCovFunc)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go test -p 1 ./tests/go/parser"):
			return Result{ExitCode: 1, Stderr: "parser failed"}
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: cumCovFunc}
		case strings.HasPrefix(line, "go list ./tests/..."):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/tests/a\n"}
		case strings.HasPrefix(line, "go env"):
			return Result{ExitCode: 0, Stdout: "darwin\n"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "coverage-p6", "--collect-host", "--strict",
		"--json", "/repo/tests/reports/col.json", "--out-dir", "/repo/tests/reports/col")
	if code != ExitFail {
		t.Fatalf("collect strict with failing group: %d %s", code, out)
	}
	if !strings.Contains(out, "WARN one or more collection groups failed") {
		t.Fatalf("stdout = %s", out)
	}
	// report-only still fails when no profiles were collected (RC=1, no profiles)
	code, out, _ = runCmd(t, d, "coverage-p6", "--collect-host", "--report-only",
		"--json", "/repo/tests/reports/col2.json", "--out-dir", "/repo/tests/reports/col2")
	if code != ExitFail {
		t.Fatalf("collect report-only without profiles: %d %s", code, out)
	}
}

func TestCoverageP6CovdataFailures(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/covdata/covcounters.1", []byte("x"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool covdata merge") {
			return Result{ExitCode: 1, Stderr: "covdata boom"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/covdata",
		"--json", "/repo/tests/reports/cd2.json", "--out-dir", "/repo/tests/reports/cd2", "--strict")
	if code != ExitUsage || !strings.Contains(out, "covdata boom") {
		t.Fatalf("covdata failure: %d %s", code, out)
	}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool covdata textfmt") {
			return Result{ExitCode: 1, Stderr: "textfmt boom"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ = runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/covdata",
		"--json", "/repo/tests/reports/cd3.json", "--out-dir", "/repo/tests/reports/cd3", "--strict")
	if code != ExitUsage || !strings.Contains(out, "textfmt boom") {
		t.Fatalf("textfmt failure: %d %s", code, out)
	}
}

func TestCoverageP6ExemptionMatcher(t *testing.T) {
	d, fs, _ := testDeps(t)
	fixture := `{"exemptions":[
		{"metric":"statements","path":"internal/ci/*.go","lineStart":1,"lineEnd":10},
		{"metric":"blocks","path":"b.go"},
		{"metric":"functions","path":"internal/ci/a.go","func":"FuncB"},
		{"path":"internal/ci/c.go","func":"Other"},
		{"path":"internal/ci/d.go"}]}`
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte(fixture), 0o644)
	c := NewCmd(d)
	ex := c.exemptionMatcher("/repo")
	cases := []struct {
		path, metric string
		line         int
		fn           string
		want         bool
	}{
		{"internal/ci/a.go", "statements", 5, "", true},
		{"internal/ci/a.go", "statements", 50, "", false},
		{"internal/ci/a.go", "blocks", 1, "", false},
		{"internal/ci/b.go", "blocks", 1, "", true},
		{"internal/ci/b.go", "statements", 1, "", true},
		{"internal/ci/a.go", "functions", 3, "FuncB", true},
		{"internal/ci/a.go", "functions", 3, "FuncA", false},
		{"internal/ci/c.go", "statements", 1, "Other", true},
		{"internal/ci/d.go", "functions", 1, "Any", true},
		{"other/zzz.go", "statements", 1, "", false},
	}
	for _, tc := range cases {
		if got := ex(tc.path, tc.metric, tc.line, tc.fn); got != tc.want {
			t.Fatalf("exempt(%q,%q,%d,%q) = %v, want %v", tc.path, tc.metric, tc.line, tc.fn, got, tc.want)
		}
	}
	d2, _, _ := testDeps(t)
	if NewCmd(d2).exemptionMatcher("/repo")("a", "statements", 1, "") {
		t.Fatal("missing exemptions file")
	}
}

func TestCoverageP6ExemptionsApplied(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(libCovOut), 0o644)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: libCovFunc}
		case strings.HasPrefix(line, "go list ./tests/..."):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/tests/a\n"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/tests/reports/ex.json", "--out-dir", "/repo/tests/reports/ex", "--report-only")
	if code != ExitOK {
		t.Fatalf("exemptions report-only: %d %s", code, out)
	}
	b, _ := fs.ReadFile("/repo/tests/reports/ex.json")
	if !strings.Contains(string(b), "p6-coverage/v1") {
		t.Fatalf("exemptions count: %s", b)
	}
}
func TestCoverageP6UncoveredFunctionsAndGaps(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(libCovOut), 0o644)
	_ = fs.WriteFile("/repo/cov/groups.txt", []byte("libs 0\n"), 0o644)
	runner.respond = covRunner(libCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/tests/reports/f.json", "--out-dir", "/repo/tests/reports/f",
		"--groups", "/repo/cov/groups.txt", "--report-only")
	if code != ExitOK {
		t.Fatalf("gaps: %d", code)
	}
	b, _ := fs.ReadFile("/repo/tests/reports/f.json")
	if !strings.Contains(string(b), "uncoveredFunctions") || !strings.Contains(string(b), "collectionGroups") {
		t.Fatalf("json = %s", b)
	}
}

func TestCoverageProfileBlocksErrors(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/p1.out", []byte("mode: set\nbad line\n/internal/a.go:1.1,2.2 xx 1\n/internal/a.go:1.1,2.2 1 5\n"), 0o644)
	c := NewCmd(d)
	blocks := coverageProfileBlocks(c, []string{"/repo/p1.out", "/repo/missing.out"})
	if len(blocks) != 1 {
		t.Fatalf("blocks = %v", blocks)
	}
}

var _ = errors.New
var _ = os.FileMode(0)
var _ = time.Second
