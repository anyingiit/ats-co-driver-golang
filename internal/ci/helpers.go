package ci

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// fmtSprintf is fmt.Sprintf under a stable name used across the ports.
func fmtSprintf(format string, a ...any) string { return fmt.Sprintf(format, a...) }

// fnmatchRegexCache caches compiled Python fnmatch patterns.
var fnmatchRegexCache = map[string]*regexp.Regexp{}

// fnmatch implements Python fnmatch.fnmatch (posix: case sensitive).
func fnmatch(name, pattern string) bool {
	re, ok := fnmatchRegexCache[pattern]
	if !ok {
		re = regexp.MustCompile(fnmatchTranslate(pattern))
		fnmatchRegexCache[pattern] = re
	}
	return re.MatchString(name)
}

// fnmatchTranslate converts a Python fnmatch pattern to an anchored regexp.
func fnmatchTranslate(pat string) string {
	var b strings.Builder
	b.WriteString("(?s)^")
	n := len(pat)
	for i := 0; i < n; i++ {
		c := pat[i]
		switch c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '[':
			j := i + 1
			if j < n && (pat[j] == '!' || pat[j] == '^') {
				j++
			}
			if j < n && pat[j] == ']' {
				j++
			}
			for j < n && pat[j] != ']' {
				j++
			}
			if j >= n {
				b.WriteString("\\[")
				continue
			}
			stuff := pat[i+1 : j]
			i = j
			if strings.HasPrefix(stuff, "!") {
				stuff = "^" + stuff[1:]
			} else if strings.HasPrefix(stuff, "^") {
				stuff = "\\" + stuff
			}
			b.WriteString("[" + stuff + "]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return b.String()
}

// osGetpid returns the current process id (gate-coverage temp dir naming).
func osGetpid() int { return os.Getpid() }

// osEnviron returns the process environment copy.
func osEnviron() []string { return os.Environ() }
