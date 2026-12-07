package supervisor

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Coverage tests for the small dependency-free helpers (api.go, config.go,
// runinfo.go). These are pure functions; every branch is exercised directly.
// ---------------------------------------------------------------------------

func TestZZCovItoaBranches(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{7, "7"},
		{42, "42"},
		{1234567890, "1234567890"},
		{-1, "-1"},
		{-42, "-42"},
		{-1234567890, "-1234567890"},
	}
	for _, c := range cases {
		if got := itoa(c.in); got != c.want {
			t.Fatalf("itoa(%d) = %q want %q", c.in, got, c.want)
		}
	}
}

func TestZZCovMergeEnv(t *testing.T) {
	base := []string{"A=1", "B=2", "PLAIN", "C=3"}
	got := mergeEnv(base, map[string]string{"B": "replaced", "D": "new"})
	want := map[string]bool{"A=1": false, "PLAIN": false, "C=3": false, "B=replaced": false, "D=new": false}
	for _, entry := range got {
		if _, ok := want[entry]; !ok {
			t.Fatalf("unexpected entry %q in %v", entry, got)
		}
		want[entry] = true
	}
	for k, seen := range want {
		if !seen {
			t.Fatalf("missing entry %q in %v", k, got)
		}
	}
	if len(got) != len(base)+1 {
		t.Fatalf("mergeEnv length %d, want %d: %v", len(got), len(base)+1, got)
	}
	// An empty map keeps the base untouched (and an empty base stays empty).
	if kept := mergeEnv(base, nil); len(kept) != len(base) {
		t.Fatalf("nil pairs changed the env: %v", kept)
	}
	if empty := mergeEnv(nil, nil); len(empty) != 0 {
		t.Fatalf("empty merge %v", empty)
	}
}

func TestZZCovIndexByte(t *testing.T) {
	if got := indexByte("A=B", '='); got != 1 {
		t.Fatalf("indexByte found = %d", got)
	}
	if got := indexByte("A=B", '='); got != 1 {
		t.Fatalf("indexByte found = %d", got)
	}
	if got := indexByte("plain", '='); got != -1 {
		t.Fatalf("no-equals index = %d", got)
	}
	if got := indexByte("", '='); got != -1 {
		t.Fatalf("empty index = %d", got)
	}
	if got := indexByte("==", '='); got != 0 {
		t.Fatalf("leading equals index = %d", got)
	}
}

func TestZZCovProgramDirs(t *testing.T) {
	if got := programDirs(""); got != nil {
		t.Fatalf("empty program dir must yield nil, got %v", got)
	}
	dirs := programDirs("/prog")
	if len(dirs) != 2 || dirs[0] != "/prog" || dirs[1] != filepath.Join("/prog", "bin") {
		t.Fatalf("program dirs %v", dirs)
	}
}

func TestZZCovExecutableSuffixOK(t *testing.T) {
	cases := []struct {
		path string
		goos string
		want bool
	}{
		{"/p/ats-co-driver.exe", "windows", true},
		{"/p/ats-co-driver", "windows", false},
		{"/p/ats-co-driver", "darwin", true},
		{"/p/ats-co-driver.exe", "darwin", false},
	}
	for _, c := range cases {
		if got := executableSuffixOK(c.path, c.goos); got != c.want {
			t.Fatalf("executableSuffixOK(%q,%q) = %v want %v", c.path, c.goos, got, c.want)
		}
	}
}

