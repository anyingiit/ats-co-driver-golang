package ci

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// runSmoke ports scripts/smoke.sh.
func runSmoke(c *Cmd, args []string) int {
	bin := filepath.Join(c.Root, "bin", "ats-co-driver")
	outJSON := filepath.Join(c.Root, "tests", "reports", "p4-smoke.json")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--bin":
			if i+1 >= len(args) {
				c.PEL("--bin requires a value")
				return ExitUsage
			}
			i++
			bin = args[i]
		case "--json":
			if i+1 >= len(args) {
				c.PEL("--json requires a value")
				return ExitUsage
			}
			i++
			outJSON = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	tmp, err := c.MkdirTemp()
	if err != nil {
		c.fail(err)
		return ExitFail
	}
	defer c.RemoveAll(tmp)
	pass, fail, skip := 0, 0, 0
	c.PL("[smoke] " + bin)
	v := c.RunRes(bin, "--version")
	if strings.Contains(v.Stdout+v.Stderr, "ATS Co-Driver") {
		pass++
		c.PL("  PASS version (" + strings.TrimSpace(v.Stdout+v.Stderr) + ")")
	} else {
		fail++
		c.PL("  FAIL version")
	}
	h := c.RunRes(bin, "--help")
	if strings.Contains(h.Stdout, "ats-co-driver") {
		pass++
		c.PL("  PASS help")
	} else {
		fail++
		c.PL("  FAIL help")
	}
	ph := c.RunRes(bin, "tools", "parser", "--help")
	if strings.Contains(strings.ToLower(ph.Stdout), "parser") {
		pass++
		c.PL("  PASS tools parser --help")
	} else {
		fail++
		c.PL("  FAIL tools parser --help")
	}
	gh := c.RunRes(bin, "tools", "generator", "--help")
	if strings.Contains(gh.Stdout, "commands:") {
		pass++
		c.PL("  PASS tools generator --help")
	} else {
		fail++
		c.PL("  FAIL tools generator --help")
	}
	serverLog := filepath.Join(tmp, "server.log")
	home := filepath.Join(tmp, "home")
	c.MkdirAll(home)
	env := append(os.Environ(), "CODRIVER_TEST_MODE=1", "CODRIVER_HOME="+home)
	if err := c.FS.WriteFile(serverLog, nil, 0o644); err != nil {
		c.fail(err)
		return ExitFail
	}
	proc, err := c.Runner.Start(nil, bin, []string{"server", "--port", "0", "--home", home, "--plugin-ws", ""},
		c.Root, env, ioWriter{c, serverLog}, ioWriter{c, serverLog})
	if err != nil {
		c.fail(err)
		return ExitFail
	}
	ready := false
	for i := 0; i < 150; i++ {
		if b, ok := c.TryReadFile(serverLog); ok && strings.Contains(string(b), "ready: open") {
			ready = true
			break
		}
		c.Sleep(100 * time.Millisecond)
	}
	if ready {
		b, _ := c.TryReadFile(serverLog)
		url := firstHTTPURL(string(b))
		status, body, err := c.HTTPGet(strings.TrimRight(url, "/")+"/api/meta", 5*time.Second)
		if err == nil && status >= 200 && status < 300 && len(body) > 0 {
			pass++
			c.PL("  PASS server ready + /api/meta (" + url + ")")
		} else {
			fail++
			c.PL("  FAIL /api/meta")
		}
		_ = proc.Signal(os.Interrupt)
		for i := 0; i < 50; i++ {
			c.Sleep(100 * time.Millisecond)
			if proc.Exited() {
				break
			}
		}
		code, _ := proc.Wait()
		if code == 0 {
			pass++
			c.PL("  PASS SIGTERM exit 0")
		} else {
			fail++
			c.PL("  FAIL SIGTERM exit " + strconv.Itoa(code))
		}
	} else {
		skip++
		c.PL("  SKIP server smoke (not ready; W6/W5 wiring)")
		_ = proc.Signal(os.Interrupt)
		_, _ = proc.Wait()
	}
	doc := Obj("schema", "p4-smoke/v1", "binary", bin, "pass", pass, "fail", fail, "skip", skip, "ok", fail == 0)
	writePath := outJSON
	if !filepath.IsAbs(writePath) {
		writePath = filepath.Join(c.Root, writePath)
	}
	c.MkdirAll(filepath.Dir(writePath))
	c.WriteJSON(writePath, doc, 2)
	c.PL(fmtSprintf("smoke: pass=%d fail=%d skip=%d", pass, fail, skip))
	if fail == 0 {
		return ExitOK
	}
	return ExitFail
}

