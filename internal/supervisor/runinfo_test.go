package supervisor

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunInfoRoundTrip(t *testing.T) {
	home := t.TempDir()
	if _, ok := readRunInfo(home); ok {
		t.Fatal("empty home must not have a run record")
	}
	info := RunInfo{PID: 42, ControlPort: 8081, ServerPort: 8080, SidecarPort: 25555, Version: "1.0.4", Children: []int{7, 8}}
	if err := writeRunInfo(home, info); err != nil {
		t.Fatal(err)
	}
	got, ok := readRunInfo(home)
	if !ok {
		t.Fatal("run record must be readable")
	}
	if got.Schema != schemaRunInfo || got.PID != 42 || got.ControlPort != 8081 || len(got.Children) != 2 {
		t.Fatalf("run info %+v", got)
	}
	if _, err := os.Stat(runInfoPath(home)); err != nil {
		t.Fatal(err)
	}
}

func TestRunInfoEmptyHome(t *testing.T) {
	if err := writeRunInfo("", RunInfo{}); err != nil {
		t.Fatalf("empty home write must be a no-op: %v", err)
	}
	if _, ok := readRunInfo(""); ok {
		t.Fatal("empty home must not read a record")
	}
}

func TestRunInfoCorrupt(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "run"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runInfoPath(home), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := readRunInfo(home); ok {
		t.Fatal("corrupt record must not decode")
	}
}

func TestRunInfoUnwritable(t *testing.T) {
	// A file where the run dir should be makes MkdirAll fail.
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "run"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeRunInfo(home, RunInfo{}); err == nil {
		t.Fatal("unwritable run dir must error")
	}
}

func TestJanitorCleansDeadRun(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "run"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "voice"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A run record whose pid cannot be alive (pid 1 is init; use a huge pid that
	// cannot exist and a dead child list).
	info := RunInfo{PID: 1 << 30, Children: []int{1<<30 - 1}}
	if err := writeRunInfo(home, info); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(home, "run", "plugin.sock")
	part := filepath.Join(home, "voice", "voice.onnx.part")
	legacy := filepath.Join(home, "launcher.lock")
	for _, p := range []string{sock, part, legacy} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	janitor(home)
	for _, p := range []string{rrunInfoPathForTest(home), sock, part, legacy} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("janitor must remove %s", p)
		}
	}
}

// rrunInfoPathForTest is the run record path (named to avoid a typo clash).
func rrunInfoPathForTest(home string) string { return runInfoPath(home) }

