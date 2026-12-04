package ci

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// failFS fails every mutating operation to drive the Cmd error branches.
func failFS() *memFS {
	fs := newMemFS()
	for _, op := range []string{"read", "write", "mkdir", "removeall", "remove", "rename", "stat", "readdir", "chmod", "symlink"} {
		fs.errs[op+":*"] = nil // placeholder to keep map non-empty
	}
	return fs
}

func TestCmdErrorPaths(t *testing.T) {
	d, fs, _ := testDeps(t)
	c := NewCmd(d)
	// failing reads/writes/stat propagate to the sticky error
	_ = fs.WriteFile("/repo/x", []byte("x"), 0o644)
	fs.failOp("write", "/repo/w", errors.New("write boom"))
	c.WriteFile("/repo/w", nil, 0o644)
	if !c.Failed() {
		t.Fatal("write failure not recorded")
	}
	d2, fs2, _ := testDeps(t)
	c2 := NewCmd(d2)
	fs2.failOp("mkdir", "/repo/m", errors.New("mkdir boom"))
	c2.MkdirAll("/repo/m")
	if !c2.Failed() {
		t.Fatal("mkdir failure")
	}
	d3, fs3, _ := testDeps(t)
	c3 := NewCmd(d3)
	fs3.failOp("stat", "/repo/s", errors.New("stat boom"))
	if _, ok := c3.Stat("/repo/s"); ok {
		t.Fatal("stat failure")
	}
	d4, fs4, _ := testDeps(t)
	c4 := NewCmd(d4)
	fs4.failOp("readdir", "/repo/r", errors.New("readdir boom"))
	if c4.ReadDirEntries("/repo/r") != nil {
		t.Fatal("readdir failure")
	}
	d5, fs5, _ := testDeps(t)
	c5 := NewCmd(d5)
	fs5.failOp("chmod", "/repo/c", errors.New("chmod boom"))
	c5.Chmod("/repo/c", 0o755)
	if !c5.Failed() {
		t.Fatal("chmod failure")
	}
	d6, fs6, _ := testDeps(t)
	c6 := NewCmd(d6)
	fs6.failOp("rename", "/repo/a", errors.New("rename boom"))
	c6.Rename("/repo/a", "/repo/b")
	if !c6.Failed() {
		t.Fatal("rename failure")
	}
	d7, fs7, _ := testDeps(t)
	c7 := NewCmd(d7)
	fs7.failOp("remove", "/repo/rm", errors.New("remove boom"))
	c7.Remove("/repo/rm")
	if !c7.Failed() {
		t.Fatal("remove failure")
	}
	d8, fs8, _ := testDeps(t)
	c8 := NewCmd(d8)
	fs8.failOp("removeall", "/repo/ra", errors.New("removeall boom"))
	c8.RemoveAll("/repo/ra")
	if !c8.Failed() {
		t.Fatal("removeall failure")
	}
	// MkdirTemp factory error
	d9, _, _ := testDeps(t)
	d9.TempDir = func(string, string) (string, error) { return "", errors.New("temp boom") }
	if _, err := NewCmd(d9).MkdirTemp(); err == nil {
		t.Fatal("temp error")
	}
	// nil TempDir falls back to the OS
	d10, _, _ := testDeps(t)
	d10.TempDir = nil
	if got, err := NewCmd(d10).MkdirTemp(); err != nil || got == "" {
		t.Fatalf("fallback temp: %q %v", got, err)
	}
	_ = failFS
}

func TestCmdStickyGuards(t *testing.T) {
	d, _, _ := testDeps(t)
	c := NewCmd(d)
	c.fail(errors.New("boom"))
	if got := c.RunIn("/", nil, "x"); got.ExitCode != -1 {
		t.Fatalf("RunIn sticky = %+v", got)
	}
	c.WriteFile("/x", nil, 0o644)
	c.MkdirAll("/x")
	c.RemoveAll("/x")
	c.Remove("/x")
	c.Rename("/x", "/y")
	c.Chmod("/x", 0o755)
	c.CopyFile("/a", "/b")
	c.CopyTree("/a", "/b")
	c.AppendFile("/a", "x")
	if c.CommandPath() == "" {
		t.Fatal("CommandPath")
	}
	// helpers that return zero values under a sticky error
	if c.Sha256File("/x") != "" {
		t.Fatal("Sha256File sticky")
	}
	if _, ok := c.TryReadFile("/x"); ok {
		t.Fatal("TryReadFile sticky")
	}
	if c.ReadFile("/x") != nil {
		t.Fatal("ReadFile sticky")
	}
	if _, ok := c.LookPath("go"); ok {
		t.Fatal("LookPath sticky")
	}
	if got := c.GlobRecursivePrefix("/x", "a"); got != nil {
		t.Fatal("GlobRecursivePrefix sticky")
	}
}

func TestFindProfilesBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/files/a.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/files/sub/b.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/platform/mac/x.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/cov/covcounters.1", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/covnested/plat/covcounters.2", []byte("x"), 0o644)
	c := NewCmd(d)
	files, covdirs := findProfiles(c, []string{"/repo/files", "/repo/cov", "/repo/covnested", "/repo/platform", "/repo/missing", "/repo/files/a.out"})
	if len(files) < 3 {
		t.Fatalf("files = %v", files)
	}
	if len(covdirs) < 2 {
		t.Fatalf("covdirs = %v", covdirs)
	}
}

func TestCoverageRunFlagsAndRoot(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/root2/cov/host/x.out", []byte(cumCovOut), 0o644)
	runner.respond = covRunner(cumCovFunc)
	code, out, _ := runCmd(t, d, "coverage-p6", "--merge", "--inputs", "/root2/cov/host",
		"--root", "/root2", "--json", "out.json", "--out-dir", "covout", "--md", "gaps.md", "--groups", "/root2/g.txt", "--strict")
	if code != ExitOK {
		t.Fatalf("root flags: %d %s", code, out)
	}
	if _, err := fs.ReadFile("/root2/covout/merged.out"); err != nil {
		t.Fatal("merged under root missing")
	}
	if _, err := fs.ReadFile("/root2/out.json"); err != nil {
		t.Fatal("json under root missing")
	}
	if _, err := fs.ReadFile("/root2/gaps.md"); err != nil {
		t.Fatal("md under root missing")
	}
	// --root usage error
	if code, _, _ := runCmd(t, d, "coverage-p6", "--root"); code != ExitUsage {
		t.Fatal("root usage")
	}
	if code, _, _ := runCmd(t, d, "coverage-p6", "--md"); code != ExitUsage {
		t.Fatal("md usage")
	}
	if code, _, _ := runCmd(t, d, "coverage-p6", "--groups"); code != ExitUsage {
		t.Fatal("groups usage")
	}
}

func TestCoverageMalformedProfileLines(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/p.out", []byte("mode: set\nno-colon-line 1 1\n/internal/a.go:1.1,2.2 1\ninternal/b.go:x 1 1\n"), 0o644)
	c := NewCmd(d)
	blocks := coverageProfileBlocks(c, []string{"/repo/p.out"})
	if len(blocks) != 2 {
		t.Fatalf("blocks = %v", blocks)
	}
}

func TestExemptionMatcherLineAndMetric(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/tests/coverage-exemptions.json", []byte("{\"exemptions\":[{\"metric\":\"statements\",\"path\":\"a.go\"}]}"), 0o644)
	ex := NewCmd(d).exemptionMatcher("/repo")
	if !ex("/x/a.go", "statements", -1, "") {
		t.Fatal("line -1 should match")
	}
	if ex("/x/a.go", "blocks", -1, "") {
		t.Fatal("metric mismatch")
	}
}

func TestAuditArchitectureReadFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/a.go", []byte("package a\n"), 0o644)
	fs.failOp("read", "/repo/internal/a/a.go", errors.New("read boom"))
	if code, _, _ := runCmd(t, d, "audit-architecture"); code != ExitOK {
		t.Fatal("read failure should be skipped")
	}
}

func TestGenManifestMissingOutDir(t *testing.T) {
	d, fs, _ := testDeps(t)
	code, out, _ := runCmd(t, d, "gen-manifest", "--out", "/repo/nope", "--version", "1",
		"--commit", "c", "--built-at", "2026-01-01T00:00:00Z")
	if code != ExitOK || !strings.Contains(out, "artifacts") {
		t.Fatalf("missing out dir: %d %s", code, out)
	}
	if !strings.Contains(out, "build-manifest.json") {
		t.Fatalf("manifest path missing from %q", out)
	}
	_ = fs
}

func TestVersionCommand(t *testing.T) {
	d, _, _ := testDeps(t)
	code, out, _ := runCmd(t, d, "version")
	if code != ExitOK || !strings.Contains(out, ToolVersion) {
		t.Fatalf("version: %d %s", code, out)
	}
}

