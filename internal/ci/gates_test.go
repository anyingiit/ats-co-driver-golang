package ci

import (
	"strings"
	"testing"
)

func TestRedBaselinePass(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/assets/golden/MANIFEST.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/tests/libs/base/x_test.go", []byte("package base\n\nfunc TestGoTestLibsA(t *testing.T) {}\n"), 0o644)
	jsonLines := []string{
		"{\"Action\":\"run\",\"Test\":\"TestGoTestLibsA\"}",
		"{\"Action\":\"output\",\"Test\":\"TestGoTestLibsA\",\"Output\":\"P3-RED-UNIMPLEMENTED: boom\"}",
		"{\"Action\":\"fail\",\"Test\":\"TestGoTestLibsA\"}",
	}
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go test ./tests/libs/"):
			return Result{ExitCode: 1, Stdout: strings.Join(jsonLines, "\n") + "\n"}
		case strings.HasPrefix(line, "go fmt"):
			return Result{ExitCode: 0}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "red-baseline")
	if code != ExitOK || !strings.Contains(out, "[gate] PASS") {
		t.Fatalf("red-baseline: %d %s", code, out)
	}
	b, err := fs.ReadFile("/repo/tests/reports/red-baseline-libs.json")
	if err != nil || !strings.Contains(string(b), "\"red_ok\": true") {
		t.Fatalf("report: %s %v", b, err)
	}
}

func TestRedBaselineFailures(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go build ./..."):
			return Result{ExitCode: 1, Stderr: "build fail"}
		case strings.HasPrefix(line, "go vet"):
			return Result{ExitCode: 1, Stderr: "vet fail"}
		case strings.HasPrefix(line, "go fmt"):
			return Result{ExitCode: 0, Stdout: "tests/libs/x.go\n"}
		case strings.HasPrefix(line, "go test ./tests/libs/... "):
			return Result{ExitCode: 0}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "red-baseline")
	if code != ExitFail {
		t.Fatalf("red-baseline failure: %d %s", code, out)
	}
	for _, want := range []string{"build FAIL", "vet FAIL", "gofmt FAIL", "sealed golden v1 MISSING"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if code, _, _ := runCmd(t, d, "red-baseline", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
	_ = fs
}

func TestGateCoverageCommand(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	prof := "mode: set\nats-co-driver/internal/ci/a.go:1.1,2.2 2 1\n"
	fn := "ats-co-driver/internal/ci/a.go:1:\tFuncA\t\t100.0%\ntotal:\t\t(statements)\t\t100.0%\n"
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go test -p 1"):
			return Result{ExitCode: 0}
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: fn}
		case strings.HasPrefix(line, "go list"):
			return Result{ExitCode: 0, Stdout: "ats-co-driver/internal/ci\n"}
		}
		return Result{ExitCode: 0}
	}
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/parts/libs.out", []byte(prof), 0o644)
	_, _, _ = runCmd(t, d, "gate-coverage", "--report-dir", "/repo/tests/reports", "--report-only", "--json")
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-dir"); code != ExitUsage {
		t.Fatal("usage")
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestGateCoverageReport(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\nats-co-driver/internal/ci/a.go:1.1,2.2 2 1\nats-co-driver/internal/ci/a.go:3.1,4.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("ats-co-driver/internal/ci/a.go:1:\tFuncA\t\t100.0%\nats-co-driver/internal/ci/a.go:3:\tFuncB\t\t0.0%\ntotal:\t\t(statements)\t\t66.7%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("ats-co-driver/internal/ci\n"), 0o644)
	code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0)
	if code != ExitOK {
		t.Fatalf("report-only should pass: %d", code)
	}
	b, err := fs.ReadFile("/repo/rep/p4-coverage.json")
	if err != nil || !strings.Contains(string(b), "p4-coverage/v2") {
		t.Fatalf("json: %s %v", b, err)
	}
	for _, p := range []string{"/repo/rep/p4-coverage.md", "/repo/rep/p4-coverage-gaps.json", "/repo/rep/p4-coverage-gaps.md"} {
		if _, err := fs.ReadFile(p); err != nil {
			t.Fatalf("missing %s", p)
		}
	}
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", true, 0); code != ExitFail {
		t.Fatal("strict should fail")
	}
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", true, 1); code != ExitFail {
		t.Fatal("core rc should fail")
	}
}

func TestGateCoverageFullyCovered(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte(`{"exemptions":[]}`), 0o644)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\nats-co-driver/internal/ci/a.go:1.1,2.2 2 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("ats-co-driver/internal/ci/a.go:1:\tFuncA\t\t100.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", true, 0); code != ExitOK {
		t.Fatalf("fully covered strict should pass: %d", code)
	}
}

func TestPerFileHasAndTempBase(t *testing.T) {
	per := map[string]*coverageFileStat{"internal/ci/a.go": {}}
	if !perFileHas(per, "internal/ci") {
		t.Fatal("perFileHas hit")
	}
	if perFileHas(per, "internal/other") {
		t.Fatal("perFileHas miss")
	}
	if tempBase() == "" {
		t.Fatal("tempBase")
	}
	if osGetpid() <= 0 {
		t.Fatal("osGetpid")
	}
	if len(osEnviron()) == 0 {
		t.Fatal("osEnviron")
	}
	d, _, _ := testDeps(t)
	if pidOf(NewCmd(d)) <= 0 {
		t.Fatal("pidOf")
	}
}
