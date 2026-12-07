package ci

import (
	"fmt"
	"io"
	"os"
)

// command is one codriver-ci subcommand.
type command struct {
	name string
	help string
	run  func(c *Cmd, args []string) int
}

// commands lists every subcommand in dispatch order.
var commands = []command{
	{"coverage-p6", "collect/merge coverage and enforce the P6 gate", runCoverageP6},
	{"gate-p6", "aggregate P6 gate G1-G10", runGateP6},
	{"gate-arch", "architecture import-boundary audit (P6 G5)", runGateArch},
	{"gate-coverage", "legacy P4 coverage gate", runGateCoverage},
	{"audit-architecture", "P6 architecture audit JSON report", runAuditArchitecture},
	{"check-p5-ledger", "P5 final ledger/approvals gate (P6 G6)", runCheckP5Ledger},
	{"gen-manifest", "generate build-manifest.json", runGenManifest},
	{"ws-hello", "minimal RFC6455 client handshake check", runWSHello},
	{"shim-build", "build the plugin shim (.dylib/.so)", runShimBuild},
	{"shim-build-windows", "cross-build the Windows shim DLL (mingw-w64)", runShimBuildWindows},
	{"shim-coverage", "shim C/C++ coverage (clang/llvm-cov)", runShimCoverage},
	{"fakehost-build", "build the fake SDK hosts", runFakehostBuild},
	{"p7-host-build", "build the P7 real-plugin host", runP7HostBuild},
	{"p7-ci", "P7 plugin host CI lane", runP7CI},
	{"build", "host/cross product build + manifest", runBuild},
	{"ci-linux", "Linux CI job body", runCILinux},
	{"smoke", "product smoke check (version/help/server/SIGTERM)", runSmoke},
	{"package-linux", "Linux tar.gz packaging", runPackageLinux},
	{"brew-formula", "render the Homebrew tap formula", runBrewFormula},
	{"release", "assemble the release payload (macOS tarball / Windows ZIP / Linux)", runRelease},
	{"package-linux-deb", "Linux .deb tree/build", runPackageLinuxDeb},
	{"package-macos-dmg", "macOS DMG packaging", runPackageMacOSDMG},
	{"red-baseline", "P3 libs red-baseline gate", runRedBaseline},
	{"verify", "run the full acceptance suite locally", runVerify},
	{"make", "run a legacy Makefile target (verify/build/test/gate/...)", runMake},
	{"version", "print the codriver-ci version", runVersion},
}

// Main dispatches one codriver-ci invocation.
func Main(args []string, deps *Deps) int {
	if deps == nil {
		deps = DefaultDeps()
	}
	if len(args) == 0 {
		usage(deps.Stdout)
		return ExitOK
	}
	switch args[0] {
	case "--help", "-h", "help":
		usage(deps.Stdout)
		return ExitOK
	case "--version", "version":
		fmt.Fprintln(deps.Stdout, "codriver-ci "+ToolVersion)
		return ExitOK
	}
	for _, cmd := range commands {
		if cmd.name == args[0] {
			c := NewCmd(deps)
			return cmd.run(c, args[1:])
		}
	}
	fmt.Fprintf(deps.Stderr, "codriver-ci: unknown command %q\n", args[0])
	usage(deps.Stderr)
	return ExitUsage
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "codriver-ci "+ToolVersion)
	fmt.Fprintln(w, "usage: codriver-ci <command> [flags]")
	fmt.Fprintln(w, "commands:")
	for _, cmd := range commands {
		fmt.Fprintf(w, "  %-24s %s\n", cmd.name, cmd.help)
	}
}

// runVersion prints the tool version.
func runVersion(c *Cmd, args []string) int {
	c.PL("codriver-ci " + ToolVersion)
	return ExitOK
}

// runVerify runs the local acceptance suite (build/vet/test + gates).
func runVerify(c *Cmd, args []string) int {
	steps := []struct {
		name string
		args []string
	}{
		{"go build ./...", []string{"build", "./..."}},
		{"go vet ./...", []string{"vet", "./..."}},
		{"go test ./...", []string{"test", "./...", "-count=1"}},
	}
	for _, s := range steps {
		c.PL("[verify] " + s.name)
		res := c.Go(s.args...)
		if res.ExitCode != 0 {
			c.PE("%s", res.Stdout+res.Stderr)
			return ExitFail
		}
	}
	c.PL("[verify] OK")
	return ExitOK
}

var _ = os.FileMode(0)
