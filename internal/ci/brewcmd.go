package ci

import (
	"path/filepath"
	"strings"

	"ats-co-driver/internal/build"
)

// brewFormulaName is the tap-relative formula path rendered by brew-formula.
const brewFormulaName = "Formula/ats-co-driver.rb"

// runBrewFormula renders the Homebrew tap formula for one macOS release.
// It is a pure renderer: the release workflow passes the real payload URL and
// SHA-256, then commits the formula to the tap.
func runBrewFormula(c *Cmd, args []string) int {
	version := ""
	sha256 := ""
	url := ""
	out := filepath.Join(c.Root, "dist", "homebrew", "Formula", "ats-co-driver.rb")
	tapRepo := build.BrewDefaultTapRepo
	homepage := ""
	bottleRoot := ""
	var bottles []build.BrewBottle
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			if i+1 >= len(args) {
				c.PEL("--version requires a value")
				return ExitUsage
			}
			i++
			version = args[i]
		case "--sha256":
			if i+1 >= len(args) {
				c.PEL("--sha256 requires a value")
				return ExitUsage
			}
			i++
			sha256 = args[i]
		case "--url":
			if i+1 >= len(args) {
				c.PEL("--url requires a value")
				return ExitUsage
			}
			i++
			url = args[i]
		case "--out":
			if i+1 >= len(args) {
				c.PEL("--out requires a value")
				return ExitUsage
			}
			i++
			out = args[i]
		case "--tap-repo":
			if i+1 >= len(args) {
				c.PEL("--tap-repo requires a value")
				return ExitUsage
			}
			i++
			tapRepo = args[i]
		case "--homepage":
			if i+1 >= len(args) {
				c.PEL("--homepage requires a value")
				return ExitUsage
			}
			i++
			homepage = args[i]
		case "--bottle-root-url":
			if i+1 >= len(args) {
				c.PEL("--bottle-root-url requires a value")
				return ExitUsage
			}
			i++
			bottleRoot = args[i]
		case "--bottle":
			if i+1 >= len(args) {
				c.PEL("--bottle requires a value")
				return ExitUsage
			}
			i++
			cellar, sha, ok := strings.Cut(args[i], "=")
			if !ok || strings.TrimSpace(cellar) == "" || strings.TrimSpace(sha) == "" {
				c.PEL("--bottle wants cellar=sha256, got " + args[i])
				return ExitUsage
			}
			bottles = append(bottles, build.BrewBottle{Cellar: cellar, SHA256: sha})
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if version == "" {
		c.PEL("brew-formula requires --version")
		return ExitUsage
	}
	if sha256 == "" {
		c.PEL("brew-formula requires --sha256")
		return ExitUsage
	}
	if url == "" {
		c.PEL("brew-formula requires --url")
		return ExitUsage
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	formula, err := build.RenderBrewFormula(build.BrewOptions{
		Version: version, Commit: c.brewCommit(), TapRepo: tapRepo, Homepage: homepage,
		URL: url, SHA256: sha256, BottleRootURL: bottleRoot, Bottles: bottles,
	})
	if err != nil {
		c.fail(err)
		return ExitFail
	}
	c.MkdirAll(filepath.Dir(out))
	c.WriteFile(out, formula, 0o644)
	if c.Failed() {
		return ExitFail
	}
	c.PL("[brew] OK -> " + out)
	return c.Done(ExitOK)
}

// brewCommit returns the short commit recorded in the formula header.
func (c *Cmd) brewCommit() string {
	if commit := c.Env("GITHUB_SHA"); commit != "" {
		if len(commit) > 7 {
			return commit[:7]
		}
		return commit
	}
	if res := c.RunRes("git", "rev-parse", "--short", "HEAD"); res.ExitCode == 0 {
		return strings.TrimSpace(res.Stdout)
	}
	return ""
}
