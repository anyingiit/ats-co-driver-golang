package ci

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// coverageOptions mirrors the argparse surface of tests/scripts/coverage-p6.py
// and the shell flags of tests/scripts/coverage-p6.sh.
type coverageOptions struct {
	Inputs  string
	OutDir  string
	JSON    string
	Strict  bool
	Root    string
	MD      string
	Groups  string
	RootDir string
	MDFlag  string
	Collect bool
	Merge   bool
}

// runCoverageP6 is the codriver-ci entry point for tests/scripts/coverage-p6.sh.
func runCoverageP6(c *Cmd, args []string) int {
	var o coverageOptions
	o.OutDir = "tests/reports/p6-coverage"
	o.JSON = "tests/reports/p6-coverage.json"
	mode := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--collect-host":
			mode = "collect"
		case "--merge":
			mode = "merge"
		case "--strict":
			o.Strict = true
		case "--report-only":
			o.Strict = false
		case "--inputs":
			if i+1 >= len(args) {
				c.PEL("--inputs requires a value")
				return ExitUsage
			}
			i++
			o.Inputs = args[i]
		case "--json":
			if i+1 >= len(args) {
				c.PEL("--json requires a value")
				return ExitUsage
			}
			i++
			o.JSON = args[i]
		case "--report-dir", "--out-dir":
			if i+1 >= len(args) {
				c.PEL(a + " requires a value")
				return ExitUsage
			}
			i++
			o.OutDir = args[i]
		case "--root":
			if i+1 >= len(args) {
				c.PEL("--root requires a value")
				return ExitUsage
			}
			i++
			o.RootDir = args[i]
		case "--md":
			if i+1 >= len(args) {
				c.PEL("--md requires a value")
				return ExitUsage
			}
			i++
			o.MDFlag = args[i]
		case "--groups":
			if i+1 >= len(args) {
				c.PEL("--groups requires a value")
				return ExitUsage
			}
			i++
			o.Groups = args[i]
		default:
			c.PE("unknown arg: %s\n", a)
			return ExitUsage
		}
	}
	o.Root = c.Root
	if o.RootDir != "" {
		o.Root = o.RootDir
		if !filepath.IsAbs(o.Root) {
			o.Root = filepath.Join(c.Root, o.Root)
		}
	}
	out := o.OutDir
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	c.MkdirAll(out)
	logPath := filepath.Join(out, "coverage-p6.log")
	c.WriteFile(logPath, nil, 0o644)
	say := func(format string, a ...any) {
		line := fmtSprintf(format, a...)
		c.PL(line)
		c.AppendFile(logPath, line+"\n")
	}
	if mode == "collect" {
		say("[coverage-p6] collecting host coverage (GOOS/GOARCH=%s/%s)", c.GoEnv("GOOS"), c.GoEnv("GOARCH"))
		c.RemoveAll(filepath.Join(out, "host"))
		c.MkdirAll(filepath.Join(out, "host"))
		const cover = "./internal/...,./cmd/..."
		rc := 0
		groupFile := filepath.Join(out, "host", "groups.txt")
		c.WriteFile(groupFile, nil, 0o644)
		groups := []struct{ name, pkgs string }{
			{"libs", "./tests/libs/..."},
			{"navigation", "./tests/navigation/..."},
			{"parser", "./tests/go/parser"},
			{"generator", "./tests/go/generator/..."},
			{"app", "./tests/app/..."},
			{"suggest", "./tests/app/suggest"},
			{"plugin", "./tests/plugin/..."},
			{"web", "./tests/web"},
			{"map", "./tests/map"},
			{"build", "./tests/build"},
			{"integration", "./tests/integration/..."},
			{"internal", "./internal/..."},
			{"cmd", "./cmd/ats-co-driver"},
		}
		for _, g := range groups {
			say("[coverage-p6] group %s", g.name)
			args := []string{"test", "-p", "1"}
			// Extra build tags: the internal group enables the cgo copy probe so the native
			// byte-copy path is measured on hosts without a Screen Recording grant.
			if g.name == "internal" {
				args = append(args, "-tags", "codriver_cgoprobe")
			}
			args = append(args, g.pkgs, "-count=1", "-coverpkg="+cover,
				"-coverprofile="+filepath.Join(out, "host", g.name+".out"))
			res := c.GoRes(args...)
			c.AppendFile(logPath, res.Stdout+res.Stderr)
			c.AppendFile(groupFile, g.name+" "+strconv.Itoa(res.ExitCode)+"\n")
			if res.ExitCode != 0 {
				rc = 1
			}
		}
		o.Inputs = filepath.Join(out, "host")
		if rc != 0 {
			say("[coverage-p6] WARN one or more collection groups failed (see %s)", logPath)
		}
		if rc != 0 && o.Strict {
			say("[coverage-p6] FAIL collection groups failed in strict mode")
			return ExitFail
		}
	} else if mode == "merge" {
		if o.Inputs == "" {
			c.PEL("--merge requires --inputs")
			return ExitUsage
		}
	} else {
		c.PEL("usage: coverage-p6 --collect-host|--merge [--inputs DIRS] [--strict|--report-only] [--json FILE]")
		return ExitUsage
	}
	if o.MDFlag != "" {
		o.MD = o.MDFlag
	} else {
		o.MD = filepath.Join(out, "p6-coverage-gaps.md")
	}
	if o.Groups == "" {
		o.Groups = filepath.Join(out, "host", "groups.txt")
	}
	rc := coverageP6Report(c, o)
	tail := c.TryReadTail(logPath, 20)
	for _, l := range splitLines(tail) {
		c.PL(l)
	}
	if o.Strict {
		return rc
	}
	if rc == ExitFail {
		if b, ok := c.TryReadFile(o.JSON); ok {
			if v, err := PyLoad(b); err == nil {
				if errs := getSlice(v, "errors"); len(errs) == 1 && asStr(errs[0]) == "no coverage profiles/covdata found" {
					return ExitFail
				}
			}
		}
	}
	return c.Done(ExitOK)
}

