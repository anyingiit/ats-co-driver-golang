package ci

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// seedRepo creates a minimal fake repo tree in the mem FS.
func seedRepo(fs *memFS) {
	_ = fs.WriteFile("/repo/assets/asset-manifest.json", []byte("{\"files\":[{\"path\":\"a\",\"license\":\"MIT\"}]}"), 0o644)
	_ = fs.WriteFile("/repo/go.sum", []byte("sum"), 0o644)
	_ = fs.WriteFile("/repo/LICENSE", []byte("GPL"), 0o644)
	_ = fs.WriteFile("/repo/README.md", []byte("readme"), 0o644)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte("{\"exemptions\":[]}"), 0o644)
	_ = fs.WriteFile("/repo/tests/scripts/arch-allowlist.txt", []byte("# c\nats-co-driver/internal/launcher:net\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/a.go", []byte("package a\n\nimport (\n\t\"fmt\"\n\t\"os/exec\"\n)\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/a_test.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/testdata/x.go", []byte("package a\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/launcher/l.go", []byte("package launcher\n\nimport (\n\t\"net\"\n\t\"os/exec\"\n)\n"), 0o644)
	_ = fs.WriteFile("/repo/cmd/x/main.go", []byte("package main\n\nimport \"ats-co-driver/tests/lib\"\n"), 0o644)
	_ = fs.WriteFile("/repo/assets/golden/MANIFEST.json", []byte("{}"), 0o644)
}

func TestAuditArchitecture(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(string) Result { return Result{ExitCode: 0} }
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "tests/reports/arch.json")
	if code != ExitFail {
		t.Fatalf("expected violations, code=%d out=%s", code, out)
	}
	if !strings.Contains(out, "\"violations\": 1") {
		t.Fatalf("stdout = %s", out)
	}
	b, rerr := fs.ReadFile("/repo/tests/reports/arch.json")
	if rerr != nil || !strings.Contains(string(b), "p6/arch-audit/v1") {
		t.Fatalf("report missing: %s", b)
	}
	d2, fs2, _ := testDeps(t)
	_ = fs2.WriteFile("/repo/internal/a/a.go", []byte("package a\n"), 0o644)
	code, out, _ = runCmd(t, d2, "audit-architecture")
	if code != ExitOK || !strings.Contains(out, "\"ok\": true") {
		t.Fatalf("clean audit: code=%d out=%s", code, out)
	}
	code, _, errOut := runCmd(t, d, "audit-architecture", "--root")
	if code != ExitUsage || !strings.Contains(errOut, "--root") {
		t.Fatalf("usage: %d %s", code, errOut)
	}
	code, _, errOut = runCmd(t, d, "audit-architecture", "--json")
	if code != ExitUsage || !strings.Contains(errOut, "--json") {
		t.Fatalf("usage json: %d %s", code, errOut)
	}
	code, _, _ = runCmd(t, d, "audit-architecture", "--bogus")
	if code != ExitUsage {
		t.Fatalf("unknown arg: %d", code)
	}
}

func TestGateArch(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go list") {
			return Result{ExitCode: 0, Stdout: "ats-co-driver/internal/launcher|net,os/exec\n" +
				"ats-co-driver/internal/libs|fmt\nats-co-driver/internal/x|net\n"}
		}
		return Result{}
	}
	code, out, _ := runCmd(t, d, "gate-arch")
	if code != ExitOK || !strings.Contains(out, "packages=1 violations=1") {
		t.Fatalf("gate-arch: code=%d out=%s", code, out)
	}
	if !strings.Contains(out, "ARCH-VIOLATION: internal/launcher imports os/exec") {
		t.Fatalf("missing violation line: %s", out)
	}
	code, out, _ = runCmd(t, d, "gate-arch", "--strict")
	if code != ExitFail {
		t.Fatalf("strict should fail: %d %s", code, out)
	}
	runner.respond = func(string) Result { return Result{ExitCode: 1} }
	code, out, _ = runCmd(t, d, "gate-arch")
	if code != ExitOK || !strings.Contains(out, "packages=0 violations=0") {
		t.Fatalf("list failure: %d %s", code, out)
	}
	if code, _, _ = runCmd(t, d, "gate-arch", "--bogus"); code != ExitUsage {
		t.Fatalf("unknown arg: %d", code)
	}
}

