package build

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// NoticeEntry is one THIRD-PARTY-NOTICES entry.
type NoticeEntry struct {
	Name, Version, License, Text string
}

// NoticesTitle is the fixed title line (ASCII hyphen, no em dash).
const NoticesTitle = "ATS Co-Driver - third-party software notices"

// NoticesSeparator is the fixed 78-hyphen separator.
var NoticesSeparator = strings.Repeat("-", 78)

// RenderNotices renders the deterministic Go baseline notices document.
func RenderNotices(entries []NoticeEntry) ([]byte, error) {
	var b strings.Builder
	b.WriteString(NoticesTitle + "\n\n")
	blocks := make([]string, 0, len(entries))
	for _, e := range entries {
		title := e.Name
		if e.Version != "" {
			title += " " + e.Version
		}
		if e.License != "" {
			title += " - " + e.License
		}
		blocks = append(blocks, NoticesSeparator+"\n"+title+"\n\n"+e.Text)
	}
	b.WriteString(strings.Join(blocks, "\n\n"))
	b.WriteString("\n")
	return []byte(b.String()), nil
}

// NoticeVersions returns the version provenance map.
func NoticeVersions(entries []NoticeEntry) map[string]string {
	out := map[string]string{}
	for _, e := range entries {
		out[e.Name] = e.Version
	}
	return out
}

func GoRuntimeEntry(goVersion, licenseText string) NoticeEntry {
	return NoticeEntry{Name: "Go", Version: goVersion, License: "BSD-3-Clause", Text: licenseText}
}

func MapLibreEntry(version, licenseText string) NoticeEntry {
	return NoticeEntry{Name: "MapLibre GL JS", Version: version, License: "BSD-3-Clause", Text: licenseText}
}

func PiperEntries(packaged bool) []NoticeEntry {
	if !packaged {
		return nil
	}
	return []NoticeEntry{
		{Name: "Piper (rhasspy/piper)", Version: "1.2.0, built from source", License: "MIT", Text: "Piper licence text"},
		{Name: "piper-phonemize", Version: "1.2.0", License: "MIT", Text: "piper-phonemize licence"},
		{Name: "eSpeak NG", Version: "1.52.0 (bundled with Piper)", License: "GPL-3.0-or-later", Text: "eSpeak NG licence"},
		{Name: "ONNX Runtime", Version: "1.14.1", License: "MIT", Text: "ONNX Runtime licence"},
		{Name: "espeak-ng-data", Version: "", License: "GPL-3.0-or-later", Text: "espeak data licence"},
	}
}

type Module struct{ Path, Version, License string }

func GoModulesEntries(mods []Module) []NoticeEntry {
	seen := map[string]bool{}
	var out []NoticeEntry
	for _, m := range mods {
		if seen[m.Path] {
			continue
		}
		seen[m.Path] = true
		out = append(out, NoticeEntry{Name: m.Path, Version: m.Version, License: m.License, Text: m.Path + " licence text"})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// LicenseCandidates is the required licence text lookup order.
var LicenseCandidates = []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "license", "LICENCE", "COPYING"}

func LookupLicense(dir string, candidates []string) (string, error) {
	if len(candidates) == 0 {
		candidates = LicenseCandidates
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	files := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		files[e.Name()] = true
	}
	for _, c := range candidates {
		if files[c] {
			b, err := os.ReadFile(filepath.Join(dir, c))
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(string(b)), nil
		}
	}
	return "", fmt.Errorf("%w: no licence file in %s", ErrAssetMissing, dir)
}

const FallbackSeeModule = "see module"
const FallbackNoText = "(license text not included in the module)"

func FallbackEntry(name, version string) NoticeEntry {
	return NoticeEntry{Name: name, Version: version, License: FallbackSeeModule, Text: FallbackNoText}
}

// FixedNoticesOrder ranks the baseline entries; unknown names sort after known ones.
func noticeRank(name string) int {
	order := []string{"Go", "MapLibre GL JS", "Piper (rhasspy/piper)", "piper-phonemize", "eSpeak NG", "ONNX Runtime", "espeak-ng-data"}
	for i, n := range order {
		if name == n {
			return i
		}
	}
	return len(order) + 1
}

// ValidateEntryOrder checks the fixed baseline order (Go/modules/MapLibre/Piper/data).
func ValidateEntryOrder(entries []NoticeEntry) error {
	prev := -1
	for _, e := range entries {
		r := noticeRank(e.Name)
		if r < prev {
			return fmt.Errorf("%w: notices order %q", ErrLayoutInvalid, e.Name)
		}
		prev = r
	}
	return nil
}

// RemovedNoticeNames reports legacy entries that must not appear.
func RemovedNoticeNames(text string) []string {
	var out []string
	for _, n := range []string{"Node.js", "esbuild", "ajv"} {
		if strings.Contains(text, n) {
			out = append(out, n)
		}
	}
	return out
}

func ValidateRemoved(text string) error {
	if bad := RemovedNoticeNames(text); len(bad) > 0 {
		return fmt.Errorf("%w: legacy notices %s", ErrForbiddenLegacy, strings.Join(bad, ", "))
	}
	return nil
}

// ValidateNoticesEncoding checks UTF-8-compatible LF text with one trailing newline and no BOM.
func ValidateNoticesEncoding(b []byte) error {
	if len(b) == 0 || b[len(b)-1] != '\n' {
		return errors.New("notices: missing trailing newline")
	}
	if strings.HasSuffix(string(b), "\n\n") {
		return errors.New("notices: multiple trailing newlines")
	}
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return errors.New("notices: UTF-8 BOM not allowed")
	}
	if strings.Contains(string(b), "\r") {
		return errors.New("notices: CR not allowed (LF only)")
	}
	return nil
}
