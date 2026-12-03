package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Plugin artifact names and installation layout (REQ-PLAT-PLUG-001..003).
func (r *Runtime) PluginArtifactName() string {
	if r.IsMac() {
		return "ats_codriver.dylib"
	}
	if r.kind == KindLinux {
		return "ats_codriver.so"
	}
	return "ats_codriver.dll"
}

// PluginInstallDir returns the game plugin directory for the platform.
func (r *Runtime) PluginInstallDir(gameDir string) (string, error) {
	if !r.Supported() {
		return "", r.EnsureSupported("plugin-install-dir")
	}
	if r.IsMac() {
		return filepath.Join(gameDir, "American Truck Simulator.app", "Contents", "MacOS", "plugins"), nil
	}
	if r.kind == KindLinux {
		base := r.Getenv("XDG_DATA_HOME")
		if base == "" {
			base = filepath.Join(r.home, ".local", "share")
		}
		return filepath.Join(base, "American Truck Simulator", "plugins"), nil
	}
	return filepath.Join(gameDir, "bin", "win_x64", "plugins"), nil
}

// PluginInstallPath returns the installed artifact path.
func (r *Runtime) PluginInstallPath(gameDir string) (string, error) {
	dir, err := r.PluginInstallDir(gameDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, r.PluginArtifactName()), nil
}

// FileSHA256 returns the hex SHA-256 of a file.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// PluginUpToDate reports whether dst already matches src by SHA-256.
func PluginUpToDate(dst, src string) bool {
	a, err1 := FileSHA256(dst)
	if err1 != nil {
		return false
	}
	b, err2 := FileSHA256(src)
	return err2 == nil && a == b
}

// PluginInstallStatus values mirror the interface contract.
const (
	PluginInstalled         = "installed"
	PluginUpToDateStatus    = "up-to-date"
	PluginInstalledElevated = "installed-elevated"
	PluginBlocked           = "blocked"
	PluginFailed            = "failed"
)

// InstallPlugin copies the plugin, finalizes it on macOS and returns a status.
func (r *Runtime) InstallPlugin(gameDir, src string, log func(string, ...any)) (string, string, error) {
	if log == nil {
		log = func(string, ...any) {}
	}
	dst, err := r.PluginInstallPath(gameDir)
	if err != nil {
		return PluginFailed, err.Error(), err
	}
	if PluginUpToDate(dst, src) {
		return PluginUpToDateStatus, "already installed", nil
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return PluginFailed, err.Error(), err
	}
	if err := copyFile(src, dst); err != nil {
		return r.classifyPluginError(err, gameDir, dst, src, log)
	}
	if err := r.FinalizePluginInstall(dst, log); err != nil {
		log("codesign failed:", err)
	}
	return PluginInstalled, "installed", nil
}

func (r *Runtime) classifyPluginError(err error, gameDir, dst, src string, log func(string, ...any)) (string, string, error) {
	if errors.Is(err, fs.ErrPermission) {
		if r.IsWindows() {
			if r.tryElevatedCopy(dst, src, log) {
				return PluginInstalledElevated, "installed (with administrator permission)", nil
			}
		}
		return PluginFailed, "permission denied", err
	}
	if errors.Is(err, os.ErrExist) || strings.Contains(err.Error(), "busy") {
		return PluginBlocked, "game running", err
	}
	return PluginFailed, err.Error(), err
}

func (r *Runtime) tryElevatedCopy(dst, src string, log func(string, ...any)) bool {
	command := "Start-Process -Verb RunAs -Wait -FilePath cmd.exe -ArgumentList '/c copy /y \"" + src + "\" \"" + dst + "\""
	_, code, err := r.ex.Run("powershell.exe", "-NoProfile", "-Command", command)
	if err != nil || code != 0 {
		return false
	}
	return PluginUpToDate(dst, src)
}

// FinalizePluginInstall removes quarantine and ad-hoc signs on macOS.
func (r *Runtime) FinalizePluginInstall(dst string, log func(string, ...any)) error {
	if r.kind == KindLinux {
		return os.Chmod(dst, 0o755)
	}
	if !r.IsMac() {
		return nil
	}
	if log == nil {
		log = func(string, ...any) {}
	}
	if _, code, err := r.ex.Run("xattr", "-d", "com.apple.quarantine", dst); err != nil || code != 0 {
		log("xattr failed:", err)
	}
	if _, code, err := r.ex.Run("codesign", "-f", "-s", "-", dst); err != nil || code != 0 {
		return err
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// RememberPlugin appends dst to plugin-paths.txt (case-insensitive dedupe).
func (r *Runtime) RememberPlugin(listPath, dst string) error {
	var lines []string
	if b, err := os.ReadFile(listPath); err == nil {
		for _, ln := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
			if strings.TrimSpace(ln) != "" {
				lines = append(lines, ln)
			}
		}
	}
	for _, ln := range lines {
		if strings.EqualFold(ln, dst) {
			return nil
		}
	}
	lines = append(lines, dst)
	data := strings.Join(lines, r.PluginListNewline()) + r.PluginListNewline()
	return os.WriteFile(listPath, []byte(data), 0o644)
}

// ReadPluginPaths returns the remembered plugin destinations.
func ReadPluginPaths(listPath string) ([]string, error) {
	b, err := os.ReadFile(listPath)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, ln := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(ln) != "" {
			out = append(out, strings.TrimSpace(ln))
		}
	}
	return out, nil
}