func TestGenManifest(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = func(line string) Result {
		if line == "go version" {
			return Result{ExitCode: 0, Stdout: "go version go1.27.4 darwin/arm64\n"}
		}
		return Result{}
	}
	_ = fs.WriteFile("/repo/out/ats-co-driver", []byte("bin"), 0o755)
	_ = fs.WriteFile("/repo/out/ats-co-driver-x.exe", []byte("x"), 0o755)
	_ = fs.WriteFile("/repo/out/other.txt", []byte("o"), 0o644)
	_ = fs.WriteFile("/repo/assets/asset-manifest.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/go.sum", []byte("sum"), 0o644)
	code, out, _ := runCmd(t, d, "gen-manifest", "--out", "/repo/out", "--version", "1.2.3",
		"--commit", "abc", "--built-at", "2026-01-01T00:00:00Z")
	if code != ExitOK || !strings.Contains(out, "\"artifacts\": 2") {
		t.Fatalf("gen-manifest: %d %s", code, out)
	}
	b, rerr := fs.ReadFile("/repo/out/build-manifest.json")
	if rerr != nil || !strings.Contains(string(b), "\"schemaVersion\": 1") || !strings.HasSuffix(string(b), "\n") {
		t.Fatalf("manifest: %s", b)
	}
	for _, args := range [][]string{
		{"gen-manifest"},
		{"gen-manifest", "--out"},
		{"gen-manifest", "--out", "/o", "--version"},
		{"gen-manifest", "--out", "/o", "--version", "1", "--commit"},
		{"gen-manifest", "--out", "/o", "--version", "1", "--commit", "c", "--built-at"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("expected usage for %v, got %d", args, code)
		}
	}
	if code, _, _ := runCmd(t, d, "gen-manifest", "--bogus"); code != ExitUsage {
		t.Fatalf("unknown flag: %d", code)
	}
	d2, fs2, r2 := testDeps(t)
	r2.respond = func(string) Result { return Result{ExitCode: 1} }
	_ = fs2.WriteFile("/repo/out/ats-co-driver", []byte("b"), 0o755)
	code, _, _ = runCmd(t, d2, "gen-manifest", "--out", "out", "--version", "1.0.0",
		"--commit", "c", "--built-at", "2026-01-01T00:00:00Z", "all")
	if code != ExitOK {
		t.Fatalf("defaults: %d", code)
	}
	b2, _ := fs2.ReadFile("/repo/out/build-manifest.json")
	if !strings.Contains(string(b2), "\"targets\": \"all\"") {
		t.Fatalf("targets: %s", b2)
	}
}

