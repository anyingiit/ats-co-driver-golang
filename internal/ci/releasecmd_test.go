package ci

import (
	"errors"
	"strings"
	"testing"
)

// tarRunner fakes the external commands releaseMac runs: git rev-parse and tar
// (which, like the real tool, produces its -czf output file in the run dir).
func tarRunner(fs *memFS, commit, runDir string) func(string) Result {
	return func(line string) Result {
		if line == "git rev-parse --short HEAD" {
			if commit == "" {
				return Result{ExitCode: 1}
			}
			return Result{ExitCode: 0, Stdout: commit + "\n"}
		}
		if strings.HasPrefix(line, "tar -czf ") {
			fields := strings.Fields(line)
			if len(fields) > 2 {
				name := fields[2]
				if !strings.HasPrefix(name, "/") {
					name = runDir + "/" + name
				}
				_ = fs.WriteFile(name, []byte("tar"), 0o644)
			}
		}
		return Result{ExitCode: 0}
	}
}

// releaseMacDeps seeds a repo + bin dir with the macOS release inputs.
func releaseMacDeps(t *testing.T) (*Deps, *memFS, *fakeRunner) {
	t.Helper()
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/bin/ats-co-driver", []byte("macbin"), 0o755)
	_ = fs.WriteFile("/repo/bin/plugin-sidecar", []byte("sidecar"), 0o755)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("dylib"), 0o755)
	runner.respond = tarRunner(fs, "abc1234", "/repo/dist")
	return d, fs, runner
}

func TestReleaseMacPayload(t *testing.T) {
	d, fs, runner := releaseMacDeps(t)
	code, out, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "darwin")
	if code != ExitOK || !strings.Contains(out, "[release] OK -> /repo/dist/ats-co-driver-1.0.4-macos-arm64.tar.gz") {
		t.Fatalf("release darwin: %d %s / %s", code, out, errOut)
	}
	// The tarball is produced from the staged payload dir and the stage is cleaned up.
	if !runner.hasCall("tar -czf ats-co-driver-1.0.4-macos-arm64.tar.gz -C macos-payload .") {
		t.Fatalf("tar call missing: %v", runner.calls)
	}
	for _, p := range []string{
		"/repo/dist/ats-co-driver-1.0.4-macos-arm64.tar.gz",
		"/repo/dist/ats-co-driver-1.0.4-macos-arm64.tar.gz.sha256",
	} {
		if _, err := fs.ReadFile(p); err != nil {
			t.Fatalf("release artifact missing: %s", p)
		}
	}
	if _, err := fs.ReadFile("/repo/dist/macos-payload/ats-co-driver"); err == nil {
		t.Fatal("staging dir must be removed after archiving")
	}
	// The payload manifest states the console/homebrew contract.
	man := releaseManifest(NewCmd(d), "1.0.4", "abc1234")
	for _, want := range []string{`"console": true`, `"installMode": "homebrew"`, `"version": "1.0.4"`, `"commit": "abc1234"`, `"plugin/ats_codriver.dylib"`} {
		if !strings.Contains(man, want) {
			t.Fatalf("manifest missing %q:\n%s", want, man)
		}
	}
}

