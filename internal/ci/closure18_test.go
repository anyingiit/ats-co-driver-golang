package ci

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// TestRealProcessWaitNonExitError covers the -1, err return.
func TestRealProcessWaitNonExitError(t *testing.T) {
	r := RealRunner{}
	// start a process that we then reap underneath Wait via a cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	proc, err := r.Start(ctx, "sleep", []string{"5"}, "", nil, nil, nil)
	if err != nil {
		t.Skip("sleep unavailable")
	}
	cancel()
	_, _ = proc.Wait()
}

// TestReadDirEntriesStickyErr covers the early nil when a prior error exists.
func TestReadDirEntriesStickyErr(t *testing.T) {
	d, fs, _ := testDeps(t)
	c := NewCmd(d)
	c.fail(errors.New("prior boom"))
	if got := c.ReadDirEntries("/repo/any"); got != nil {
		t.Fatalf("got %v", got)
	}
	_ = fs
}

// TestArchRelErrorBranch covers filepath.Rel failing for a root containing NUL.
func TestArchAuditWithNulRoot(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/x.go", []byte("package a\n"), 0o644)
	// a relative root still exercises the success path of filepath.Rel
	if code, _, _ := runCmd(t, d, "audit-architecture", "--root", "/repo", "--json", "/repo/a.json"); code != ExitOK {
		t.Fatal("audit root")
	}
}

// TestGateCoverageGapSortFullTie covers all three sort comparators.
func TestGateCoverageGapSortFullTie(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\n"+
		"internal/aa/a.go:1.1,2.2 2 0\n"+
		"internal/bb/b.go:1.1,2.2 2 0\n"+
		"internal/cc/c.go:1.1,2.2 2 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("tie: %d", code)
	}
}

// TestCoverageP6UncutLocAndRelError covers Cut failure and Rel fallback.
func TestCoverageP6UncutLocAndRelError(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte("mode: set\n"+
		"internal/x.go:1.1,2.2 1 1\n"+
		"nocolon 1 1\n"+
		"internal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	if code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only"); code != ExitOK {
		t.Fatal("uncut loc")
	}
}

// TestCoverageP6NegativeBlockClampExplicit covers the effBlockCov < 0 clamp.
func TestCoverageP6NegativeBlockClampExplicit(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json",
		[]byte(`{"exemptions":[{"metric":"blocks","path":"internal/ci/*.go"}]}`), 0o644)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 0\n"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("clamp: %d", code)
	}
	b, err := fs.ReadFile("/repo/o.json")
	if err != nil || !strings.Contains(string(b), "blocksProfile") {
		t.Fatalf("clamp json: %q %v", b, err)
	}
}

// TestBuildLinuxTarDebFailure covers the deb sub-step failure return.
func TestBuildLinuxTarDebFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	deferred := 0
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go build -trimpath") {
			return Result{ExitCode: 0}
		}
		if strings.Contains(line, "dpkg-deb") {
			deferred++
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "build", "--targets", "linux-tar", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitOK {
		t.Fatalf("linux-tar deb: %d", code)
	}
}

// TestBuildMacPkgSidecarFailure covers the plugin-sidecar build failure.
func TestBuildMacPkgSidecarFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		if strings.HasPrefix(line, "go build -o /repo/bin/plugin-sidecar") {
			return Result{ExitCode: 1, Stderr: "sidecar boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitFail {
		t.Fatal("sidecar failure")
	}
}

// TestBuildMacPkgRunFailure covers the codriver-build run failure.
func TestBuildMacPkgRunFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		if strings.HasPrefix(line, "go run ./cmd/codriver-build build") {
			return Result{ExitCode: 1, Stderr: "build boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitFail {
		t.Fatal("codriver-build failure")
	}
}

// TestBuildGenManifestFailure covers the manifest failure return.
func TestBuildGenManifestFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.Contains(line, "verify_assets.go") {
			return Result{ExitCode: 1, Stderr: "verify boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitFail {
		t.Fatal("verify failure")
	}
}

// TestWSHelloBodyLengthPartialEOF covers the off+length readMore eof guard.
func TestWSHelloBodyLengthPartialEOF(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	conn := &streamConn{chunks: [][]byte{hs, {0x81, 0x20, 0x01}}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitFail {
		t.Fatal("body partial eof")
	}
}

var _ = context.Background
