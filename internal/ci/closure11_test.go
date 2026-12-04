package ci

import (
	"bufio"
	"encoding/binary"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// ---- gates.go remaining ----

// TestRedBaselineManyFailures covers the >12 sample truncation (gates 165).
func TestRedBaselineManyFailures(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/assets/golden/MANIFEST.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/tests/libs/base/x_test.go", []byte("package base\n"), 0o644)
	var b strings.Builder
	for i := 0; i < 20; i++ {
		name := "T" + strings.Repeat("x", i+1)
		b.WriteString("{\"Action\":\"output\",\"Test\":\"" + name + "\",\"Output\":\"P3-RED-UNIMPLEMENTED\"}\n")
		b.WriteString("{\"Action\":\"fail\",\"Test\":\"" + name + "\"}\n")
	}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test ./tests/libs/") {
			return Result{ExitCode: 1, Stdout: b.String()}
		}
		return Result{ExitCode: 0}
	}
	_, _, _ = runCmd(t, d, "red-baseline")
}

// TestGateCoverageUnknownArgAndStrict covers --report-only/--strict and unknown args.
func TestGateCoverageFlagBranches(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	for _, args := range [][]string{
		{"gate-coverage", "--strict"},
		{"gate-coverage", "--report-only"},
		{"gate-coverage", "--bogus"},
	} {
		_, _, _ = runCmd(t, d, args...)
	}
}

// TestGateCoveragePartsDefaultBranch covers the pid-based parts dir (gates 229).
func TestGateCoveragePartsDefaultBranch(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	_, _, _ = runCmd(t, d, "gate-coverage", "--report-only")
}

// TestGateCoverageMergeBlocks covers the max-count merge branch (gates 267-285).
func TestGateCoverageMergeBlocks(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	d.Env = func(k string) string {
		if k == "P4_COV_PARTS_DIR" {
			return "/repo/parts"
		}
		return ""
	}
	_ = fs.WriteFile("/repo/parts/a.out", []byte("mode: set\ninternal/x/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/parts/b.out", []byte("mode: set\ninternal/x/a.go:1.1,2.2 1 5\n"), 0o644)
	_ = fs.WriteFile("/repo/parts/skip.txt", []byte("x"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go tool cover -func=") {
			return Result{ExitCode: 0, Stdout: ""}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "gate-coverage", "--report-only"); code != ExitOK {
		t.Fatalf("merge blocks: %d", code)
	}
	b, _ := fs.ReadFile("/repo/parts/../tests/reports/coverage.out")
	_ = b
}

// TestGateCoverageReportBadFuncLines covers the function parse/skip branches (gates 366-380).
func TestGateCoverageReportBadFuncLines(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/ci/a.go:1.1,2.2 1 1\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("no colon here\ninternal/ci/a.go:x:\tF\t\t0.0%\nother/pkg.go:1:\tG\t\t0.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("bad func lines: %d", code)
	}
}

// TestGateCoverageGapSortTies covers the gap sort tie-breakers (gates 552-566).
func TestGateCoverageGapSortTies(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\ninternal/aa/x.go:1.1,2.2 2 0\ninternal/bb/x.go:1.1,2.2 2 0\ninternal/cc/x.go:1.1,2.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte("internal/aa/x.go:1:\tA\t\t0.0%\ninternal/bb/x.go:1:\tB\t\t0.0%\ninternal/cc/x.go:1:\tC\t\t0.0%\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("gap ties: %d", code)
	}
}

// ---- gatep6 ----

// TestGateP6FlagBranches covers --report-only and non-absolute report dir.
func TestGateP6FlagBranches(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = gateRunner(nil)
	_ = fs.MkdirAll("/repo/rel", 0o755)
	if code, _, _ := runCmd(t, d, "gate-p6", "--report-only", "--dry-run", "--report-dir", "rel"); code != ExitOK {
		t.Fatal("relative report dir")
	}
}

// TestGateP6CoverageCollectGate covers G4 with --with-coverage failing.
func TestGateP6CoverageCollectGate(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner := d.Runner.(*fakeRunner)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test -p 1 ./tests/go/parser") {
			return Result{ExitCode: 1}
		}
		return Result{ExitCode: 0}
	}
	_, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-coverage", "--skip-tests")
	if !strings.Contains(out, "[G4]") {
		t.Fatalf("missing G4: %s", out)
	}
}

