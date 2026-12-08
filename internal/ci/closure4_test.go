package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestBuildErrorReturns drives every early-return in runBuild.
func TestBuildErrorReturns(t *testing.T) {
	type tc struct {
		name string
		args []string
		over map[string]Result
	}
	cases := []tc{
		{"windows-sidecar", []string{"build", "--targets", "windows", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.0 -X main.commit=c -o /repo/bin/plugin-sidecar-windows-amd64.exe ./cmd/plugin-sidecar": {ExitCode: 1, Stderr: "ws boom"}}},
		{"all-linux", []string{"build", "--targets", "all", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.0 -X main.commit=c -o /repo/bin/ats-co-driver-linux-amd64": {ExitCode: 1, Stderr: "l boom"}}},
		{"all-darwin", []string{"build", "--targets", "all", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.0 -X main.commit=c -o /repo/bin/ats-co-driver-darwin-arm64": {ExitCode: 1, Stderr: "d boom"}}},
		{"verify-layout", []string{"build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go run ./scripts/verify_assets.go --out": {ExitCode: 1, Stderr: "v boom"}}},
		{"mac-sidecar", []string{"build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go build -o /repo/bin/plugin-sidecar": {ExitCode: 1, Stderr: "s boom"}}},
		{"mac-build", []string{"build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"go run ./cmd/codriver-build build": {ExitCode: 1, Stderr: "p boom"}}},
		{"dmg", []string{"build", "--targets", "macos-pkg", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"},
			map[string]Result{"codesign": {ExitCode: 1, Stderr: "sign boom"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, fs, runner := testDeps(t)
			seedRepo(fs)
			_ = fs.MkdirAll("/repo/bin/ATS Co-Driver.app", 0o755)
			_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("d"), 0o644)
			_ = fs.WriteFile("/repo/plugin-shim/out/ats_codriver_shim.dll", []byte("d"), 0o644)
			d.Env = func(k string) string {
				if k == "P5_DMG" {
					return "1"
				}
				return ""
			}
			runner.respond = func(line string) Result {
				for prefix, res := range c.over {
					if strings.HasPrefix(line, prefix) {
						return res
					}
				}
				if line == "go env GOOS" {
					return Result{ExitCode: 0, Stdout: "darwin"}
				}
				if line == "go env GOARCH" {
					return Result{ExitCode: 0, Stdout: "arm64"}
				}
				return Result{ExitCode: 0}
			}
			code, _, _ := runCmd(t, d, c.args...)
			if code != ExitFail {
				t.Fatalf("expected failure for %s, got %d", c.name, code)
			}
		})
	}
}

// TestGenManifestBuildFailure covers the manifest write failure under a sticky error.
func TestGenManifestBuildFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	// An unwritable writing barrier for the manifest path makes WriteFile fail.
	fs.failOp("write", "/repo/out/build-manifest.json", errors.New("manifest boom"))
	c := NewCmd(d)
	code := runGenManifest(c, []string{"--out", "/repo/out", "--version", "1.0.0",
		"--commit", "c", "--built-at", "2026-01-01T00:00:00Z"})
	if code == ExitOK && !c.Failed() {
		t.Fatalf("manifest write should fail: %d", code)
	}
}

// TestCILinuxPackageFailure covers the packaging failure return in ci-linux.
func TestCILinuxPackageFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("so"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "tar -czf") {
			return Result{ExitCode: 1, Stderr: "tar boom"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "ci-linux"); code != ExitFail {
		t.Fatal("packaging failure")
	}
}

// TestPackageLinuxPkgTreeFromDeb covers the deb tree-missing rebuild failure.
func TestPackageLinuxDebRebuildFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "tar -czf") {
			return Result{ExitCode: 1}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "package-linux-deb", "--out", "/repo/dist/linux", "--tree-only"); code != ExitFail {
		t.Fatal("deb rebuild failure")
	}
}

// TestPackageLinuxDebBuildFailure covers runPackageLinux failing inside the deb command.
func TestPackageLinuxDebDpkgBuildFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.lookup["dpkg-deb"] = "/usr/bin/dpkg-deb"
	_ = fs.MkdirAll("/repo/dist/linux/ats-co-driver-linux-amd64", 0o755)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "dpkg-deb") {
			return Result{ExitCode: 1, Stderr: "dpkg boom"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut := runCmd(t, d, "package-linux-deb", "--out", "/repo/dist/linux")
	if code != ExitFail || !strings.Contains(errOut, "dpkg boom") {
		t.Fatalf("dpkg build failure: %d %s", code, errOut)
	}
}

// TestPackageLinuxAssetsEmbedded pins that the Linux payload carries no
// filesystem assets/ tree: web/maplibre/generator resources are go:embed'ed into
// the product binary (ADR-013, REQ-BUILD 0.5 item 2). The repository asset
// manifest is still read to render THIRD-PARTY-NOTICES.txt.
func TestPackageLinuxAssetsEmbedded(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/assets/web/index.html", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/assets/asset-manifest.json", []byte(`{"files":[{"path":"web/index.html","license":"MIT"}]}`), 0o644)
	runner.respond = pkgRunner(nil)
	if code, _, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim"); code != ExitOK {
		t.Fatal("asset dirs")
	}
	for _, p := range []string{
		"/repo/dist/ats-co-driver-linux-amd64/assets",
		"/repo/dist/ats-co-driver-linux-amd64/assets/web/index.html",
	} {
		if _, err := fs.ReadFile(p); err == nil {
			t.Fatalf("%s must not be in the payload (assets are embedded)", p)
		}
	}
	notices, err := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/THIRD-PARTY-NOTICES.txt")
	if err != nil || !strings.Contains(string(notices), "web/index.html") {
		t.Fatalf("notices must list the embedded asset manifest: %s %v", notices, err)
	}
}

// TestSmokeJSONWriteFailure covers the server-log write failure path.
func TestSmokeServerLogWriteFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	fs.failOp("write", "/tmp/test-tmp/server.log", errors.New("log boom"))
	if code, _, _ := runCmd(t, d, "smoke", "--bin", "/repo/bin/x"); code != ExitFail {
		t.Fatal("server log failure")
	}
}

// TestAuditRelativeRoot covers the relative --root join branch.
func TestAuditRelativeRoot(t *testing.T) {
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	code, _, _ := runCmd(t, d, "audit-architecture", "--root", "rel", "--json", "/repo/a.json")
	_ = code
}

// TestAuditSkipTestAndTestdata covers the _test.go / testdata skip branches.
func TestAuditSkipTestAndTestdata(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/skip_test.go", []byte("package a\n\nimport \"ats-co-driver/tests/x\"\n"), 0o644)
	_ = fs.WriteFile("/repo/internal/a/testdata/deep/x.go", []byte("package a\n\nimport \"ats-co-driver/tests/y\"\n"), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/a.json")
	if code != ExitOK || !strings.Contains(out, "\"files\": 0") {
		t.Fatalf("skip branches: %d %s", code, out)
	}
}

// TestGateP6GateFailBranches forces G4/G5/G6/G8/G9 to fail.
func TestGateP6GateFailBranches(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	_ = fs.WriteFile("/repo/tests/reports/p6-coverage.json", []byte("not json"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test ./tests/plugin/contracts") {
			return Result{ExitCode: 1}
		}
		return Result{ExitCode: 0}
	}
	_, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if !strings.Contains(out, "PARTIAL") && !strings.Contains(out, "FAIL") {
		t.Fatalf("expected partial/fail: %s", out)
	}
}

// TestGateP6DocsMissing covers G8 missing-docs failure.
func TestGateP6DocsMissing(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	_ = code
	if !strings.Contains(out, "FAIL") {
		t.Fatalf("docs should fail: %s", out)
	}
}

// TestGenManifestMissingFlags covers flag parse errors.
func TestGenManifestMissingFlags(t *testing.T) {
	d, _, _ := testDeps(t)
	for _, args := range [][]string{
		{"gen-manifest", "--out"},
		{"gen-manifest", "--version"},
		{"gen-manifest", "--commit"},
		{"gen-manifest", "--built-at"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
}
