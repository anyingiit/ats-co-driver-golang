package ci

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// archRule is one forbidden-layer-edge rule from audit-architecture.py RULES.
type archRule struct {
	prefix  string
	forbids []string
}

// archRules is the ordered rule table (kept identical to the Python script).
var archRules = []archRule{
	{"internal/libs/", []string{
		"ats-co-driver/internal/server", "ats-co-driver/internal/app",
		"ats-co-driver/internal/launcher", "ats-co-driver/internal/plugin",
		"ats-co-driver/internal/navigation", "ats-co-driver/internal/parser",
		"ats-co-driver/internal/generator", "ats-co-driver/cmd"}},
	{"internal/parser/", []string{
		"ats-co-driver/internal/server", "ats-co-driver/internal/app",
		"ats-co-driver/internal/launcher", "ats-co-driver/internal/generator",
		"ats-co-driver/internal/navigation", "ats-co-driver/cmd"}},
	{"internal/generator/", []string{
		"ats-co-driver/internal/server", "ats-co-driver/internal/app",
		"ats-co-driver/internal/launcher", "ats-co-driver/internal/parser",
		"ats-co-driver/internal/navigation", "ats-co-driver/cmd"}},
	{"internal/navigation/", []string{
		"ats-co-driver/internal/server", "ats-co-driver/internal/app",
		"ats-co-driver/internal/launcher", "ats-co-driver/cmd"}},
	{"internal/server/", []string{
		"ats-co-driver/cmd"}},
}

// universalForbiddenImports are imports production code may never use.
var universalForbiddenImports = []string{"ats-co-driver/tests"}

var (
	archImportBlockRe  = regexp.MustCompile("(?s)import\\s*\\((.*?)\\)")
	archImportLineRe   = regexp.MustCompile("^(?:[A-Za-z0-9_.]+\\s+)?\"([^\"]+)\"")
	archSingleImportRe = regexp.MustCompile("(?m)^import\\s+(?:[A-Za-z0-9_.]+\\s+)?\"([^\"]+)\"")
)

// goFileImports extracts the imports of one Go file like the Python script.
func goFileImports(text string) []string {
	var out []string
	if m := archImportBlockRe.FindStringSubmatch(text); m != nil {
		for _, line := range strings.Split(m[1], "\n") {
			line = strings.TrimSpace(line)
			mm := archImportLineRe.FindStringSubmatch(line)
			if mm != nil {
				out = append(out, mm[1])
			}
		}
	}
	for _, mm := range archSingleImportRe.FindAllStringSubmatch(text, -1) {
		out = append(out, mm[1])
	}
	return sortedUnique(out)
}

func sortedUnique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// runAuditArchitecture ports tests/scripts/audit-architecture.py.
func runAuditArchitecture(c *Cmd, args []string) int {
	root := c.Root
	jsonOut := "tests/reports/p6-arch-audit.json"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--root":
			if i+1 >= len(args) {
				c.PEL("--root requires a value")
				return ExitUsage
			}
			i++
			root = args[i]
			if !filepath.IsAbs(root) {
				root = filepath.Join(c.Root, root)
			}
		case "--json":
			if i+1 >= len(args) {
				c.PEL("--json requires a value")
				return ExitUsage
			}
			i++
			jsonOut = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	violations := []any{}
	files := 0
	var goFiles []string
	for _, pat := range []string{"internal", "cmd"} {
		goFiles = append(goFiles, c.GlobRecursive(filepath.Join(root, pat), ".go")...)
	}
	sort.Strings(goFiles)
	for _, path := range goFiles {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(path, "_test.go") || strings.Contains("/"+rel, "/testdata/") {
			continue
		}
		files++
		data, ok := c.TryReadFile(path)
		if !ok {
			continue
		}
		for _, im := range goFileImports(string(data)) {
			if containsStr(universalForbiddenImports, im) || strings.HasPrefix(im, "ats-co-driver/tests/") {
				violations = append(violations, Obj("file", rel, "import", im, "rule", "production-imports-tests"))
			}
			for _, rule := range archRules {
				if !strings.HasPrefix(rel, rule.prefix) {
					continue
				}
				for _, fb := range rule.forbids {
					if im == fb || strings.HasPrefix(im, fb+"/") {
						violations = append(violations, Obj("file", rel, "import", im,
							"rule", "forbidden-layer-edge", "layer", rule.prefix))
					}
				}
			}
		}
	}
	target := jsonOut
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	c.MkdirAll(filepath.Dir(target))
	out := Obj("schema", "p6/arch-audit/v1", "files", files, "violations", violations, "ok", len(violations) == 0)
	c.WriteJSON(target, out, 2)
	c.PL(string(MarshalPyJSON(Obj("files", files, "violations", len(violations), "ok", len(violations) == 0), -1)))
	if len(violations) > 0 {
		c.PL(string(MarshalPyJSON(headN(violations, 10), 2)))
		return ExitFail
	}
	return c.Done(ExitOK)
}

// archBusinessPrefixes are the packages gate-arch treats as business code.
var archBusinessPrefixes = []string{
	"ats-co-driver/internal/libs/", "ats-co-driver/internal/mapdata",
	"ats-co-driver/internal/nav", "ats-co-driver/internal/parser",
	"ats-co-driver/internal/generator", "ats-co-driver/internal/server/",
	"ats-co-driver/internal/app/server", "ats-co-driver/internal/platform",
	"ats-co-driver/internal/launcher",
}

// archForbiddenImports are the portability violations gate-arch flags.
var archForbiddenImports = []string{
	"os/exec", "syscall", "os/signal", "net", "golang.org/x/sys/windows/registry",
}

// runGateArch ports tests/scripts/gate-arch.sh (feeding arch-audit.py the
// go list output the shell pipeline used to provide on stdin).
func runGateArch(c *Cmd, args []string) int {
	strict := false
	for _, a := range args {
		switch a {
		case "--strict":
			strict = true
		default:
			c.PE("unknown arg: %s\n", a)
			return ExitUsage
		}
	}
	allowPath := filepath.Join(c.Root, "tests/scripts/arch-allowlist.txt")
	allowed := map[string]bool{}
	if b, ok := c.TryReadFile(allowPath); ok {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				allowed[line] = true
			}
		}
	}
	list := c.GoRes("list", "-f", "{{.ImportPath}}|{{join .Imports \",\"}}", "./internal/...")
	var violations [][2]string
	packages := 0
	if list.ExitCode == 0 {
		for _, line := range strings.Split(list.Stdout, "\n") {
			line = strings.TrimSpace(line)
			if !strings.Contains(line, "|") {
				continue
			}
			pkg, imports, _ := strings.Cut(line, "|")
			if !hasAnyPrefix(pkg, archBusinessPrefixes) {
				continue
			}
			packages++
			for _, imp := range strings.Split(imports, ",") {
				if containsStr(archForbiddenImports, imp) && !allowed[pkg+":"+imp] {
					violations = append(violations, [2]string{strings.ReplaceAll(pkg, "ats-co-driver/", ""), imp})
				}
			}
		}
	}
	for _, v := range violations {
		c.PL(fmtSprintf("ARCH-VIOLATION: %s imports %s (use internal/sys port)", v[0], v[1]))
	}
	c.PL(fmtSprintf("arch-audit: packages=%d violations=%d allowlist=%d strict=%s",
		packages, len(violations), len(allowed), pyBool(strict)))
	if strict && len(violations) > 0 {
		return ExitFail
	}
	return c.Done(ExitOK)
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// headN returns at most n leading items of a JSON slice.
func headN(items []any, n int) []any {
	if len(items) > n {
		return items[:n]
	}
	return items
}
