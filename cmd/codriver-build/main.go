// Command codriver-build is the Go build/packaging tool (BS-01/BS-09).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"ats-co-driver/internal/build"
)

const toolVersion = "0.1.0-p5"

func usage() {
	fmt.Fprintln(os.Stdout, "codriver-build "+toolVersion+"\n\nusage: codriver-build <command> [flags]\n\ncommands:\n  build (assemble-macos)  build macOS .app/zip/manifest\n  sign                    ad-hoc sign and verify .app\n  package-zip             zip an assembled directory\n  verify                  verify macOS layout/manifest\n  version                 print tool version\n  help                    this help")
}

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 0
	}
	cmd := args[0]
	switch cmd {
	case "version", "--version":
		fmt.Fprintln(os.Stdout, "codriver-build "+toolVersion)
		return 0
	case "help", "--help", "-h":
		usage()
		return 0
	case "build", "assemble-macos":
		return cmdBuild(args[1:])
	case "sign":
		return cmdSign(args[1:])
	case "package-zip":
		return cmdZip(args[1:])
	case "verify":
		return cmdVerify(args[1:])
	case "windows-iss":
		return cmdWindowsISS(args[1:])
	case "win-portable":
		return cmdWinPortable(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "codriver-build: unknown command %q\n", cmd)
		return 2
	}
}

func cmdBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "dist", "output directory")
	binary := fs.String("binary", "", "product binary")
	version := fs.String("version", "", "product version (else --version-file)")
	versionFile := fs.String("version-file", "VERSION", "VERSION file")
	commit := fs.String("commit", "", "commit")
	icon := fs.String("icon", os.Getenv("P5_ICON"), "icon.icns (build asset; env P5_ICON)")
	shim := fs.String("plugin-shim", "", "plugin shim dylib")
	sidecar := fs.String("plugin-sidecar", "", "plugin sidecar binary")
	piper := fs.String("piper", os.Getenv("P5_PIPER"), "optional piper directory (env P5_PIPER)")
	assetsDir := fs.String("assets-dir", "assets", "sealed assets directory")
	licDefault := os.Getenv("P5_LICENSE")
	if licDefault == "" {
		licDefault = "LICENSE"
	}
	license := fs.String("license", licDefault, "LICENSE path (env P5_LICENSE)")
	skipSign := fs.Bool("skip-sign", false, "skip ad-hoc codesign")
	noZip := fs.Bool("no-zip", false, "skip zip")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	v := *version
	if v == "" {
		sv, err := build.ReadVersionFile(*versionFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "codriver-build:", err)
			return 2
		}
		v = sv.Raw
	}
	res, err := build.BuildMacPackage(build.MacOptions{
		Version: v, Commit: *commit, Out: *out, Binary: *binary, Icon: *icon,
		PluginShim: *shim, PluginSidecar: *sidecar, PiperDir: *piper,
		AssetsDir: *assetsDir, LicensePath: *license, SkipSign: *skipSign, NoZip: *noZip,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build:", err)
		return 1
	}
	j, _ := json.MarshalIndent(res, "", "  ")
	fmt.Fprintln(os.Stdout, string(j))
	return 0
}

func cmdSign(args []string) int {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	app := fs.String("app", "", "ATS Co-Driver.app")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *app == "" {
		fmt.Fprintln(os.Stderr, "codriver-build: --app required")
		return 2
	}
	if out, err := exec.Command("codesign", "--force", "--deep", "--sign", "-", *app).CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build: codesign:", string(out), err)
		return 1
	}
	if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", *app).CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build: verify:", string(out), err)
		return 1
	}
	fmt.Fprintln(os.Stdout, "sign: ad-hoc OK")
	return 0
}

func cmdZip(args []string) int {
	fs := flag.NewFlagSet("package-zip", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "directory to zip")
	zipPath := fs.String("zip", "", "output zip")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" || *zipPath == "" {
		fmt.Fprintln(os.Stderr, "codriver-build: --dir and --zip required")
		return 2
	}
	os.Remove(*zipPath)
	if out, err := exec.Command("ditto", "-c", "-k", "--norsrc", *dir, *zipPath).CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build: ditto:", string(out), err)
		return 1
	}
	fmt.Fprintln(os.Stdout, "zip:", *zipPath)
	return 0
}

func cmdVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "dist", "assembled output directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	files := []string{}
	root := filepath.Join(*out, "ATS Co-Driver.app", "Contents")
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			rel, _ := filepath.Rel(*out, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err := build.ValidateMacLayout(files); err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build verify:", err)
		return 1
	}
	fmt.Fprintln(os.Stdout, "verify: OK")
	return 0
}

func cmdWindowsISS(args []string) int {
	fs := flag.NewFlagSet("windows-iss", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "dist/installer", "output directory for .iss")
	version := fs.String("version", "", "product version")
	versionFile := fs.String("version-file", "VERSION", "VERSION file")
	dist := fs.String("dist", "..\\dist\\ATS Co-Driver", "Windows portable dist path referenced by the .iss")
	source := fs.String("source", "", "optional portable directory to enumerate files")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	v := *version
	if v == "" {
		sv, err := build.ReadVersionFile(*versionFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "codriver-build:", err)
			return 2
		}
		v = sv.Raw
	}
	o := build.InnoOptions{Version: v, DistDir: *dist, OutDir: *out, OutFile: "ATS-Co-Driver-Setup-" + v, SourceDir: *source}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build:", err)
		return 1
	}
	iss, sign, err := build.WriteInnoISS(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build:", err)
		return 1
	}
	j, _ := json.MarshalIndent(map[string]string{"iss": iss, "signTemplate": sign, "version": v, "note": "ISCC compile requires Windows/VM (pending)"}, "", "  ")
	fmt.Fprintln(os.Stdout, string(j))
	return 0
}

func cmdWinPortable(args []string) int {
	fs := flag.NewFlagSet("win-portable", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "dist/windows-portable", "output directory")
	version := fs.String("version", "", "product version (else --version-file)")
	versionFile := fs.String("version-file", "VERSION", "VERSION file")
	binary := fs.String("binary", "", "ats-co-driver.exe")
	sidecar := fs.String("sidecar", "", "plugin-sidecar.exe")
	shim := fs.String("shim", "", "plugin shim dll")
	commit := fs.String("commit", "", "commit")
	license := fs.String("license", "LICENSE", "LICENSE path")
	assets := fs.String("assets-dir", "assets", "sealed assets dir")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	v := *version
	if v == "" {
		sv, err := build.ReadVersionFile(*versionFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "codriver-build:", err)
			return 2
		}
		v = sv.Raw
	}
	res, err := build.BuildWindowsPortable(build.WinPortableOptions{Version: v, Commit: *commit, Out: *out, Binary: *binary, Sidecar: *sidecar, Shim: *shim, LicensePath: *license, AssetsDir: *assets})
	if err != nil {
		fmt.Fprintln(os.Stderr, "codriver-build:", err)
		return 1
	}
	j, _ := json.MarshalIndent(res, "", "  ")
	fmt.Fprintln(os.Stdout, string(j))
	return 0
}
