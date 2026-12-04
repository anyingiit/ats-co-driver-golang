package ci

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// runRedBaseline ports tests/libs/run-red-baseline.sh.
func runRedBaseline(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	reportDir := filepath.Join(c.Root, "tests", "reports")
	c.MkdirAll(reportDir)
	logPath := filepath.Join(reportDir, "red-baseline-libs.log")
	jsonPath := filepath.Join(reportDir, "red-baseline-libs.json")
	txtPath := filepath.Join(reportDir, "red-baseline-libs.txt")
	runPath := filepath.Join(reportDir, "red-baseline-libs.run.json")
	c.WriteFile(logPath, nil, 0o644)
	ok := true
	say := func(line string) {
		c.PL(line)
		c.AppendFile(logPath, line+"\n")
	}
	say("[G0] go build ./...")
	if res := c.GoRes("build", "./..."); res.ExitCode != 0 {
		c.AppendFile(logPath, res.Stdout+res.Stderr)
		say("build FAIL")
		ok = false
	}
	say("[G1] go vet ./tests/libs/... ./tests/testutil/...")
	if res := c.GoRes("vet", "./tests/libs/...", "./tests/testutil/..."); res.ExitCode != 0 {
		c.AppendFile(logPath, res.Stdout+res.Stderr)
		say("vet FAIL")
		ok = false
	}
	say("[G2] gofmt check (tests/libs + tests/testutil)")
	gofmtRes := c.GoRes("fmt", "-l", "tests/libs", "tests/testutil")
	unformatted := strings.TrimSpace(gofmtRes.Stdout)
	if unformatted != "" {
		say("gofmt FAIL: " + unformatted)
		ok = false
	} else {
		say("gofmt PASS")
	}
	say("[G3] golden v1 sealed check: assets/golden/MANIFEST.json")
	if c.IsFile(filepath.Join(c.Root, "assets", "golden", "MANIFEST.json")) {
		say("sealed golden v1 present")
	} else {
		say("sealed golden v1 MISSING (task-97)")
		ok = false
	}
	say("[G4] red run: go test ./tests/libs/... (expect all fail)")
	testRes := c.GoRes("test", "./tests/libs/...", "-count=1", "-json")
	c.WriteFile(runPath, []byte(testRes.Stdout), 0o644)
	testRC := testRes.ExitCode
	say(fmtSprintf("go test exit=%d (expected non-zero)", testRC))
	// expected test count
	expected := 0
	for _, p := range c.GlobRecursive(filepath.Join(c.Root, "tests", "libs"), "_test.go") {
		if b, okf := c.TryReadFile(p); okf {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "func TestGoTestLibs") {
					expected++
				}
			}
		}
	}
	events := map[string]string{}
	order := []string{}
	outputs := map[string][]string{}
	for _, line := range strings.Split(testRes.Stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		ev, err := PyLoad([]byte(line))
		if err != nil {
			continue
		}
		name := getStr(ev, "Test")
		if name == "" {
			continue
		}
		action := getStr(ev, "Action")
		if action == "pass" || action == "fail" || action == "skip" {
			if _, okEv := events[name]; !okEv {
				order = append(order, name)
			}
			events[name] = action
		} else if action == "output" {
			outputs[name] = append(outputs[name], getStr(ev, "Output"))
		}
	}
	var fails, passes, skips []string
	for _, n := range order {
		switch events[n] {
		case "fail":
			fails = append(fails, n)
		case "pass":
			passes = append(passes, n)
		case "skip":
			skips = append(skips, n)
		}
	}
	classify := func(name string) string {
		joined := strings.Join(outputs[name], "")
		if strings.Contains(joined, "P3-RED-GOLDEN-MISSING") || strings.Contains(joined, "P3-RED-GOLDEN-INVALID") {
			return "P3-RED-GOLDEN"
		}
		if strings.Contains(joined, "P3-RED-UNIMPLEMENTED") {
			return "P3-RED-UNIMPLEMENTED"
		}
		return "OTHER"
	}
	classes := map[string]int{}
	for _, n := range fails {
		classes[classify(n)]++
	}
	goldenRoot := filepath.Join(c.Root, "assets", "golden")
	goldenFiles := 0
	for _, p := range c.GlobRecursive(goldenRoot, "") {
		if c.IsFile(p) {
			goldenFiles++
		}
	}
	hasManifest := c.IsFile(filepath.Join(goldenRoot, "MANIFEST.json"))
	redOK := expected > 0 && len(events) == expected && len(fails) == expected &&
		len(passes) == 0 && len(skips) == 0 && classes["OTHER"] == 0 && testRC != 0 && hasManifest
	classObj := NewObj()
	classKeys := make([]string, 0, len(classes))
	for k := range classes {
		classKeys = append(classKeys, k)
	}
	sort.Strings(classKeys)
	for _, k := range classKeys {
		classObj.Set(k, classes[k])
	}
	report := Obj("gate", "p3-wp2-libs-red", "expected_tests", expected, "ran", len(events),
		"fail", len(fails), "pass", len(passes), "skip", len(skips),
		"failure_classes", classObj, "golden_v1_sealed_manifest", hasManifest,
		"golden_v1_files", goldenFiles, "go_test_exit", testRC, "red_ok", redOK)
	c.WriteFile(jsonPath, append(MarshalPyJSON(report, 2), 0x0a), 0o644)
	lines := []string{
		"# P3-WP2 libs (base/io/map) red baseline (generated, sealed golden v1)",
		"",
		"- command: go test ./tests/libs/... -count=1 -json",
		fmtSprintf("- expected tests: %d", expected),
		fmtSprintf("- ran: %d, fail: %d, pass: %d, skip: %d", len(events), len(fails), len(passes), len(skips)),
		"- failure classes: " + string(MarshalPyJSON(classObj, -1)),
		fmtSprintf("- sealed golden v1: manifest=%s, files=%d (assets/golden)", pyBool(hasManifest), goldenFiles),
		fmtSprintf("- go test exit: %d (expected non-zero)", testRC),
		"- red_ok: " + pyBool(redOK),
		"- artifacts: red-baseline-libs.json, red-baseline-libs.log, red-baseline-libs.run.json",
		"",
		"## sample failures",
	}
	sortedFails := append([]string{}, fails...)
	sort.Strings(sortedFails)
	for i, name := range sortedFails {
		if i >= 12 {
			break
		}
		last := ""
		for _, out := range outputs[name] {
			if strings.Contains(out, "P3-RED-") {
				last = strings.TrimSpace(out)
			}
		}
		if len(last) > 160 {
			last = last[:160]
		}
		lines = append(lines, "- "+name+" :: "+last)
	}
	c.WriteFile(txtPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	c.PL(string(MarshalPyJSON(report, 2)))
	if redOK {
		say("G4 red-baseline check PASS (all skeleton tests red)")
	} else {
		say("G4 red-baseline check FAIL (see " + jsonPath + ")")
		ok = false
	}
	verdict := "FAIL"
	if ok {
		verdict = "PASS"
	}
	say("[gate] " + verdict)
	if ok {
		return ExitOK
	}
	return ExitFail
}

