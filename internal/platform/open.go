package platform

import (
	"errors"
	"path/filepath"
)

// OpenBrowser opens url in the default browser (REQ-PLAT-OPEN-001).
func (r *Runtime) OpenBrowser(url string) error {
	if r.Getenv("CODRIVER_NO_BROWSER") != "" {
		return nil
	}
	if !r.Supported() {
		return r.EnsureSupported("open-browser")
	}
	if r.IsMac() {
		_, _, err := r.ex.Run("open", url)
		return err
	}
	if r.kind == KindLinux {
		_, _, err := r.ex.Run("xdg-open", url)
		return err
	}
	_, _, err := r.ex.Run("cmd.exe", "/c", "start", "", url)
	return err
}

// OpenFolder opens dir in the platform file manager (REQ-PLAT-OPEN-002).
func (r *Runtime) OpenFolder(dir string) error {
	if !r.Supported() {
		return r.EnsureSupported("open-folder")
	}
	if r.IsMac() {
		_, _, err := r.ex.Run("open", dir)
		return err
	}
	_, _, err := r.ex.Run("explorer.exe", dir)
	return err
}

// OpenBrowserPlan returns argv for the platform browser command (test seam).
func (r *Runtime) OpenBrowserPlan(url string) ([]string, error) {
	if r.Getenv("CODRIVER_NO_BROWSER") != "" {
		return nil, nil
	}
	if !r.Supported() {
		return nil, r.EnsureSupported("open-browser")
	}
	if r.IsMac() {
		return []string{"open", url}, nil
	}
	if r.kind == KindLinux {
		return []string{"xdg-open", url}, nil
	}
	return []string{"cmd.exe", "/c", "start", "", url}, nil
}

// OpenFolderPlan returns argv for the platform folder command (test seam).
func (r *Runtime) OpenFolderPlan(dir string) ([]string, error) {
	if !r.Supported() {
		return nil, r.EnsureSupported("open-folder")
	}
	if r.IsMac() {
		return []string{"open", dir}, nil
	}
	if r.kind == KindLinux {
		return []string{"xdg-open", dir}, nil
	}
	return []string{"explorer.exe", dir}, nil
}

// ErrNoBrowserCommand indicates a platform without a browser command.
var ErrNoBrowserCommand = errors.New("platform: no browser command")

// Piper helpers.

// PiperExePath returns the Piper executable path (env override wins).
func (r *Runtime) PiperExePath(programDir string) string {
	if p := r.Getenv("CODRIVER_PIPER_EXE"); p != "" {
		return p
	}
	name := "piper"
	if r.IsWindows() {
		name = "piper.exe"
	}
	return filepath.Join(programDir, "piper", name)
}

// Piper models/protocol helpers live in tts.go.
