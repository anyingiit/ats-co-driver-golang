package ci

import (
	"path/filepath"
	"strings"
)

// runRelease assembles the release payload for one platform from already-built
// binaries. It never signs, notarizes or installs a service: the distribution
// contract is a standard console binary, a portable ZIP on Windows and a
// Homebrew-managed tarball on macOS (ADR-013).
//
//	macOS    dist/ats-co-driver-<v>-macos-arm64.tar.gz (the Homebrew payload:
//	         ats-co-driver, plugin-sidecar, plugin/ats_codriver.dylib,
//	         plugin/ats-codriver-sidecar, LICENSE, THIRD-PARTY-NOTICES.txt,
//	         build-manifest.json) + .sha256
//	Windows  dist/ATS-Co-Driver-<v>-win-x64.zip via codriver-build win-portable
//	Linux    delegates to package-linux (same-shape tar.gz)
func runRelease(c *Cmd, args []string) int {
	version := ""
	commit := ""
	out := filepath.Join(c.Root, "dist")
	binDir := filepath.Join(c.Root, "bin")
	platform := c.GOOS
	for i := 0; i < len(args); i++ {
		switch args[i] {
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
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			out = args[i]
		case "--bin-dir":
			if i+1 >= len(args) {
				c.PEL("--bin-dir requires a value")
				return ExitUsage
			}
			i++
			binDir = args[i]
		case "--platform":
			if i+1 >= len(args) {
				c.PEL("--platform requires a value")
				return ExitUsage
			}
			i++
			platform = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if version == "" {
		c.PEL("release requires --version")
		return ExitUsage
	}
	if commit == "" {
		commit = "unknown"
		if res := c.RunRes("git", "rev-parse", "--short", "HEAD"); res.ExitCode == 0 {
			if s := strings.TrimSpace(res.Stdout); s != "" {
				commit = s
			}
		}
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	if !filepath.IsAbs(binDir) {
		binDir = filepath.Join(c.Root, binDir)
	}
	switch platform {
	case "darwin":
		return releaseMac(c, version, commit, out, binDir)
	case "windows":
		return releaseWindows(c, version, commit, out, binDir)
	case "linux":
		return runPackageLinux(c, []string{"--version", version, "--out", out})
	default:
		c.PEL("release: unsupported platform " + platform)
		return ExitFail
	}
}

// releaseMac builds the macOS payload tarball consumed by the Homebrew formula.
// The payload is exactly what the formula's `libexec.install` list expects; the
// bin wrapper the formula writes sets CODRIVER_PROGRAM_DIR to libexec, so the
// existing <ProgramDir>/plugin/ats_codriver.dylib resolution holds.
func releaseMac(c *Cmd, version, commit, out, binDir string) int {
	bin := filepath.Join(binDir, "ats-co-driver")
	sidecar := filepath.Join(binDir, "plugin-sidecar")
	if !c.IsFile(bin) || !c.IsFile(sidecar) {
		c.PEL("[release] missing macOS binaries in " + binDir + " (need ats-co-driver and plugin-sidecar)")
		return ExitFail
	}
	shim := filepath.Join(c.Root, "plugin-shim", "out", "libats_codriver_shim.dylib")
	if !c.IsFile(shim) {
		c.PEL("[release] ERROR: plugin shim dylib missing; run `codriver-ci shim-build` first")
		return ExitFail
	}
	c.MkdirAll(out)
	stage := filepath.Join(out, "macos-payload")
	c.RemoveAll(stage)
	c.MkdirAll(filepath.Join(stage, "plugin"))
	c.PL("[release] macOS payload")
	c.CopyFile(bin, filepath.Join(stage, "ats-co-driver"))
	c.CopyFile(sidecar, filepath.Join(stage, "plugin-sidecar"))
	c.CopyFile(sidecar, filepath.Join(stage, "plugin", "ats-codriver-sidecar"))
	c.CopyFile(shim, filepath.Join(stage, "plugin", "ats_codriver.dylib"))
	licData := []byte(gplFallback)
	if b, ok := c.TryReadFile(filepath.Join(c.Root, "LICENSE")); ok {
		licData = b
	}
	c.WriteFile(filepath.Join(stage, "LICENSE"), licData, 0o644)
	c.WriteFile(filepath.Join(stage, "THIRD-PARTY-NOTICES.txt"), []byte(buildNotices(c)), 0o644)
	c.WriteFile(filepath.Join(stage, "build-manifest.json"), []byte(releaseManifest(c, version, commit)), 0o644)
	for _, exe := range []string{"ats-co-driver", "plugin-sidecar", filepath.Join("plugin", "ats-codriver-sidecar")} {
		c.Chmod(filepath.Join(stage, exe), 0o755)
	}
	archive := "ats-co-driver-" + version + "-macos-arm64.tar.gz"
	c.PL("[release] tar.gz -> " + archive)
	res := c.RunIn(out, nil, "tar", "-czf", archive, "-C", "macos-payload", ".")
	if res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.RemoveAll(stage)
	c.writeReleaseChecksum(out, archive)
	c.PL("[release] OK -> " + filepath.Join(out, archive))
	return c.Done(ExitOK)
}

// releaseWindows delegates the portable ZIP to codriver-build win-portable (the
// single Windows artifact: console exe + cmd wrapper + sidecar + plugin shim).
func releaseWindows(c *Cmd, version, commit, out, binDir string) int {
	bin := filepath.Join(binDir, "ats-co-driver.exe")
	sidecar := filepath.Join(binDir, "plugin-sidecar.exe")
	if !c.IsFile(bin) || !c.IsFile(sidecar) {
		c.PEL("[release] missing Windows binaries in " + binDir + " (need ats-co-driver.exe and plugin-sidecar.exe)")
		return ExitFail
	}
	c.MkdirAll(out)
	sargs := []string{"run", "./cmd/codriver-build", "win-portable",
		"--out", out, "--binary", bin, "--sidecar", sidecar,
		"--version", version, "--commit", commit, "--assets-dir", "assets"}
	if shim := filepath.Join(c.Root, "plugin-shim", "out", "ats_codriver_shim.dll"); c.IsFile(shim) {
		sargs = append(sargs, "--shim", shim)
	}
	c.PL("[release] Windows portable ZIP + sha256")
	if res := c.GoRes(sargs...); res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[release] OK")
	return c.Done(ExitOK)
}

// releaseManifest renders the macOS payload build-manifest.json.
func releaseManifest(c *Cmd, version, commit string) string {
	doc := Obj(
		"schemaVersion", 1, "version", version, "commit", commit,
		"targets", "macos-arm64", "console", true, "installMode", "homebrew",
		"artifacts", []any{
			Obj("id", "macos-binary", "path", "ats-co-driver"),
			Obj("id", "plugin-sidecar", "path", "plugin-sidecar"),
			Obj("id", "plugin-sidecar-compat", "path", "plugin/ats-codriver-sidecar"),
			Obj("id", "plugin-shim", "path", "plugin/ats_codriver.dylib"),
		},
	)
	return string(MarshalPyJSON(doc, 2))
}

// writeReleaseChecksum writes the `.sha256` sidecar for one release archive.
func (c *Cmd) writeReleaseChecksum(dir, name string) {
	sum := c.TrySha256File(filepath.Join(dir, name))
	if sum == "" {
		c.Failf("release: cannot hash %s", name)
		return
	}
	c.WriteFile(filepath.Join(dir, name+".sha256"), []byte(sum+"  "+name+"\n"), 0o644)
}
