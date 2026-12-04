package ci

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// gateP6State is the gate state accumulated by the G1-G9 checks.
type gateP6State struct {
	gates  map[string]string
	strict bool
	race   bool
	cov    bool
	skip   bool
	dry    bool
	json   bool
	report string
	main   string
	logf   *os.File
	log    string
	tmp    string
}

// runGateP6 ports tests/scripts/gate-p6.sh.
func runGateP6(c *Cmd, args []string) int {
	reportDir := filepath.Join(c.Root, "tests", "reports")
	st := &gateP6State{gates: map[string]string{}}
	for i := 1; i <= 9; i++ {
		st.gates[fmtSprintf("G%d", i)] = "skip"
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--report-only":
			st.strict = false
		case "--strict":
			st.strict = true
		case "--with-race":
			st.race = true
		case "--with-coverage":
			st.cov = true
		case "--skip-tests":
			st.skip = true
		case "--dry-run":
			st.dry = true
		case "--json":
			st.json = true
		case "--quiet":
		case "--report-dir":
			if i+1 >= len(args) {
				c.PEL("--report-dir requires a value")
				return ExitUsage
			}
			i++
			reportDir = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if !filepath.IsAbs(reportDir) {
		reportDir = filepath.Join(c.Root, reportDir)
	}
	c.MkdirAll(reportDir)
	logPath := filepath.Join(reportDir, "p6-gate.log")
	jsonPath := filepath.Join(reportDir, "p6-gate.json")
	mdPath := filepath.Join(reportDir, "p6-gate.md")
	c.WriteFile(logPath, nil, 0o644)
	say := func(format string, a ...any) {
		line := fmtSprintf(format, a...)
		c.PL(line)
		c.AppendFile(logPath, line+"\n")
	}
	mainRepo := c.Env("MAIN_REPO")
	if mainRepo == "" {
		home, _ := os.UserHomeDir()
		mainRepo = filepath.Join(home, "Workspace/ats-co-driver")
	}
	if ws := c.Env("GITHUB_WORKSPACE"); ws != "" && c.IsFile(filepath.Join(ws, "docs/refactor/evidence/p5/diff-ledger-final.json")) {
		mainRepo = ws
	}
	tmp, err := c.MkdirTemp()
	if err != nil {
		c.fail(err)
		return ExitFail
	}
	defer c.RemoveAll(tmp)
	c.MkdirAll(filepath.Join(tmp, "bin"))

	// G1 three-platform build
	say("[G1] three-platform build (native + GOOS=windows/linux amd64)")
	if st.dry {
		say("  skipped (dry-run)")
	} else {
		ok := true
		builds := []struct {
			env      []string
			out, pkg string
		}{
			{nil, filepath.Join(tmp, "bin", "ats-co-driver"), "./cmd/ats-co-driver"},
			{nil, filepath.Join(tmp, "bin", "codriver-build"), "./cmd/codriver-build"},
			{[]string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}, filepath.Join(tmp, "bin", "ats-co-driver-windows-amd64.exe"), "./cmd/ats-co-driver"},
			{[]string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"}, filepath.Join(tmp, "bin", "ats-co-driver-linux-amd64"), "./cmd/ats-co-driver"},
			{[]string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}, filepath.Join(tmp, "bin", "codriver-build-windows-amd64.exe"), "./cmd/codriver-build"},
			{[]string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"}, filepath.Join(tmp, "bin", "codriver-build-linux-amd64"), "./cmd/codriver-build"},
		}
		for _, b := range builds {
			env := os.Environ()
			if b.env != nil {
				env = append(env, b.env...)
			}
			res := c.RunIn(c.Root, env, "go", "build", "-o", b.out, b.pkg)
			c.AppendFile(logPath, res.Stdout+res.Stderr)
			if res.ExitCode != 0 {
				ok = false
			}
		}
		if ok {
			st.gates["G1"] = "pass"
			say("  PASS")
		} else {
			st.gates["G1"] = "fail"
			say("  FAIL (see log)")
		}
	}
	// G2 full tests
	say("[G2] full test suite")
	if st.dry || st.skip {
		say("  skipped")
	} else {
		res := c.GoRes("test", "-p", "1", "./...", "-count=1", "-timeout", "900s")
		c.AppendFile(logPath, res.Stdout+res.Stderr)
		if res.ExitCode == 0 {
			st.gates["G2"] = "pass"
			say("  PASS")
		} else {
			st.gates["G2"] = "fail"
			say("  FAIL (see log)")
		}
	}
	// G3 race + perf
	say("[G3] race + performance")
	if st.dry {
		say("  skipped")
	} else if st.race {
		res := c.GoRes("test", "-p", "1", "./tests/...", "./cmd/...", "-count=1", "-race", "-short")
		c.AppendFile(logPath, res.Stdout+res.Stderr)
		if res.ExitCode == 0 {
			st.gates["G3"] = "pass"
			say("  race PASS")
		} else {
			st.gates["G3"] = "fail"
			say("  race FAIL")
		}
	} else {
		st.gates["G3"] = "skip"
		say("  skipped (use --with-race)")
	}
	if !st.dry && c.IsFile(filepath.Join(tmp, "bin", "ats-co-driver")) {
		start := c.Now()
		res := c.RunRes(filepath.Join(tmp, "bin", "ats-co-driver"), "--version")
		c.AppendFile(logPath, res.Stdout+res.Stderr)
		end := c.Now()
		perf := Obj("schema", "p6/perf/v1",
			"version_wall_ms", pyRound(end.Sub(start).Seconds()*1000.0, 2), "budget_ms", 2000)
		perf.Set("ok", asFloat(mustGet(perf, "version_wall_ms")) <= 2000)
		c.WriteJSON(filepath.Join(reportDir, "p6-perf.json"), perf, 2)
		c.AppendFile(logPath, string(MarshalPyJSON(perf, -1))+"\n")
	}
	// G4 coverage
	say("[G4] coverage (cross-platform merge / host baseline)")
	if st.dry {
		say("  skipped")
	} else if st.cov {
		code := runCoverageP6(c, []string{"--collect-host", "--strict", "--json", filepath.Join(reportDir, "p6-coverage.json"),
			"--out-dir", filepath.Join(reportDir, "p6-coverage")})
		if code == ExitOK {
			st.gates["G4"] = "pass"
			say("  PASS")
		} else {
			st.gates["G4"] = "fail"
			say("  FAIL")
		}
	} else if c.IsFile(filepath.Join(reportDir, "p6-coverage.json")) {
		passed := false
		if b, ok := c.TryReadFile(filepath.Join(reportDir, "p6-coverage.json")); ok {
			if v, err := PyLoad(b); err == nil {
				passed = asBool(mustGet(asObj(v), "ok"))
			}
		}
		if passed {
			st.gates["G4"] = "pass"
			say("  PASS (existing p6-coverage.json)")
		} else {
			st.gates["G4"] = "partial"
			say("  PARTIAL (existing coverage below target)")
		}
	} else {
		st.gates["G4"] = "skip"
		say("  skipped (use --with-coverage)")
	}
	// G5 architecture audit
	say("[G5] architecture audit")
	if st.dry {
		say("  skipped")
	} else {
		code := runAuditArchitecture(c, []string{"--json", filepath.Join(reportDir, "p6-arch-audit.json")})
		if code == ExitOK {
			st.gates["G5"] = "pass"
			say("  PASS")
		} else {
			st.gates["G5"] = "fail"
			say("  FAIL")
		}
	}
	// G6 P5 ledger behaviour
	say("[G6] P5 final ledger/approvals (G6 behavior handoff)")
	if st.dry {
		say("  skipped")
	} else {
		code := runCheckP5Ledger(c, []string{"--repo", mainRepo, "--json", filepath.Join(reportDir, "p6-p5-ledger-check.json")})
		if code == ExitOK {
			st.gates["G6"] = "pass"
			say("  PASS")
		} else {
			st.gates["G6"] = "fail"
			say("  FAIL")
		}
	}
	// G7 plugin + installer
	say("[G7] plugin + installer")
	if st.dry || st.skip {
		say("  skipped")
	} else {
		ok := true
		if res := c.GoRes("build", "-o", filepath.Join(tmp, "bin", "plugin-sidecar"), "./cmd/plugin-sidecar"); res.ExitCode != 0 {
			ok = false
		}
		if res := c.GoRes("test", "./tests/plugin/contracts", "./tests/build", "-count=1"); res.ExitCode != 0 {
			ok = false
		}
		if ok {
			st.gates["G7"] = "pass"
			say("  PASS")
		} else {
			st.gates["G7"] = "fail"
			say("  FAIL")
		}
	}
	// G8 docs
	say("[G8] docs/evidence")
	if st.dry {
		say("  skipped")
	} else {
		need := []string{
			filepath.Join(mainRepo, "docs/refactor/reports/p5-final-summary.md"),
			filepath.Join(mainRepo, "docs/refactor/reports/p5-t5-summary.md"),
			filepath.Join(mainRepo, "docs/refactor/evidence/p5/INDEX.md"),
			filepath.Join(mainRepo, "docs/refactor/evidence/p5/diff-ledger-final.json"),
			filepath.Join(mainRepo, "docs/refactor/reports/p6-w4a-gate-ci.md"),
		}
		var missing []any
		for _, p := range need {
			if !c.IsFile(p) {
				missing = append(missing, p)
			}
		}
		docCheck := Obj("schema", "p6/docs-check/v1", "required", len(need), "missing", missing, "ok", len(missing) == 0)
		c.WriteJSON(filepath.Join(c.Root, "tests/reports/p6-docs-check.json"), docCheck, 2)
		c.AppendFile(logPath, string(MarshalPyJSON(Obj("required", len(need), "missing", missing), -1))+"\n")
		if len(missing) == 0 {
			st.gates["G8"] = "pass"
			say("  PASS")
		} else {
			st.gates["G8"] = "fail"
			say("  FAIL")
		}
	}
	// G9 reproducibility + P7 handoff
	say("[G9] reproducible build + handoff")
	if st.dry {
		say("  skipped")
	} else {
		buildArgs := []string{"build", "-trimpath", "-buildvcs=false", "-ldflags=-s", "-ldflags=-w", "-o"}
		c.RunRes("go", append(append([]string{}, buildArgs...), filepath.Join(tmp, "bin", "repro1"), "./cmd/ats-co-driver")...)
		res2 := c.RunRes("go", append(append([]string{}, buildArgs...), filepath.Join(tmp, "bin", "repro2"), "./cmd/ats-co-driver")...)
		c.AppendFile(logPath, res2.Stdout+res2.Stderr)
		s1 := c.TrySha256File(filepath.Join(tmp, "bin", "repro1"))
		s2 := c.TrySha256File(filepath.Join(tmp, "bin", "repro2"))
		v := c.RunRes(filepath.Join(tmp, "bin", "repro1"), "--version")
		h := c.RunRes(filepath.Join(tmp, "bin", "repro1"), "--help")
		handoff := Obj("schema", "p6/handoff/v1", "binary", filepath.Base(filepath.Join(tmp, "bin", "repro1")),
			"repro_sha", s1, "repro_sha2", s2, "repro_equal", s1 != "" && s1 == s2,
			"version", strings.TrimSpace(v.Stdout),
			"help_ok", strings.Contains(h.Stdout, "Usage:"),
			"p7_handoff", []any{"go1.27.4", "three-platform build target", "coverage artifact merge", "P5 ledger gate"})
		handoff.Set("ok", asBool(mustGet(handoff, "repro_equal")) && asBool(mustGet(handoff, "help_ok")))
		c.WriteJSON(filepath.Join(reportDir, "p6-handoff.json"), handoff, 2)
		c.AppendFile(logPath, string(MarshalPyJSON(handoff, -1))+"\n")
		if asBool(mustGet(handoff, "ok")) {
			st.gates["G9"] = "pass"
			say("  PASS")
		} else {
			st.gates["G9"] = "fail"
			say("  FAIL")
		}
	}
	// G10 report
	say("[G10] report")
	status := "report-only"
	if st.strict {
		status = "strict"
	}
	gateOrder := []string{"G1", "G2", "G3", "G4", "G5", "G6", "G7", "G8", "G9"}
	gateObj := NewObj()
	for _, k := range gateOrder {
		gateObj.Set(k, st.gates[k])
	}
	required := []string{"G1", "G2", "G5", "G6", "G7", "G8", "G9"}
	if st.race {
		required = append(required, "G3")
	}
	if st.cov {
		required = append(required, "G4")
	}
	strictOK := true
	for _, k := range required {
		if v := st.gates[k]; v != "pass" && v != "skip" {
			strictOK = false
		}
	}
	load := func(name string) any {
		if b, ok := c.TryReadFile(filepath.Join(reportDir, name)); ok {
			if v, err := PyLoad(b); err == nil {
				return v
			}
		}
		return Obj()
	}
	generated := c.Now().UTC().Format("2006-01-02T15:04:05.000000-07:00")
	out := Obj("schema", "p6-gate/v1", "generated", generated, "mode", status,
		"with_race", st.race, "with_coverage", st.cov, "skip_tests", st.skip,
		"gates", gateObj, "strict_ok", strictOK, "main_repo", mainRepo,
		"perf", load("p6-perf.json"), "coverage", load("p6-coverage.json"),
		"arch", load("p6-arch-audit.json"), "p5_ledger", load("p6-p5-ledger-check.json"),
		"docs", load("p6-docs-check.json"), "handoff", load("p6-handoff.json"))
	c.WriteJSON(jsonPath, out, 2)
	mdLines := []string{"# P6 gate report (generated)", "", "- generated: " + generated,
		"- mode: " + status, "- gates: " + gateSummary(gateOrder, st.gates), "- strict_ok: " + pyBool(strictOK), ""}
	for _, k := range []string{"perf", "coverage", "arch", "p5_ledger", "docs", "handoff"} {
		d, _ := out.Get(k)
		if o := asObj(d); o != nil && o.Len() > 0 {
			s := string(MarshalPyJSON(d, -1))
			if len(s) > 500 {
				s = s[:500]
			}
			mdLines = append(mdLines, "- "+k+": "+s)
		}
	}
	c.WriteFile(mdPath, []byte(strings.Join(mdLines, "\n")+"\n"), 0o644)
	c.AppendFile(logPath, string(MarshalPyJSON(Obj("gates", gateObj, "strict_ok", strictOK), 2))+"\n")
	say("  wrote %s, %s, %s", jsonPath, mdPath, logPath)
	if st.json {
		if b, ok := c.TryReadFile(jsonPath); ok {
			c.PL(strings.TrimSuffix(string(b), "\n"))
		}
	}
	if st.strict {
		if strictOK {
			return ExitOK
		}
		return ExitFail
	}
	say("[gate-p6] report-only OK")
	return c.Done(ExitOK)
}

func gateSummary(order []string, gates map[string]string) string {
	parts := make([]string, 0, len(order))
	for _, k := range order {
		parts = append(parts, k+"="+gates[k])
	}
	return strings.Join(parts, ", ")
}

var _ = time.Now
