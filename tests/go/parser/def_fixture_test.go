// Package parser contains the P4-W3d DEF pipeline tests (REQ-PARSER-DEF-001..032).
package parser

import (
	"fmt"
	"sort"
	"strings"

	"ats-co-driver/internal/parser/def"
)

// defDirListing is one directory's ordered direct children.
type defDirListing struct {
	files []string
	subs  []string
}

// defFixture is an in-memory def Entries fixture: ordered directory listings
// plus logical file contents (no real game data is required).
type defFixture struct {
	contents map[string][]byte
	listings map[string]defDirListing
}

func newDefFixture() *defFixture {
	return &defFixture{contents: map[string][]byte{}, listings: map[string]defDirListing{}}
}

// file registers a logical file.
func (f *defFixture) file(path, content string) *defFixture {
	f.contents[path] = []byte(content)
	return f
}

// fileBytes registers a binary logical file (PPD/PMG payloads).
func (f *defFixture) fileBytes(path string, content []byte) *defFixture {
	f.contents[path] = content
	return f
}

// dir registers an ordered directory listing.
func (f *defFixture) dir(path string, files, subs []string) *defFixture {
	f.listings[path] = defDirListing{files: files, subs: subs}
	return f
}

// required registers the four mandatory def directories (REQ-PARSER-DEF-001).
func (f *defFixture) required() *defFixture {
	f.dir("def", nil, nil)
	f.dir("def/company", nil, nil)
	f.dir("def/world", nil, nil)
	f.dir("def/photo_album", nil, nil)
	return f
}

func (f *defFixture) merge(other *defFixture) *defFixture {
	for k, v := range other.contents {
		f.contents[k] = v
	}
	for k, v := range other.listings {
		f.listings[k] = v
	}
	return f
}

// defEntries is the def.Entries implementation backed by defFixture.
type defEntries struct {
	contents map[string][]byte
	listings map[string]defDirListing
}

func (f *defFixture) entries() *defEntries {
	return &defEntries{contents: f.contents, listings: f.listings}
}

func (e *defEntries) Read(path string) ([]byte, error) {
	if c, ok := e.contents[path]; ok {
		return append([]byte(nil), c...), nil
	}
	return nil, fmt.Errorf("%s does not exist", path)
}

func (e *defEntries) Files(dir string) ([]string, error) {
	l, ok := e.listings[dir]
	if !ok {
		return nil, fmt.Errorf("%s does not exist", dir)
	}
	return append([]string(nil), l.files...), nil
}

func (e *defEntries) Subdirectories(dir string) ([]string, error) {
	l, ok := e.listings[dir]
	if !ok {
		return nil, fmt.Errorf("%s does not exist", dir)
	}
	return append([]string(nil), l.subs...), nil
}

// mustParseDef runs the def pipeline over the fixture.
func mustParseDef(t interface {
	Helper()
	Fatalf(format string, args ...any)
}, entries def.Entries, app def.Application) *def.Result {
	t.Helper()
	result, err := def.Parse(entries, def.Options{Application: app})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	return result
}

// parseDef runs the def pipeline and returns the error for negative cases.
func parseDef(entries def.Entries, app def.Application) (*def.Result, error) {
	return def.Parse(entries, def.Options{Application: app})
}

// orderedJSONKeys is used by tests that need a sorted key list from DefData.
func orderedJSONKeys(result *def.Result) []string {
	keys := make([]string, 0, len(result.DefData()))
	for k := range result.DefData() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func containsAll(haystack []string, needles ...string) bool {
	set := map[string]bool{}
	for _, s := range haystack {
		set[s] = true
	}
	for _, n := range needles {
		if !set[n] {
			return false
		}
	}
	return true
}

func tokensOf(result *def.Result, key string) []string {
	var tokens []string
	switch key {
	case "cities":
		result.Cities.Range(func(k string, _ *def.City) bool { tokens = append(tokens, k); return true })
	case "countries":
		result.Countries.Range(func(k string, _ *def.Country) bool { tokens = append(tokens, k); return true })
	case "companies":
		result.Companies.Range(func(k string, _ *def.Company) bool { tokens = append(tokens, k); return true })
	case "cargoes":
		result.Cargoes.Range(func(k string, _ *def.Cargo) bool { tokens = append(tokens, k); return true })
	case "ferries":
		result.Ferries.Range(func(k string, _ *def.Ferry) bool { tokens = append(tokens, k); return true })
	case "prefabs":
		result.Prefabs.Range(func(k string, _ *def.PrefabDescription) bool { tokens = append(tokens, k); return true })
	case "models":
		result.Models.Range(func(k string, _ *def.ModelDescription) bool { tokens = append(tokens, k); return true })
	case "roadLooks":
		result.RoadLooks.Range(func(k string, _ *def.RoadLook) bool { tokens = append(tokens, k); return true })
	case "signs":
		result.Signs.Range(func(k string, _ *def.SignDescription) bool { tokens = append(tokens, k); return true })
	case "mileageTargets":
		result.MileageTargets.Range(func(k string, _ *def.MileageTarget) bool { tokens = append(tokens, k); return true })
	case "achievements":
		result.Achievements.Range(func(k string, _ *def.Achievement) bool { tokens = append(tokens, k); return true })
	case "routes":
		result.Routes.Range(func(k string, _ *def.Route) bool { tokens = append(tokens, k); return true })
	default:
		panic("unknown collection " + key)
	}
	return tokens
}

func joinTokens(tokens []string) string { return strings.Join(tokens, ",") }
