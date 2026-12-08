package supervisor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"ats-co-driver/internal/sys"
)

// RunInfo is the <home>/run/run.json record written by a running supervisor.
// The janitor uses it on the next start to clean leftovers, and a second
// launch uses ControlPort to focus the running instance.
type RunInfo struct {
	Schema      string `json:"schema"`
	PID         int    `json:"pid"`
	ControlPort int    `json:"controlPort"`
	ServerPort  int    `json:"serverPort"`
	SidecarPort int    `json:"sidecarPort"`
	Version     string `json:"version"`
	StartedAt   string `json:"startedAt"`
	// Children records the child pids so the janitor can identify leftovers.
	Children []int `json:"children"`
}

const schemaRunInfo = "codriver/run/v1"

// runInfoPath is the run-record path under the user-data home.
func runInfoPath(home string) string { return filepath.Join(home, "run", "run.json") }

// writeRunInfo persists the run record (best effort: it is diagnostic state).
func writeRunInfo(home string, info RunInfo) error {
	if home == "" {
		return nil
	}
	info.Schema = schemaRunInfo
	if err := os.MkdirAll(filepath.Join(home, "run"), 0o755); err != nil {
		return err
	}
	b, err := marshalRunInfo(info)
	if err != nil {
		return err
	}
	return os.WriteFile(runInfoPath(home), append(b, '\n'), 0o644)
}

// readRunInfo reads the run record; missing/corrupt returns false.
func readRunInfo(home string) (RunInfo, bool) {
	if home == "" {
		return RunInfo{}, false
	}
	b, err := os.ReadFile(runInfoPath(home))
	if err != nil {
		return RunInfo{}, false
	}
	var info RunInfo
	if err := json.Unmarshal(b, &info); err != nil {
		return RunInfo{}, false
	}
	return info, true
}

// janitor cleans leftovers of an unclean exit after the lock was acquired.
//
// It only removes files this product owns and only when no live process claims
// them: a stale run record whose pids are dead is removed, the IPC socket file
// and partial downloads are unlinked. It never kills a process it cannot prove
// is ours.
func janitor(home string) {
	if home == "" {
		return
	}
	if info, ok := readRunInfo(home); ok {
		ownerAlive := info.PID > 0 && sys.PIDAlive(info.PID)
		childAlive := false
		for _, pid := range info.Children {
			if pid > 0 && sys.PIDAlive(pid) {
				childAlive = true
				break
			}
		}
		// Keep the record whenever any recorded process is still alive; only a
		// record whose whole tree is gone is a leftover of an unclean exit.
		if !ownerAlive && !childAlive {
			_ = os.Remove(runInfoPath(home))
		}
	}
	// The supervisor owns the lock, so any IPC socket under run/ is a leftover
	// of a dead process; the sidecar recreates it on start.
	_ = os.Remove(filepath.Join(home, "run", "plugin.sock"))
	// Partial downloads (voice assets) never survive a clean exit.
	if matches, err := filepath.Glob(filepath.Join(home, "voice", "*.part")); err == nil {
		for _, p := range matches {
			_ = os.Remove(p)
		}
	}
	// The legacy launcher lock is superseded by run/supervisor.lock; remove a
	// stale one so an upgrade does not leave a misleading file behind.
	_ = os.Remove(filepath.Join(home, "launcher.lock"))
}

// hostGOOS is the test seam over runtime.GOOS used by the executable-name and
// plugin-artifact lookups.
var hostGOOS = func() string { return runtime.GOOS }

// marshalRunInfo is the test seam over the run-record JSON encoder.
var marshalRunInfo = func(info RunInfo) ([]byte, error) { return json.MarshalIndent(info, "", "  ") }

// binaryName is the product executable name for the host (ats-co-driver[.exe]).
func binaryName() string { return binaryNameFor(hostGOOS()) }

// binaryNameFor returns the product executable name for a GOOS value.
func binaryNameFor(goos string) string {
	if goos == "windows" {
		return "ats-co-driver.exe"
	}
	return "ats-co-driver"
}

// sidecarBinaryNames are the candidate sidecar file names across packaging
// layouts (Windows installer vs portable root, macOS/Linux libexec, dev bin/).
func sidecarBinaryNames(goos string) []string {
	if goos == "windows" {
		return []string{"plugin-sidecar.exe", "plugin/ats-codriver-sidecar.exe"}
	}
	return []string{"plugin-sidecar", "plugin/ats-codriver-sidecar", "ats-codriver-sidecar"}
}

