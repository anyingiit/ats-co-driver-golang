//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// windowsDefaultSteamLookup resolves Steam from the per-user registry and then
// scans libraryfolders.vdf. Wired into DefaultSteamLookup for Windows builds.
func windowsDefaultSteamLookup() (string, bool) {
	r := New(Config{Kind: KindWindows})
	candidates := []string{}
	if out, code, err := r.Exec().Run("reg", "query", "HKCU\\Software\\Valve\\Steam", "/v", "SteamPath"); err == nil && code == 0 {
		re := regexp.MustCompile("SteamPath\\s+REG_\\w+\\s+(.+)")
		if m := re.FindStringSubmatch(out); m != nil {
			val := strings.TrimSpace(m[1])
			val = strings.ReplaceAll(val, "/", "\\")
			candidates = append(candidates, val)
		}
	}
	if pf := os.Getenv("ProgramFiles(x86)"); pf != "" {
		candidates = append(candidates, filepath.Join(pf, "Steam"))
	}
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		candidates = append(candidates, filepath.Join(pf, "Steam"))
	}
	for _, root := range candidates {
		if dir, ok := r.FindGameDirFromSteam(root); ok {
			return dir, true
		}
	}
	return "", false
}

func init() { DefaultSteamLookup = windowsDefaultSteamLookup }
