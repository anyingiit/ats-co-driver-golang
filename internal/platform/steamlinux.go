package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// steamRootsLinux returns Steam root candidates in REQ-PLAT order (dedup).
func (r *Runtime) steamRootsLinux() []string {
	home := r.home
	candidates := []string{
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".steam", "steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".steam", "root"),
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".steam", "root"),
		filepath.Join(home, ".steam", "debian-installation"),
	}
	snap := r.Getenv("SNAP_USER_DATA")
	if snap == "" {
		snap = filepath.Join(home, "snap")
	}
	candidates = append(candidates,
		filepath.Join(snap, "steam", "common", ".local", "share", "Steam"),
		filepath.Join(snap, "steam", "common", ".steam", "steam"),
		filepath.Join(snap, "steam", "common", ".steam", "root"))
	seen := map[string]bool{}
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// ParseSteamLibraryFolders extracts path values from libraryfolders.vdf.
func ParseSteamLibraryFolders(vdf string) []string {
	q := string([]byte{34})
	prefix := q + "path" + q
	var out []string
	for _, line := range strings.Split(vdf, string([]byte{10})) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToLower(line), prefix) {
			continue
		}
		parts := strings.Split(line, q)
		if len(parts) >= 4 {
			p := strings.TrimSpace(parts[3])
			p = strings.ReplaceAll(p, string([]byte{92, 92}), string([]byte{92}))
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

// SteamLibraryFoldersLinux parses libraryfolders.vdf under every Steam root and
// returns existing steamapps directories (REQ-PLAT Steam Linux discovery).
func (r *Runtime) SteamLibraryFoldersLinux() []string {
	seen := map[string]bool{}
	var out []string
	for _, root := range r.steamRootsLinux() {
		data, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, p := range ParseSteamLibraryFolders(string(data)) {
			lib := filepath.Join(p, "steamapps")
			if seen[lib] {
				continue
			}
			seen[lib] = true
			if st, err := os.Stat(lib); err == nil && st.IsDir() {
				out = append(out, lib)
			}
		}
	}
	return out
}

// FindGameDirLinux resolves the game via Steam libraryfolders.vdf.
func (r *Runtime) FindGameDirLinux(saved string, log func(string, ...any)) (string, bool) {
	if log == nil {
		log = func(string, ...any) {}
	}
	if r.IsAtsDir(saved) {
		return saved, true
	}
	for _, lib := range r.SteamLibraryFoldersLinux() {
		dir := filepath.Join(lib, "common", "American Truck Simulator")
		if r.IsAtsDir(dir) {
			return dir, true
		}
	}
	for _, guess := range r.SteamGameDirGuesses() {
		if r.IsAtsDir(guess) {
			return guess, true
		}
	}
	log("steam linux lookup:", "game directory not found")
	return "", false
}