func TestReleaseMacFailures(t *testing.T) {
	// Missing binaries.
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	code, _, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "darwin")
	if code != ExitFail || !strings.Contains(errOut, "missing macOS binaries") {
		t.Fatalf("missing binaries: %d %s", code, errOut)
	}
	// Missing shim.
	d2, fs2, _ := testDeps(t)
	seedRepo(fs2)
	_ = fs2.WriteFile("/repo/bin/ats-co-driver", []byte("b"), 0o755)
	_ = fs2.WriteFile("/repo/bin/plugin-sidecar", []byte("s"), 0o755)
	code, _, errOut = runCmd(t, d2, "release", "--version", "1.0.4", "--platform", "darwin")
	if code != ExitFail || !strings.Contains(errOut, "plugin shim dylib missing") {
		t.Fatalf("missing shim: %d %s", code, errOut)
	}
	// tar failure.
	d3, _, r3 := releaseMacDeps(t)
	r3.respond = func(line string) Result {
		if strings.HasPrefix(line, "tar -czf") {
			return Result{ExitCode: 1, Stderr: "tar boom"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut = runCmd(t, d3, "release", "--version", "1.0.4", "--platform", "darwin")
	if code != ExitFail || !strings.Contains(errOut, "tar boom") {
		t.Fatalf("tar failure: %d %s", code, errOut)
	}
}

func TestReleaseWindowsPayload(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/bin/ats-co-driver.exe", []byte("exe"), 0o755)
	_ = fs.WriteFile("/repo/bin/plugin-sidecar.exe", []byte("side"), 0o755)
	_ = fs.WriteFile("/repo/plugin-shim/out/ats_codriver_shim.dll", []byte("dll"), 0o644)
	runner.respond = func(line string) Result {
		if line == "git rev-parse --short HEAD" {
			return Result{ExitCode: 0, Stdout: "deadbee\n"}
		}
		return Result{ExitCode: 0}
	}
	code, out, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "windows")
	if code != ExitOK || !strings.Contains(out, "[release] OK") {
		t.Fatalf("release windows: %d %s / %s", code, out, errOut)
	}
	if !runner.hasCall("go run ./cmd/codriver-build win-portable") {
		t.Fatalf("win-portable call missing: %v", runner.calls)
	}
	if !runner.hasCall("go run ./cmd/codriver-build win-portable --out /repo/dist --binary /repo/bin/ats-co-driver.exe --sidecar /repo/bin/plugin-sidecar.exe --version 1.0.4 --commit deadbee --assets-dir assets --shim /repo/plugin-shim/out/ats_codriver_shim.dll") {
		t.Fatalf("win-portable args: %v", runner.calls)
	}
}

func TestReleaseWindowsFailures(t *testing.T) {
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	code, _, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "windows")
	if code != ExitFail || !strings.Contains(errOut, "missing Windows binaries") {
		t.Fatalf("missing binaries: %d %s", code, errOut)
	}
	d2, fs2, r2 := testDeps(t)
	seedRepo(fs2)
	_ = fs2.WriteFile("/repo/bin/ats-co-driver.exe", []byte("exe"), 0o755)
	_ = fs2.WriteFile("/repo/bin/plugin-sidecar.exe", []byte("side"), 0o755)
	r2.respond = func(line string) Result {
		if strings.HasPrefix(line, "go run ./cmd/codriver-build win-portable") {
			return Result{ExitCode: 1, Stderr: "portable boom"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut = runCmd(t, d2, "release", "--version", "1.0.4", "--platform", "windows")
	if code != ExitFail || !strings.Contains(errOut, "portable boom") {
		t.Fatalf("portable failure: %d %s", code, errOut)
	}
}

func TestReleaseLinuxDelegates(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("so"), 0o644)
	runner.respond = pkgRunner(nil)
	code, out, _ := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "linux", "--out", "/repo/dist")
	if code != ExitOK || !strings.Contains(out, "[linux-pkg] OK ->") {
		t.Fatalf("release linux: %d %s", code, out)
	}
}

func TestReleaseUnsupportedPlatform(t *testing.T) {
	d, _, _ := testDeps(t)
	code, _, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "plan9")
	if code != ExitFail || !strings.Contains(errOut, "unsupported platform") {
		t.Fatalf("unsupported: %d %s", code, errOut)
	}
}

func TestReleaseUsageErrors(t *testing.T) {
	d, _, _ := testDeps(t)
	for _, args := range [][]string{
		{"release"},
		{"release", "--version"},
		{"release", "--commit"},
		{"release", "--out"},
		{"release", "--bin-dir"},
		{"release", "--platform"},
		{"release", "--bogus"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v: %d", args, code)
		}
	}
	if code, _, errOut := runCmd(t, d, "release", "--platform", "darwin"); code != ExitUsage || !strings.Contains(errOut, "--version") {
		t.Fatalf("required version: %d %s", code, errOut)
	}
}

// TestReleaseExplicitCommit covers the --commit flag (no git probe).
func TestReleaseExplicitCommit(t *testing.T) {
	d, fs, runner := releaseMacDeps(t)
	runner.respond = tarRunner(fs, "", "/repo/dist")
	code, _, errOut := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "darwin", "--commit", "feedbee")
	if code != ExitOK {
		t.Fatalf("explicit commit: %d %s", code, errOut)
	}
	if runner.hasCall("git rev-parse --short HEAD") {
		t.Fatalf("explicit commit must not probe git: %v", runner.calls)
	}
	if !strings.Contains(releaseManifest(NewCmd(d), "1.0.4", "feedbee"), `"commit": "feedbee"`) {
		t.Fatal("release manifest commit")
	}
}

// TestReleaseChecksumFailure covers the unreadable-archive branch of the
// checksum helper (an archive that vanished between tar and hashing).
func TestReleaseChecksumFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	c := NewCmd(d)
	fs.failOp("read", "/repo/dist/archive.tar.gz", errors.New("hash boom"))
	if code := c.Done(ExitOK); code != ExitOK {
		t.Fatalf("precondition: %d", code)
	}
	c.writeReleaseChecksum("/repo/dist", "archive.tar.gz")
	if !c.Failed() {
		t.Fatal("missing archive must record a failure")
	}
}

func TestReleaseDefaultCommitFallback(t *testing.T) {
	d, fs, runner := releaseMacDeps(t)
	runner.respond = tarRunner(fs, "", "/repo/reldist")
	code, _, _ := runCmd(t, d, "release", "--version", "1.0.4", "--platform", "darwin", "--out", "reldist", "--bin-dir", "bin")
	if code != ExitOK {
		t.Fatalf("relative dirs: %d", code)
	}
	// Relative --out/--bin-dir are resolved against the repository root.
	if _, err := fs.ReadFile("/repo/reldist/ats-co-driver-1.0.4-macos-arm64.tar.gz"); err != nil {
		t.Fatalf("relative out: %v", err)
	}
	man := releaseManifest(NewCmd(d), "1.0.4", "unknown")
	if !strings.Contains(man, `"commit": "unknown"`) {
		t.Fatalf("default commit = %s", man)
	}
}
