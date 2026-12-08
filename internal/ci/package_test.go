package ci

import (
	"strings"
	"testing"
)

// pkgRunnerFS is pkgRunner plus the side effect a real `go build -o` has: it
// materializes the requested output file, so packaging assertions can inspect
// the produced payload tree.
func pkgRunnerFS(fs *memFS, over map[string]Result) func(string) Result {
	base := pkgRunner(over)
	return func(line string) Result {
		res := base(line)
		if res.ExitCode == 0 && strings.HasPrefix(line, "go build ") {
			if _, rest, ok := strings.Cut(line, " -o "); ok {
				if fields := strings.Fields(rest); len(fields) > 0 {
					_ = fs.WriteFile(fields[0], []byte("bin"), 0o755)
				}
			}
		}
		return res
	}
}

func pkgRunner(over map[string]Result) func(string) Result {
	return func(line string) Result {
		for prefix, res := range over {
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
		if strings.HasPrefix(line, "go version") {
			return Result{ExitCode: 0, Stdout: "go version go1.27.4 darwin/arm64"}
		}
		if strings.HasPrefix(line, "shasum") {
			return Result{ExitCode: 0, Stdout: "abc  file\n"}
		}
		return Result{ExitCode: 0}
	}
}

func TestPackageLinux(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.so", []byte("so"), 0o644)
	runner.respond = pkgRunnerFS(fs, nil)
	code, out, _ := runCmd(t, d, "package-linux", "--version", "1.0.0", "--out", "/repo/dist")
	if code != ExitOK || !strings.Contains(out, "[linux-pkg] OK ->") {
		t.Fatalf("package-linux: %d %s", code, out)
	}
	if !runner.hasCall("go build -trimpath -buildvcs=false -ldflags -s -w -X main.version=1.0.0") {
		t.Fatalf("missing builds: %v", runner.calls)
	}
	// Same-shape payload: bin/ + plugin/ + the top-level docs/licence/manifest set.
	for _, p := range []string{
		"/repo/dist/ats-co-driver-linux-amd64/bin/ats-co-driver",
		"/repo/dist/ats-co-driver-linux-amd64/bin/plugin-sidecar",
		"/repo/dist/ats-co-driver-linux-amd64/plugin/ats_codriver.so",
		"/repo/dist/ats-co-driver-linux-amd64/plugin/ats-codriver-sidecar",
		"/repo/dist/ats-co-driver-linux-amd64/THIRD-PARTY-NOTICES.txt",
		"/repo/dist/ats-co-driver-linux-amd64/ats-co-driver.desktop",
		"/repo/dist/ats-co-driver-linux-amd64/install.sh",
		"/repo/dist/ats-co-driver-linux-amd64/README-LINUX.txt",
		"/repo/dist/ats-co-driver-linux-amd64/build-manifest.json",
		"/repo/dist/ats-co-driver-linux-amd64/LICENSE",
	} {
		if _, err := fs.ReadFile(p); err != nil {
			t.Fatalf("missing %s", p)
		}
	}
	// The binaries must be executable and the payload must state the single-switch contract.
	for _, exe := range []string{
		"/repo/dist/ats-co-driver-linux-amd64/bin/ats-co-driver",
		"/repo/dist/ats-co-driver-linux-amd64/bin/plugin-sidecar",
	} {
		if mode := fs.modes[exe]; mode&0o111 == 0 {
			t.Fatalf("%s mode = %v", exe, mode)
		}
	}
	readme, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/README-LINUX.txt")
	for _, want := range []string{
		"Run bin/ats-co-driver",
		"Keep the terminal open",
		"Closing the terminal",
		"stops",
		"Start American Truck Simulator before or after Co-Driver — the order does not matter",
		"No system service is installed",
		"foreground-only by design",
	} {
		if !strings.Contains(string(readme), want) {
			t.Fatalf("README-LINUX.txt missing %q:\n%s", want, readme)
		}
	}
	// install.sh targets the user prefix and the wrapper exports CODRIVER_PROGRAM_DIR.
	inst, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/install.sh")
	for _, want := range []string{
		`$HOME/.local/opt/ats-co-driver`,
		`$HOME/.local/bin/ats-co-driver`,
		`export CODRIVER_PROGRAM_DIR=`,
		`exec "$DEST/bin/ats-co-driver"`,
		// desktop files do not expand $HOME, so the installer rewrites Exec to the
		// absolute wrapper path.
		`sed "s#^Exec=.*#Exec=$WRAPPER#"`,
	} {
		if !strings.Contains(string(inst), want) {
			t.Fatalf("install.sh missing %q:\n%s", want, inst)
		}
	}
	// The .desktop Exec must point at the installed wrapper.
	desktop, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/ats-co-driver.desktop")
	if !strings.Contains(string(desktop), "Exec=$HOME/.local/bin/ats-co-driver") {
		t.Fatalf("desktop Exec = %s", desktop)
	}
	// The build manifest records the console/portable contract.
	manifest, _ := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/build-manifest.json")
	for _, want := range []string{`"console": true`, `"installMode": "portable-user"`, `"version": "1.0.0"`} {
		if !strings.Contains(string(manifest), want) {
			t.Fatalf("manifest missing %q:\n%s", want, manifest)
		}
	}
	if !runner.hasCall("tar -czf ats-co-driver-linux-amd64.tar.gz") {
		t.Fatalf("tar: %v", runner.calls)
	}
}

func TestPackageLinuxShimErrors(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	code, _, errOut := runCmd(t, d, "package-linux", "--out", "/repo/dist")
	if code != ExitFail || !strings.Contains(errOut, "shim .so missing") {
		t.Fatalf("missing shim: %d %s", code, errOut)
	}
	code, _, warnOut := runCmd(t, d, "package-linux", "--out", "/repo/dist2", "--allow-missing-shim")
	if code != ExitOK || !strings.Contains(warnOut, "WARN: shim .so missing") {
		t.Fatalf("allow: %d %s", code, warnOut)
	}
	_ = fs.WriteFile("/repo/custom.so", []byte("so"), 0o644)
	code, _, _ = runCmd(t, d, "package-linux", "--out", "/repo/dist3", "--shim", "/repo/custom.so")
	if code != ExitOK {
		t.Fatalf("explicit shim: %d", code)
	}
	for _, args := range [][]string{
		{"package-linux", "--version"},
		{"package-linux", "--out"},
		{"package-linux", "--shim"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
	if code, _, _ := runCmd(t, d, "package-linux", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}
func TestPackageLinuxTarFailure(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(map[string]Result{"tar -czf": {ExitCode: 1, Stderr: "tar boom"}})
	code, _, errOut := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim")
	if code != ExitFail || !strings.Contains(errOut, "tar boom") {
		t.Fatalf("tar failure: %d %s", code, errOut)
	}
}

func TestPackageLinuxNoReadmeLicense(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.Remove("/repo/README.md")
	_ = fs.Remove("/repo/LICENSE")
	runner.respond = pkgRunner(nil)
	code, _, _ := runCmd(t, d, "package-linux", "--out", "/repo/dist", "--allow-missing-shim")
	if code != ExitOK {
		t.Fatalf("no readme/license: %d", code)
	}
	// The README-LINUX.txt contract is generated, never copied from README.md.
	if _, err := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/README.md"); err == nil {
		t.Fatal("README.md must not be part of the payload")
	}
	if b, err := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/LICENSE"); err != nil || !strings.Contains(string(b), "GPL-3.0-or-later") {
		t.Fatalf("license fallback = %s %v", b, err)
	}
	if b, err := fs.ReadFile("/repo/dist/ats-co-driver-linux-amd64/README-LINUX.txt"); err != nil || !strings.Contains(string(b), "ATS Co-Driver") || !strings.Contains(string(b), "Keep the terminal open") {
		t.Fatalf("readme = %s %v", b, err)
	}
}

func TestPackageLinuxDeb(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/dist/linux/ats-co-driver-linux-amd64/ats-co-driver", []byte("b"), 0o755)
	_ = fs.WriteFile("/repo/dist/linux/ats-co-driver-linux-amd64/ats-co-driver.desktop", []byte("Exec=ats-co-driver\n"), 0o644)
	runner.respond = pkgRunner(nil)
	code, out, _ := runCmd(t, d, "package-linux-deb", "--version", "1.0.0", "--out", "/repo/dist/linux", "--tree-only")
	if code != ExitOK || !strings.Contains(out, "PENDING build on Linux CI/VM") {
		t.Fatalf("deb: %d %s", code, out)
	}
	for _, p := range []string{
		"/repo/dist/linux/deb/ats-co-driver_1.0.0_amd64/DEBIAN/control",
		"/repo/dist/linux/deb/ats-co-driver_1.0.0_amd64/DEBIAN/postinst",
		"/repo/dist/linux/deb/ats-co-driver_1.0.0_amd64/DEBIAN/prerm",
		"/repo/dist/linux/ats-co-driver_1.0.0_amd64.deb.PENDING",
	} {
		if _, err := fs.ReadFile(p); err != nil {
			t.Fatalf("missing %s", p)
		}
	}
	if b, _ := fs.ReadFile("/repo/dist/linux/deb/ats-co-driver_1.0.0_amd64/usr/share/applications/ats-co-driver.desktop"); !strings.Contains(string(b), "Exec=/usr/bin/ats-co-driver") {
		t.Fatalf("desktop rewrite = %s", b)
	}
}

func TestPackageLinuxDebDpkg(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.lookup["dpkg-deb"] = "/usr/bin/dpkg-deb"
	runner.respond = pkgRunner(nil)
	_ = fs.WriteFile("/repo/dist/linux/ats-co-driver-linux-amd64/ats-co-driver", []byte("b"), 0o755)
	code, out, _ := runCmd(t, d, "package-linux-deb", "--out", "/repo/dist/linux")
	if code != ExitOK || !strings.Contains(out, "[deb] OK ->") {
		t.Fatalf("deb dpkg: %d %s", code, out)
	}
	runner.respond = pkgRunner(map[string]Result{"dpkg-deb --build": {ExitCode: 1, Stderr: "dpkg boom"}})
	code, _, errOut := runCmd(t, d, "package-linux-deb", "--out", "/repo/dist/linux")
	if code != ExitFail || !strings.Contains(errOut, "dpkg boom") {
		t.Fatalf("dpkg failure: %d %s", code, errOut)
	}
}

func TestPackageLinuxDebCreatesTree(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	code, out, _ := runCmd(t, d, "package-linux-deb", "--version", "2.0.0", "--out", "/repo/dist/linux", "--tree-only")
	if code != ExitOK || !strings.Contains(out, "[deb] package tree missing") {
		t.Fatalf("deb tree build: %d %s", code, out)
	}
	if code, _, errOut := runCmd(t, d, "package-linux-deb", "--root", "/repo/nope", "--out", "/repo/dist/linux", "--tree-only"); code != ExitFail || !strings.Contains(errOut, "missing package dir") {
		t.Fatalf("missing pkg: %d %s", code, errOut)
	}
	for _, args := range [][]string{
		{"package-linux-deb", "--version"},
		{"package-linux-deb", "--out"},
		{"package-linux-deb", "--root"},
	} {
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
}

func TestPackageMacOSDMG(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.MkdirAll("/repo/dist/pkg/ATS Co-Driver.app", 0o755)
	_ = fs.WriteFile("/repo/dist/pkg/Uninstall ATS Co-Driver.command", []byte("u"), 0o755)
	_ = fs.WriteFile("/repo/dist/pkg/README-macOS.txt", []byte("r"), 0o644)
	runner.respond = pkgRunner(nil)
	code, out, _ := runCmd(t, d, "package-macos-dmg", "--version", "1.0.0", "--pkg", "/repo/dist/pkg", "--out", "/repo/dist")
	if code != ExitOK || !strings.Contains(out, "[dmg] OK ->") {
		t.Fatalf("dmg: %d %s", code, out)
	}
	if b, err := fs.ReadFile("/repo/dist/ATS-Co-Driver-1.0.0.dmg.sha256"); err != nil || !strings.Contains(string(b), "abc") {
		t.Fatalf("sha256 = %s %v", b, err)
	}
	d2, fs2, r2 := testDeps(t)
	_ = fs2.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	r2.respond = pkgRunner(nil)
	d2.Env = func(k string) string {
		if k == "P6_CODESIGN_ID" {
			return "Developer ID Test"
		}
		return ""
	}
	code, out, _ = runCmd(t, d2, "package-macos-dmg")
	if code != ExitOK || !strings.Contains(out, "Developer ID signing: Developer ID Test") {
		t.Fatalf("codesign: %d %s", code, out)
	}
}

func TestPackageMacOSDMGFailures(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = pkgRunner(nil)
	code, _, errOut := runCmd(t, d, "package-macos-dmg", "--pkg", "/repo/missing")
	if code != ExitFail || !strings.Contains(errOut, "[dmg] missing") {
		t.Fatalf("missing app: %d %s", code, errOut)
	}
	d2, fs2, r2 := testDeps(t)
	_ = fs2.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	r2.respond = pkgRunner(map[string]Result{"codesign --verify": {ExitCode: 1, Stderr: "verify boom"}})
	if code, _, _ := runCmd(t, d2, "package-macos-dmg"); code != ExitFail {
		t.Fatal("codesign verify failure")
	}
	d3, fs3, r3 := testDeps(t)
	_ = fs3.MkdirAll("/repo/dist/ATS Co-Driver.app", 0o755)
	r3.respond = pkgRunner(map[string]Result{"hdiutil create": {ExitCode: 1, Stderr: "hdiutil boom"}})
	if code, _, _ := runCmd(t, d3, "package-macos-dmg"); code != ExitFail {
		t.Fatal("hdiutil failure")
	}
	for _, args := range [][]string{
		{"package-macos-dmg", "--version"},
		{"package-macos-dmg", "--pkg"},
		{"package-macos-dmg", "--out"},
	} {
		if code, _, _ := runCmd(t, d3, args...); code != ExitUsage {
			t.Fatalf("usage for %v", args)
		}
	}
	if code, _, _ := runCmd(t, d3, "package-macos-dmg", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestBuildNotices(t *testing.T) {
	d, fs, _ := testDeps(t)
	manifest := "{\"files\":[{\"path\":\"a\",\"license\":\"MIT\"}]}"
	_ = fs.WriteFile("/repo/assets/asset-manifest.json", []byte(manifest), 0o644)
	got := buildNotices(NewCmd(d))
	if !strings.Contains(got, "MIT") || !strings.Contains(got, "Go dependencies") {
		t.Fatalf("notices = %q", got)
	}
	if debControl("1.0") == "" {
		t.Fatal("debControl")
	}
}
