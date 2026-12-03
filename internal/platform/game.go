package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// IsAtsDir reports whether dir looks like an ATS install for this platform.
func (r *Runtime) IsAtsDir(dir string) bool {
	if dir == "" {
		return false
	}
	if st, err := os.Stat(filepath.Join(dir, "base_map.scs")); err != nil || st.IsDir() {
		return false
	}
	if r.IsMac() {
		st, err := os.Stat(filepath.Join(dir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"))
		return err == nil && !st.IsDir()
	}
	if r.IsWindows() {
		st, err := os.Stat(filepath.Join(dir, "bin", "win_x64"))
		return err == nil && st.IsDir()
	}
	if r.kind == KindLinux {
		st, err := os.Stat(filepath.Join(dir, "bin", "linux_x64"))
		return err == nil && st.IsDir()
	}
	return false
}

// SteamGameDirGuesses returns platform-specific default install paths.
func (r *Runtime) SteamGameDirGuesses() []string {
	switch r.kind {
	case KindDarwin:
		return []string{filepath.Join(r.home, "Library", "Application Support", "Steam", "steamapps", "common", "American Truck Simulator")}
	case KindWindows:
		return []string{
			"C:\\Program Files (x86)\\Steam\\steamapps\\common\\American Truck Simulator",
			"C:\\Program Files\\Steam\\steamapps\\common\\American Truck Simulator",
		}
	case KindLinux:
		var out []string
		for _, root := range r.steamRootsLinux() {
			out = append(out, filepath.Join(root, "steamapps", "common", "American Truck Simulator"))
		}
		return out
	}
	return nil
}

// FindGameDir resolves the game dir: saved -> Steam lookup -> guesses.
// steamLookup is injected (P4 uses registry/vdf; tests supply a fake).
func (r *Runtime) FindGameDir(saved string, steamLookup func() (string, bool), log func(string, ...any)) (string, bool) {
	if log == nil {
		log = func(string, ...any) {}
	}
	if r.IsAtsDir(saved) {
		return saved, true
	}
	if steamLookup != nil {
		if dir, ok := steamLookup(); ok && r.IsAtsDir(dir) {
			return dir, true
		}
	}
	for _, guess := range r.SteamGameDirGuesses() {
		if r.IsAtsDir(guess) {
			return guess, true
		}
	}
	log("steam lookup:", "game directory not found")
	return "", false
}

// DefaultSteamLookup is a placeholder for the P4 registry/vdf lookup. It is
// wired by the launcher when a real implementation is available; P4 tests use
// injected fakes (the "steam-locate equivalence" is covered by REQ-PLAT-GAME).
var DefaultSteamLookup func() (string, bool)

// GameRunning reports whether the game process is running.
func (r *Runtime) GameRunning() bool {
	if !r.Supported() {
		return false
	}
	if r.IsMac() || r.kind == KindLinux {
		out, code, err := r.ex.Run("pgrep", "-x", "amtrucks")
		return err == nil && code == 0 && strings.TrimSpace(out) != ""
	}
	out, code, err := r.ex.Run("tasklist", "/FI", "IMAGENAME eq amtrucks.exe", "/NH")
	if err != nil || code != 0 {
		return false
	}
	return strings.Contains(strings.ToLower(out), "amtrucks.exe")
}
