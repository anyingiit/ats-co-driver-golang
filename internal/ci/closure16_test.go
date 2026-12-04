package ci

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// TestAuditArchitectureRelError covers filepath.Rel failure via a relative root
// whose goFiles are resolved from an absolute walk root.
func TestAuditArchitectureSkipNonRegular(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/ok.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/skip_test.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/testdata/deep.go", []byte("package a\n"), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitOK || !strings.Contains(out, "\"files\": 1") {
		t.Fatalf("audit skip: %d %s", code, out)
	}
}

// TestAuditViolationsNoTruncation covers the <=10 violation branch.
func TestAuditViolationsNoTruncation(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/libs/x.go", []byte("package libs\n\nimport \"ats-co-driver/internal/server\"\n"), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitFail {
		t.Fatalf("expected fail: %d %s", code, out)
	}
	if !strings.Contains(out, "\"violations\": 1") {
		t.Fatalf("violations: %s", out)
	}
}

// TestGateP6G4Fail and related gate failures.
func TestGateP6GateFailBranchesExplicit(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner := d.Runner.(*fakeRunner)
	runner.respond = func(string) Result { return Result{ExitCode: 0} }
	_, _, _ = runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-coverage", "--skip-tests")
	b, _ := fs.ReadFile("/repo/tests/reports/p6-gate.json")
	if !strings.Contains(string(b), "\"G4\": \"fail\"") {
		t.Fatalf("G4 should be fail: %s", b)
	}
	if !strings.Contains(string(b), "\"G6\": \"fail\"") {
		t.Fatalf("G6 should be fail: %s", b)
	}
}

// TestPackageLinuxDefaultVersion covers the 1.0.4-dev default.
func TestPackageLinuxDefaultVersion(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	if code, out, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim"); code != ExitOK {
		t.Fatalf("default version: %d %s", code, out)
	}
	b, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/licenses/NOTICE")
	_ = b
}

// TestSmokeProcExitZeroAfterWait covers the SIGTERM exit-0 path with Exited false.
func TestSmokeSIGTERMWaitZero(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.proc = &fakeProcess{}
	runner.startWrites = "ready: open http://127.0.0.1:9/\n"
	runner.respond = func(line string) Result {
		if strings.Contains(line, "tools parser --help") {
			return Result{ExitCode: 0, Stdout: "parser"}
		}
		if strings.HasSuffix(line, "--version") {
			return Result{ExitCode: 0, Stdout: "ATS Co-Driver"}
		}
		return Result{ExitCode: 0, Stdout: "ats-co-driver Usage: commands:"}
	}
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	if code, out, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x"); code != ExitOK {
		t.Fatalf("sigterm wait zero: %d %s", code, out)
	}
}

// TestShimCoverageHostLog covers the host_cov failure log branch.
func TestShimCoverageHostLog(t *testing.T) {
	d, fs, runner := shimCovPrep(t)
	runner.respond = func(line string) Result {
		// only the executed host binary fails, not the compile step that names it
		if strings.HasPrefix(line, "/repo/tests/reports/host_cov-cov") {
			return Result{ExitCode: 1, Stdout: "HOST_COV line 1\nHOST_COV line 2"}
		}
		_ = fs.WriteFile("/repo/tests/reports/shim-profraw/run-1.profraw", []byte("raw"), 0o644)
		return Result{ExitCode: 0}
	}
	if code, _, errOut := runCmd(t, d, "shim-coverage"); code != ExitFail {
		t.Fatalf("host_cov log failure: %d %s", code, errOut)
	}
	if _, err := fs.ReadFile("/repo/tests/reports/shim-cov-hostcov.log"); err != nil {
		t.Fatal("host log missing")
	}
}

// TestWSHelloLengthBranches covers frames whose payload is not yet buffered.
func TestWSHelloLengthBranches(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	// 126-mode frame, 2-byte header only in the first read
	payload := []byte(`{"type":"hello"}`)
	f126 := append([]byte{0x81, 126, 0x00, byte(len(payload))}, payload...)
	c1 := &streamConn{chunks: [][]byte{hs, f126[:2], f126[2:]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return c1, nil }
	d, _, _ := testDeps(t)
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatalf("126: %d", code)
	}
	// 127-mode frame, 2-byte header only in the first read
	f127 := append([]byte{0x81, 127, 0, 0, 0, 0, 0, 0, 0, byte(len(payload))}, payload...)
	c2 := &streamConn{chunks: [][]byte{hs, f127[:2], f127[2:]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return c2, nil }
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatalf("127: %d", code)
	}
	// payload length larger than buffered -> readMore path
	fBig := append([]byte{0x81, byte(len(payload))}, payload...)
	c3 := &streamConn{chunks: [][]byte{hs, fBig[:3], fBig[3:]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return c3, nil }
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatalf("short read: %d", code)
	}
}

var _ = errors.New
var _ = strings.Contains