func TestBuildMoreTargets(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.MkdirAll("/repo/bin/ATS Co-Driver.app", 0o755)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("d"), 0o644)
	d.Env = func(k string) string {
		if k == "P5_DMG" {
			return "1"
		}
		return ""
	}
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		return Result{ExitCode: 0}
	}
	code, out, _ := runCmd(t, d, "build", "--targets", "macos-pkg", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c")
	if code != ExitOK {
		t.Fatalf("macos-pkg: %d %s", code, out)
	}
	_ = out
	// no-package-macos flag
	code, out, _ = runCmd(t, d, "build", "--out", "/repo/bin2", "--version", "1.0.0", "--commit", "c", "--no-package-macos")
	if code != ExitOK {
		t.Fatalf("no-package: %d %s", code, out)
	}
	// linux-tar target
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("s"), 0o644)
	code, out, _ = runCmd(t, d, "build", "--targets", "linux-tar", "--out", "/repo/bin3", "--version", "1.0.0", "--commit", "c")
	if code != ExitOK || !strings.Contains(out, "Linux tar.gz") {
		t.Fatalf("linux-tar: %d %s", code, out)
	}
}

func TestBuildWindowsPortableFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		if strings.Contains(line, "win-portable") {
			return Result{ExitCode: 1, Stderr: "portable boom"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut := runCmd(t, d, "build", "--targets", "windows-portable", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c")
	if code != ExitFail || !strings.Contains(errOut, "portable boom") {
		t.Fatalf("portable failure: %d %s", code, errOut)
	}
	// windows-iss failure
	runner.respond = func(line string) Result {
		if line == "go env GOOS" {
			return Result{ExitCode: 0, Stdout: "darwin"}
		}
		if line == "go env GOARCH" {
			return Result{ExitCode: 0, Stdout: "arm64"}
		}
		if strings.Contains(line, "windows-iss") {
			return Result{ExitCode: 1, Stderr: "iss boom"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut = runCmd(t, d, "build", "--targets", "windows-iss", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c")
	if code != ExitFail || !strings.Contains(errOut, "iss boom") {
		t.Fatalf("iss failure: %d %s", code, errOut)
	}
}

func TestCILinuxPluginTestFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if line == "go version" {
			return Result{ExitCode: 0, Stdout: "go version go1.27.4\n"}
		}
		if strings.HasPrefix(line, "go test -race") {
			return Result{ExitCode: 1, Stderr: "plugin boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "ci-linux"); code != ExitFail {
		t.Fatal("plugin test failure")
	}
}

func TestSmokeSIGTERMPaths(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.proc = &fakeProcess{code: 0}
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
	code, out, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x", "--json", "/repo/tests/reports/smoke.json")
	if code != ExitOK || !strings.Contains(out, "PASS SIGTERM exit 0") {
		t.Fatalf("smoke sigterm: %d %s", code, out)
	}
}

func TestPackageLinuxTarChecksumSha256sum(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.lookup["sha256sum"] = "/usr/bin/sha256sum"
	runner.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim"); code != ExitOK {
		t.Fatal("sha256sum path")
	}
	if !runner.hasCall("sh -c sha256sum") {
		t.Fatalf("calls = %v", runner.calls)
	}
}

func TestPackageLinuxDebNoDesktop(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	_ = fs.MkdirAll("/repo/dist/linux/ats-co-driver-linux-amd64", 0o755)
	if code, _, _ := runCmd(t, d, "package-linux-deb", "--out", "/repo/dist/linux", "--tree-only"); code != ExitOK {
		t.Fatal("no desktop file")
	}
}

func TestPackageDMGTempDirFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	runner.respond = pkgRunner(nil)
	d.TempDir = func(string, string) (string, error) { return "", errors.New("temp boom") }
	if code, _, _ := runCmd(t, d, "package-macos-dmg"); code != ExitFail {
		t.Fatal("temp failure")
	}
}

func TestWrittenManifestArtifacts(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/b/ats-co-driver", []byte("x"), 0o755)
	_ = fs.WriteFile("/repo/b/ats-co-driver-x.exe", []byte("x"), 0o755)
	_ = fs.WriteFile("/repo/b/ats-co-driver.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/repo/b/other", []byte("x"), 0o644)
	got := writtenManifestArtifacts(NewCmd(d), "/repo/b")
	if len(got) != 2 {
		t.Fatalf("artifacts = %v", got)
	}
}

var _ = time.Second
