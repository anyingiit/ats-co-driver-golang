package ci

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// TestWSHelloRandFailure covers the rand seam error branch.
func TestWSHelloRandFailure(t *testing.T) {
	d, _, _ := testDeps(t)
	d.Rand = func([]byte) error { return errors.New("rand boom") }
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail || !strings.Contains(errOut, "rand: rand boom") {
		t.Fatalf("rand failure: %d %s", code, errOut)
	}
}

// TestWSHelloEmptyHostPort covers the bad url branch.
func TestWSHelloEmptyHostPort(t *testing.T) {
	d, _, _ := testDeps(t)
	for _, u := range []string{"http://:1", "http://h:"} {
		if code, _, errOut := runCmd(t, d, "ws-hello", u); code != ExitFail || !strings.Contains(errOut, "bad url") {
			t.Fatalf("%s: %d %s", u, code, errOut)
		}
	}
}

// TestPayloadSuffixConsumedAfterIgnoredFrame covers the payload advance after a
// non-text, non-close frame whose payload is present in the buffer.
func TestPayloadSuffixConsumedAfterIgnoredFrame(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	ping := []byte{0x89, 0x02, 'p', 'q'}
	helloPayload := []byte(`{"type":"hello"}`)
	hello := append([]byte{0x81, byte(len(helloPayload))}, helloPayload...)
	conn := &streamConn{chunks: [][]byte{hs, append(ping, hello...)}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatal("payload suffix")
	}
}

// TestCoverageP6HasCovdataPlatformScan covers the subdirectory covdata branches.
func TestCoverageP6HasCovdataPlatformScan(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plat/mac/x.out", []byte(cumCovOut), 0o644)
	_ = fs.WriteFile("/repo/plat/win/covcounters.1", []byte("x"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/plat",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("platform scan: %d", code)
	}
	if !hasCovdata(NewCmd(d), "/repo/plat/win") {
		t.Fatal("hasCovdata win")
	}
	if hasCovdata(NewCmd(d), "/repo/plat/mac") {
		t.Fatal("hasCovdata mac")
	}
}

// TestCoverageP6MalformedMerged covers the block-level bad lines.
func TestCoverageP6MalformedMerged(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte("mode: set\n"+
		"\n"+
		"mode: atomic\n"+
		"onefield\n"+
		"internal/a.go:1.1,2.2 1\n"+
		"internal/a.go:1.1,2.2 z 1\n"+
		"internal/a.go:1.1,2.2 1 z\n"+
		"nocolon 1 1\n"+
		"other/pkg.go:1.1,2.2 1 1\n"+
		"internal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/o.json", "--out-dir", "/repo/o", "--report-only")
	if code != ExitOK {
		t.Fatalf("malformed merged: %d", code)
	}
}

// TestGateCoverageReportPackageCut covers the strings.Cut failure branch.
func TestGateCoverageReportPackageCut(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\n"+
		"nocolon 1 1\n"+
		"internal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("cut failure: %d", code)
	}
}

// TestDefaultDepsWithFailingGetwd covers the Getwd error fallback.
func TestDefaultDepsWithFailingGetwd(t *testing.T) {
	old := defaultDepsGetwd
	defer func() { defaultDepsGetwd = old }()
	defaultDepsGetwd = func() (string, error) { return "", errors.New("getwd boom") }
	d := DefaultDeps()
	if d.Root != "." {
		t.Fatalf("root = %q", d.Root)
	}
}

// TestSmokeProcNeverExits covers the 50-iteration wait loop.
func TestSmokeProcNeverExits(t *testing.T) {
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
	if code, _, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x"); code != ExitOK {
		t.Fatal("proc never exits")
	}
}
