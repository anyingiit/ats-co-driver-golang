package main

// tests/trace - P3 trace matrix / TBD registry / test-id-map aggregation (clean-room).
// Run: go run ./tests/trace -root . -out tests/reports
// Exit 1 on structural errors (duplicate map tests, map test missing in code,
// dangling REQ ids, duplicate TBDs). Coverage/TBD gaps are reported, not fatal.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	reqRe     = regexp.MustCompile("REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\\d{2,3}")
	defHeadRe = regexp.MustCompile("^\\s*(?:#{1,6}\\s+|#{2}\\s+\\d+\\.\\s+)(REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\\d+)\\b")
	defBoldRe = regexp.MustCompile("^\\s*(?:[-*]\\s*)?\\*\\*(REQ-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\\d+)\\b")
	tbdRe     = regexp.MustCompile("TBD-[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)*-\\d{1,3}[a-z]*")
	funcRe    = regexp.MustCompile("^func (Test\\w+)\\(")
	ifaceRe   = regexp.MustCompile("(?:docs/)?05-interfaces/([A-Za-z0-9_.-]+\\.ts)#([A-Za-z0-9_$]+)")
	exportRe  = regexp.MustCompile("export\\s+(?:declare\\s+)?(?:abstract\\s+)?(?:interface|type|enum|const|function|class)\\s+([A-Za-z0-9_$]+)")
	ownerRe   = regexp.MustCompile("owner=([A-Za-z0-9_-]+)")
	reqDomRe  = regexp.MustCompile("^REQ-([A-Z][A-Z0-9]*)-")
	rangeRe   = regexp.MustCompile("(TBD-[A-Z0-9-]*?)(\\d{3})\\.\\.(?:TBD-[A-Z0-9-]*?)?(\\d{3})")
)

type TestInfo struct {
	Name     string
	File     string
	Pkg      string
	BuildTag string
	Reqs     []string
	TBDs     []string
	Ifaces   []string
}

type MapEntry struct {
	Test string
	TBD  []string
	Req  string
	Pkg  string
	File string
}

type MapFile struct {
	Path    string
	Format  string
	Count   int
	Entries []MapEntry
}

type TBDEntry struct {
	ID     string
	Phase  string
	Owner  string
	Reqs   []string
	Tests  []string
	Source []string
}

type MatrixDomain struct {
	Total     int
	Covered   int
	P3Missing int
	P5        int
	P6        int
	NA        int
	Missing   int
}

type MatrixOut struct {
	Total         int
	Covered       int
	P3Missing     int
	P5            int
	P6            int
	NA            int
	Missing       int
	Domains       map[string]MatrixDomain
	MissingList   []string
	P3MissingList []string
	P5List        []string
	P6List        []string
	NAList        []string
}

type InterfaceOut struct {
	Total       int
	Covered     int
	Missing     int
	MissingList []string
}

type TraceSummary struct {
	Root              string
	ReqTotal          int
	ReqCovered        int
	ReqTBD            int
	ReqP3Missing      int
	ReqP5             int
	ReqP6             int
	ReqMissing        int
	ReqNA             int
	ReqDomains        map[string]MatrixDomain
	IfacesTotal       int
	IfacesCovered     int
	IfacesMissing     int
	TBDTotal          int
	TBDByPhase        map[string]int
	TBDUnclassified   []string
	ExpectedMapTests  int
	ScannedTests      int
	UnmappedTests     int
	UnmappedByDir     map[string]int
	UnmappedDetails   []string
	DerivedMaps       int
	DecisionTBDs      []string
	BlockedTBDs       []string
	MissingMapDirs    []string
	DuplicateMapTests []string
	MapMissingInCode  []string
	DanglingReqs      []string
	StructuralOK      bool
}

func readLines(p string) []string {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return strings.Split(string(b), "\n")
}