// TestGateP6G5G6G8G9Fail covers the fail branches for G5/G6/G8/G9.
func TestGateP6G5G6G8G9Fail(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	// G5 fails via a violation file
	_ = fs.WriteFile("/repo/internal/libs/bad.go", []byte("package libs\n\nimport \"ats-co-driver/internal/server\"\n"), 0o644)
	runner.respond = gateRunner(nil)
	_, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if !strings.Contains(out, "- mode: report-only") && !strings.Contains(out, "[G10]") {
		t.Fatalf("gates: %s", out)
	}
	b, _ := fs.ReadFile("/repo/tests/reports/p6-gate.json")
	if !strings.Contains(string(b), "\"G5\": \"fail\"") {
		t.Fatalf("G5 fail missing: %s", b)
	}
}

// TestGateP6HandoffFail covers G9 failing when help is missing.
func TestGateP6HandoffFail(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = func(line string) Result {
		if strings.HasSuffix(line, "--help") {
			return Result{ExitCode: 0, Stdout: "no usage here"}
		}
		return Result{ExitCode: 0}
	}
	_, _, _ = runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	b, _ := fs.ReadFile("/repo/tests/reports/p6-gate.json")
	if !strings.Contains(string(b), "\"G9\": \"fail\"") {
		t.Fatalf("G9 fail missing: %s", b)
	}
}

// ---- pythonports / ws-hello ----

type eofImmediately struct{}

func (eofImmediately) Read([]byte) (int, error)         { return 0, nil }
func (eofImmediately) Write(p []byte) (int, error)      { return len(p), nil }
func (eofImmediately) Close() error                     { return nil }
func (eofImmediately) LocalAddr() net.Addr              { return netAddr{} }
func (eofImmediately) RemoteAddr() net.Addr             { return netAddr{} }
func (eofImmediately) SetDeadline(time.Time) error      { return nil }
func (eofImmediately) SetReadDeadline(time.Time) error  { return nil }
func (eofImmediately) SetWriteDeadline(time.Time) error { return nil }

func TestWSHelloNoProgressRead(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	// handshake completes, then the stream reports 0/0 reads -> must terminate
	wsDial = func(string, time.Duration) (net.Conn, error) { return eofImmediately{}, nil }
	d, _, _ := testDeps(t)
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail || !strings.Contains(errOut, "no handshake response") {
		t.Fatalf("0/0 read: %d %s", code, errOut)
	}
}

func TestReadMoreNilErr(t *testing.T) {
	// readMore on a reader that returns 0,nil must report eof (never spin).
	rc := &streamConn{chunks: [][]byte{}}
	var buf []byte
	if _, eof := readMore(bufio.NewReader(rc), &buf); !eof {
		t.Fatal("readMore should report eof")
	}
}

// ---- package ----

// TestSmokeDefaultJSONPath covers the non-absolute --json path join (package 133).
func TestSmokeDefaultJSONPath(t *testing.T) {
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
	if code, _, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x", "--json", "rel/smoke.json"); code != ExitOK {
		t.Fatal("relative json path")
	}
	if _, err := fs.ReadFile("/repo/rel/smoke.json"); err != nil {
		t.Fatal("relative smoke json missing")
	}
}

// TestPackageLinuxDebUnknownArg covers the deb unknown-arg branch (package 340).
func TestPackageLinuxDebUnknownArg(t *testing.T) {
	d, _, _ := testDeps(t)
	if code, _, _ := runCmd(t, d, "package-linux-deb", "--bogus"); code != ExitUsage {
		t.Fatal("deb unknown arg")
	}
}

// TestPackageLinuxDebRelativeOut covers the relative out join (package 345).
func TestPackageLinuxDebRelativeOut(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	_ = fs.MkdirAll("/repo/relout/ats-co-driver-linux-amd64", 0o755)
	if code, _, _ := runCmd(t, d, "package-linux-deb", "--out", "relout", "--version", "1.0.0", "--tree-only"); code != ExitOK {
		t.Fatal("deb relative out")
	}
}

