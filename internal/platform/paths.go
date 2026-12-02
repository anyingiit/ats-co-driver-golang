package platform

import (
	"path/filepath"
	"regexp"
	"strings"
)

// UserDataDir resolves the Co-Driver user data root. CODRIVER_HOME wins.
func (r *Runtime) UserDataDir() (string, error) {
	if v := r.Getenv("CODRIVER_HOME"); v != "" {
		return v, nil
	}
	if !r.Supported() {
		return "", r.EnsureSupported("user-data-dir")
	}
	switch r.kind {
	case KindDarwin:
		return filepath.Join(r.home, "Library", "Application Support", "ATS Co-Driver"), nil
	case KindWindows:
		base := r.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(r.home, "AppData", "Local")
		}
		return filepath.Join(base, "ATS Co-Driver"), nil
	}
	return "", fmtUnsupported("user-data-dir", r.kind)
}

// DocumentsDir resolves the user's Documents folder. Windows uses the
// registry "Personal" value, expanding %VAR% references, then falls back.
func (r *Runtime) DocumentsDir() (string, error) {
	if !r.IsWindows() {
		if !r.Supported() {
			return "", r.EnsureSupported("documents-dir")
		}
		return filepath.Join(r.home, "Documents"), nil
	}
	if out, code, err := r.ex.Run("reg", "query",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\User Shell Folders",
		"/v", "Personal"); err == nil && code == 0 {
		re := regexp.MustCompile("Personal\\s+REG_\\w+\\s+(.+)")
		if m := re.FindStringSubmatch(out); m != nil {
			val := strings.TrimSpace(m[1])
			val = regexp.MustCompile("%([^%]+)%").ReplaceAllStringFunc(val, func(s string) string {
				name := strings.Trim(s, "%")
				return r.Getenv(name)
			})
			if val != "" {
				return val, nil
			}
		}
	}
	return filepath.Join(r.home, "Documents"), nil
}

// DefaultGameDocs resolves the game's own user-data folder.
func (r *Runtime) DefaultGameDocs() (string, error) {
	if !r.Supported() {
		return "", r.EnsureSupported("game-docs")
	}
	if r.IsMac() {
		return filepath.Join(r.home, "Library", "Application Support", "American Truck Simulator"), nil
	}
	docs, err := r.DocumentsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(docs, "American Truck Simulator"), nil
}

func fmtUnsupported(cap string, k Kind) error {
	return &unsupportedError{capability: cap, kind: k}
}

type unsupportedError struct {
	capability string
	kind       Kind
}

func (e *unsupportedError) Error() string {
	return "platform: " + e.capability + " unsupported on " + string(e.kind)
}

// NewlineForPluginList returns the plugin-paths separator for the platform.
func (r *Runtime) PluginListNewline() string {
	if r.IsWindows() {
		return "\r\n"
	}
	return "\n"
}
