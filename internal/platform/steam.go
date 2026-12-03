package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ParseLibraryFoldersVDF extracts Steam library root paths from
// steamapps/libraryfolders.vdf (Valve KeyValues text). It is platform-neutral
// so it is unit-tested on all hosts; Windows wires it to the registry lookup.
func ParseLibraryFoldersVDF(text string) []string {
	re := regexp.MustCompile("\"path\"\\s+\"((?:[^\"\\\\]|\\\\.)*)\"")
	var out []string
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		p := strings.ReplaceAll(m[1], "\\\\", "\\")
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// SteamLibraryFolders reads libraryfolders.vdf under a Steam root and returns
// candidate library roots (including the Steam root itself).
func (r *Runtime) SteamLibraryFolders(steamRoot string) []string {
	roots := []string{steamRoot}
	if b, err := os.ReadFile(filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf")); err == nil {
		for _, p := range ParseLibraryFoldersVDF(string(b)) {
			roots = append(roots, p)
		}
	}
	return roots
}

// FindGameDirFromSteam checks Steam library roots for the ATS install.
func (r *Runtime) FindGameDirFromSteam(steamRoot string) (string, bool) {
	for _, lib := range r.SteamLibraryFolders(steamRoot) {
		p := filepath.Join(lib, "steamapps", "common", "American Truck Simulator")
		if r.IsAtsDir(p) {
			return p, true
		}
	}
	return "", false
}