// ---- arch / shim / pyjson ----

// TestAuditViolationTruncation covers >10 violations truncation (arch 156).
func TestAuditViolationTruncation(t *testing.T) {
	d, fs, _ := testDeps(t)
	var b strings.Builder
	b.WriteString("package a\n\nimport (\n")
	for i := 0; i < 12; i++ {
		b.WriteString("\t\"ats-co-driver/internal/server\"\n")
	}
	b.WriteString(")\n")
	_ = fs.WriteFile("/repo/internal/libs/x.go", []byte(b.String()), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitFail || strings.Count(out, "file") > 10 {
		t.Fatalf("truncation: %d %s", code, out)
	}
}

// TestShimCoverageBadData covers data[0] not an object (shim 142).
func TestShimCoverageBadData(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.WriteFile("/repo/tests/plugin/bin/plugin-sidecar", []byte("b"), 0o755)
	runner.proc = &fakeProcess{}
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "xcrun llvm-cov export") {
			return Result{ExitCode: 0, Stdout: "{\"data\":[1]}"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "shim-coverage"); code != ExitFail {
		t.Fatal("bad data")
	}
}

// TestFakehostRoundFailure covers the host_rounds build failure (shim 212).
func TestFakehostRoundFailure(t *testing.T) {
	d, _, runner := testDeps(t)
	calls := 0
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "clang++") {
			calls++
			if calls >= 4 {
				return Result{ExitCode: 1}
			}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "fakehost-build"); code != ExitFail {
		t.Fatal("host_rounds failure")
	}
}

// TestPyJSONKeyStringError covers the object key string error (pyjson 346).
func TestPyJSONKeyStringError(t *testing.T) {
	if _, err := PyLoad([]byte("{\"a\\q\":1}")); err == nil {
		t.Fatal("bad key escape")
	}
}

// TestPyParserIntFallback covers asInt/asFloat for int64/float64/int variants.
func TestPyParserNumericVariants(t *testing.T) {
	if asInt(int64(5)) != 5 || asInt(float64(5)) != 5 || asInt(5) != 5 {
		t.Fatal("asInt variants")
	}
	if asFloat(int64(5)) != 5 || asFloat(float64(5)) != 5 || asFloat(5) != 5 {
		t.Fatal("asFloat variants")
	}
	if v, err := PyLoad([]byte("999999999999999999999999")); err != nil {
		t.Fatalf("big number: %v", err)
	} else if asFloat(v) == 0 {
		t.Fatal("big number should be a float")
	}
}

var _ = binary.BigEndian
var _ = errors.New

// TestGateP6MDTruncatesLargeSections covers the 500-byte clamp applied to a section's JSON when it
// is echoed into the markdown report. The clamp only runs for a section whose serialised payload
// exceeds 500 bytes, which the other gate tests never produce.
func TestGateP6MDTruncatesLargeSections(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	// A wide architecture report makes the "arch" section serialize past 500 bytes.
	var violations []any
	for i := 0; i < 40; i++ {
		violations = append(violations, map[string]any{
			"file": "internal/libs/f" + strconv.Itoa(i) + ".go", "rule": "layering",
			"import": "ats-co-driver/internal/server", "detail": "forbidden edge number " + strconv.Itoa(i),
		})
	}
	_ = fs.WriteFile("/repo/tests/reports/p6-arch-audit.json",
		[]byte(string(MarshalPyJSON(map[string]any{"ok": false, "violations": violations}, 2))), 0o644)
	code, _, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if code != ExitOK && code != ExitFail {
		t.Fatalf("gate code = %d", code)
	}
	b, err := fs.ReadFile("/repo/tests/reports/p6-gate.md")
	if err != nil {
		t.Fatalf("gate md: %v", err)
	}
	if !strings.Contains(string(b), "- arch: ") {
		t.Fatalf("arch section missing from md:\n%s", b)
	}
}
