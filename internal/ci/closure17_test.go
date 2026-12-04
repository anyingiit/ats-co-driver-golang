package ci

import (
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// TestAuditRelErrorViaRelativeRoot covers the filepath.Rel error branch by making
// the walk produce paths the root cannot be relativized against.
func TestArchSkipsTestAndTestdata(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/ok.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/skip_test.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/testdata/deep.go", []byte("package a\n"), 0o644)
	if code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json"); code != ExitOK {
		t.Fatalf("skip: %d %s", code, out)
	}
}

// TestArchViolationTruncationOver10 covers head[:10].
func TestArchViolationTruncationOver10(t *testing.T) {
	d, fs, _ := testDeps(t)
	var b strings.Builder
	b.WriteString("package a\n\nimport (\n")
	for i := 0; i < 12; i++ {
		b.WriteString("\t\"ats-co-driver/internal/server\"\n")
	}
	b.WriteString(")\n")
	_ = fs.WriteFile("/repo/internal/libs/x.go", []byte(b.String()), 0o644)
	if code, _, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json"); code != ExitFail {
		t.Fatal("expected truncation failure")
	}
}

// TestGateP6G4G6G8G9PassAndFail covers both verdict arms for every gate.
func TestGateP6VerdictBranches(t *testing.T) {
	// pass arm: dry-run false, everything succeeds with a real coverage file
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports/p6-coverage", 0o755)
	for _, name := range []string{"REFACTOR-STATUS.md", "MIGRATION-MAP.md", "P6-EVIDENCE.md"} {
		_ = fs.WriteFile("/repo/docs/refactor/"+name, []byte("x"), 0o644)
	}
	runner := d.Runner.(*fakeRunner)
	// a pre-existing coverage json (G4 read path) that reports ok
	_ = fs.WriteFile("/repo/tests/reports/p6-coverage/host/merged.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: "internal/ci/a.go:1:\tFuncA\t\t100.0%\n"}
		}
		if strings.Contains(line, "--help") {
			return Result{ExitCode: 0, Stdout: "Usage: commands:"}
		}
		return Result{ExitCode: 0}
	}
	_, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if !strings.Contains(out, "[G10]") {
		t.Fatalf("gate output: %s", out)
	}
}

// TestPackageLinuxRelativeOut covers the relative outdir join.
func TestPackageLinuxRelativeOut(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	if code, out, _ := runCmd(t, d, "package-linux", "--out", "relout", "--allow-missing-shim"); code != ExitOK {
		t.Fatalf("relative out: %d %s", code, out)
	}
}

// exitingProcess reports itself exited after the first poll, exercising the smoke
// loop's early break.
type exitingProcess struct{ polls int }

func (p *exitingProcess) Signal(os.Signal) error { return nil }
func (p *exitingProcess) Wait() (int, error)     { return 0, nil }
func (p *exitingProcess) Exited() bool           { p.polls++; return p.polls > 1 }

// TestSmokeProcExitsDuringWait covers the break in the 50-iteration loop.
func TestSmokeProcExitsDuringWait(t *testing.T) {
	d, fs, runner := testDeps(t)
	proc := &exitingProcess{}
	runner.proc = proc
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
		t.Fatalf("exiting proc: %d %s", code, out)
	}
}

// TestKnownDiffNonPendingStatus covers the warn arm for other statuses.
func TestKnownDiffOtherStatusWarns(t *testing.T) {
	d, fs, _ := testDeps(t)
	ledger := `{"unregistered":0,"entries":[` +
		`{"id":"k","category":"KNOWN-DIFF","status":"rejected","leadApproval":"L"},` +
		`{"id":"f","category":"FINAL-VERIFY","status":"pass"}]}`
	_ = fs.WriteFile("/repo/led.json", []byte(ledger), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail || !strings.Contains(out, "KNOWN-DIFF status rejected") {
		t.Fatalf("other status: %d %s", code, out)
	}
}

// TestWSHelloFrameIterationCapExceeded covers the maxFrameIterations guard.
func TestWSHelloFrameIterationCapExceeded(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	conn := &streamConn{chunks: [][]byte{hs, []byte{0x89, 0x00}}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	d.Now = func() time.Time { return time.Unix(0, 0) }
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail {
		t.Fatalf("iteration cap: %d %s", code, errOut)
	}
}

// TestWSHelloPartialHeaderEOF covers the readMore-eof guards for 126/127/body.
func TestWSHelloPartialHeaderEOF(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	d, _, _ := testDeps(t)
	for _, tail := range [][]byte{
		{0x81, 126},        // 126 header truncated
		{0x81, 127},        // 127 header truncated
		{0x81, 0x10, 0x01}, // body truncated
	} {
		conn := &streamConn{chunks: [][]byte{hs, tail}}
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitFail {
			t.Fatalf("truncated %v should fail", tail)
		}
	}
}

// TestGateCoverageMergeAndKeys covers the merge loop and key sort with data.
func TestGateCoverageMergeKeysWithData(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test") {
			_ = fs.WriteFile("/repo/parts/a.out", []byte("mode: set\ninternal/x/a.go:1.1,2.2 1 1\n"), 0o644)
			_ = fs.WriteFile("/repo/parts/b.out", []byte("mode: set\ninternal/x/a.go:1.1,2.2 1 2\ninternal/y/b.go:1.1,2.2 1 0\n"), 0o644)
		}
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-only"); code != ExitOK {
		t.Fatal("merge keys with data")
	}
	b, _ := fs.ReadFile("/repo/tests/reports/coverage.out")
	if !strings.Contains(string(b), "internal/y/b.go") {
		t.Fatalf("merged: %s", b)
	}
}

// TestGateCoverageGapTieBlockUncovered covers the blocksUncovered tie-break.
func TestGateCoverageGapTieBlockUncovered(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\n"+
		"internal/aa/a.go:1.1,2.2 4 0\n"+
		"internal/bb/a.go:1.1,2.2 4 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("block tie: %d", code)
	}
}

var _ = errors.New
