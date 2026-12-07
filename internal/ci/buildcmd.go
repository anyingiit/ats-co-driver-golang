package ci

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// runBuild ports scripts/build.sh (host + cross binaries, assets verify,
// build-manifest.json, macOS package, linux tar/deb, optional DMG).
func runBuild(c *Cmd, args []string) int {
	targets := "host"
	out := filepath.Join(c.Root, "bin")
	version := ""
	commit := ""
	packageMacOS := true
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--targets":
			if i+1 >= len(args) {
				c.PEL("--targets requires a value")
				return ExitUsage
			}
			i++
			targets = args[i]
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			out = args[i]
		case "--version":
			if i+1 >= len(args) {
				c.PEL("--version requires a value")
				return ExitUsage
			}
			i++
			version = args[i]
		case "--commit":
			if i+1 >= len(args) {
				c.PEL("--commit requires a value")
				return ExitUsage
			}
			i++
			commit = args[i]
		case "--no-package-macos":
			packageMacOS = false
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if version == "" {
		version = "1.0.4-dev"
	}
	switch targets {
	case "windows", "windows-iss", "windows-portable", "linux-tar":
		packageMacOS = false
	}
	if commit == "" {
		if res := c.RunRes("git", "rev-parse", "--short", "HEAD"); res.ExitCode == 0 {
			commit = strings.TrimSpace(res.Stdout)
		} else {
			commit = "unknown"
		}
	}
	builtAt := c.Now().UTC().Format("2006-01-02T15:04:05Z")
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	c.MkdirAll(out)
	c.PL("[build] build-domain tests (56) + embedded assets")
	if res := c.GoRes("test", "./tests/build", "-count=1"); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	if res := c.GoRes("run", "./scripts/verify_assets.go"); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	ldflags := "-s -w -X main.version=" + version + " -X main.commit=" + commit
	buildOne := func(goos, goarch, name string) bool {
		c.PL(fmtSprintf("[build] %s/%s -> %s", goos, goarch, name))
		env := append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)
		res := c.RunIn(c.Root, env, "go", "build", "-trimpath", "-buildvcs=false",
			"-ldflags", ldflags, "-o", filepath.Join(out, name), "./cmd/ats-co-driver")
		if res.ExitCode != 0 {
			c.PE("%s", res.Stdout+res.Stderr)
			return false
		}
		return true
	}
	hostOK := buildOne(c.GoEnv("GOOS"), c.GoEnv("GOARCH"), "ats-co-driver")
	if !hostOK {
		return ExitFail
	}
	if targets == "all" || targets == "windows" || targets == "windows-iss" || targets == "windows-portable" {
		if !buildOne("windows", "amd64", "ats-co-driver-windows-amd64.exe") {
			return ExitFail
		}
		c.PL("[build] windows plugin sidecar")
		env := append(os.Environ(), "CGO_ENABLED=0", "GOOS=windows", "GOARCH=amd64")
		res := c.RunIn(c.Root, env, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags", ldflags,
			"-o", filepath.Join(out, "plugin-sidecar-windows-amd64.exe"), "./cmd/plugin-sidecar")
		if res.ExitCode != 0 {
			c.PE("%s", res.Stdout+res.Stderr)
			return ExitFail
		}
		if targets == "windows-portable" {
			c.PL("[build] Windows portable ZIP (primary, user-level; no admin)")
			sargs := []string{"run", "./cmd/codriver-build", "win-portable",
				"--out", filepath.Join(out, "windows-portable"),
				"--binary", filepath.Join(out, "ats-co-driver-windows-amd64.exe"),
				"--sidecar", filepath.Join(out, "plugin-sidecar-windows-amd64.exe"),
				"--version", version, "--commit", commit, "--assets-dir", "assets"}
			if shim := filepath.Join(c.Root, "plugin-shim", "out", "ats_codriver_shim.dll"); c.IsFile(shim) {
				sargs = append(sargs, "--shim", "plugin-shim/out/ats_codriver_shim.dll")
			}
			if res := c.GoRes(sargs...); res.ExitCode != 0 {
				c.PE("%s", res.Stdout+res.Stderr)
				return ExitFail
			}
		}
		if targets == "windows-iss" {
			c.PL("[build] Windows Inno .iss generator (ISCC compile requires Windows/VM)")
			if res := c.GoRes("run", "./cmd/codriver-build", "windows-iss",
				"--out", filepath.Join(out, "windows-installer"),
				"--version", version, "--dist", "..\\dist\\ATS Co-Driver"); res.ExitCode != 0 {
				c.PE("%s", res.Stdout+res.Stderr)
				return ExitFail
			}
		}
	}
	if targets == "all" {
		if !buildOne("linux", "amd64", "ats-co-driver-linux-amd64") {
			return ExitFail
		}
		if !buildOne("darwin", "arm64", "ats-co-driver-darwin-arm64") {
			return ExitFail
		}
	}
	c.PL("[build] verify output layout/forbidden entries")
	if res := c.GoRes("run", "./scripts/verify_assets.go", "--out", out); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[build] generate build-manifest.json")
	runGenManifest(c, []string{"--out", out, "--version", version, "--commit", commit, "--built-at", builtAt, targets})
	if c.GoEnv("GOOS") == "darwin" && packageMacOS {
		if code := buildMacPackage(c, out, version, commit); code != ExitOK {
			return ExitFail
		}
	}
	if targets == "linux-tar" {
		if code := buildLinuxTar(c, out, version); code != ExitOK {
			return ExitFail
		}
	}
	if targets == "macos-pkg" && c.GoEnv("GOOS") == "darwin" && c.IsDir(filepath.Join(out, "ATS Co-Driver.app")) && c.Env("P5_DMG") != "" {
		c.PL("[build] macOS DMG (optional)")
		if code := runPackageMacOSDMG(c, []string{"--version", version, "--pkg", out, "--out", out}); code != ExitOK {
			return ExitFail
		}
	}
	c.PL("[build] OK -> " + out)
	return c.Done(ExitOK)
}