// mergeCoverProfiles unions every profile in dir by max hit count, ignoring
// malformed lines (mirrors the shell's block merge).
func mergeCoverProfiles(c *Cmd, dir string) map[string][2]int {
	blocks := map[string][2]int{}
	for _, name := range c.ListDirNames(dir) {
		if !strings.HasSuffix(name, ".out") {
			continue
		}
		b, ok := c.TryReadFile(filepath.Join(dir, name))
		if !ok {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "mode:") {
				continue
			}
			parts := splitNFromRight(line, " ", 2)
			if len(parts) != 3 {
				continue
			}
			n, err1 := strconv.Atoi(parts[1])
			cnt, err2 := strconv.Atoi(parts[2])
			if err1 != nil || err2 != nil {
				continue
			}
			old, ok := blocks[parts[0]]
			if !ok || cnt > old[1] {
				blocks[parts[0]] = [2]int{n, cnt}
			}
		}
	}
	return blocks
}

// gapRow is one package's coverage shortfall.
type gapRow struct {
	pkg                                                                                                       string
	statements, covered, uncovered, blocks, blocksCovered, blocksUncovered, functions, funcsCovered, funcsUnc int
	profile                                                                                                   bool
}

// gapRowLess orders coverage gaps: most uncovered statements first, then most
// uncovered blocks, then package name.
func gapRowLess(a, b gapRow) bool {
	if a.uncovered != b.uncovered {
		return a.uncovered > b.uncovered
	}
	if a.blocksUncovered != b.blocksUncovered {
		return a.blocksUncovered > b.blocksUncovered
	}
	return a.pkg < b.pkg
}