// ioWriter appends process output to a file.
type ioWriter struct {
	c    *Cmd
	path string
}

func (w ioWriter) Write(p []byte) (int, error) {
	w.c.AppendFile(w.path, string(p))
	return len(p), nil
}

// firstHTTPURL returns the first http:// token in text.
func firstHTTPURL(text string) string {
	i := strings.Index(text, "http://")
	if i < 0 {
		return ""
	}
	rest := text[i:]
	if j := strings.IndexAny(rest, " \t\r\n"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// runPackageLinux ports scripts/package-linux.sh.
func runPackageLinux(c *Cmd, args []string) int {
	version := ""
	outdir := filepath.Join(c.Root, "dist")
	shim := ""
	allow := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			if i+1 >= len(args) {
				c.PEL("--version requires a value")
				return ExitUsage
			}
			i++
			version = args[i]
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			outdir = args[i]
		case "--shim":
			if i+1 >= len(args) {
				c.PEL("--shim requires a value")
				return ExitUsage
			}
			i++
			shim = args[i]
		case "--allow-missing-shim":
			allow = true
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if version == "" {
		version = "1.0.4-dev"
	}
	if !filepath.IsAbs(outdir) {
		outdir = filepath.Join(c.Root, outdir)
	}
	target := "ats-co-driver-linux-amd64"
	pkg := filepath.Join(outdir, target)
	c.RemoveAll(pkg)
	c.MkdirAll(filepath.Join(pkg, "assets"))
	c.MkdirAll(filepath.Join(pkg, "licenses"))
	ldflags := "-s -w -X main.version=" + version
	c.PL("[linux-pkg] build binary + sidecar")
	env := append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64")
	for _, spec := range []struct{ out, pkgPath string }{
		{filepath.Join(pkg, "ats-co-driver"), "./cmd/ats-co-driver"},
		{filepath.Join(pkg, "plugin-sidecar"), "./cmd/plugin-sidecar"},
	} {
		res := c.RunIn(c.Root, env, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags", ldflags, "-o", spec.out, spec.pkgPath)
		if res.ExitCode != 0 {
			c.PE("%s", res.Stdout+res.Stderr)
			return ExitFail
		}
	}
	c.PL("[linux-pkg] shim")
	if shim == "" {
		def := filepath.Join("plugin-shim/out/libats_codriver_shim.so")
		if c.IsFile(filepath.Join(c.Root, def)) {
			shim = def
		}
	}
	shimPath := shim
	if shimPath != "" && !filepath.IsAbs(shimPath) {
		shimPath = filepath.Join(c.Root, shimPath)
	}
	if shim != "" && c.IsFile(shimPath) {
		c.CopyFile(shimPath, filepath.Join(pkg, "ats_codriver.so"))
	} else if allow {
		c.PEL("[linux-pkg] WARN: shim .so missing (build on Linux CI with bash plugin-shim/build.sh)")
	} else {
		c.PEL("[linux-pkg] ERROR: shim .so missing; run plugin-shim/build.sh on Linux or pass --shim/--allow-missing-shim")
		return ExitFail
	}
	c.PL("[linux-pkg] assets")
	for _, d := range []string{"web", "maplibre", "generator-resources", "icons", "plugin-sdk"} {
		src := filepath.Join(c.Root, "assets", d)
		if c.IsDir(src) {
			c.CopyTree(src, filepath.Join(pkg, "assets", d))
		}
	}
	c.CopyFile(filepath.Join(c.Root, "assets", "asset-manifest.json"), filepath.Join(pkg, "assets", "asset-manifest.json"))
	if c.IsFile(filepath.Join(c.Root, "README.md")) {
		c.CopyFile(filepath.Join(c.Root, "README.md"), filepath.Join(pkg, "README.md"))
	} else {
		c.WriteFile(filepath.Join(pkg, "README.md"), []byte("ATS Co-Driver (Linux)\n\nRun ./ats-co-driver for first-run setup, then ./ats-co-driver server.\n"), 0o644)
	}
	if c.IsFile(filepath.Join(c.Root, "LICENSE")) {
		c.CopyFile(filepath.Join(c.Root, "LICENSE"), filepath.Join(pkg, "LICENSE"))
	} else {
		c.WriteFile(filepath.Join(pkg, "LICENSE"), []byte("ATS Co-Driver is distributed under GPL-3.0-or-later (project repository license).\nThird-party licenses: see licenses/NOTICE and assets/asset-manifest.json.\n"), 0o644)
	}
	c.WriteFile(filepath.Join(pkg, "licenses", "NOTICE"), []byte(buildNotices(c)), 0o644)
	c.WriteFile(filepath.Join(pkg, "ats-co-driver.desktop"), []byte(desktopEntry), 0o644)
	c.WriteFile(filepath.Join(pkg, "install.sh"), []byte(installScript), 0o755)
	c.Chmod(filepath.Join(pkg, "ats-co-driver"), 0o755)
	c.PL("[linux-pkg] tar.gz + checksums")
	res := c.RunIn(outdir, nil, "tar", "-czf", target+".tar.gz", target)
	if res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	if _, ok := c.LookPath("sha256sum"); ok {
		c.RunIn(outdir, nil, "sh", "-c", "sha256sum "+target+".tar.gz > "+target+".tar.gz.sha256")
	} else {
		c.RunIn(outdir, nil, "shasum", "-a", "256", target+".tar.gz")
		// write checksum file like the shell redirect
		sum := c.RunRes("shasum", "-a", "256", filepath.Join(outdir, target+".tar.gz"))
		c.WriteFile(filepath.Join(outdir, target+".tar.gz.sha256"), []byte(sum.Stdout), 0o644)
	}
	c.PL("[linux-pkg] OK -> " + filepath.Join(outdir, target+".tar.gz"))
	return c.Done(ExitOK)
}

// buildNotices renders the P6 Linux package third-party notice file.
func buildNotices(c *Cmd) string {
	var files []any
	if b, ok := c.TryReadFile(filepath.Join(c.Root, "assets", "asset-manifest.json")); ok {
		if v, err := PyLoad(b); err == nil {
			files = getSlice(v, "files")
		}
	}
	lines := []string{"ATS Co-Driver third-party notices (P6 Linux package)", ""}
	for _, e := range files {
		lines = append(lines, fmtSprintf("%-70s %s", getStr(e, "path"), getStr(e, "license")))
	}
	lines = append(lines, "")
	lines = append(lines, "Go dependencies: github.com/Microsoft/go-winio v0.6.2 (MIT), golang.org/x/sys v0.10.0 (BSD-3-Clause)")
	return strings.Join(lines, "\n") + "\n"
}

const desktopEntry = "[Desktop Entry]\nType=Application\nName=ATS Co-Driver\nComment=Telemetry dashboard and co-driver for American Truck Simulator\nExec=ats-co-driver\nTerminal=false\nCategories=Game;Utility;\n"

const installScript = "#!/usr/bin/env bash\nset -euo pipefail\nHERE=\"$(cd \"$(dirname \"$0\")\" && pwd)\"\nDEST=\"$HOME/.local/opt/ats-co-driver\"\nmkdir -p \"$DEST\"\ncp -R \"$HERE\"/. \"$DEST\"/\nmkdir -p \"$HOME/.local/share/applications\"\nsed \"s#^Exec=ats-co-driver#Exec=$DEST/ats-co-driver#\" \"$HERE/ats-co-driver.desktop\" > \"$HOME/.local/share/applications/ats-co-driver.desktop\"\necho \"installed to $DEST (plugin .so: $DEST/ats_codriver.so)\"\n"

// runPackageLinuxDeb ports scripts/package-linux-deb.sh.
func runPackageLinuxDeb(c *Cmd, args []string) int {
	version := "1.0.4-dev"
	out := filepath.Join(c.Root, "dist", "linux")
	pkg := ""
	treeOnly := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			if i+1 >= len(args) {
				c.PEL("--version requires a value")
				return ExitUsage
			}
			i++
			version = args[i]
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			out = args[i]
		case "--root":
			if i+1 >= len(args) {
				c.PEL("--root requires a value")
				return ExitUsage
			}
			i++
			pkg = args[i]
		case "--tree-only":
			treeOnly = true
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	if pkg == "" {
		pkg = filepath.Join(out, "ats-co-driver-linux-amd64")
		if !c.IsDir(pkg) {
			c.PL("[deb] package tree missing; building tar.gz layout")
			if code := runPackageLinux(c, []string{"--version", version, "--out", out, "--allow-missing-shim"}); code != ExitOK {
				return code
			}
		}
	}
	if !c.IsDir(pkg) {
		c.PEL("[deb] missing package dir: " + pkg)
		return ExitFail
	}
	debroot := filepath.Join(out, "deb", "ats-co-driver_"+version+"_amd64")
	c.RemoveAll(debroot)
	for _, d := range []string{"DEBIAN", "usr/lib/ats-co-driver", "usr/bin", "usr/share/applications"} {
		c.MkdirAll(filepath.Join(debroot, filepath.FromSlash(d)))
	}
	c.CopyTree(pkg, filepath.Join(debroot, "usr", "lib", "ats-co-driver"))
	if err := c.FS.Symlink("/usr/lib/ats-co-driver/ats-co-driver", filepath.Join(debroot, "usr", "bin", "ats-co-driver")); err != nil {
		c.fail(err)
	}
	if c.IsFile(filepath.Join(pkg, "ats-co-driver.desktop")) {
		data, _ := c.TryReadFile(filepath.Join(pkg, "ats-co-driver.desktop"))
		replaced := strings.Replace(string(data), "Exec=ats-co-driver", "Exec=/usr/bin/ats-co-driver", 1)
		c.WriteFile(filepath.Join(debroot, "usr", "share", "applications", "ats-co-driver.desktop"), []byte(replaced), 0o644)
	}
	c.WriteFile(filepath.Join(debroot, "DEBIAN", "control"), []byte(debControl(version)), 0o644)
	c.WriteFile(filepath.Join(debroot, "DEBIAN", "postinst"), []byte(postinstScript), 0o755)
	c.WriteFile(filepath.Join(debroot, "DEBIAN", "prerm"), []byte(prermScript), 0o755)
	c.PL("[deb] tree: " + debroot)
	_, hasDpkg := c.LookPath("dpkg-deb")
	if treeOnly || !hasDpkg {
		c.PL("[deb] dpkg-deb unavailable or --tree-only: PENDING build on Linux CI/VM")
		c.MkdirAll(out)
		pending := fmtSprintf("deb tree ready: %s\nversion: %s\nbuild: run dpkg-deb --build on Linux CI\n", debroot, version)
		c.WriteFile(filepath.Join(out, "ats-co-driver_"+version+"_amd64.deb.PENDING"), []byte(pending), 0o644)
		return c.Done(ExitOK)
	}
	res := c.RunRes("dpkg-deb", "--build", debroot, filepath.Join(out, "ats-co-driver_"+version+"_amd64.deb"))
	if res.ExitCode != 0 {
		c.PE("%s", res.Stdout+res.Stderr)
		return ExitFail
	}
	c.PL("[deb] OK -> " + filepath.Join(out, "ats-co-driver_"+version+"_amd64.deb"))
	return c.Done(ExitOK)
}

func debControl(version string) string {
	return "Package: ats-co-driver\nVersion: " + version + "\nSection: games\nPriority: optional\nArchitecture: amd64\nMaintainer: ATS Co-Driver <noreply@localhost>\nDepends: libc6 (>= 2.35)\nDescription: Telemetry dashboard and co-driver for American Truck Simulator\n Free and open source Go build. First run builds the map from your own game\n files. Not affiliated with SCS Software.\n"
}

const postinstScript = "#!/bin/sh\nset -e\nif command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q || true; fi\necho \"ATS Co-Driver installed. Run ats-co-driver to set up (the game plugin is installed by the launcher).\"\n"

const prermScript = "#!/bin/sh\nset -e\npkill -f '/usr/lib/ats-co-driver/ats-co-driver' >/dev/null 2>&1 || true\nexit 0\n"

// runPackageMacOSDMG ports scripts/package-macos-dmg.sh.
func runPackageMacOSDMG(c *Cmd, args []string) int {
	version := "1.0.4-dev"
	pkg := ""
	out := filepath.Join(c.Root, "dist")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			if i+1 >= len(args) {
				c.PEL("--version requires a value")
				return ExitUsage
			}
			i++
			version = args[i]
		case "--pkg":
			if i+1 >= len(args) {
				c.PEL("--pkg requires a value")
				return ExitUsage
			}
			i++
			pkg = args[i]
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			out = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if pkg == "" {
		pkg = out
	}
	if !filepath.IsAbs(pkg) {
		pkg = filepath.Join(c.Root, pkg)
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	app := filepath.Join(pkg, "ATS Co-Driver.app")
	if !c.IsDir(app) {
		c.PEL("[dmg] missing " + app + " (run build.sh --targets macos-pkg first)")
		return ExitFail
	}
	if id := c.Env("P6_CODESIGN_ID"); id != "" {
		c.PL("[dmg] Developer ID signing: " + id)
		c.Run("codesign", "--force", "--deep", "--options", "runtime", "--sign", id, app)
	} else {
		c.PL("[dmg] ad-hoc codesign (P6 no notarization)")
		c.Run("codesign", "--force", "--deep", "--sign", "-", app)
	}
	c.Run("codesign", "--verify", "--deep", "--strict", app)
	if c.Failed() {
		return ExitFail
	}
	stage, err := c.MkdirTemp()
	if err != nil {
		c.fail(err)
		return ExitFail
	}
	defer c.RemoveAll(stage)
	c.CopyTree(app, filepath.Join(stage, "ATS Co-Driver.app"))
	for _, f := range []string{"Uninstall ATS Co-Driver.command", "README-macOS.txt"} {
		if c.IsFile(filepath.Join(pkg, f)) {
			c.CopyFile(filepath.Join(pkg, f), filepath.Join(stage, f))
		}
	}
	if err := c.FS.Symlink("/Applications", filepath.Join(stage, "Applications")); err != nil {
		c.fail(err)
	}
	c.MkdirAll(out)
	dmg := filepath.Join(out, "ATS-Co-Driver-"+version+".dmg")
	c.Remove(dmg)
	c.Run("hdiutil", "create", "-volname", "ATS Co-Driver "+version, "-srcfolder", stage, "-ov", "-format", "UDZO", dmg)
	if c.Failed() {
		return ExitFail
	}
	sum := c.RunRes("shasum", "-a", "256", dmg)
	c.WriteFile(dmg+".sha256", []byte(sum.Stdout), 0o644)
	c.PL("[dmg] OK -> " + dmg)
	return c.Done(ExitOK)
}