// programDirs are the directories that hold the product binaries for one
// ProgramDir: the directory itself (Homebrew libexec, portable Windows root,
// developer bin/) and its bin/ subdirectory (the Linux tar.gz and installed
// wrapper layout).
func programDirs(programDir string) []string {
	if programDir == "" {
		return nil
	}
	return []string{programDir, filepath.Join(programDir, "bin")}
}

// locateExecutable resolves one product executable across packaging layouts.
func locateExecutable(programDir, name, goos string, stat func(string) (os.FileInfo, error)) (string, error) {
	if stat == nil {
		stat = os.Stat
	}
	var tried []string
	for _, dir := range programDirs(programDir) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if st, err := stat(p); err == nil && !st.IsDir() && executableSuffixOK(p, goos) {
			return p, nil
		}
		tried = append(tried, p)
	}
	return "", errors.New("supervisor: " + name + " not found (looked for " + strings.Join(tried, ", ") + ")")
}

// executableSuffixOK rejects an executable name that belongs to another OS
// (a stray ats-co-driver next to ats-co-driver.exe must not win on Windows).
func executableSuffixOK(path, goos string) bool {
	hasExe := strings.HasSuffix(path, ".exe")
	return hasExe == (goos == "windows")
}

// locateSidecar resolves the sidecar executable for programDir, trying every
// packaging layout (ADR-037 problem #4 in the startup-chain review).
func locateSidecar(programDir, goos string, stat func(string) (os.FileInfo, error)) (string, error) {
	if programDir == "" {
		return "", errors.New("supervisor: no program dir")
	}
	var tried []string
	for _, name := range sidecarBinaryNames(goos) {
		p, err := locateExecutable(programDir, name, goos, stat)
		if err == nil {
			return p, nil
		}
		tried = append(tried, filepath.Join(programDir, filepath.FromSlash(name)))
	}
	return "", errors.New("supervisor: plugin sidecar not found (looked for " + strings.Join(tried, ", ") + ")")
}

// locatePluginArtifact resolves the game plugin artifact for the host kind.
// The macOS/Homebrew layout keeps it under <libexec>/plugin while the .app
// layout used Contents/Resources/plugin: both are tried.
func locatePluginArtifact(programDir string, isMac bool, stat func(string) (os.FileInfo, error)) (string, error) {
	if stat == nil {
		stat = os.Stat
	}
	name := "ats_codriver.dll"
	switch {
	case isMac:
		name = "ats_codriver.dylib"
	case hostGOOS() == "linux":
		name = "ats_codriver.so"
	}
	// Every layout this project actually ships (ADR-037), in priority order:
	//
	//   <dir>/plugin/                       Homebrew libexec, Windows portable, `make build`
	//   <dir>/bin/plugin/                   a packaged tree run through bin/ (tar.gz / .app-adjacent)
	//   <dir>/../plugin/                    the Linux tar.gz and `make build` run as bin/ats-co-driver
	//   <dir>/../Resources/plugin/          the macOS .app bundle (Contents/MacOS -> Contents/Resources)
	//
	// A bare binary built by `make build` therefore works whether it is started as
	// bin/ats-co-driver or from inside the .app, without copying anything by hand.
	candidates := []string{
		filepath.Join(programDir, "plugin", name),
		filepath.Join(programDir, "bin", "plugin", name),
		filepath.Join(programDir, "..", "plugin", name),
		filepath.Join(programDir, "..", "Resources", "plugin", name),
	}
	var tried []string
	for _, p := range candidates {
		if st, err := stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
		tried = append(tried, filepath.Clean(p))
	}
	return "", errors.New("supervisor: plugin artifact " + name + " not found (looked for " +
		strings.Join(tried, ", ") + ")")
}

// parseSidecarSeq extracts the telemetry sequence counter from the sidecar
// /stats document. Missing/unparsable seq returns ok=false.
func parseSidecarSeq(body []byte) (uint64, bool) {
	if len(body) == 0 {
		return 0, false
	}
	// Decode only the seq field to tolerate any future /stats additions.
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil {
		return 0, false
	}
	raw, ok := doc["seq"]
	if !ok {
		return 0, false
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false
	}
	v, err := strconv.ParseUint(n.String(), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