func TestCheckP5Ledger(t *testing.T) {
	ledger := "{\"unregistered\":0,\"entries\":[" +
		"{\"id\":\"k1\",\"category\":\"KNOWN-DIFF\",\"status\":\"approved\",\"leadApproval\":\"L\"}," +
		"{\"id\":\"a1\",\"category\":\"ACCEPTED-DIFF\",\"status\":\"approved\",\"leadApproval\":\"L\"}," +
		"{\"id\":\"g1\",\"category\":\"GAP-CLOSED\"},{\"id\":\"g2\",\"category\":\"GAP-CLOSED\"}," +
		"{\"id\":\"g3\",\"category\":\"GAP-CLOSED\"},{\"id\":\"g4\",\"category\":\"GAP-CLOSED\"}," +
		"{\"id\":\"g5\",\"category\":\"GAP-CLOSED\"},{\"id\":\"g6\",\"category\":\"GAP-CLOSED\"}," +
		"{\"id\":\"g7\",\"category\":\"GAP-CLOSED\"}," +
		"{\"id\":\"f1\",\"category\":\"FINAL-VERIFY\",\"status\":\"pass\"}," +
		"{\"id\":\"b1\",\"status\":\"blocked\",\"phase\":\"P6\"}]}"
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/docs/refactor/evidence/p5/diff-ledger-final.json", []byte(ledger), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--repo", "/repo", "--json", "tests/reports/led.json")
	if code != ExitOK || !strings.Contains(out, "\"ok\": true") {
		t.Fatalf("ledger ok: %d %s", code, out)
	}
	b, rerr := fs.ReadFile("/repo/tests/reports/led.json")
	if rerr != nil || !strings.Contains(string(b), "p6/p5-ledger-check/v1") {
		t.Fatalf("ledger json: %s", b)
	}
	bad := "{\"unregistered\":2,\"entries\":[" +
		"{\"id\":\"k1\",\"category\":\"KNOWN-DIFF\",\"status\":\"pending-approval\"}," +
		"{\"id\":\"k2\",\"category\":\"KNOWN-DIFF\",\"status\":\"approved\",\"leadApproval\":\"L\"}," +
		"{\"id\":\"a1\",\"category\":\"ACCEPTED-DIFF\",\"status\":\"rejected\"}," +
		"{\"id\":\"f1\",\"category\":\"FINAL-VERIFY\",\"status\":\"fail\"}," +
		"{\"id\":\"b1\",\"status\":\"deferred\",\"phase\":\"P5\"}]}"
	_ = fs.WriteFile("/repo/docs/refactor/evidence/p5/diff-ledger-final.json", []byte(bad), 0o644)
	code, out, _ = runCmd(t, d, "check-p5-ledger", "--repo", "/repo", "--json", "/repo/tests/reports/led2.json")
	if code != ExitFail || !strings.Contains(out, "\"ok\": false") {
		t.Fatalf("ledger bad: %d %s", code, out)
	}
	if !strings.Contains(out, "unregistered != 0") || !strings.Contains(out, "GAP-CLOSED < 7") {
		t.Fatalf("missing errors: %s", out)
	}
	code, out, _ = runCmd(t, d, "check-p5-ledger", "--ledger", "/missing.json", "--json", "/repo/t.json")
	if code != ExitFail || !strings.Contains(out, "\"ledger unreadable") {
		t.Fatalf("unreadable: %d %s", code, out)
	}
	_ = fs.WriteFile("/repo/bad.json", []byte("{oops"), 0o644)
	code, _, _ = runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/bad.json", "--json", "/repo/t2.json")
	if code != ExitFail {
		t.Fatalf("malformed: %d", code)
	}
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--repo"); code != ExitUsage {
		t.Fatal("usage repo")
	}
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--ledger"); code != ExitUsage {
		t.Fatal("usage ledger")
	}
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--json"); code != ExitUsage {
		t.Fatal("usage json")
	}
	if code, _, _ := runCmd(t, d, "check-p5-ledger", "--bogus"); code != ExitUsage {
		t.Fatal("usage unknown")
	}
	d3, fs3, _ := testDeps(t)
	d3.Env = func(k string) string {
		if k == "MAIN_REPO" {
			return "/repo"
		}
		return ""
	}
	_ = fs3.WriteFile("/repo/docs/refactor/evidence/p5/diff-ledger-final.json", []byte(ledger), 0o644)
	if code, _, _ := runCmd(t, d3, "check-p5-ledger", "--json", "/repo/t3.json"); code != ExitOK {
		t.Fatal("env repo")
	}
}

// fakeConn implements net.Conn for the ws-hello port tests.
type fakeConn struct {
	reads   [][]byte
	writes  []byte
	readIdx int
}

func (f *fakeConn) Read(p []byte) (int, error) {
	if f.readIdx >= len(f.reads) {
		return 0, errors.New("eof")
	}
	n := copy(p, f.reads[f.readIdx])
	f.readIdx++
	return n, nil
}
func (f *fakeConn) Write(p []byte) (int, error) {
	f.writes = append(f.writes, p...)
	return len(p), nil
}
func (f *fakeConn) Close() error                     { return nil }
func (f *fakeConn) LocalAddr() net.Addr              { return netAddrLike{} }
func (f *fakeConn) RemoteAddr() net.Addr             { return netAddrLike{} }
func (f *fakeConn) SetDeadline(time.Time) error      { return nil }
func (f *fakeConn) SetReadDeadline(time.Time) error  { return nil }
func (f *fakeConn) SetWriteDeadline(time.Time) error { return nil }