// runCILinux ports scripts/ci-linux.sh.
func runCILinux(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	ver := c.GoRes("version")
	c.PL("[ci] go version: " + strings.TrimSpace(ver.Stdout))
	c.PL("[ci] build (GOOS=linux GOARCH=amd64)")
	env := append(os.Environ(), "GOOS=linux", "GOARCH=amd64")
	if res := c.RunIn(c.Root, env, "go", "build", "./..."); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[ci] vet")
	if res := c.RunIn(c.Root, env, "go", "vet", "./..."); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[ci] unit tests")
	if res := c.GoRes("test", "./..."); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[ci] plugin sidecar + shim .so + fakehost")
	if res := c.GoRes("build", "-o", "tests/plugin/bin/plugin-sidecar", "./cmd/plugin-sidecar"); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	if code := runShimBuild(c, nil); code != ExitOK {
		return code
	}
	if code := runFakehostBuild(c, nil); code != ExitOK {
		return code
	}
	c.PL("[ci] plugin 85 tests (Linux)")
	pluginEnv := append(os.Environ(), "ATS_PLUGIN_SIDECAR="+filepath.Join(c.Root, "tests/plugin/bin/plugin-sidecar"))
	if res := c.RunIn(c.Root, pluginEnv, "go", "test", "-race", "./tests/plugin/...", "-count=1"); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[ci] packaging tar.gz")
	short := "dev"
	if res := c.RunRes("git", "rev-parse", "--short", "HEAD"); res.ExitCode == 0 {
		short = strings.TrimSpace(res.Stdout)
	}
	if code := runPackageLinux(c, []string{"--version", short}); code != ExitOK {
		return code
	}
	c.PL("[ci] OK")
	return c.Done(ExitOK)
}