func uniqSorted(in []string) []string {
	m := map[string]bool{}
	for _, s := range in {
		if s != "" {
			m[s] = true
		}
	}
	out := make([]string, 0, len(m))
	for s := range m {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func addAll(dst *[]string, src ...string) { *dst = append(*dst, src...) }

func expandTBD(line string) []string {
	out := []string{}
	if m := rangeRe.FindStringSubmatch(line); m != nil {
		pre := m[1]
		a, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		for i := a; i <= b; i++ {
			out = append(out, fmt.Sprintf("%s%03d", pre, i))
		}
	}
	return out
}

func reqDomain(id string) string {
	if m := reqDomRe.FindStringSubmatch(id); m != nil {
		return m[1]
	}
	return "OTHER"
}

func tbdDomain(id string) string {
	parts := strings.Split(id, "-")
	if len(parts) > 2 {
		if parts[1] == "IF" && len(parts) > 3 {
			return parts[2]
		}
		return parts[1]
	}
	return "OTHER"
}

var ownerByDomain = map[string]string{
	"LIB": "libs-base-io", "MAP": "libs-map", "NAV": "nav", "PARSER": "parser", "GEN": "generator",
	"PLAT": "app-platform", "LAUNCH": "app-platform", "TEL": "app-server", "UIAPI": "app-server", "SUG": "app-server",
	"PLUG": "plugin", "WEB": "web", "BUILD": "build-scripts", "NFR": "lead", "BUG": "lead", "CLEANUP": "lead",
}

func main() {
	root := flag.String("root", ".", "clean-room root")
	out := flag.String("out", "tests/reports", "output directory")
	flag.Parse()
	absRoot, _ := filepath.Abs(*root)
	outDir := *out
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(absRoot, outDir)
	}
	os.MkdirAll(outDir, 0o755)

	reqSet := map[string]bool{}
	reqFiles, _ := filepath.Glob(filepath.Join(absRoot, "docs/04-requirements/REQ-*.md"))
	for _, f := range reqFiles {
		base := filepath.Base(f)
		dom := strings.TrimSuffix(strings.TrimPrefix(base, "REQ-"), ".md")
		prefix := "REQ-" + dom + "-"
		for _, ln := range readLines(f) {
			id := ""
			if m := defHeadRe.FindStringSubmatch(ln); m != nil {
				id = m[1]
			} else if m := defBoldRe.FindStringSubmatch(ln); m != nil {
				id = m[1]
			}
			if id == "REQ-WEB-025" || id == "REQ-WEB-026" || id == "REQ-BUG-LAUNCH-001" {
				continue // downstream aliases of REQ-BUG-1/2 (REQ-BUG is authoritative)
			}
			if id != "" && strings.HasPrefix(id, prefix) {
				reqSet[id] = true
			}
		}
	}

	tests := map[string]*TestInfo{}
	testFileDirs := map[string]bool{}
	_ = filepath.Walk(filepath.Join(absRoot, "tests"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(absRoot, p)
		dir := filepath.ToSlash(filepath.Dir(rel))
		testFileDirs[dir] = true
		lines := readLines(p)
		firstFunc := len(lines)
		for i, ln := range lines {
			if funcRe.MatchString(ln) {
				firstFunc = i
				break
			}
		}
		collect := func(ctx []string) ([]string, []string, []string) {
			var rs, ts, is []string
			for _, cl := range ctx {
				if strings.Contains(cl, "REQ:") {
					rs = append(rs, reqRe.FindAllString(cl, -1)...)
				}
				if strings.Contains(cl, "TBD:") {
					ts = append(ts, expandTBD(cl)...)
					ts = append(ts, tbdRe.FindAllString(cl, -1)...)
				}
				for _, m := range ifaceRe.FindAllStringSubmatch(cl, -1) {
					is = append(is, "05-interfaces/"+m[1]+"#"+m[2])
				}
			}
			return uniqSorted(rs), uniqSorted(ts), uniqSorted(is)
		}
		fileReqs, fileTBDs, fileIfaces := []string{}, []string{}, []string{}
		hdrEnd := firstFunc
		if hdrEnd > 20 {
			hdrEnd = 20
		}
		for i := 0; i < hdrEnd; i++ {
			rs, ts, is := collect(lines[i : i+1])
			addAll(&fileReqs, rs...)
			addAll(&fileTBDs, ts...)
			addAll(&fileIfaces, is...)
		}
		fileReqs, fileTBDs, fileIfaces = uniqSorted(fileReqs), uniqSorted(fileTBDs), uniqSorted(fileIfaces)

		funcLines := []int{}
		for i, ln := range lines {
			if funcRe.MatchString(ln) {
				funcLines = append(funcLines, i)
			}
		}
		for fi, idx := range funcLines {
			m := funcRe.FindStringSubmatch(lines[idx])
			name := m[1]
			end := len(lines)
			if fi+1 < len(funcLines) {
				end = funcLines[fi+1]
			}
			start := idx - 12
			if start < 0 {
				start = 0
			}
			ctx := append([]string{}, lines[start:idx]...)
			ctx = append(ctx, lines[idx:end]...)
			rs, ts, is := collect(ctx)
			rs = uniqSorted(append(rs, fileReqs...))
			ts = uniqSorted(append(ts, fileTBDs...))
			is = uniqSorted(append(is, fileIfaces...))
			tag := ""
			for _, hl := range lines[:5] {
				if strings.Contains(hl, "go:build") && (strings.Contains(hl, "fixture") || strings.Contains(hl, "integration")) {
					tag = "fixture/integration"
				}
			}
			tests[name] = &TestInfo{Name: name, File: rel, Pkg: dir, BuildTag: tag, Reqs: rs, TBDs: ts, Ifaces: is}
		}
		return nil
	})

	mapFiles := []MapFile{}
	globs := []string{
		filepath.Join(absRoot, "tests/*/testdata/*id-map*.json"),
		filepath.Join(absRoot, "tests/*/*/testdata/*id-map*.json"),
	}
	seenMap := map[string]bool{}
	for _, g := range globs {
		files, _ := filepath.Glob(g)
		for _, f := range files {
			if seenMap[f] {
				continue
			}
			seenMap[f] = true
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			var raw map[string]any
			if err := json.Unmarshal(b, &raw); err != nil {
				fmt.Fprintln(os.Stderr, "bad map:", f, err)
				os.Exit(1)
			}
			rel, _ := filepath.Rel(absRoot, f)
			mf := MapFile{Path: filepath.ToSlash(rel)}
			if arr, ok := raw["tests"].([]any); ok {
				mf.Format = "tests"
				for _, it := range arr {
					e, _ := it.(map[string]any)
					if e == nil {
						continue
					}
					ent := MapEntry{TBD: []string{}, Test: str(e, "go_test"), Req: str(e, "req"), Pkg: str(e, "pkg", "package"), File: str(e, "file")}
					ent.TBD = append(ent.TBD, asStrings(e["tbd"])...)
					ent.TBD = append(ent.TBD, asStrings(e["id"])...)
					mf.Entries = append(mf.Entries, ent)
				}
			} else if arr, ok := raw["entries"].([]any); ok {
				mf.Format = "entries"
				for _, it := range arr {
					e, _ := it.(map[string]any)
					if e == nil {
						continue
					}
					mf.Entries = append(mf.Entries, MapEntry{TBD: asStrings(e["tbd"]), Test: str(e, "test"), Req: str(e, "req"), File: str(e, "file"), Pkg: str(e, "pkg", "package")})
				}
			} else {
				fmt.Fprintln(os.Stderr, "unknown map format:", f)
				os.Exit(1)
			}
			mf.Count = len(mf.Entries)
			mapFiles = append(mapFiles, mf)
		}
	}
	sort.Slice(mapFiles, func(i, j int) bool { return mapFiles[i].Path < mapFiles[j].Path })

	expected := map[string]MapEntry{}
	dupMap := []string{}
	for _, mf := range mapFiles {
		for _, e := range mf.Entries {
			if e.Test == "" {
				continue
			}
			if _, ok := expected[e.Test]; ok {
				dupMap = append(dupMap, e.Test)
			}
			expected[e.Test] = e
		}
	}
	mapMissingInCode := []string{}
	for t := range expected {
		if tests[t] == nil {
			mapMissingInCode = append(mapMissingInCode, t)
		}
	}
	sort.Strings(mapMissingInCode)

	// Derived maps from // REQ annotations for WPs without testdata map.
	derivedEntries := []MapEntry{}
	for name, ti := range tests {
		if _, ok := expected[name]; ok {
			continue
		}
		if ti.BuildTag != "" || len(ti.Reqs) == 0 {
			continue
		}
		if strings.Contains(name, "Fixture") || strings.Contains(name, "Selftest") || strings.Contains(name, "Smoke") || strings.Contains(name, "GoldenRegistry") {
			continue
		}
		ent := MapEntry{Test: name, Req: ti.Reqs[0], TBD: ti.TBDs, Pkg: ti.Pkg, File: ti.File}
		derivedEntries = append(derivedEntries, ent)
		expected[name] = ent
	}
	if len(derivedEntries) > 0 {
		sort.Slice(derivedEntries, func(i, j int) bool { return derivedEntries[i].Test < derivedEntries[j].Test })
		mapFiles = append(mapFiles, MapFile{Path: "derived/annotations", Format: "derived", Count: len(derivedEntries), Entries: derivedEntries})
	}

	mapCountByDir := map[string]int{}
	for _, mf := range mapFiles {
		for _, e := range mf.Entries {
			p := e.Pkg
			if p == "" {
				p = filepath.ToSlash(filepath.Dir(filepath.Dir(filepath.Dir(mf.Path))))
			}
			p = strings.TrimPrefix(filepath.ToSlash(p), "./")
			mapCountByDir[p]++
		}
	}
	unmappedByDir := map[string]int{}
	unmapped := 0
	unmappedDetails := []string{}
	for name, ti := range tests {
		if _, ok := expected[name]; ok {
			continue
		}
		unmapped++
		unmappedByDir[ti.Pkg]++
		reason := "no // REQ annotation"
		if ti.BuildTag != "" {
			reason = "build-tag suite (" + ti.BuildTag + ")"
		} else if len(ti.Reqs) > 0 {
			reason = "fixture/selftest name rule"
		}
		unmappedDetails = append(unmappedDetails, name+" ("+ti.Pkg+"): "+reason)
	}
	sort.Strings(unmappedDetails)
	missingMapDirs := []string{}
	for dir := range testFileDirs {
		if strings.Contains(dir, "testutil") || strings.Contains(dir, "fixtures") || strings.Contains(dir, "trace") {
			continue
		}
		covered := false
		for md := range mapCountByDir {
			if dir == md || strings.HasPrefix(dir+"/", md+"/") || strings.HasPrefix(md+"/", dir+"/") {
				covered = true
				break
			}
		}
		if !covered {
			missingMapDirs = append(missingMapDirs, dir)
		}
	}
	sort.Strings(missingMapDirs)

	tbdReg := map[string]*TBDEntry{}
	touch := func(id, phase, owner, source string) *TBDEntry {
		e := tbdReg[id]
		if e == nil {
			e = &TBDEntry{ID: id}
			tbdReg[id] = e
		}
		if phase != "" && (e.Phase == "" || e.Phase == "planned") {
			e.Phase = phase
		}
		if owner != "" {
			e.Owner = owner
		}
		if source != "" {
			e.Source = append(e.Source, source)
		}
		return e
	}
	for _, mf := range mapFiles {
		for _, e := range mf.Entries {
			for _, id := range e.TBD {
				x := touch(id, "P3", "", mf.Path)
				if e.Req != "" {
					x.Reqs = append(x.Reqs, e.Req)
				} else {
					x.Reqs = append(x.Reqs, deriveReqFromTBD(id)...)
				}
				x.Tests = append(x.Tests, e.Test)
			}
		}
	}
	for name, ti := range tests {
		for _, id := range ti.TBDs {
			x := touch(id, "P3", "", ti.File)
			x.Tests = append(x.Tests, name)
			x.Reqs = append(x.Reqs, ti.Reqs...)
		}
	}
	traceFiles, _ := filepath.Glob(filepath.Join(absRoot, "docs/04-requirements/TRACEABILITY-*.md"))
	for _, f := range traceFiles {
		rel, _ := filepath.Rel(absRoot, f)
		for _, ln := range readLines(f) {
			ids := tbdRe.FindAllString(ln, -1)
			if len(ids) == 0 {
				continue
			}
			phase := ""
			low := strings.ToLower(ln)
			trimmed := strings.TrimSpace(ln)
			switch {
			case strings.Contains(ln, "P5"):
				phase = "P5"
			case strings.Contains(ln, "P6"):
				phase = "P6"
			case strings.Contains(low, "decision"):
				phase = "decision"
			case strings.Contains(low, "blocked"):
				phase = "blocked"
			case strings.HasPrefix(trimmed, "|"):
				phase = "P3"
			}
			owner := ""
			if m := ownerRe.FindStringSubmatch(ln); m != nil {
				owner = m[1]
			}
			for _, id := range ids {
				if phase == "" {
					if tbdReg[id] == nil {
						touch(id, "planned", owner, filepath.ToSlash(rel))
					} else {
						touch(id, "", owner, filepath.ToSlash(rel))
					}
				} else {
					touch(id, phase, owner, filepath.ToSlash(rel))
				}
			}
		}
	}
	tbdEntries := []*TBDEntry{}
	byPhase := map[string]int{}
	for _, e := range tbdReg {
		if e.Phase == "" {
			e.Phase = "planned"
		}
		if e.Phase == "planned" && strings.HasPrefix(e.ID, "TBD-BUG-") {
			e.Phase = "P5"
		}
		if e.Owner == "" {
			e.Owner = ownerByDomain[tbdDomain(e.ID)]
		}
		e.Reqs = uniqSorted(e.Reqs)
		e.Tests = uniqSorted(e.Tests)
		e.Source = uniqSorted(e.Source)
		byPhase[e.Phase]++
		tbdEntries = append(tbdEntries, e)
	}
	sort.Slice(tbdEntries, func(i, j int) bool { return tbdEntries[i].ID < tbdEntries[j].ID })
	unclassified := []string{}
	for _, e := range tbdEntries {
		if e.Phase == "planned" {
			unclassified = append(unclassified, e.ID)
		}
	}
	sort.Strings(unclassified)

	reqTests := map[string][]string{}
	for name, ti := range tests {
		for _, r := range ti.Reqs {
			reqTests[r] = append(reqTests[r], name)
		}
	}
	for _, mf := range mapFiles {
		for _, e := range mf.Entries {
			rs := []string{}
			if e.Req != "" {
				rs = append(rs, e.Req)
			}
			rs = append(rs, deriveReqFromTBD(e.TBD...)...)
			for _, r := range rs {
				if r == "" || tests[e.Test] == nil {
					continue
				}
				reqTests[r] = append(reqTests[r], e.Test)
			}
		}
	}
	tbdByReq := map[string]bool{}
	tbdPhasesByReq := map[string]map[string]bool{}
	decisionTBDs := []string{}
	blockedTBDs := []string{}
	for _, e := range tbdEntries {
		reqs := append([]string{}, e.Reqs...)
		reqs = append(reqs, deriveReqFromTBD(e.ID)...)
		for _, r := range reqs {
			tbdByReq[r] = true
			if tbdPhasesByReq[r] == nil {
				tbdPhasesByReq[r] = map[string]bool{}
			}
			tbdPhasesByReq[r][e.Phase] = true
		}
		if e.Phase == "decision" {
			decisionTBDs = append(decisionTBDs, e.ID)
		}
		if e.Phase == "blocked" {
			blockedTBDs = append(blockedTBDs, e.ID)
		}
	}
	sort.Strings(decisionTBDs)
	sort.Strings(blockedTBDs)
	matrix := MatrixOut{Domains: map[string]MatrixDomain{}}
	for id := range reqSet {
		d := reqDomain(id)
		dm := matrix.Domains[d]
		dm.Total++
		if special := classifySpecialMatrix(id); special == "P5" {
			dm.P5++
			matrix.P5++
			matrix.P5List = append(matrix.P5List, id)
		} else if special == "NA" {
			dm.NA++
			matrix.NA++
			matrix.NAList = append(matrix.NAList, id)
		} else if len(uniqSorted(reqTests[id])) > 0 {
			dm.Covered++
			matrix.Covered++
		} else if phases := tbdPhasesByReq[id]; len(phases) > 0 {
			switch {
			case phases["P3"]:
				cls := classifyTBDOnly(id)
				switch cls {
				case "P5":
					dm.P5++
					matrix.P5++
					matrix.P5List = append(matrix.P5List, id)
				case "P6":
					dm.P6++
					matrix.P6++
					matrix.P6List = append(matrix.P6List, id)
				case "NA":
					dm.NA++
					matrix.NA++
					matrix.NAList = append(matrix.NAList, id)
				default:
					dm.P3Missing++
					matrix.P3Missing++
					matrix.P3MissingList = append(matrix.P3MissingList, id)
				}
			case phases["P5"]:
				dm.P5++
				matrix.P5++
				matrix.P5List = append(matrix.P5List, id)
			case phases["P6"]:
				dm.P6++
				matrix.P6++
				matrix.P6List = append(matrix.P6List, id)
			default:
				dm.NA++
				matrix.NA++
				matrix.NAList = append(matrix.NAList, id)
			}
		} else if isApprovedNA(id) {
			matrix.NA++
			matrix.NAList = append(matrix.NAList, id)
		} else {
			dm.Missing++
			matrix.Missing++
			matrix.MissingList = append(matrix.MissingList, id)
		}
		matrix.Domains[d] = dm
	}
	matrix.Total = len(reqSet)
	sort.Strings(matrix.MissingList)

	ifaceUniverse := map[string]bool{}
	tsFiles, _ := filepath.Glob(filepath.Join(absRoot, "docs/05-interfaces/*.ts"))
	for _, f := range tsFiles {
		base := filepath.Base(f)
		for _, ln := range readLines(f) {
			if m := exportRe.FindStringSubmatch(ln); m != nil {
				ifaceUniverse["05-interfaces/"+base+"#"+m[1]] = true
			}
		}
	}
	ifaceCovered := map[string][]string{}
	for name, ti := range tests {
		for _, i := range ti.Ifaces {
			if ifaceUniverse[i] {
				ifaceCovered[i] = append(ifaceCovered[i], name)
			}
		}
	}
	ifaceOut := InterfaceOut{Total: len(ifaceUniverse)}
	for i := range ifaceUniverse {
		if len(ifaceCovered[i]) > 0 {
			ifaceOut.Covered++
		} else {
			ifaceOut.Missing++
			ifaceOut.MissingList = append(ifaceOut.MissingList, i)
		}
	}
	sort.Strings(ifaceOut.MissingList)

	dangling := []string{}
	for name, ti := range tests {
		for _, r := range ti.Reqs {
			if reqSet[r] {
				continue
			}
			parts := strings.Split(r, "-")
			category := false
			for _, seg := range parts[1:] {
				if seg == "CLEANUP" || seg == "OPEN" || seg == "CAND" || strings.HasPrefix(seg, "CAND") {
					category = true
				}
			}
			if !category {
				dangling = append(dangling, name+" -> "+r)
			}
		}
	}
	sort.Strings(dangling)

	sum := TraceSummary{
		Root: absRoot, ReqTotal: matrix.Total, ReqCovered: matrix.Covered, ReqP3Missing: matrix.P3Missing, ReqP5: matrix.P5, ReqP6: matrix.P6, ReqMissing: matrix.Missing, ReqNA: matrix.NA,
		ReqDomains: matrix.Domains, IfacesTotal: ifaceOut.Total, IfacesCovered: ifaceOut.Covered, IfacesMissing: ifaceOut.Missing,
		TBDTotal: len(tbdEntries), TBDByPhase: byPhase, TBDUnclassified: unclassified,
		ExpectedMapTests: len(expected), ScannedTests: len(tests), UnmappedTests: unmapped, UnmappedByDir: unmappedByDir,
		MissingMapDirs: missingMapDirs, DuplicateMapTests: uniqSorted(dupMap), MapMissingInCode: mapMissingInCode,
		DanglingReqs: dangling,
	}
	sum.StructuralOK = len(sum.DuplicateMapTests) == 0 && len(sum.MapMissingInCode) == 0 && len(sum.DanglingReqs) == 0

	writeJSON(outDir, "req-test-matrix.json", matrix)
	writeJSON(outDir, "interface-map.json", ifaceOut)
	writeJSON(outDir, "tbd-registry.json", map[string]any{"total": len(tbdEntries), "by_phase": byPhase, "unclassified": unclassified, "entries": tbdEntries})
	writeJSON(outDir, "test-id-map-summary.json", map[string]any{"maps": mapFiles, "expected_tests": len(expected), "duplicate_tests": sum.DuplicateMapTests,
		"map_missing_in_code": mapMissingInCode, "scanned_tests": len(tests), "unmapped_tests": unmapped, "unmapped_by_dir": unmappedByDir, "missing_map_dirs": missingMapDirs})
	writeJSON(outDir, "trace-summary.json", sum)
	writeMD(outDir, matrix, ifaceOut, tbdEntries, byPhase, unclassified, sum)
	fmt.Printf("trace: req %d covered %d tbd %d missing %d | iface %d/%d | tbd %d (%s) | tests scanned %d mapped %d unmapped %d | structural_ok=%v\\n",
		sum.ReqTotal, sum.ReqCovered, sum.ReqTBD, sum.ReqMissing, sum.IfacesTotal, sum.IfacesCovered,
		sum.ReqP3Missing, fmtPhase(byPhase), sum.ScannedTests, sum.ExpectedMapTests, sum.UnmappedTests, sum.StructuralOK)
	if !sum.StructuralOK {
		os.Exit(1)
	}
}

func classifyTBDOnly(id string) string {
	dom := reqDomain(id)
	switch dom {
	case "WEB":
		if id == "REQ-WEB-120" || id == "REQ-WEB-122" {
			return "NA"
		}
		return "P5"
	case "BUILD":
		if strings.Contains(id, "CI-") {
			return "P6"
		}
		return "P5"
	case "NFR":
		return "NA"
	case "BUG":
		return "P5"
	}
	return "P3Missing"
}

func isApprovedNA(id string) bool {
	if id == "REQ-GEN-106" {
		return true
	}
	return false
}

// classifySpecialMatrix applies lead-audit decisions that are independent of
// test evidence: BUG-1/2 are P5-deferred (user item 2 fixes after refactor),
// PLUG CLEANUP-01..08 are deferred/cleanup (P5), other CLEANUP/CAND/OPEN ids
// are non-product (NA). This keeps the matrix at the current 1309 REQ count.
func classifySpecialMatrix(id string) string {
	dom := reqDomain(id)
	if id == "REQ-BUG-1" || id == "REQ-BUG-2" {
		return "P5"
	}
	if dom == "BUG" {
		return "NA"
	}
	if strings.Contains(id, "CLEANUP") || strings.Contains(id, "CAND") || strings.Contains(id, "OPEN") {
		if dom == "PLUG" && strings.Contains(id, "CLEANUP") {
			return "P5"
		}
		return "NA"
	}
	return ""
}

func fmtPhase(m map[string]int) string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	out := []string{}
	for _, k := range ks {
		out = append(out, k+"="+strconv.Itoa(m[k]))
	}
	return strings.Join(out, ",")
}

