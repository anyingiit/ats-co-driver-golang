package ci

// runMake ports the legacy Makefile targets: every target is a composition of the other
// subcommands, so `make verify` and `codriver-ci make verify` are the same thing and the
// repository needs no build logic in a non-Go language.
func runMake(c *Cmd, args []string) int {
	version := "1.0.4-dev"
	out := "bin"
	target := ""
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
		default:
			if target != "" {
				c.PE("unexpected arg: %s\n", args[i])
				return ExitUsage
			}
			target = args[i]
		}
	}
	switch target {
	case "", "help":
		for _, line := range []string{
			"verify     - gofmt/vet, asset integrity, ingress sanity",
			"build      - host binary + build-manifest.json",
			"build-all  - host + linux/amd64 + darwin/arm64 + windows/amd64",
			"smoke      - version/help/tools/server ready+/api/meta/SIGTERM",
			"test       - go test ./... -count=1",
			"gate       - phase-6 gate (report mode)",
			"clean      - remove build output",
		} {
			c.PL("  " + line)
		}
		return ExitOK
	case "verify":
		return runVerify(c, nil)
	case "test":
		res := c.RunRes("go", "test", "./...", "-count=1")
		c.PL(res.Stdout + res.Stderr)
		if res.ExitCode != 0 {
			return ExitFail
		}
		return ExitOK
	case "build":
		return runBuild(c, []string{"--targets", "host", "--out", out, "--version", version})
	case "build-all":
		return runBuild(c, []string{"--targets", "all", "--out", out, "--version", version})
	case "smoke":
		if code := runBuild(c, []string{"--targets", "host", "--out", out, "--version", version}); code != ExitOK {
			return code
		}
		return runSmoke(c, []string{"--bin", out + "/ats-co-driver"})
	case "gate":
		return runGateP6(c, []string{"--report-only"})
	case "clean":
		c.RemoveAll(out)
		return ExitOK
	default:
		c.PE("unknown make target: %s\n", target)
		return ExitUsage
	}
}