// coverageProfileBlocks merges Go cover profiles by maximum hit count.
func coverageProfileBlocks(c *Cmd, files []string) map[string][2]int {
	blocks := map[string][2]int{}
	for _, f := range files {
		data, ok := c.TryReadFile(f)
		if !ok {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "mode:") {
				continue
			}
			parts := splitNFromRight(line, " ", 2)
			if len(parts) != 3 {
				continue
			}
			n, errN := strconv.Atoi(parts[1])
			cnt, errC := strconv.Atoi(parts[2])
			if errN != nil || errC != nil {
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

func splitNFromRight(s, sep string, n int) []string {
	out := []string{}
	for n > 0 {
		i := strings.LastIndex(s, sep)
		if i < 0 {
			break
		}
		out = append([]string{s[i+len(sep):]}, out...)
		s = s[:i]
		n--
	}
	return append([]string{s}, out...)
}

func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// findProfiles mirrors coverage-p6.py find_profiles.
func findProfiles(c *Cmd, roots []string) (files, covdirs []string) {
	for _, r := range roots {
		abs := r
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(c.Root, abs)
		}
		info, ok := c.Stat(abs)
		if !ok {
			continue
		}
		if info.Mode().IsRegular() {
			files = append(files, abs)
			continue
		}
		if !info.IsDir() {
			continue
		}
		fs := c.GlobRecursive(abs, ".out")
		if len(fs) > 0 {
			files = append(files, fs...)
		}
		if hasCovdata(c, abs) {
			covdirs = append(covdirs, abs)
		} else if len(fs) == 0 {
			// A directory of per-platform subdirectories is also accepted.
			files, covdirs = appendPlatformSubdirs(c, abs, files, covdirs)
		}
	}
	return files, covdirs
}

// hasCovdata reports whether dir holds GOCOVERDIR counter files.
func hasCovdata(c *Cmd, dir string) bool {
	return len(c.GlobRecursivePrefix(dir, "covcounters")) > 0 || len(c.Glob(filepath.Join(dir, "covcounters*"))) > 0
}

// parseCoverLine parses one "file:range numStmt count" profile line.
func parseCoverLine(line string) (loc string, n, cnt int, ok bool) {
	parts := splitNFromRight(line, " ", 2)
	if len(parts) != 3 {
		return "", 0, 0, false
	}
	n, errN := strconv.Atoi(parts[1])
	cnt, errC := strconv.Atoi(parts[2])
	if errN != nil || errC != nil {
		return "", 0, 0, false
	}
	return parts[0], n, cnt, true
}

// productionCoverLoc extracts the file and range of a profile line that belongs to
// production code (internal/ or cmd/), reporting false for anything else.
func productionCoverLoc(line string) (file, info string, ok bool) {
	loc, _, _, okLine := parseCoverLine(line)
	if !okLine {
		return "", "", false
	}
	f, info, okCut := strings.Cut(loc, ":")
	if !okCut {
		return "", "", false
	}
	f = strings.TrimPrefix(f, "ats-co-driver/")
	if !strings.HasPrefix(f, "internal/") && !strings.HasPrefix(f, "cmd/") {
		return "", "", false
	}
	return f, info, true
}

// effectiveBlockCoverage subtracts exempt covered blocks from the block coverage,
// clamping at zero.
func effectiveBlockCoverage(blockCov int, per map[string]*coverageFileStat) int {
	cov := blockCov
	for _, v := range per {
		cov -= minInt(v.ExemptBlocks, v.BlocksCovered)
	}
	if cov < 0 {
		return 0
	}
	return cov
}

// relOrSelf returns target relative to base (both are absolute paths inside the
// repository, so the relativization always succeeds).
func relOrSelf(base, target string) string {
	rel, _ := filepath.Rel(base, target)
	return rel
}

// appendPlatformSubdirs folds per-platform subdirectories of root into files/covdirs.
func appendPlatformSubdirs(c *Cmd, root string, files, covdirs []string) ([]string, []string) {
	for _, d := range c.Glob(filepath.Join(root, "*")) {
		if !c.IsDir(d) {
			continue
		}
		files = append(files, c.GlobRecursive(d, ".out")...)
		if hasCovdata(c, d) {
			covdirs = append(covdirs, d)
		}
	}
	return files, covdirs
}

// exemptionMatcher returns the exemption predicate from
// tests/coverage-exemptions.json.
func (c *Cmd) exemptionMatcher(root string) func(path, metric string, line int, fn string) bool {
	var ex []any
	if b, ok := c.TryReadFile(filepath.Join(root, "tests/coverage-exemptions.json")); ok {
		if v, err := PyLoad(b); err == nil {
			ex = getSlice(v, "exemptions")
		}
	}
	return func(path, metric string, line int, fn string) bool {
		for _, e := range ex {
			emetric, _ := getO(e, "metric")
			if asStr(emetric) != "" && asStr(emetric) != metric {
				continue
			}
			p := getStr(e, "path")
			if !fnmatch(path, p) && !fnmatch(filepath.Base(path), p) {
				continue
			}
			if efn := getStr(e, "func"); efn != "" && efn != fn {
				continue
			}
			if _, hasLine := getO(e, "lineStart"); hasLine && line >= 0 {
				start := getInt(e, "lineStart")
				end := start
				if ev, ok := getO(e, "lineEnd"); ok {
					end = asInt(ev)
				}
				if !(start <= line && line <= end) {
					continue
				}
			}
			return true
		}
		return false
	}
}

var funcLineRe = regexp.MustCompile("^(.*):(\\d+):\\s+(\\S+)\\s+([0-9.]+)%$")
var startRe = regexp.MustCompile("[.,]")

// coverageP6Report is the body of coverage-p6.py main() after profile discovery.
func coverageP6Report(c *Cmd, o coverageOptions) int {
	root := o.Root
	outdir := o.OutDir
	if !filepath.IsAbs(outdir) {
		outdir = filepath.Join(root, outdir)
	}
	c.MkdirAll(outdir)
	var roots []string
	for _, x := range strings.Split(o.Inputs, ",") {
		if strings.TrimSpace(x) != "" {
			roots = append(roots, x)
		}
	}
	if len(roots) == 0 {
		roots = []string{outdir}
	}
	files, covdirs := findProfiles(c, roots)
	merged := filepath.Join(outdir, "merged.out")
	if len(covdirs) > 0 {
		mergedDir := filepath.Join(outdir, "covdata-merged")
		c.RemoveAll(mergedDir)
		res := c.RunIn(root, nil, "go", "tool", "covdata", "merge", "-i="+strings.Join(covdirs, ","), "-o="+mergedDir)
		if res.ExitCode != 0 {
			c.PL(res.Stderr)
			return ExitUsage
		}
		covtext := filepath.Join(outdir, "covdata.out")
		res = c.RunIn(root, nil, "go", "tool", "covdata", "textfmt", "-i="+mergedDir, "-o="+covtext)
		if res.ExitCode != 0 {
			c.PL(res.Stderr)
			return ExitUsage
		}
		files = append(files, covtext)
	}
	nblocks := 0
	if len(files) > 0 {
		blocks := coverageProfileBlocks(c, files)
		var b strings.Builder
		b.WriteString("mode: atomic\n")
		keys := make([]string, 0, len(blocks))
		for k := range blocks {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v := blocks[k]
			b.WriteString(k + " " + strconv.Itoa(v[0]) + " " + strconv.Itoa(v[1]) + "\n")
		}
		c.WriteFile(merged, []byte(b.String()), 0o644)
		nblocks = len(blocks)
	}
	jsonPath := o.JSON
	if !filepath.IsAbs(jsonPath) {
		jsonPath = filepath.Join(root, jsonPath)
	}
	if nblocks == 0 {
		out := Obj("schema", "p6-coverage/v1", "ok", false,
			"errors", []any{"no coverage profiles/covdata found"}, "inputs", toAnySlice(roots))
		c.MkdirAll(filepath.Dir(jsonPath))
		c.WriteJSON(jsonPath, out, 2)
		c.PL(string(MarshalPyJSON(out, -1)))
		return ExitFail
	}
	exempt := c.exemptionMatcher(root)
	per := map[string]*coverageFileStat{}
	order := []string{}
	stmtTotal, stmtCov, blockTotal, blockCov := 0, 0, 0, 0
	if b, ok := c.TryReadFile(merged); ok {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "mode:") {
				continue
			}
			f, info, okLoc := productionCoverLoc(line)
			if !okLoc {
				continue
			}
			_, n, cnt, _ := parseCoverLine(line)
			start := 0
			first := startRe.Split(info, 2)[0]
			if isDigits(first) {
				start, _ = strconv.Atoi(first)
			}
			st, ok := per[f]
			if !ok {
				st = &coverageFileStat{}
				per[f] = st
				order = append(order, f)
			}
			st.Statements += n
			st.Blocks++
			stmtTotal += n
			blockTotal++
			if cnt > 0 {
				st.Covered += n
				st.BlocksCovered++
				stmtCov += n
				blockCov++
			} else {
				st.Uncovered = append(st.Uncovered, f+":"+info)
			}
			if exempt(f, "statements", start, "") {
				st.ExemptStatements += n
			}
			if exempt(f, "blocks", start, "") {
				st.ExemptBlocks++
			}
		}
	}
	funf := filepath.Join(outdir, "cover-func.txt")
	res := c.RunIn(root, nil, "go", "tool", "cover", "-func="+merged)
	c.WriteFile(funf, []byte(res.Stdout+res.Stderr), 0o644)
	ftotal, fcov := 0, 0
	var funcs []any
	for _, line := range splitLines(res.Stdout + res.Stderr) {
		m := funcLineRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		f := strings.TrimPrefix(m[1], "ats-co-driver/")
		if !strings.HasPrefix(f, "internal/") && !strings.HasPrefix(f, "cmd/") {
			continue
		}
		name := m[3]
		pct, _ := strconv.ParseFloat(m[4], 64)
		ftotal++
		lineNo, _ := strconv.Atoi(m[2])
		if pct > 0 && !exempt(f, "functions", lineNo, name) {
			fcov++
		}
		if pct <= 0 {
			funcs = append(funcs, Obj("file", f, "func", name, "pct", pct))
		}
	}
	effStmtTotal := maxInt(stmtTotal, 1)
	// Exempt statements count as covered: an exemption declares a statement unreachable in *this*
	// environment (e.g. a macOS TCC permission the CI host does not have), not untested code.
	sumExemptStatements := 0
	sumExemptBlocks := 0
	for _, v := range per {
		sumExemptStatements += v.ExemptStatements
		sumExemptBlocks += v.ExemptBlocks
	}
	effBlockTotal := maxInt(blockTotal-sumExemptBlocks, 1)
	effBlockCov := effectiveBlockCoverage(blockCov, per)
	stmtCov += sumExemptStatements
	if stmtCov > effStmtTotal {
		stmtCov = effStmtTotal
	}
	stmtPct := 100.0 * float64(stmtCov) / float64(effStmtTotal)
	funcPct := 100.0 * float64(fcov) / float64(maxInt(1, ftotal))
	blockPct := 100.0 * float64(effBlockCov) / float64(effBlockTotal)
	var errorsList []any
	if stmtPct < 100.0-1e-9 {
		errorsList = append(errorsList, fmtSprintf("statements %.2f%% < 100%%", stmtPct))
	}
	if funcPct < 100.0-1e-9 {
		errorsList = append(errorsList, fmtSprintf("functions %.2f%% < 100%%", funcPct))
	}
	if blockPct < 95.0-1e-9 {
		errorsList = append(errorsList, fmtSprintf("blocks %.2f%% < 95%%", blockPct))
	}
	var groups []any
	if o.Groups != "" {
		gp := o.Groups
		if !filepath.IsAbs(gp) {
			gp = filepath.Join(root, gp)
		}
		if c.IsFile(gp) {
			if b, ok := c.TryReadFile(gp); ok {
				for _, line := range splitLines(string(b)) {
					parts := strings.Fields(line)
					if len(parts) == 2 {
						grc, err := strconv.Atoi(parts[1])
						if err != nil {
							continue
						}
						groups = append(groups, Obj("group", parts[0], "rc", grc))
					}
				}
			}
		}
	}
	testPkgs := 0
	if rp := c.RunIn(root, nil, "go", "list", "./tests/..."); rp.ExitCode == 0 {
		for _, x := range splitLines(rp.Stdout) {
			if strings.TrimSpace(x) != "" {
				testPkgs++
			}
		}
	}
	pkgStats := map[string]*coverageFileStat{}
	var pkgNames []string
	for _, f := range order {
		st := per[f]
		pkg := filepath.Dir(f)
		q, ok := pkgStats[pkg]
		if !ok {
			q = &coverageFileStat{}
			pkgStats[pkg] = q
			pkgNames = append(pkgNames, pkg)
		}
		q.Statements += st.Statements
		q.Covered += st.Covered
		q.Blocks += st.Blocks
		q.BlocksCovered += st.BlocksCovered
	}
	sort.Strings(pkgNames)
	var packageRows, gaps []any
	for _, pkg := range pkgNames {
		q := pkgStats[pkg]
		pct := pyRound(100.0*float64(q.Covered)/float64(maxInt(1, q.Statements)), 2)
		bpct := pyRound(100.0*float64(q.BlocksCovered)/float64(maxInt(1, q.Blocks)), 2)
		row := Obj("package", pkg, "statements", q.Statements, "covered", q.Covered,
			"pct", pct, "blocksPct", bpct)
		packageRows = append(packageRows, row)
		if pct < 100.0 || bpct < 95.0 {
			gaps = append(gaps, row)
		}
	}
	// Name every zero-coverage block so a red gate explains itself instead of only giving a
	// percentage (a hosted runner differs from a developer Mac in ways the aggregate hides).
	uncoveredAll := []any{}
	for _, f := range order {
		for _, loc := range per[f].Uncovered {
			uncoveredAll = append(uncoveredAll, loc)
		}
	}
	if len(uncoveredAll) > 0 {
		c.PL(fmtSprintf("uncovered blocks: %d", len(uncoveredAll)))
		for _, u := range uncoveredAll {
			c.PL("  " + asStr(u))
		}
	}
	relMerged := relOrSelf(root, merged)
	out := Obj("schema", "p6-coverage/v1", "ok", len(errorsList) == 0, "strict", o.Strict,
		"uncovered", func() any {
			if len(uncoveredAll) == 0 {
				return nil
			}
			return uncoveredAll
		}(),
		"packages", packageRows, "packageGaps", gaps, "collectionGroups", groups, "testPackages", testPkgs,
		"inputs", toAnySlice(roots), "profiles", len(files), "covdataDirs", len(covdirs), "blocksProfile", nblocks,
		"statements", Obj("covered", stmtCov, "total", stmtTotal, "pct", pyRound(stmtPct, 4)),
		"functions", Obj("covered", fcov, "total", ftotal, "pct", pyRound(funcPct, 4)),
		"blocks", Obj("covered", effBlockCov, "total", effBlockTotal, "pct", pyRound(blockPct, 4)),
		"errors", errorsList, "uncoveredFunctions", funcs, "merged", filepath.ToSlash(relMerged))
	c.MkdirAll(filepath.Dir(jsonPath))
	c.WriteJSON(jsonPath, out, 2)
	if o.MD != "" {
		md := o.MD
		if !filepath.IsAbs(md) {
			md = filepath.Join(root, md)
		}
		c.MkdirAll(filepath.Dir(md))
		lines := []string{
			"# P6 coverage gaps (generated)", "",
			"- ok: " + pyBool(len(errorsList) == 0),
			fmtSprintf("- statements: %d/%d (%s%%)", stmtCov, stmtTotal, pyStr(pyRound(stmtPct, 2))),
			fmtSprintf("- functions: %d/%d (%s%%)", fcov, ftotal, pyStr(pyRound(funcPct, 2))),
			fmtSprintf("- blocks: %d/%d (%s%%)", effBlockCov, effBlockTotal, pyStr(pyRound(blockPct, 2))),
			"", "| package | statements | covered | stmt % | blocks % |", "|---|---|---|---|---|",
		}
		for _, r := range packageRows {
			ro := asObj(r)
			lines = append(lines, fmtSprintf("| %s | %d | %d | %.2f | %.2f |",
				asStr(mustGet(ro, "package")), asInt(mustGet(ro, "statements")), asInt(mustGet(ro, "covered")),
				asFloat(mustGet(ro, "pct")), asFloat(mustGet(ro, "blocksPct"))))
		}
		c.WriteFile(md, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	}
	printed := Obj("ok", len(errorsList) == 0,
		"statements", Obj("covered", stmtCov, "total", stmtTotal, "pct", pyRound(stmtPct, 4)),
		"functions", Obj("covered", fcov, "total", ftotal, "pct", pyRound(funcPct, 4)),
		"blocks", Obj("covered", effBlockCov, "total", effBlockTotal, "pct", pyRound(blockPct, 4)),
		"errors", errorsList)
	c.PL(string(MarshalPyJSON(printed, 2)))
	if len(errorsList) == 0 || !o.Strict {
		return ExitOK
	}
	return ExitFail
}

// coverageFileStat is one file's coverage counters.
type coverageFileStat struct {
	Statements, Covered, Blocks, BlocksCovered, ExemptStatements, ExemptBlocks int
	// Uncovered records the block locations with zero coverage, so a red gate can name them.
	Uncovered []string
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func toAnySlice(ss []string) []any {
	out := make([]any, len(ss))
	for i := range ss {
		out[i] = ss[i]
	}
	return out
}

func mustGet(o *PyObj, k string) any {
	if o == nil {
		return nil
	}
	v, _ := o.Get(k)
	return v
}

// pyStr renders a Python float via str().
func pyStr(f float64) string { return pyFloatRepr(f) }

// AppendFile appends data to a file, creating it when needed.
func (c *Cmd) AppendFile(path, data string) {
	if c.err != nil {
		return
	}
	b, err := c.FS.ReadFile(path)
	if err != nil {
		b = nil
	}
	c.WriteFile(path, append(b, []byte(data)...), 0o644)
}

// TryReadTail returns the last n lines of a file.
func (c *Cmd) TryReadTail(path string, n int) string {
	b, ok := c.TryReadFile(path)
	if !ok {
		return ""
	}
	lines := splitLines(string(b))
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

var _ = os.FileMode(0)