func TestZZCovLocateExecutableLayouts(t *testing.T) {
	// Root layout.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ats-co-driver"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := locateExecutable(root, "ats-co-driver", "darwin", nil)
	if err != nil || got != filepath.Join(root, "ats-co-driver") {
		t.Fatalf("root layout: %q %v", got, err)
	}
	// bin/ layout (Linux tar.gz / installed wrapper).
	binRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(binRoot, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binRoot, "bin", "ats-co-driver"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err = locateExecutable(binRoot, "ats-co-driver", "darwin", nil)
	if err != nil || got != filepath.Join(binRoot, "bin", "ats-co-driver") {
		t.Fatalf("bin layout: %q %v", got, err)
	}
	// A directory with the right name is not an executable.
	dirRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirRoot, "ats-co-driver"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locateExecutable(dirRoot, "ats-co-driver", "darwin", nil); err == nil {
		t.Fatal("directory must not count as an executable")
	}
	// The wrong-OS suffix is rejected (a stray non-.exe on Windows, or an .exe
	// on a unix host).
	exeRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(exeRoot, "ats-co-driver"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locateExecutable(exeRoot, "ats-co-driver", "windows", nil); err == nil {
		t.Fatal("a non-.exe file must not satisfy a windows lookup")
	}
	exeRoot2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(exeRoot2, "ats-co-driver.exe"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locateExecutable(exeRoot2, "ats-co-driver.exe", "darwin", nil); err == nil {
		t.Fatal("an .exe file must not satisfy a unix lookup")
	}
	// A stat error is folded into "not found".
	statErr := func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if _, err := locateExecutable(root, "ats-co-driver", "darwin", statErr); err == nil {
		t.Fatal("stat errors must be reported as not found")
	}
}

func TestZZCovServerBinaryError(t *testing.T) {
	// serverBinary resolves the product executable and can report a missing one.
	// The shared harness installs a sidecar AND the product binary, so this test
	// uses an empty program dir to reach the error branch.
	empty := t.TempDir()
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProgramDir = empty })
	if _, err := s.serverBinary(); err == nil {
		t.Fatal("missing product binary must error (the temp home holds no binary)")
	}
	// A sidecar alone must not satisfy the server binary lookup.
	if err := os.WriteFile(filepath.Join(empty, "plugin-sidecar"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := s.serverBinary(); err == nil {
		t.Fatal("sidecar alone must not satisfy the server binary lookup")
	}
	bin := filepath.Join(s.Config().ProgramDir, binaryName())
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := s.serverBinary()
	if err != nil || got != bin {
		t.Fatalf("server binary: %q %v", got, err)
	}
}

func TestZZCovBinaryNameHost(t *testing.T) {
	want := "ats-co-driver"
	if runtime.GOOS == "windows" {
		want = "ats-co-driver.exe"
	}
	if got := binaryName(); got != want {
		t.Fatalf("binaryName() = %q want %q", got, want)
	}
}

func TestZZCovWriteRunInfoWriteError(t *testing.T) {
	// A FILE where the run dir should be makes MkdirAll fail: that branch is
	// already covered by TestRunInfoUnwritable. This one covers the final
	// WriteFile error: a valid run/ directory but an unwritable run.json target
	// (a directory named run.json cannot be written over).
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "run", "run.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeRunInfo(home, RunInfo{PID: 1}); err == nil {
		t.Fatal("writing over a directory must error")
	}
}

func TestZZCovWriteSessionWithControlAndChildren(t *testing.T) {
	// writeSession records the control port and the live child pids.
	s, spawner, _, _, _ := newTestSupervisor(t, nil)
	touchSidecar(t, s.Config().ProgramDir)
	ctx := t.Context()
	if err := s.startSidecar(ctx); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(s.Config().ProgramDir, binaryName())
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.startServer(ctx); err != nil {
		t.Fatal(err)
	}
	// A live control server contributes its resolved port.
	cs, err := newControlServer(s, testListenControl, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.close()
	s.mu.Lock()
	s.control = cs
	s.mu.Unlock()
	s.writeSession()
	info, ok := readRunInfo(s.Config().Home)
	if !ok {
		t.Fatal("writeSession must persist the run record")
	}
	if info.ControlPort != cs.port() || info.ControlPort == 0 {
		t.Fatalf("control port %d (server %d)", info.ControlPort, cs.port())
	}
	if len(info.Children) != 2 || info.Children[0] == 0 || info.Children[1] == 0 {
		t.Fatalf("children %v", info.Children)
	}
	if info.ServerPort != s.Config().ServerPort || info.Version != "1.0.4" {
		t.Fatalf("run info %+v", info)
	}
	_ = spawner
}

func TestZZCovWriteSessionLogsWriteError(t *testing.T) {
	// A home whose run dir is a file makes the run record unwritable: the error
	// is logged, never fatal.
	var buf syncBuffer
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Stdout = &buf })
	home := s.Config().Home
	if err := os.WriteFile(filepath.Join(home, "run"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.writeSession()
	if !strings.Contains(buf.String(), "run record:") {
		t.Fatalf("expected a run-record log line, got %q", buf.String())
	}
}

func TestZZCovLocatePluginArtifactStatError(t *testing.T) {
	// stat errors and directory candidates fall through to not-found.
	statErr := func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if _, err := locatePluginArtifact("/prog", true, statErr); err == nil {
		t.Fatal("stat errors must be reported as not found")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "plugin", "ats_codriver.dylib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := locatePluginArtifact(dir, true, nil); err == nil {
		t.Fatal("a directory must not count as the plugin artifact")
	}
	// The linux name branch: only when the host is linux can the name be
	// observed, but the isMac=false/darwin branch is exercised on this host.
	if runtime.GOOS == "linux" {
		linuxDir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(linuxDir, "plugin"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(linuxDir, "plugin", "ats_codriver.so"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if p, err := locatePluginArtifact(linuxDir, false, nil); err != nil || !strings.HasSuffix(p, "ats_codriver.so") {
			t.Fatalf("linux artifact %q %v", p, err)
		}
	}
}
