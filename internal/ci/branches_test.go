package ci

import (
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

type streamConn struct {
	chunks [][]byte
	idx    int
	wrote  []byte
	reads  int
}

func (s *streamConn) Read(p []byte) (int, error) {
	s.reads++
	if s.reads > 100000 {
		return 0, errors.New("read budget exhausted")
	}
	if s.idx >= len(s.chunks) {
		return 0, errors.New("eof")
	}
	n := copy(p, s.chunks[s.idx])
	s.idx++
	return n, nil
}
func (s *streamConn) Write(p []byte) (int, error) {
	s.wrote = append(s.wrote, p...)
	return len(p), nil
}
func (s *streamConn) Close() error                     { return nil }
func (s *streamConn) LocalAddr() net.Addr              { return netAddr{} }
func (s *streamConn) RemoteAddr() net.Addr             { return netAddr{} }
func (s *streamConn) SetDeadline(time.Time) error      { return nil }
func (s *streamConn) SetReadDeadline(time.Time) error  { return nil }
func (s *streamConn) SetWriteDeadline(time.Time) error { return nil }

type netAddr struct{}

func (netAddr) Network() string { return "tcp" }
func (netAddr) String() string  { return "x:0" }

func frameWithLen(opcode byte, payloadLen int) []byte {
	out := []byte{0x80 | opcode}
	switch {
	case payloadLen < 126:
		out = append(out, byte(payloadLen))
	case payloadLen < 65536:
		out = append(out, 126, byte(payloadLen>>8), byte(payloadLen))
	default:
		out = append(out, 127)
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(payloadLen))
		out = append(out, b[:]...)
	}
	return out
}

func TestWSHelloFragmentedFrames(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")

	run := func(t *testing.T, chunks [][]byte) (int, string) {
		t.Helper()
		conn := &streamConn{chunks: chunks}
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, out, _ := runCmd(t, d, "ws-hello", "http://h:1")
		return code, out
	}

	bigPayload := []byte("{\"type\":\"hello\",\"v\":\"" + strings.Repeat("a", 130) + "\"}")
	frame := append(frameWithLen(1, len(bigPayload)), bigPayload...)
	chunks := [][]byte{hs}
	for i := 0; i < len(frame); i++ {
		chunks = append(chunks, frame[i:i+1])
	}
	if code, out := run(t, chunks); code != ExitOK || !strings.Contains(out, "hello") {
		t.Fatalf("fragmented 16-bit: %d %s", code, out)
	}

	hugePayload := []byte("{\"type\":\"hello\",\"v\":\"" + strings.Repeat("b", 65600) + "\"}")
	huge := append(frameWithLen(1, len(hugePayload)), hugePayload...)
	chunks2 := [][]byte{hs, huge[:1]}
	for i := 1; i < 12; i++ {
		chunks2 = append(chunks2, huge[i:i+1])
	}
	for rest := huge[12:]; len(rest) > 0; {
		n := len(rest)
		if n > 4096 {
			n = 4096
		}
		chunks2 = append(chunks2, rest[:n])
		rest = rest[n:]
	}
	if code, out := run(t, chunks2); code != ExitOK || !strings.Contains(out, "hello") {
		t.Fatalf("fragmented 64-bit: %d %s", code, out)
	}
}

func TestWSHelloPartialPayloadAndSmallReads(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	payload := []byte("{\"type\":\"state\"}")
	frame := append([]byte{0x81, byte(len(payload))}, payload...)
	chunks := [][]byte{hs, frame[:3], frame[3:]}
	conn := &streamConn{chunks: chunks}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	code, out, _ := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitOK || !strings.Contains(out, "state") {
		t.Fatalf("partial payload: %d %s", code, out)
	}
	conn2 := &streamConn{chunks: [][]byte{hs, frame[:1]}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn2, nil }
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail || !strings.Contains(errOut, "connection closed before hello") {
		t.Fatalf("closed: %d %s", code, errOut)
	}
}