// buildMacPackage builds the plugin sidecar and the macOS .app, then copies the
// packaged entries into out.
func buildMacPackage(c *Cmd, out, version, commit string) int {
	c.PL("[build] codriver-build macOS package")
	pkgOut := filepath.Join(out, "package")
	c.RemoveAll(pkgOut)
	if res := c.GoRes("build", "-o", filepath.Join(out, "plugin-sidecar"), "./cmd/plugin-sidecar"); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	sargs := []string{"run", "./cmd/codriver-build", "build", "--out", pkgOut,
		"--binary", filepath.Join(out, "ats-co-driver"), "--version", version,
		"--commit", commit, "--assets-dir", "assets",
		"--plugin-sidecar", filepath.Join(out, "plugin-sidecar")}
	if shim := filepath.Join(c.Root, "plugin-shim", "out", "libats_codriver_shim.dylib"); c.IsFile(shim) {
		sargs = append(sargs, "--plugin-shim", "plugin-shim/out/libats_codriver_shim.dylib")
	}
	if res := c.GoRes(sargs...); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	for _, name := range c.ListDirNames(pkgOut) {
		c.CopyTree(filepath.Join(pkgOut, name), filepath.Join(out, name))
	}
	c.RemoveAll(pkgOut)
	// Make <out> itself a self-contained program directory, exactly like the
	// Homebrew libexec the installer uses: <out>/plugin/<shim> next to the
	// binaries. Without this, `make build` only produced the .app bundle, so
	// running ./bin/ats-co-driver failed the plugin-artifact preflight and the
	// only way to try the product locally was to dig the dylib out of the bundle.
	if code := exposePluginDir(c, out); code != ExitOK {
		return code
	}
	return ExitOK
}

// exposePluginDir mirrors the plugin artifacts into <out>/plugin so the bare
// binaries in <out> form a complete installation (ADR-037 layouts: Homebrew
// libexec, Windows portable, Linux tar.gz). It is idempotent and best-effort:
// a missing shim is reported (the supervisor will refuse to start) but does not
// fail the build, because the shim is cross-compiled separately on Linux/CI.
func exposePluginDir(c *Cmd, out string) int {
	pluginDir := filepath.Join(out, "plugin")
	c.MkdirAll(pluginDir)
	sidecar := filepath.Join(out, "plugin-sidecar")
	if c.IsFile(sidecar) {
		c.CopyFile(sidecar, filepath.Join(pluginDir, "ats-codriver-sidecar"))
	}
	shim := filepath.Join(c.Root, "plugin-shim", "out", "libats_codriver_shim.dylib")
	if c.IsFile(shim) {
		c.CopyFile(shim, filepath.Join(pluginDir, "ats_codriver.dylib"))
		c.PL("[build] plugin/ exposed for direct ./" + filepath.Base(out) + "/ats-co-driver runs")
		return ExitOK
	}
	c.PL("[build] WARNING: plugin shim not built; run `go run ./cmd/codriver-ci shim-build`")
	c.PL("[build]          (./" + filepath.Base(out) + "/ats-co-driver will refuse to start until plugin/ats_codriver.dylib exists)")
	return ExitOK
}

// buildLinuxTar produces the Linux tar.gz layout plus the deb tree.
func buildLinuxTar(c *Cmd, out, version string) int {
	c.PL("[build] Linux tar.gz + deb tree (P6 target)")
	if code := runPackageLinux(c, []string{"--version", version, "--out", filepath.Join(out, "linux"), "--allow-missing-shim"}); code != ExitOK {
		return ExitFail
	}
	if code := runPackageLinuxDeb(c, []string{"--root", filepath.Join(out, "linux", "ats-co-driver-linux-amd64"),
		"--version", version, "--out", filepath.Join(out, "linux"), "--tree-only"}); code != ExitOK {
		return ExitFail
	}
	return ExitOK
}

// writtenManifestArtifacts returns the manifest artifacts of a directory
// (helper shared by the gate reports).
func writtenManifestArtifacts(c *Cmd, dir string) []any {
	names := c.ListDirNames(dir)
	sort.Strings(names)
	var arts []any
	for _, n := range names {
		if !strings.HasPrefix(n, "ats-co-driver") || strings.HasSuffix(n, ".json") {
			continue
		}
		if !c.IsFile(filepath.Join(dir, n)) {
			continue
		}
		arts = append(arts, n)
	}
	return arts
}

var _ = strconv.Itoa