type netAddrLike struct{}

func (netAddrLike) Network() string { return "tcp" }
func (netAddrLike) String() string  { return "127.0.0.1:0" }

func wsFrame(opcode byte, payload []byte) []byte {
	out := []byte{0x80 | opcode}
	switch {
	case len(payload) < 126:
		out = append(out, byte(len(payload)))
	case len(payload) < 65536:
		out = append(out, 126, byte(len(payload)>>8), byte(len(payload)))
	default:
		out = append(out, 127)
		l := uint64(len(payload))
		for i := 7; i >= 0; i-- {
			out = append(out, byte(l>>(8*uint(i))))
		}
	}
	return append(out, payload...)
}

func TestWSHello(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	handshake := []byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n\r\n")
	setup := func(frames ...[]byte) *fakeConn {
		c := &fakeConn{}
		c.reads = append(c.reads, handshake)
		c.reads = append(c.reads, frames...)
		return c
	}
	t.Run("hello", func(t *testing.T) {
		conn := setup(wsFrame(1, []byte(`{"type":"hello","settings":{}}`)))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, out, _ := runCmd(t, d, "ws-hello", "http://127.0.0.1:8080")
		if code != ExitOK || !strings.Contains(out, "\"type\": \"hello\"") {
			t.Fatalf("hello: %d %s", code, out)
		}
	})
	t.Run("state", func(t *testing.T) {
		conn := setup(wsFrame(1, []byte(`{"type":"state"}`)))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
			t.Fatalf("state code=%d", code)
		}
	})
	t.Run("settings-only", func(t *testing.T) {
		conn := setup(wsFrame(1, []byte(`{"settings":{"a":1}}`)))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
			t.Fatalf("settings code=%d", code)
		}
	})
	t.Run("close-frame", func(t *testing.T) {
		conn := setup(wsFrame(8, []byte{}))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "server closed before hello") {
			t.Fatalf("close: %d %s", code, errOut)
		}
	})
	t.Run("bad-json", func(t *testing.T) {
		conn := setup(wsFrame(1, []byte("{bad")))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "bad hello json") {
			t.Fatalf("bad json: %d %s", code, errOut)
		}
	})
	t.Run("unexpected", func(t *testing.T) {
		conn := setup(wsFrame(1, []byte(`{"type":"other"}`)))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "unexpected hello payload") {
			t.Fatalf("unexpected: %d %s", code, errOut)
		}
	})
	t.Run("extended-length", func(t *testing.T) {
		payload := []byte(`{"type":"hello","x":"` + strings.Repeat("a", 200) + `"}`)
		conn := setup(wsFrame(1, payload))
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		if code, _, _ := runCmd(t, d, "ws-hello", "http://h:1"); code != ExitOK {
			t.Fatalf("extended code=%d", code)
		}
	})
	t.Run("no-handshake", func(t *testing.T) {
		conn := &fakeConn{}
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "no handshake response") {
			t.Fatalf("no handshake: %d %s", code, errOut)
		}
	})
	t.Run("handshake-failed", func(t *testing.T) {
		conn := &fakeConn{reads: [][]byte{[]byte("HTTP/1.1 200 OK\r\n\r\n")}}
		wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "handshake failed") {
			t.Fatalf("handshake: %d %s", code, errOut)
		}
	})
	t.Run("dial-error", func(t *testing.T) {
		wsDial = func(string, time.Duration) (net.Conn, error) { return nil, errors.New("refused") }
		d, _, _ := testDeps(t)
		code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
		if code != ExitFail || !strings.Contains(errOut, "connect:") {
			t.Fatalf("dial: %d %s", code, errOut)
		}
	})
	t.Run("usage", func(t *testing.T) {
		d, _, _ := testDeps(t)
		if code, _, errOut := runCmd(t, d, "ws-hello"); code != ExitUsage || !strings.Contains(errOut, "usage") {
			t.Fatalf("usage: %d", code)
		}
		if code, _, _ := runCmd(t, d, "ws-hello", "http://x"); code != ExitFail {
			t.Fatal("bad url")
		}
		if code, _, _ := runCmd(t, d, "ws-hello", "http://h:nope"); code != ExitFail {
			t.Fatal("bad port")
		}
	})
}

