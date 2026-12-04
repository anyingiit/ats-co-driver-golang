package ci

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

func TestGateCoverageBadPartsLinesAndMerge(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/parts/a.out", []byte("mode: set\n"+
		"internal/x.go:1.1,2.2 1\n"+
		"internal/x.go:1.1,2.2 1 1\n"+
		"internal/x.go:1.1,2.2 z 1\n"+
		"internal/x.go:1.1,2.2 1 z\n"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-only"); code != ExitOK {
		t.Fatalf("bad parts: %d", code)
	}
	if _, err := fs.ReadFile("/repo/tests/reports/coverage.out"); err != nil {
		t.Fatal("merged profile missing")
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-dir", "relrep", "--report-only"); code != ExitOK {
		t.Fatal("relative report dir")
	}
}

func TestGateCoverageReportCutAndSkip(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(
		"internal/ci/a.go:1:\tFuncA\t\t100.0%\n"+
			"internal/ci/a.go:no-line:\tFuncB\t\t0.0%\n"+
			"internal/ci/a.go:1:\tFuncC\t\tnot-a-percent%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("func parse: %d", code)
	}
}

func TestGateCoverageReportNoPackagesProfiled(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/zzz/a.go:1.1,2.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("ats-co-driver/internal/other\n"), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("auto-create pkg: %d", code)
	}
}

func TestGateCoverageGapSortThirdTie(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/bb/a.go:1.1,2.2 3 0\ninternal/aa/a.go:1.1,2.2 3 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("tie sort: %d", code)
	}
}

func TestCheckP5LedgerRelativeJSONMissing(t *testing.T) {
	d, fs, _ := testDeps(t)
	code, _, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/missing.json", "--json", "rel/x.json")
	if code != ExitFail {
		t.Fatalf("unreadable: %d", code)
	}
	if _, err := fs.ReadFile("/repo/rel/x.json"); err != nil {
		t.Fatal("relative json not written")
	}
}

func TestCheckP5LedgerUnregisteredString(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/led.json", []byte(`{"unregistered":"n/a","entries":[]}`), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail || !strings.Contains(out, "unregistered") {
		t.Fatalf("unregistered string: %d %s", code, out)
	}
}

func TestCheckP5LedgerMalformedRelativeJSON(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/bad.json", []byte("{oops"), 0o644)
	code, _, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/bad.json", "--json", "rel/bad.json")
	if code != ExitFail {
		t.Fatalf("malformed: %d", code)
	}
}

func TestCheckP5LedgerBlockedTruncation(t *testing.T) {
	d, fs, _ := testDeps(t)
	var b strings.Builder
	b.WriteString(`{"unregistered":0,"entries":[`)
	for i := 0; i < 8; i++ {
		b.WriteString(`{"id":"b` + string(rune('0'+i)) + `","status":"blocked","phase":"P5"},`)
	}
	b.WriteString(`{"id":"f","category":"FINAL-VERIFY","status":"pass"}]}`)
	_ = fs.WriteFile("/repo/led.json", []byte(b.String()), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail || !strings.Contains(out, "blocked entries outside P6") {
		t.Fatalf("blocked truncation: %d %s", code, out)
	}
}

type noProgressConn struct{}

func (noProgressConn) Read([]byte) (int, error)         { return 0, nil }
func (noProgressConn) Write(p []byte) (int, error)      { return len(p), nil }
func (noProgressConn) Close() error                     { return nil }
func (noProgressConn) LocalAddr() net.Addr              { return netAddr{} }
func (noProgressConn) RemoteAddr() net.Addr             { return netAddr{} }
func (noProgressConn) SetDeadline(time.Time) error      { return nil }
func (noProgressConn) SetReadDeadline(time.Time) error  { return nil }
func (noProgressConn) SetWriteDeadline(time.Time) error { return nil }

type connReader struct{ conn noProgressConn }

func (c *connReader) Read(p []byte) (int, error) { return c.conn.Read(p) }

func TestReadMoreNoProgress(t *testing.T) {
	var buf []byte
	rdr := bufio.NewReader(&connReader{conn: noProgressConn{}})
	if _, eof := readMore(rdr, &buf); !eof {
		t.Fatal("readMore should report eof for 0,nil")
	}
}

func TestWSHelloURLParsing(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	d, _, _ := testDeps(t)
	wsDial = func(string, time.Duration) (net.Conn, error) { return &streamConn{}, nil }
	code, _, errOut := runCmd(t, d, "ws-hello", "h:1")
	if code != ExitFail || !strings.Contains(errOut, "no handshake response") {
		t.Fatalf("no scheme: %d %s", code, errOut)
	}
	wsDial = func(string, time.Duration) (net.Conn, error) { return &streamConn{}, nil }
	code, _, _ = runCmd(t, d, "ws-hello", "ws://h:1/ws")
	if code != ExitFail {
		t.Fatalf("with path: %d", code)
	}
}

func TestWSHelloFrameIterationCap(t *testing.T) {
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

func TestWSHelloExtendedLengthPartial(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	payload := []byte(`{"type":"hello"}`)
	frame := append([]byte{0x81, 126, 0x00, byte(len(payload))}, payload...)
	conn := &streamConn{chunks: [][]byte{hs, frame[:2], frame[2:]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatalf("126 partial header: %d", code)
	}
	frame2 := append([]byte{0x81, 127, 0, 0, 0, 0, 0, 0, 0, byte(len(payload))}, payload...)
	conn2 := &streamConn{chunks: [][]byte{hs, frame2[:2], frame2[2:]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn2, nil }
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
		t.Fatalf("127 partial header: %d", code)
	}
	conn3 := &streamConn{chunks: [][]byte{hs, []byte{0x88, 0x00}}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn3, nil }
	if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitFail {
		t.Fatal("close frame")
	}
}

func TestWSHelloPayloadSuffixAfterPing(t *testing.T) {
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
		t.Fatal("ping then hello in one buffer")
	}
}