// runGateCoverage ports tests/scripts/gate-coverage.sh (legacy P4 gate).
func runGateCoverage(c *Cmd, args []string) int {
	reportDir := filepath.Join(c.Root, "tests", "reports")
	strict := false
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--strict":
			strict = true
		case "--report-only":
			strict = false
		case "--json":
			jsonOut = true
		case "--report-dir":
			if i+1 >= len(args) {
				c.PEL("--report-dir requires a value")
				return ExitUsage
			}
			i++
			reportDir = args[i]
			if !filepath.IsAbs(reportDir) {
				reportDir = filepath.Join(c.Root, reportDir)
			}
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	c.MkdirAll(reportDir)
	merged := filepath.Join(reportDir, "coverage.out")
	parts := c.Env("P4_COV_PARTS_DIR")
	if parts == "" {
		parts = filepath.Join(tempBase(), "p4cov-parts-"+strconv.Itoa(pidOf(c)))
	}
	c.RemoveAll(parts)
	c.MkdirAll(parts)
	c.PL("[coverage] parts=" + parts)
	const cover = "./internal/...,./cmd/..."
	testRC := 0
	groups := []struct{ name, pkgs string }{
		{"libs", "./tests/libs/..."},
		{"navigation", "./tests/navigation/..."},
		{"parser", "./tests/go/parser"},
		{"generator", "./tests/go/generator/..."},
		{"app", "./tests/app/..."},
		{"plugin", "./tests/plugin/..."},
		{"web", "./tests/web"},
		{"map", "./tests/map"},
		{"build", "./tests/build"},
		{"integration", "./tests/integration/..."},
		{"internal", "./internal/..."},
		{"cmd", "./cmd/ats-co-driver"},
	}
	c.PL("[coverage] per-group union: tests/libs, navigation, parser, generator, app, plugin, web, map, build, integration, cmd")
	for _, g := range groups {
		env := append(envOf(c), "GOFLAGS=-mod=readonly")
		res := c.RunIn(c.Root, env, "go", "test", "-p", "1", g.pkgs, "-count=1", "-coverpkg="+cover,
			"-coverprofile="+filepath.Join(parts, g.name+".out"))
		c.WriteFile(filepath.Join(parts, g.name+".log"), []byte(res.Stdout+res.Stderr), 0o644)
		rc := res.ExitCode
		c.PL(fmtSprintf("  group %s rc=%d", g.name, rc))
		if rc != 0 {
			testRC = 1
		}
	}
	blocks := mergeCoverProfiles(c, parts)
	var mergedBuilder strings.Builder
	mergedBuilder.WriteString("mode: atomic\n")
	keys := make([]string, 0, len(blocks))
	for k := range blocks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := blocks[k]
		mergedBuilder.WriteString(k + " " + strconv.Itoa(v[0]) + " " + strconv.Itoa(v[1]) + "\n")
	}
	c.WriteFile(merged, []byte(mergedBuilder.String()), 0o644)
	c.PL(fmtSprintf("merged blocks: %d", len(blocks)))
	pkgList := c.GoRes("list", "./internal/...", "./cmd/...")
	c.WriteFile(filepath.Join(reportDir, "p4-coverage-packages.txt"), []byte(pkgList.Stdout), 0o644)
	funcRes := c.GoRes("tool", "cover", "-func="+merged)
	c.WriteFile(filepath.Join(reportDir, "p4-coverage-func.txt"), []byte(funcRes.Stdout+funcRes.Stderr), 0o644)
	code := gateCoverageReport(c, reportDir, merged, strict, testRC)
	if jsonOut {
		if b, ok := c.TryReadFile(filepath.Join(reportDir, "p4-coverage.json")); ok {
			c.PL(strings.TrimSuffix(string(b), "\n"))
		}
	}
	return code
}

