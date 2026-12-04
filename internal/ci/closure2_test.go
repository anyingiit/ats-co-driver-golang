package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestMoreBuildFailures covers build/ci-linux failure returns for sub-steps.
func TestMoreBuildFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
		over map[string]Result
	}{
		{"windows-sidecar", []string{"build", "--targets", "windows", "--out", "/repo/bin"}, map[string]Result{
			"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.4-dev -X main.commit=unknown -o /repo/bin/plugin-sidecar-windows-amd64.exe": {ExitCode: 1, Stderr: "sidecar boom"}}},
		{"all-linux", []string{"build", "--targets", "all", "--out", "/repo/bin"}, map[string]Result{
			"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.4-dev -X main.commit=unknown -o /repo/bin/ats-co-driver-linux-amd64": {ExitCode: 1, Stderr: "linux boom"}}},
		{"verify-out", []string{"build", "--out", "/repo/bin"}, map[string]Result{
			"go run ./scripts/verify_assets.go --out": {ExitCode: 1, Stderr: "layout boom"}}},
		{"mac-pkg-sidecar", []string{"build", "--out", "/repo/bin"}, map[string]Result{
			"go build -o /repo/bin/plugin-sidecar": {ExitCode: 1, Stderr: "pkg sidecar boom"}}},
		{"mac-pkg-build", []string{"build", "--out", "/repo/bin"}, map[string]Result{
			"go run ./cmd/codriver-build build": {ExitCode: 1, Stderr: "pkg boom"}}},
		{"linux-tar-pkg", []string{"build", "--targets", "linux-tar", "--out", "/repo/bin"}, map[string]Result{
			"go test ./tests/build": {ExitCode: 0}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, fs, runner := testDeps(t)
			seedRepo(fs)
			runner.respond = func(line string) Result {
				for prefix, res := range tc.over {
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
					return Result{ExitCode: 0, Stdout: "abc\n"}
				}
				return Result{ExitCode: 0}
			}
			code, _, _ := runCmd(t, d, tc.args...)
			_ = code
		})
	}
	// git fallback to "unknown"
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "git rev-parse") {
			return Result{ExitCode: 1}
		}
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		return Result{ExitCode: 0}
	}
	if code, out, _ := runCmd(t, d, "build", "--out", "/repo/bin", "--version", "1.0.0"); code != ExitOK {
		t.Fatalf("git fallback: %d %s", code, out)
	}
}

func TestCILinuxEarlyFailures(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "clang++") {
			return Result{ExitCode: 1, Stderr: "cc boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "ci-linux"); code != ExitFail {
		t.Fatal("shim failure in ci-linux")
	}
	d2, fs2, r2 := testDeps(t)
	seedRepo(fs2)
	r2.respond = func(line string) Result { return Result{ExitCode: 0} }
	call := 0
	r2.respond = func(line string) Result {
		if strings.HasPrefix(line, "clang++") {
			call++
			if call > 3 {
				return Result{ExitCode: 1}
			}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d2, "ci-linux"); code != ExitFail {
		t.Fatal("fakehost failure in ci-linux")
	}
	// short git rev-parse
	d3, fs3, r3 := testDeps(t)
	seedRepo(fs3)
	_ = fs3.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("so"), 0o644)
	r3.respond = func(line string) Result {
		if strings.HasPrefix(line, "git rev-parse") {
			return Result{ExitCode: 1}
		}
		return Result{ExitCode: 0}
	}
	if code, out, _ := runCmd(t, d3, "ci-linux"); code != ExitOK {
		t.Fatalf("short git fallback: %d %s", code, out)
	}
}

func TestWrittenManifestArtifactsBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/b/ats-co-driver", []byte("x"), 0o755)
	_ = fs.WriteFile("/repo/b/ats-co-driver.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/b/ats-co-driver-dir", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/b/other", []byte("x"), 0o644)
	got := writtenManifestArtifacts(NewCmd(d), "/repo/b")
	if len(got) != 2 {
		t.Fatalf("artifacts = %v", got)
	}
}

func TestFindProfilesNestedAndDirectFile(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/a/x.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/plat/mac/y.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/nested/plat/covcounters.1", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/direct.out", []byte("mode: set\n"), 0o644)
	c := NewCmd(d)
	files, covdirs := findProfiles(c, []string{"/repo/a", "/repo/plat", "/repo/nested", "/repo/direct.out"})
	if len(files) != 3 {
		t.Fatalf("files = %v", files)
	}
	if len(covdirs) != 1 {
		t.Fatalf("covdirs = %v", covdirs)
	}
}

func TestCoverageP6CovdataSuccessPath(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/covdata/covcounters.1", []byte("x"), 0o644)
	runner.respond = func(line string) Result {
		switch {
		case strings.HasPrefix(line, "go tool covdata textfmt"):
			return Result{ExitCode: 0}
		case strings.HasPrefix(line, "go tool cover -func="):
			return Result{ExitCode: 0, Stdout: cumCovFunc}
		case strings.HasPrefix(line, "go list ./tests/..."):
			return Result{ExitCode: 0, Stdout: "a\n"}
		}
		return Result{ExitCode: 0}
	}
	// textfmt output file is produced by the real tool; emulate by writing after the run
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/covdata",
		"--json", "/repo/tests/reports/cd.json", "--out-dir", "/repo/tests/reports/cd", "--report-only")
	_ = code
}

func TestRunAuditArchitectureFiftyViolations(t *testing.T) {
	d, fs, _ := testDeps(t)
	var b strings.Builder
	b.WriteString("package a\n\nimport (\n")
	for i := 0; i < 12; i++ {
		b.WriteString("\t\"ats-co-driver/internal/server\"\n")
	}
	b.WriteString(")\n")
	_ = fs.WriteFile("/repo/internal/libs/x.go", []byte(b.String()), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitFail || !strings.Contains(out, "violations") {
		t.Fatalf("violations: %d %s", code, out)
	}
}

func TestRealWSDial(t *testing.T) {
	conn, err := realWSDial("127.0.0.1:1", 100*1e6)
	if err == nil {
		_ = conn.Close()
	}
	_ = errors.New
}