func TestPyJSONMoreBranches(t *testing.T) {
	for _, f := range []float64{1e15, 1e16, 1.5e-5, 100.0, 1e-4, -1e20, 0.1} {
		if got := pyFloatRepr(f); got == "" {
			t.Fatalf("pyFloatRepr(%v) empty", f)
		}
	}
	got := string(MarshalPyJSON(Obj("a", nil, "b", Obj(), "c", []any{}), -1))
	if got != "{\"a\": null, \"b\": {}, \"c\": []}" {
		t.Fatalf("nested = %q", got)
	}
	for _, src := range []string{"\"\\b\\f\\n\\r\\t\"", "1e-3", "-1.5e2", "{\"a\":{\"b\":[]}}", "[{\"a\":1}]"} {
		if _, err := PyLoad([]byte(src)); err != nil {
			t.Fatalf("PyLoad(%q): %v", src, err)
		}
	}
	for _, src := range []string{"\"\\z\"", "{\"a\" 1}", "{\"a\":1 \"b\"}", "[1 2]", "\"\\u12\"", "{\"a\":1}extra", "{\"a\":1,}"} {
		if _, err := PyLoad([]byte(src)); err == nil {
			t.Fatalf("PyLoad(%q) expected error", src)
		}
	}
	if _, err := PyLoad([]byte("truex")); err == nil {
		t.Fatal("truex")
	}
}

func TestGateP6MoreBranches(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-race", "--skip-tests", "--dry-run")
	if code != ExitOK {
		t.Fatalf("race dry: %d %s", code, out)
	}
	d2, fs2, r2 := testDeps(t)
	_ = fs2.MkdirAll("/repo/tests/reports", 0o755)
	_ = fs2.WriteFile("/repo/tests/reports/p6-coverage.json", []byte("{\"ok\":true}"), 0o644)
	r2.respond = gateRunner(nil)
	code, _, _ = runCmd(t, d2, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-race", "--skip-tests", "--json")
	if code != ExitOK {
		t.Fatalf("race run: %d", code)
	}
	if code, _, _ := runCmd(t, d2, "gate-p6", "--report-dir"); code != ExitUsage {
		t.Fatal("usage")
	}
}

func TestGateP6CoverageCollectFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner := d.Runner.(*fakeRunner)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test -p 1 ./tests/go/parser") {
			return Result{ExitCode: 1}
		}
		return Result{ExitCode: 0}
	}
	_, _, _ = runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-coverage")
}

func TestGateCoverageParsingBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\nbad line\nother/pkg.go:1.1,2.2 1 1\ninternal/ci/a.go:x 1 1\ninternal/ci/a.go:1.1,2.2 2 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("bad func line\nother/pkg.go:1:\tX\t\t0.0%\ninternal/ci/a.go:1:\tFuncA\t\t100.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte("other/mod\nats-co-driver/internal/ci\ncmd/x\n"), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("parsing branches: %d", code)
	}
	d2, fs2, _ := testDeps(t)
	_ = fs2.WriteFile("/repo/rep2/p4-coverage-func.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d2), "/repo/rep2", "/repo/missing.out", false, 0); code != ExitOK {
		t.Fatalf("missing merged: %d", code)
	}
}

func TestGateCoverageExemptionIssues(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte("{\"exemptions\":[{\"path\":\"a.go\"}]}"), 0o644)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\nats-co-driver/internal/ci/a.go:1.1,2.2 2 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("ats-co-driver/internal/ci/a.go:1:\tFuncA\t\t100.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", true, 0); code != ExitFail {
		t.Fatal("exemption issue should fail strict")
	}
}

func TestCoverageP6GroupFileAndBadLines(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/cov/host/x.out", []byte(cumCovOut+"\nbad line\ninternal/x.go:1.1,2.2 a b\n"), 0o644)
	_ = fs.WriteFile("/repo/cov/groups.txt", []byte("libs 0\ncmd\nbroken x\n"), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/repo/cov/host",
		"--json", "/repo/tests/reports/g.json", "--out-dir", "/repo/tests/reports/g",
		"--groups", "/repo/cov/groups.txt", "--report-only")
	if code != ExitOK {
		t.Fatalf("groups: %d", code)
	}
}