// gateCoverageReport is the Python report body of gate-coverage.sh.
func gateCoverageReport(c *Cmd, reportDir, merged string, strict bool, coreRC int) int {
	jsonPath := filepath.Join(reportDir, "p4-coverage.json")
	mdPath := filepath.Join(reportDir, "p4-coverage.md")
	gapsPath := filepath.Join(reportDir, "p4-coverage-gaps.json")
	gapsMDPath := filepath.Join(reportDir, "p4-coverage-gaps.md")
	funcPath := filepath.Join(reportDir, "p4-coverage-func.txt")
	pkgsPath := filepath.Join(reportDir, "p4-coverage-packages.txt")
	var ex []any
	if b, ok := c.TryReadFile(filepath.Join(c.Root, "tests", "coverage-exemptions.json")); ok {
		if v, err := PyLoad(b); err == nil {
			ex = getSlice(v, "exemptions")
		}
	}
	exMatch := func(path, metric string, line int, fn string) bool {
		for _, e := range ex {
			if m := getStr(e, "metric"); m != "" && m != metric {
				continue
			}
			p := getStr(e, "path")
			if !fnmatch(path, p) && !fnmatch(filepath.Base(path), p) {
				continue
			}
			if efn := getStr(e, "func"); efn != "" && efn != fn {
				continue
			}
			if _, has := getO(e, "lineStart"); has && line >= 0 {
				start := getInt(e, "lineStart")
				end := start
				if v, ok := getO(e, "lineEnd"); ok {
					end = asInt(v)
				}
				if !(start <= line && line <= end) {
					continue
				}
			}
			return true
		}
		return false
	}
	perFile := map[string]*coverageFileStat{}
	var fileOrder []string
	totalBlocks := 0
	if b, ok := c.TryReadFile(merged); ok {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "mode:") {
				continue
			}
			loc, n, cnt, okLine := parseCoverLine(line)
			if !okLine {
				continue
			}
			f, info, okCut := strings.Cut(loc, ":")
			if !okCut {
				continue
			}
			f = strings.TrimPrefix(f, "ats-co-driver/")
			if !strings.HasPrefix(f, "internal/") && !strings.HasPrefix(f, "cmd/") {
				continue
			}
			first := startRe.Split(info, 2)[0]
			start := 0
			if isDigits(first) {
				start, _ = strconv.Atoi(first)
			}
			pf, okf := perFile[f]
			if !okf {
				pf = &coverageFileStat{}
				perFile[f] = pf
				fileOrder = append(fileOrder, f)
			}
			pf.Statements += n
			pf.Blocks++
			totalBlocks++
			if cnt > 0 {
				pf.Covered += n
				pf.BlocksCovered++
			}
			if exMatch(f, "statements", start, "") {
				pf.ExemptStatements += n
			}
			if exMatch(f, "blocks", start, "") {
				pf.ExemptBlocks++
			}
		}
	}
	type funcStat struct {
		total, covered int
		uncovered      []string
	}
	pkgFuncs := map[string]*funcStat{}
	funcTotal, funcCov := 0, 0
	var funcUncovered []any
	if b, ok := c.TryReadFile(funcPath); ok {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimRight(line, "\r")
			m := funcLineRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			f := strings.TrimPrefix(m[1], "ats-co-driver/")
			if !strings.HasPrefix(f, "internal/") && !strings.HasPrefix(f, "cmd/") {
				continue
			}
			name := m[3]
			pct, _ := strconv.ParseFloat(m[4], 64)
			pkg := filepath.Dir(f)
			st, okp := pkgFuncs[pkg]
			if !okp {
				st = &funcStat{}
				pkgFuncs[pkg] = st
			}
			st.total++
			funcTotal++
			lineNo, _ := strconv.Atoi(m[2])
			if pct > 0 && !exMatch(f, "functions", lineNo, name) {
				st.covered++
				funcCov++
			} else {
				st.uncovered = append(st.uncovered, f+":"+name)
				if !exMatch(f, "functions", lineNo, name) {
					funcUncovered = append(funcUncovered, f+":"+name)
				}
			}
		}
	}
	var declared []string
	if b, ok := c.TryReadFile(pkgsPath); ok {
		for _, line := range strings.Split(string(b), "\n") {
			p := strings.TrimSpace(line)
			if p == "" {
				continue
			}
			p = strings.TrimPrefix(p, "ats-co-driver/")
			if strings.HasPrefix(p, "internal/") || strings.HasPrefix(p, "cmd/") {
				declared = append(declared, p)
			}
		}
	}
	pkgSet := map[string]bool{}
	for _, p := range declared {
		pkgSet[p] = true
	}
	for f := range perFile {
		pkgSet[filepath.Dir(f)] = true
	}
	allPkgs := make([]string, 0, len(pkgSet))
	for p := range pkgSet {
		allPkgs = append(allPkgs, p)
	}
	sort.Strings(allPkgs)
	pkgs := map[string]*coverageFileStat{}
	for _, p := range allPkgs {
		pkgs[p] = &coverageFileStat{}
	}
	for _, f := range fileOrder {
		v := perFile[f]
		d := pkgs[filepath.Dir(f)]
		d.Statements += v.Statements
		d.Covered += v.Covered
		d.Blocks += v.Blocks
		d.BlocksCovered += v.BlocksCovered
		d.ExemptStatements += v.ExemptStatements
		d.ExemptBlocks += v.ExemptBlocks
	}
	statTotal, statCov := 0, 0
	exStat, exBlocks := 0, 0
	covStat := 0
	blockCov := 0
	for _, v := range perFile {
		statTotal += v.Statements
		statCov += v.Covered
		exStat += v.ExemptStatements
		exBlocks += v.ExemptBlocks
		cover := v.Covered + v.ExemptStatements
		if cover > v.Statements {
			cover = v.Statements
		}
		covStat += cover
		blockCov += v.BlocksCovered
	}
	pct := 0.0
	if statTotal > 0 {
		pct = 100.0 * float64(covStat) / float64(statTotal)
	}
	covBlocks := 0
	for _, v := range perFile {
		c := v.BlocksCovered + v.ExemptBlocks
		if c > v.Blocks {
			c = v.Blocks
		}
		covBlocks += c
	}
	blockPct := 0.0
	if totalBlocks > 0 {
		blockPct = 100.0 * float64(covBlocks) / float64(totalBlocks)
	}
	funcPct := 0.0
	if funcTotal > 0 {
		funcPct = 100.0 * float64(funcCov) / float64(funcTotal)
	}
	var gapRows []gapRow
	for p, d := range pkgs {
		covered := d.Covered + d.ExemptStatements
		if covered > d.Statements {
			covered = d.Statements
		}
		unc := d.Statements - covered
		covB := d.BlocksCovered + d.ExemptBlocks
		if covB > d.Blocks {
			covB = d.Blocks
		}
		uncB := d.Blocks - covB
		fs := pkgFuncs[p]
		ftotal, fcov := 0, 0
		if fs != nil {
			ftotal, fcov = fs.total, fs.covered
		}
		if unc > 0 || ftotal-fcov > 0 {
			gapRows = append(gapRows, gapRow{pkg: p, statements: d.Statements, covered: d.Covered,
				uncovered: unc, blocks: d.Blocks, blocksCovered: d.BlocksCovered, blocksUncovered: uncB,
				functions: ftotal, funcsCovered: fcov, funcsUnc: ftotal - fcov, profile: perFileHas(perFile, p)})
		}
	}
	sort.SliceStable(gapRows, func(i, j int) bool { return gapRowLess(gapRows[i], gapRows[j]) })
	var issues []any
	if coreRC != 0 {
		issues = append(issues, fmtSprintf("core tests rc=%d (see p4-coverage.txt)", coreRC))
	}
	if pct < 100.0 {
		issues = append(issues, fmtSprintf("statements/lines %.2f%% < 100%%", pct))
	}
	if funcPct < 100.0 {
		issues = append(issues, fmtSprintf("functions %.2f%% < 100%% (uncovered %d)", funcPct, len(funcUncovered)))
	}
	if blockPct < 95.0 {
		issues = append(issues, fmtSprintf("blocks %.2f%% < 95%%", blockPct))
	}
	if len(gapRows) > 0 {
		issues = append(issues, fmtSprintf("packages with gaps: %d", len(gapRows)))
	}
	for _, e := range ex {
		for _, k := range []string{"path", "reason", "adr", "executedIn", "approvedBy"} {
			if getStr(e, k) == "" {
				issues = append(issues, "exemption missing "+k+": "+valueOrQ(getStr(e, "path")))
			}
		}
	}
	ok := len(issues) == 0
	blocksObj := Obj("total", totalBlocks, "covered", blockCov, "exempt", exBlocks, "effective_pct", pyRound(blockPct, 2))
	filesList := []any{}
	for _, f := range fileOrder {
		v := perFile[f]
		filesList = append(filesList, Obj("path", f, "statements", v.Statements, "covered", v.Covered,
			"blocks", v.Blocks, "blocksCovered", v.BlocksCovered,
			"exemptStatements", v.ExemptStatements, "exemptBlocks", v.ExemptBlocks))
	}
	pkgObj := NewObj()
	for _, p := range allPkgs {
		d := pkgs[p]
		fs := pkgFuncs[p]
		ft, fc := 0, 0
		if fs != nil {
			ft, fc = fs.total, fs.covered
		}
		profile := perFileHas(perFile, p)
		filesCount := 0
		for f := range perFile {
			if filepath.Dir(f) == p {
				filesCount++
			}
		}
		pkgObj.Set(p, Obj("statements", d.Statements, "covered", d.Covered, "blocks", d.Blocks,
			"blocks_covered", d.BlocksCovered, "exempt_statements", d.ExemptStatements,
			"exempt_blocks", d.ExemptBlocks, "functions", ft, "functions_covered", fc,
			"files", filesCount, "profile", profile))
	}
	out := Obj("schema", "p4-coverage/v2", "ok", ok, "strict", strict, "core_rc", coreRC, "cmd_rc", 0,
		"statements", Obj("total", statTotal, "covered", statCov, "exempt", exStat, "effective_pct", pyRound(pct, 2)),
		"functions", Obj("total", funcTotal, "covered", funcCov, "pct", pyRound(funcPct, 2), "uncovered", funcUncovered),
		"blocks", blocksObj,
		"exemptions", len(ex), "issues", issues, "packages", pkgObj, "files", filesList)
	c.WriteJSON(jsonPath, out, 2)
	gapsList := []any{}
	for _, g := range gapRows {
		gapsList = append(gapsList, Obj("package", g.pkg, "statements", g.statements, "covered", g.covered,
			"uncovered", g.uncovered, "blocks", g.blocks, "blocks_covered", g.blocksCovered,
			"blocks_uncovered", g.blocksUncovered, "functions", g.functions,
			"functions_covered", g.funcsCovered, "functions_uncovered", g.funcsUnc, "profile", g.profile))
	}
	c.WriteJSON(gapsPath, Obj("schema", "p4-coverage-gaps/v1", "gaps", gapsList, "block_only_gaps", []any{}, "packages", len(pkgs)), 2)
	lines := []string{"# P4 coverage (generated)", "",
		fmtSprintf("- ok: %s (strict=%s)", pyBool(ok), pyBool(strict)),
		fmtSprintf("- statements: %d/%d (%.2f%%, exempt %d)", statCov, statTotal, pct, exStat),
		fmtSprintf("- functions: %d/%d (%.2f%%, uncovered %d)", funcCov, funcTotal, funcPct, len(funcUncovered)),
		fmtSprintf("- blocks: %d/%d (%.2f%%, exempt %d)", blockCov, totalBlocks, blockPct, exBlocks),
		fmtSprintf("- gaps: %d packages", len(gapRows)), "", "## Package gaps", "",
		"| package | statements | blocks | functions |", "|---|---:|---:|---:|"}
	for i, g := range gapRows {
		if i >= 80 {
			break
		}
		sp := "no profile"
		if g.statements != 0 {
			sp = fmtSprintf("%.1f%% (%d/%d)", 100.0*float64(g.covered)/float64(g.statements), g.covered, g.statements)
		}
		lines = append(lines, fmtSprintf("| %s | %s | %d/%d | %d/%d |", g.pkg, sp, g.blocksCovered, g.blocks, g.funcsCovered, g.functions))
	}
	lines = append(lines, "", "## Issues", "")
	if len(issues) == 0 {
		lines = append(lines, "- none")
	} else {
		for _, x := range issues {
			lines = append(lines, "- "+asStr(x))
		}
	}
	c.WriteFile(mdPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	c.WriteFile(gapsMDPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	c.PL(fmtSprintf("coverage: statements %d/%d (%.2f%%), functions %d/%d (%.2f%%), blocks %d/%d (%.2f%%), gaps %d, ok=%s",
		statCov, statTotal, pct, funcCov, funcTotal, funcPct, blockCov, totalBlocks, blockPct, len(gapRows), pyBool(ok)))
	if ok || !strict {
		return ExitOK
	}
	return ExitFail
}

func perFileHas(per map[string]*coverageFileStat, pkg string) bool {
	for f := range per {
		if filepath.Dir(f) == pkg {
			return true
		}
	}
	return false
}

func valueOrQ(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

// tempBase returns the shell temp base directory (TMPDIR or /tmp).
func tempBase() string { return "/tmp" }

// pidOf returns the current process id.
func pidOf(c *Cmd) int { return osGetpid() }

var envOf = func(c *Cmd) []string { return osEnviron() }