func TestSplitHelpersAndReadTail(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/f", []byte("1\n2\n3\n"), 0o644)
	c := NewCmd(d)
	if got := c.TryReadTail("/repo/f", 2); got != "2\n3\n" {
		t.Fatalf("tail = %q", got)
	}
	if got := c.TryReadTail("/repo/missing", 2); got != "" {
		t.Fatalf("missing tail = %q", got)
	}
	c.AppendFile("/repo/f2", "a")
	c.AppendFile("/repo/f2", "b")
	if b, _ := fs.ReadFile("/repo/f2"); string(b) != "ab" {
		t.Fatalf("append = %q", b)
	}
	c2 := NewCmd(d)
	c2.fail(errors.New("sticky"))
	c2.AppendFile("/repo/f3", "x")
	if _, rerr := fs.ReadFile("/repo/f3"); rerr == nil {
		t.Fatal("append after sticky error")
	}
}

func TestCopyTreeAndHash(t *testing.T) {
	d, fs, _ := testDeps(t)
	c := NewCmd(d)
	_ = fs.WriteFile("/repo/src/a/b.txt", []byte("x"), 0o600)
	c.CopyTree("/repo/src", "/repo/dst")
	if b, rerr := fs.ReadFile("/repo/dst/a/b.txt"); rerr != nil || string(b) != "x" {
		t.Fatalf("copytree = %q", b)
	}
	c.CopyTree("/repo/src/a/b.txt", "/repo/dst/single")
	if b, rerr := fs.ReadFile("/repo/dst/single"); rerr != nil || string(b) != "x" {
		t.Fatalf("copyfile = %q", b)
	}
	c2 := NewCmd(d)
	c2.CopyTree("/repo/nope", "/repo/x")
	if !c2.Failed() {
		t.Fatal("copytree missing should fail")
	}
	if got := NewCmd(d).Sha256File("/repo/src/a/b.txt"); len(got) != 64 {
		t.Fatalf("sha = %q", got)
	}
	if got := NewCmd(d).TrySha256File("/repo/missing"); got != "" {
		t.Fatalf("trysha missing = %q", got)
	}
	if got := NewCmd(d).TrySha256File("/repo/src/a/b.txt"); len(got) != 64 {
		t.Fatalf("trysha = %q", got)
	}
	c3 := NewCmd(d)
	c3.fail(errors.New("boom"))
	for _, fn := range []func(){
		func() { c3.MkdirAll("/x") }, func() { c3.RemoveAll("/x") }, func() { c3.Remove("/x") },
		func() { c3.Rename("/a", "/b") }, func() { c3.Chmod("/a", 0o755) },
		func() { c3.WriteFile("/w", nil, 0o644) }, func() { c3.CopyFile("/a", "/b") },
		func() { c3.CopyTree("/a", "/b") }, func() { c3.WriteJSON("/j", Obj(), 2) },
		func() { c3.WriteJSONLine("/j2", Obj(), 2) }, func() { c3.AppendFile("/a", "x") },
	} {
		fn()
	}
	if _, ok := c3.Stat("/x"); ok {
		t.Fatal("stat after sticky")
	}
	if c3.ReadDirEntries("/x") != nil {
		t.Fatal("readdir after sticky")
	}
	if _, ok := c3.TryReadFile("/x"); ok {
		t.Fatal("read after sticky")
	}
	if _, ok := c3.LookPath("go"); ok {
		t.Fatal("lookpath after sticky")
	}
	if c3.ReadFile("/x") != nil {
		t.Fatal("readfile after sticky")
	}
	if _, err := c3.MkdirTemp(); err == nil {
		t.Fatal("mkdirtemp after sticky")
	}
}

var _ = filepath.Join
var _ = os.FileMode(0)
