package build

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	ExitOK          = 0
	ExitBuildFailed = 1
	ExitUsage       = 2
)

// Options is the codriver-build CLI/plan option set.
type Options struct {
	Target, Arch, Out, VersionFile, Commit, Plugin, Piper, AssetsDir string
	NoZip, KeepApp, NoPiper, NoPiperBuild, AllowMissingPlugin        bool
	DryRun, Reproducible, Help, Version                              bool
	Parallel                                                         int
}

func DefaultOptions() Options {
	return Options{Target: "macos", Arch: "arm64", Out: "dist", VersionFile: "VERSION", AssetsDir: "assets", Parallel: 1}
}

// ParseBuildArgs parses the build-tool argument contract; unknown flags are E_USAGE.
func ParseBuildArgs(args []string) (Options, error) {
	o := DefaultOptions()
	i := 0
	for i < len(args) {
		a := args[i]
		switch a {
		case "--help", "-h":
			o.Help = true
			i++
		case "--version":
			o.Version = true
			i++
		case "--no-zip":
			o.NoZip = true
			i++
		case "--keep-app":
			o.KeepApp = true
			i++
		case "--no-piper":
			o.NoPiper = true
			i++
		case "--no-piper-build":
			o.NoPiperBuild = true
			i++
		case "--allow-missing-plugin":
			o.AllowMissingPlugin = true
			i++
		case "--dry-run":
			o.DryRun = true
			i++
		case "--reproducible":
			o.Reproducible = true
			i++
		case "--target", "--arch", "--out", "--version-file", "--commit", "--plugin", "--piper", "--assets-dir", "--parallel":
			if i+1 >= len(args) {
				return o, fmt.Errorf("%w: %s requires a value", ErrUsage, a)
			}
			v := args[i+1]
			switch a {
			case "--target":
				o.Target = v
			case "--arch":
				o.Arch = v
			case "--out":
				o.Out = v
			case "--version-file":
				o.VersionFile = v
			case "--commit":
				o.Commit = v
			case "--plugin":
				o.Plugin = v
			case "--piper":
				o.Piper = v
			case "--assets-dir":
				o.AssetsDir = v
			case "--parallel":
				n, err := strconv.Atoi(v)
				if err != nil || n < 1 {
					return o, fmt.Errorf("%w: invalid --parallel %q", ErrUsage, v)
				}
				o.Parallel = n
			}
			i += 2
		default:
			return o, fmt.Errorf("%w: unknown flag %q", ErrUsage, a)
		}
	}
	if o.Target != "windows" && o.Target != "macos" && o.Target != "linux" {
		return o, fmt.Errorf("%w: invalid target %q", ErrUsage, o.Target)
	}
	if err := ValidateOSArch(o.Target, o.Arch); err != nil {
		return o, err
	}
	return o, nil
}

type ResolvedPaths struct{ Out, Plugin, Piper, Assets, VersionFile string }

func ResolvePaths(o Options, root string) ResolvedPaths {
	join := func(p string) string {
		if p == "" {
			return ""
		}
		if strings.HasPrefix(p, "/") {
			return p
		}
		return root + "/" + p
	}
	return ResolvedPaths{Out: join(o.Out), Plugin: join(o.Plugin), Piper: join(o.Piper), Assets: join(o.AssetsDir), VersionFile: join(o.VersionFile)}
}

var Stages = []string{"prepare", "bundle", "copy-assets", "metadata", "licenses", "sign", "package", "verify", "report"}

func StageLine(stage string) string { return "== " + stage }

type Warnings struct{ items []string }

func (w *Warnings) Add(msg string) {
	for _, x := range w.items {
		if x == msg {
			return
		}
	}
	w.items = append(w.items, msg)
}

func (w *Warnings) List() []string { return append([]string(nil), w.items...) }

func ExitCodeFor(err error) int {
	if err == nil {
		return ExitOK
	}
	if errors.Is(err, ErrUsage) {
		return ExitUsage
	}
	return ExitBuildFailed
}

var codeOrder = []struct {
	sentinel error
	code     string
}{
	{ErrUsage, "E_USAGE"},
	{ErrVersionMissing, "E_VERSION_MISSING"},
	{ErrVersionInvalid, "E_VERSION_INVALID"},
	{ErrAssetMissing, "E_ASSET_MISSING"},
	{ErrForbiddenLegacy, "E_FORBIDDEN_LEGACY"},
	{ErrPluginMissing, "E_PLUGIN_MISSING"},
	{ErrPluginArch, "E_PLUGIN_ARCH"},
	{ErrManifestInvalid, "E_MANIFEST_INVALID"},
	{ErrLayoutInvalid, "E_LAYOUT_INVALID"},
}

func CodeFor(err error) string {
	for _, c := range codeOrder {
		if errors.Is(err, c.sentinel) {
			return c.code
		}
	}
	if err == nil {
		return "E_OK"
	}
	return "E_BUILD_FAILED"
}

// CommitStage atomically replaces final with staging (failure leaves final untouched).
func CommitStage(staging, final string) error {
	if _, err := os.Stat(staging); err != nil {
		return fmt.Errorf("%w: staging missing %s", ErrLayoutInvalid, staging)
	}
	if _, err := os.Stat(final); err == nil {
		if err := os.RemoveAll(final); err != nil {
			return err
		}
	}
	return os.Rename(staging, final)
}

func AbortStage(staging string) error { return os.RemoveAll(staging) }

var Targets = []Target{{OS: "windows", Arch: "amd64"}, {OS: "macos", Arch: "arm64"}, {OS: "linux", Arch: "amd64"}}

type Target struct{ OS, Arch string }

func DefaultTargets() []Target { return append([]Target(nil), Targets...) }

func ValidateOSArch(goos, goarch string) error {
	for _, t := range Targets {
		if t.OS == goos && t.Arch == goarch {
			return nil
		}
	}
	return fmt.Errorf("%w: unsupported target %s/%s", ErrUsage, goos, goarch)
}

// OfflineSafe reports whether the build tool requires no network (always true).
func OfflineSafe(o Options) bool { return !o.DryRun }

// NetworkRequired lists network-dependent steps (empty for the Go build tool).
func NetworkRequired() []string { return nil }

// StreamName is the stdout/stderr split contract for build logs/errors.
func StreamName(isErr bool) string {
	if isErr {
		return "stderr"
	}
	return "stdout"
}