func deriveReqFromTBD(ids ...string) []string {
	out := []string{}
	suffixRe := regexp.MustCompile("[a-z]+$")
	for _, id := range ids {
		if id == "" || strings.HasPrefix(id, "TBD-IF-") {
			continue
		}
		core := suffixRe.ReplaceAllString(id, "")
		if strings.HasPrefix(core, "TBD-") {
			out = append(out, "REQ-"+strings.TrimPrefix(core, "TBD-"))
		}
	}
	return uniqSorted(out)
}

func asStrings(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		out := []string{}
		for _, y := range x {
			if s, ok := y.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func str(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func writeJSON(dir, name string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	os.WriteFile(filepath.Join(dir, name), append(b, '\n'), 0o644)
}

func writeMD(dir string, matrix MatrixOut, iface InterfaceOut, tbds []*TBDEntry, byPhase map[string]int, unclassified []string, sum TraceSummary) {
	var b strings.Builder
	b.WriteString("# P3 trace matrix (generated)\\n\\n")
	fmt.Fprintf(&b, "- REQ: total %d, covered %d, TBD-only %d, missing %d\\n", matrix.Total, matrix.Covered, matrix.P3Missing, matrix.Missing)
	fmt.Fprintf(&b, "- interfaces: total %d, covered %d, missing %d\\n", iface.Total, iface.Covered, iface.Missing)
	fmt.Fprintf(&b, "- TBD: total %d, by phase %s, unclassified %d\\n", len(tbds), fmtPhase(byPhase), len(unclassified))
	fmt.Fprintf(&b, "- tests: scanned %d, mapped %d, unmapped %d, missing map dirs %d\\n", sum.ScannedTests, sum.ExpectedMapTests, sum.UnmappedTests, len(sum.MissingMapDirs))
	fmt.Fprintf(&b, "- structural: duplicate map tests %d, map tests missing in code %d, dangling REQ %d, ok=%v\\n\\n", len(sum.DuplicateMapTests), len(sum.MapMissingInCode), len(sum.DanglingReqs), sum.StructuralOK)
	b.WriteString("## REQ coverage by domain\\n\\n| domain | total | covered | tbd | missing |\\n|---|---:|---:|---:|---:|\\n")
	doms := make([]string, 0, len(matrix.Domains))
	for d := range matrix.Domains {
		doms = append(doms, d)
	}
	sort.Strings(doms)
	for _, d := range doms {
		m := matrix.Domains[d]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\\n", d, m.Total, m.Covered, m.P3Missing, m.Missing)
	}
	b.WriteString("\\n## Warnings / waiting items\\n\\n")
	fmt.Fprintf(&b, "- missing map dirs (%d): %s\\n", len(sum.MissingMapDirs), joinCap(sum.MissingMapDirs, 20))
	fmt.Fprintf(&b, "- unclassified TBD (%d): %s\\n", len(unclassified), joinCap(unclassified, 20))
	fmt.Fprintf(&b, "- REQ missing (%d): %s\\n", len(matrix.MissingList), joinCap(matrix.MissingList, 20))
	fmt.Fprintf(&b, "- unmapped tests by dir: %v\\n", sum.UnmappedByDir)
	os.WriteFile(filepath.Join(dir, "trace-matrix.md"), []byte(b.String()), 0o644)
}

func joinCap(xs []string, n int) string {
	if len(xs) > n {
		return strings.Join(xs[:n], ", ") + " ..."
	}
	return strings.Join(xs, ", ")
}