func TestJanitorKeepsLiveRun(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "run"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A live supervisor pid (the test process) keeps its record.
	if err := writeRunInfo(home, RunInfo{PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	janitor(home)
	if _, ok := readRunInfo(home); !ok {
		t.Fatal("a live run record must be kept")
	}
}

func TestJanitorKeepsRunWithLiveChild(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "run"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeRunInfo(home, RunInfo{PID: 1 << 30, Children: []int{os.Getpid()}}); err != nil {
		t.Fatal(err)
	}
	janitor(home)
	if _, ok := readRunInfo(home); !ok {
		t.Fatal("a record with a live child must be kept")
	}
}

func TestJanitorEmptyHome(t *testing.T) {
	janitor("") // must not panic
}

func TestBinaryNames(t *testing.T) {
	if got := binaryNameFor("windows"); got != "ats-co-driver.exe" {
		t.Fatalf("windows binary %q", got)
	}
	if got := binaryNameFor("darwin"); got != "ats-co-driver" {
		t.Fatalf("darwin binary %q", got)
	}
	host := binaryName()
	if host == "" {
		t.Fatal("host binary name")
	}
	if runtime.GOOS == "windows" && host != "ats-co-driver.exe" {
		t.Fatalf("host binary %q", host)
	}
}

func TestSidecarBinaryNames(t *testing.T) {
	win := sidecarBinaryNames("windows")
	if len(win) != 2 || win[0] != "plugin-sidecar.exe" || win[1] != "plugin/ats-codriver-sidecar.exe" {
		t.Fatalf("windows candidates %v", win)
	}
	unix := sidecarBinaryNames("darwin")
	if len(unix) != 3 || unix[0] != "plugin-sidecar" {
		t.Fatalf("unix candidates %v", unix)
	}
}

func TestLocateSidecar(t *testing.T) {
	dir := t.TempDir()
	if _, err := locateSidecar(dir, "darwin", nil); err == nil {
		t.Fatal("missing sidecar must error")
	}
	if _, err := locateSidecar("", "darwin", nil); err == nil {
		t.Fatal("empty program dir must error")
	}
	// Portable layout: root.
	if err := os.WriteFile(filepath.Join(dir, "plugin-sidecar"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := locateSidecar(dir, "darwin", nil)
	if err != nil || !strings.HasSuffix(p, "plugin-sidecar") {
		t.Fatalf("root layout: %q %v", p, err)
	}
	// Installer layout: plugin/ats-codriver-sidecar.
	dir2 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir2, "plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir2, "plugin", "ats-codriver-sidecar"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err = locateSidecar(dir2, "darwin", nil)
	if err != nil || !strings.HasSuffix(p, filepath.Join("plugin", "ats-codriver-sidecar")) {
		t.Fatalf("installer layout: %q %v", p, err)
	}
	// A directory with the sidecar name is not an executable.
	dir3 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir3, "plugin-sidecar"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locateSidecar(dir3, "darwin", nil); err == nil {
		t.Fatal("directory must not count as a sidecar")
	}
	// Windows layout.
	dir4 := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir4, "plugin-sidecar.exe"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if p, err := locateSidecar(dir4, "windows", nil); err != nil || !strings.HasSuffix(p, ".exe") {
		t.Fatalf("windows layout: %q %v", p, err)
	}
}

func TestLocatePluginArtifact(t *testing.T) {
	dir := t.TempDir()
	if _, err := locatePluginArtifact(dir, true, nil); err == nil {
		t.Fatal("missing artifact must error")
	}
	pluginDir := filepath.Join(dir, "plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "ats_codriver.dylib"), []byte("dylib"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := locatePluginArtifact(dir, true, nil)
	if err != nil || !strings.HasSuffix(p, "ats_codriver.dylib") {
		t.Fatalf("dylib: %q %v", p, err)
	}
	// The .app bundle layout (Contents/MacOS -> ../Resources/plugin).
	bundleMac := filepath.Join(dir, "ATS Co-Driver.app", "Contents", "MacOS")
	if err := os.MkdirAll(bundleMac, 0o755); err != nil {
		t.Fatal(err)
	}
	resources := filepath.Join(dir, "ATS Co-Driver.app", "Contents", "Resources", "plugin")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "ats_codriver.dylib"), []byte("dylib"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, err := locatePluginArtifact(bundleMac, true, nil); err != nil || !strings.Contains(p, "Resources") {
		t.Fatalf("bundle layout: %q %v", p, err)
	}
}

func TestLocatePluginArtifactOtherKinds(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "ats_codriver.dll"
	if runtime.GOOS == "linux" {
		name = "ats_codriver.so"
	}
	if err := os.WriteFile(filepath.Join(pluginDir, name), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := locatePluginArtifact(dir, false, nil); err != nil {
		t.Fatalf("non-mac artifact: %v", err)
	}
}

func TestParseSidecarSeq(t *testing.T) {
	cases := []struct {
		name string
		body string
		want uint64
		ok   bool
	}{
		{"seq", `{"seq":7}`, 7, true},
		{"zero", `{"seq":0}`, 0, true},
		{"extra fields", `{"received":3,"seq":42,"payload_bytes":9}`, 42, true},
		{"missing", `{"received":3}`, 0, false},
		{"bad type", `{"seq":"x"}`, 0, false},
		{"not json", `nope`, 0, false},
		{"empty", ``, 0, false},
		{"negative", `{"seq":-1}`, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := parseSidecarSeq([]byte(c.body))
			if got != c.want || ok != c.ok {
				t.Fatalf("parseSidecarSeq(%q) = %d,%v want %d,%v", c.body, got, ok, c.want, c.ok)
			}
		})
	}
}

func TestSidecarPathCandidates(t *testing.T) {
	got := sidecarPathCandidates("/prog")
	if len(got) == 0 || !strings.HasPrefix(got[0], "/prog") {
		t.Fatalf("candidates %v", got)
	}
}

func TestSleepCtx(t *testing.T) {
	if err := sleepCtx(t.Context(), time.Millisecond); err != nil {
		t.Fatalf("short sleep: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := sleepCtx(ctx, time.Hour); err == nil {
		t.Fatal("cancelled sleep must error")
	}
}

func TestExitAndProbeText(t *testing.T) {
	if got := exitText(nil); got != "exit 0" {
		t.Fatalf("nil exit %q", got)
	}
	if got := exitText(errors.New("boom")); got != "boom" {
		t.Fatalf("exit text %q", got)
	}
	if got := probeText(errors.New("dial"), 0); got != "dial" {
		t.Fatalf("probe error text %q", got)
	}
	if got := probeText(nil, 503); got != "HTTP 503" {
		t.Fatalf("probe status text %q", got)
	}
}

func TestRestartDelay(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.RestartBase = DefaultRestartBase
		c.RestartMax = DefaultRestartMax
	})
	want := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 8 * time.Second}
	for i, w := range want {
		if got := s.restartDelay(i + 1); got != w {
			t.Fatalf("delay(%d) = %v want %v", i+1, got, w)
		}
	}
	if got := s.restartDelay(0); got != DefaultRestartBase {
		t.Fatalf("delay(0) = %v", got)
	}
}

func TestShutdownTimeout(t *testing.T) {
	if got := shutdownTimeout(0); got != 2*DefaultShutdownGrace+time.Second {
		t.Fatalf("default budget %v", got)
	}
	if got := shutdownTimeout(time.Second); got != 3*time.Second {
		t.Fatalf("custom budget %v", got)
	}
}

func TestLogAndOutputFallbacks(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.cfg.Stdout = nil
	s.logf("silent %d", 1) // must not panic with a nil writer
	if s.stdout() == nil || s.stdout() != io.Discard {
		t.Fatal("stdout fallback")
	}
}
