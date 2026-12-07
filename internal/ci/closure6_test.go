package ci

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// TestPyJSONErrorBranches covers parser error paths systematically.
func TestPyJSONErrorBranches(t *testing.T) {
	cases := []string{
		"{\"a\"",             // key then eof
		"{\"a\":1",           // value then eof
		"{\"a\":1,\"b\"",     // second key then eof
		"[\"a\"",             // array value then eof
		"\"\\u12",            // truncated unicode escape
		"\"\\uZZZZ\"",        // invalid unicode escape
		"\"\\ud800\\uZZZZ\"", // invalid low surrogate
		"\"\\ud800",          // lone high surrogate with nothing after
	}
	for _, src := range cases {
		if _, err := PyLoad([]byte(src)); err == nil {
			t.Fatalf("PyLoad(%q) expected error", src)
		}
	}
	// valid surrogate pair
	if v, err := PyLoad([]byte("\"\\ud83d\\ude00\"")); err != nil || asStr(v) != "\U0001F600" {
		t.Fatalf("surrogate pair: %v %v", v, err)
	}
	// high surrogate followed by backslash-u that isn't a valid hex -> error
	if _, err := PyLoad([]byte("\"\\ud83d\\u004\"x\"")); err == nil {
		t.Fatal("bad second escape")
	}
	// asInt/asFloat on other types
	if asInt("x") != 0 || asFloat("x") != 0 || asInt(nil) != 0 || asFloat(nil) != 0 {
		t.Fatal("asInt/asFloat fallbacks")
	}
	if asInt(int(3)) != 3 || asFloat(int(3)) != 3 {
		t.Fatal("int cases")
	}
}

// TestCheckP5LedgerUnregisteredNil covers the unregistered-nil error path.
func TestCheckP5LedgerUnregisteredNil(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/led.json", []byte("{\"entries\":[]}"), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail || !strings.Contains(out, "unregistered != 0") {
		t.Fatalf("nil unregistered: %d %s", code, out)
	}
}

// TestCheckP5LedgerLeadApprovalMissing covers known/accepted detail errors.
func TestCheckP5LedgerDetailErrors(t *testing.T) {
	d, fs, _ := testDeps(t)
	ledger := "{\"unregistered\":0,\"entries\":[" +
		"{\"id\":\"k\",\"category\":\"KNOWN-DIFF\",\"status\":\"approved\"}," +
		"{\"id\":\"a\",\"category\":\"ACCEPTED-DIFF\",\"status\":\"approved\"}," +
		"{\"id\":\"f\",\"category\":\"FINAL-VERIFY\",\"status\":\"fail\"}]}"
	_ = fs.WriteFile("/repo/led.json", []byte(ledger), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail {
		t.Fatalf("detail errors: %d %s", code, out)
	}
	if !strings.Contains(out, "KNOWN-DIFF without leadApproval") {
		t.Fatalf("missing known err: %s", out)
	}
}

// TestWSHelloWriteError covers the request-write failure branch.
type writeErrConn struct{ streamConn }

func (writeErrConn) Write([]byte) (int, error) { return 0, errors.New("write boom") }

func TestWSHelloWriteError(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	conn := &writeErrConn{}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail || !strings.Contains(errOut, "write:") {
		t.Fatalf("write error: %d %s", code, errOut)
	}
}

// TestWSHelloTimeout covers the timeout branch (Now never advances).
func TestWSHelloTimeout(t *testing.T) {
	old := wsDial
	defer func() { wsDial = old }()
	hs := []byte("HTTP/1.1 101 OK\r\n\r\n")
	conn := &streamConn{chunks: [][]byte{hs, []byte{0x81, 0x05, 'h'}}}
	wsDial = func(string, time.Duration) (net.Conn, error) { return conn, nil }
	d, _, _ := testDeps(t)
	// Now advances past the deadline so the loop exits without a full frame.
	calls := 0
	base := time.Unix(0, 0)
	d.Now = func() time.Time {
		calls++
		return base.Add(time.Duration(calls) * 10 * time.Second)
	}
	code, _, errOut := runCmd(t, d, "ws-hello", "http://h:1")
	if code != ExitFail || !strings.Contains(errOut, "timeout waiting for hello") {
		t.Fatalf("timeout: %d %s", code, errOut)
	}
}

// TestCoverageP6DirsRelativeRoot covers the relative root branch and empty inputs fallback.
func TestCoverageP6RelativeRoot(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = covRunner(cumCovFunc)
	code, _, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "", "--root", "relroot",
		"--out-dir", "out", "--json", "o.json")
	_ = code
}

// TestBuildRelativeOut covers the relative --out join.
func TestBuildRelativeOut(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "build", "--out", "relout", "--version", "1.0.0", "--commit", "c", "--no-package-macos"); code != ExitOK {
		t.Fatal("relative out")
	}
}

// TestBuildRequiresShimArg covers the shim-arg append branch in windows-portable.
func TestBuildWindowsPortableShimArg(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/ats_codriver_shim.dll", []byte("d"), 0o644)
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		return Result{ExitCode: 0}
	}
	if code, out, _ := runCmd(t, d, "build", "--targets", "windows-portable", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitOK {
		t.Fatalf("portable shim: %d %s", code, out)
	}
	if !runner.hasCall("go run ./cmd/codriver-build win-portable") {
		t.Fatal("missing win-portable call")
	}
}

// TestPackageLinuxLicenseCopy covers the LICENSE copy-instead-of-fallback branch
// and the always-generated README-LINUX.txt single-switch documentation.
func TestPackageLinuxLicenseCopy(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim"); code != ExitOK {
		t.Fatal("license copy")
	}
	b, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/LICENSE")
	if string(b) != "GPL" {
		t.Fatalf("license = %q", b)
	}
	readme, err := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/README-LINUX.txt")
	if err != nil || !strings.Contains(string(readme), "Keep the terminal open") {
		t.Fatalf("readme-linux = %q %v", readme, err)
	}
}

// TestPackageMacOSDMGStageCopy covers the .app copy plus optional files.
func TestPackageMacOSDMGStageCopy(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	_ = fs.WriteFile("/repo/dist/ATS Co-Driver.app/Info.plist", []byte("plist"), 0o644)
	_ = fs.WriteFile("/repo/dist/README-macOS.txt", []byte("r"), 0o644)
	_ = fs.WriteFile("/repo/dist/Uninstall ATS Co-Driver.command", []byte("u"), 0o755)
	runner.respond = pkgRunner(nil)
	code, out, errOut := runCmd(t, d, "package-macos-dmg", "--pkg", "/repo/dist", "--out", "/repo/dist")
	if code != ExitOK || !strings.Contains(out, "[dmg] OK") {
		t.Fatalf("stage copy: %d %s / %s", code, out, errOut)
	}
	if !runner.hasCall("hdiutil create -volname ATS Co-Driver 1.0.4-dev") {
		t.Fatalf("hdiutil: %v", runner.calls)
	}
}
