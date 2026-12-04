package ci

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestPyJSONObjectKeyAndColon covers the object key/colon error paths.
func TestPyJSONObjectKeyAndColon(t *testing.T) {
	for _, src := range []string{
		"{1:2}",     // non-string key
		"{\"a\" 1}", // missing colon
		"{\"a\"",    // colon eof
		"{\"a\":",   // value eof
		"\"\\",      // escape then eof
		"{\"a\":1",  // object eof before close
		"[\"a\"",    // array eof before close
	} {
		if _, err := PyLoad([]byte(src)); err == nil {
			t.Fatalf("PyLoad(%q) expected error", src)
		}
	}
}

// TestSmokeHTTPFailureAndTempError covers /api/meta failure and temp errors.
func TestSmokeHTTPFailureAndTempError(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.proc = &fakeProcess{}
	runner.startWrites = "ready: open http://127.0.0.1:9/\n"
	d.HTTPGet = func(string, time.Duration) (int, []byte, error) { return 500, nil, errors.New("http boom") }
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
	code, out, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x")
	if code != ExitFail || !strings.Contains(out, "FAIL /api/meta") {
		t.Fatalf("http fail: %d %s", code, out)
	}
	// temp dir failure
	d2, _, _ := testDeps(t)
	d2.TempDir = func(string, string) (string, error) { return "", errors.New("temp boom") }
	if code, _, _ := runCmd(t, d2, "smoke", "--bin", "/repo/bin/x"); code != ExitFail {
		t.Fatal("temp failure")
	}
}

// TestPackageLinuxBuildFailure covers the go build failure branch.
func TestPackageLinuxBuildFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go build -trimpath") {
			return Result{ExitCode: 1, Stderr: "pkg build boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim"); code != ExitFail {
		t.Fatal("pkg build failure")
	}
}

// TestPackageLinuxDebSymlinkFailure covers the symlink error branch.
func TestPackageLinuxDebSymlinkFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.MkdirAll("/repo/dist/linux/ats-co-driver-linux-amd64", 0o755)
	runner.respond = pkgRunner(nil)
	c := NewCmd(d)
	fs.failOp("symlink", "/repo/dist/linux/deb/ats-co-driver_1.0.4-dev_amd64/usr/bin/ats-co-driver", errors.New("symlink boom"))
	code := runPackageLinuxDeb(c, []string{"--out", "/repo/dist/linux", "--tree-only"})
	if code != ExitFail || c.Err() == nil {
		t.Fatalf("symlink failure: code=%d err=%v", code, c.Err())
	}
}

// TestPackageDMGSymlinkFailure covers the stage symlink branch.
func TestPackageDMGSymlinkFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	fs.failOp("symlink", "/tmp/test-tmp/Applications", errors.New("symlink boom"))
	runner.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d, "package-macos-dmg", "--pkg", "/repo/dist", "--out", "/repo/dist"); code != ExitFail {
		t.Fatal("dmg symlink failure")
	}
}

// TestPackageDMGDefaultPaths covers default pkg/out and relative resolution.
func TestPackageDMGDefaultPaths(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	runner.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d, "package-macos-dmg"); code != ExitOK {
		t.Fatal("dmg defaults")
	}
	// relative pkg/out
	d2, fs2, r2 := testDeps(t)
	_ = fs2.MkdirAll("/repo/rel/ATS Co-Driver.app", 0o755)
	r2.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d2, "package-macos-dmg", "--pkg", "rel", "--out", "rel"); code != ExitOK {
		t.Fatal("dmg relative")
	}
}

// TestDevNullFallbacks covers deps helpers that tolerate missing directories.
func TestDevNullFallbacks(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/d", 0o755)
	c := NewCmd(d)
	// ListDirNames on a missing dir is empty, not an error
	if got := c.ListDirNames("/repo/missing"); got != nil {
		t.Fatalf("ListDirNames = %v", got)
	}
	if got := c.GlobRecursive("/repo/missing", ".go"); len(got) != 0 {
		t.Fatalf("GlobRecursive = %v", got)
	}
	if got := c.Glob("/repo/missing/*.go"); len(got) != 0 {
		t.Fatalf("Glob = %v", got)
	}
	// ReadFile error path
	fs.failOp("read", "/repo/bad", errors.New("read boom"))
	if b := c.ReadFile("/repo/bad"); b != nil {
		t.Fatalf("ReadFile = %v", b)
	}
	// MkdirTemp with nil factory
	d.TempDir = nil
	if got, err := NewCmd(d).MkdirTemp(); err != nil || got == "" {
		t.Fatal("nil tempdir factory")
	}
}

// TestRealFSStatAndReadDirErrors covers RealFS error returns.
func TestRealFSStatAndReadDirErrors(t *testing.T) {
	fs := RealFS{}
	if _, err := fs.Stat("/definitely/missing"); err == nil {
		t.Fatal("stat missing")
	}
	if _, err := fs.ReadDir("/definitely/missing"); err == nil {
		t.Fatal("readdir missing")
	}
	if err := fs.RemoveAll("/definitely/missing"); err != nil {
		t.Fatalf("removeall missing: %v", err)
	}
	if err := fs.Remove("/definitely/missing"); err == nil {
		t.Fatal("remove missing should fail")
	}
	if err := fs.Rename("/definitely/missing", "/x"); err == nil {
		t.Fatal("rename missing")
	}
	if err := fs.Chmod("/definitely/missing", 0o644); err == nil {
		t.Fatal("chmod missing")
	}
	if err := fs.Symlink("/a", "/definitely/missing/link"); err == nil {
		t.Fatal("symlink missing parent")
	}
}
