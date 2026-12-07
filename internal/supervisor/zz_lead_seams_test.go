package supervisor

// Coverage hardening for the last unreachable-by-construction branches, reached
// through the package seams added for them (ADR-037):
//
//   - writeRunInfo's JSON marshal error (marshalRunInfo seam),
//   - binaryName / locatePluginArtifact's Windows and Linux branches (hostGOOS
//     seam, so the executable naming is proven for every platform on every host),
//   - ExecSpawner.killOnCloseJob's factory error (newKillOnCloseJob seam).
//
// These are the only branches behind seams that production cannot reach on a
// given host; everything else is covered through real behaviour.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

func TestWriteRunInfoMarshalError(t *testing.T) {
	old := marshalRunInfo
	marshalRunInfo = func(RunInfo) ([]byte, error) { return nil, errors.New("marshal failed") }
	t.Cleanup(func() { marshalRunInfo = old })
	err := writeRunInfo(t.TempDir(), RunInfo{PID: 1})
	if err == nil || !strings.Contains(err.Error(), "marshal failed") {
		t.Fatalf("want the marshal error, got %v", err)
	}
}

func TestBinaryNameByHostGOOS(t *testing.T) {
	old := hostGOOS
	t.Cleanup(func() { hostGOOS = old })
	for goos, want := range map[string]string{"windows": "ats-co-driver.exe", "darwin": "ats-co-driver", "linux": "ats-co-driver"} {
		hostGOOS = func() string { return goos }
		if got := binaryName(); got != want {
			t.Fatalf("binaryName for %s = %q want %q", goos, got, want)
		}
	}
}

func TestLocatePluginArtifactHostKinds(t *testing.T) {
	old := hostGOOS
	t.Cleanup(func() { hostGOOS = old })

	// Windows: the DLL lives under <ProgramDir>/plugin.
	winDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(winDir, "plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(winDir, "plugin", "ats_codriver.dll"), []byte("dll"), 0o644); err != nil {
		t.Fatal(err)
	}
	hostGOOS = func() string { return "windows" }
	if p, err := locatePluginArtifact(winDir, false, nil); err != nil || !strings.HasSuffix(p, ".dll") {
		t.Fatalf("windows artifact: %q %v", p, err)
	}

	// Linux: the .so is resolved through the host kind branch.
	linuxDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(linuxDir, "plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linuxDir, "plugin", "ats_codriver.so"), []byte("so"), 0o644); err != nil {
		t.Fatal(err)
	}
	hostGOOS = func() string { return "linux" }
	if p, err := locatePluginArtifact(linuxDir, false, nil); err != nil || !strings.HasSuffix(p, ".so") {
		t.Fatalf("linux artifact: %q %v", p, err)
	}

	// A directory at the artifact path is not an installation.
	dirInPlace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirInPlace, "plugin", "ats_codriver.dll"), 0o755); err != nil {
		t.Fatal(err)
	}
	hostGOOS = func() string { return "windows" }
	if _, err := locatePluginArtifact(dirInPlace, false, nil); err == nil {
		t.Fatal("a directory must not count as the plugin artifact")
	}
}

func TestKillOnCloseJobFactoryError(t *testing.T) {
	old := newKillOnCloseJob
	newKillOnCloseJob = func() (sys.KillOnCloseJob, error) { return nil, errors.New("job unavailable") }
	t.Cleanup(func() { newKillOnCloseJob = old })
	spawner := NewExecSpawner(nil, nil)
	job, err := spawner.killOnCloseJob()
	if err == nil || job != nil {
		t.Fatalf("factory error must surface, got job=%v err=%v", job, err)
	}
	if !strings.Contains(err.Error(), "job unavailable") {
		t.Fatalf("error %v", err)
	}
}

// TestControlServeContextCancelCloses covers the serve() watcher's context arm:
// a cancelled supervisor context must close the control listener itself, not
// wait for the process to die.
func TestControlServeContextCancelCloses(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	cs, err := newControlServer(s, testListenControl, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan struct{})
	go func() {
		cs.serve(ctx)
		close(served)
	}()
	cancel()
	select {
	case <-served:
	case <-time.After(2 * time.Second):
		t.Fatal("serve must return once its context is cancelled")
	}
	// cleanup is idempotent with the watcher's close.
	cs.close()
}

// TestWatchExitDropsEventWhenContextCancelled covers the inner select of
// watchExit: when the exit event cannot be delivered (nobody is reading out) and
// the context is cancelled, the watcher must drop it instead of blocking
// forever.
func TestWatchExitDropsEventWhenContextCancelled(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	child := newFakeChild(31)
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role: roleServer, proc: child, state: ChildRunning,
		exitCh: make(chan error, 1), gen: 1,
	}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	// Unbuffered and never read: delivery must block, then give up on cancel.
	out := make(chan exitEvent)
	done := make(chan struct{})
	go func() {
		s.watchExit(ctx, roleServer, out)
		close(done)
	}()
	// Let the watcher block on the child's exit, then release it and cancel while
	// it is stuck trying to deliver the event.
	time.Sleep(20 * time.Millisecond)
	child.exit(errors.New("boom"))
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watchExit must not block forever on an undeliverable event")
	}
}

// TestPreflightMissingPluginArtifact covers the installation check: a ProgramDir
// that ships the binary and sidecar but no game plugin must fail preflight with
// the artifact name, before anything is spawned.
func TestPreflightMissingPluginArtifact(t *testing.T) {
	home := t.TempDir()
	prog := t.TempDir()
	touchProduct(t, prog)
	touchSidecar(t, prog) // sidecar present, plugin/ absent
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.Home = home
		c.ProgramDir = prog
		c.SkipPrepare = false
		c.NoPlugin = false
	})
	err := s.preflight()
	if err == nil || !strings.Contains(err.Error(), "plugin artifact") {
		t.Fatalf("want the plugin-artifact error, got %v", err)
	}
	// With the artifact in place (or with the plugin step disabled) preflight
	// passes.
	touchPluginArtifact(t, prog)
	if err := s.preflight(); err != nil {
		t.Fatalf("preflight with the artifact: %v", err)
	}
	s.cleanup()
}

// TestLocatePluginArtifactEveryShippedLayout covers the four layouts this project
// actually produces, because a bare binary started from any of them must find
// the game plugin without the user copying files around.
func TestLocatePluginArtifactEveryShippedLayout(t *testing.T) {
	old := hostGOOS
	t.Cleanup(func() { hostGOOS = old })
	hostGOOS = func() string { return "linux" }

	// Each case builds a throwaway tree and returns the directory the binary would
	// live in (i.e. what defaultProgramDir resolves to).
	cases := []struct {
		name       string
		programDir func(root string) string
		pluginPath func(root string) string
	}{
		{
			// Homebrew libexec / Windows portable / `make build` root layout.
			name:       "program root",
			programDir: func(root string) string { return root },
			pluginPath: func(root string) string { return filepath.Join(root, "plugin", "ats_codriver.so") },
		},
		{
			// A packaged tree whose binary sits in bin/ and plugin/ next to it.
			name:       "bin subdirectory",
			programDir: func(root string) string { return filepath.Join(root, "bin") },
			pluginPath: func(root string) string { return filepath.Join(root, "bin", "plugin", "ats_codriver.so") },
		},
		{
			// THE BUG THIS FIXED: `make build` + ./bin/ats-co-driver, and the Linux
			// tar.gz run through bin/ats-co-driver, keep plugin/ one level up.
			name:       "sibling plugin next to bin",
			programDir: func(root string) string { return filepath.Join(root, "bin") },
			pluginPath: func(root string) string { return filepath.Join(root, "plugin", "ats_codriver.so") },
		},
		{
			// The macOS .app bundle: Contents/MacOS/binary -> Contents/Resources/plugin.
			name:       "mac app bundle",
			programDir: func(root string) string { return filepath.Join(root, "Contents", "MacOS") },
			pluginPath: func(root string) string {
				return filepath.Join(root, "Contents", "Resources", "plugin", "ats_codriver.so")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			plugin := tc.pluginPath(root)
			if err := os.MkdirAll(filepath.Dir(plugin), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(plugin, []byte("shim"), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := locatePluginArtifact(tc.programDir(root), false, nil)
			if err != nil {
				t.Fatalf("layout %q must resolve: %v", tc.name, err)
			}
			if filepath.Clean(got) != filepath.Clean(plugin) {
				t.Fatalf("layout %q resolved %q, want %q", tc.name, got, plugin)
			}
		})
	}
}

// TestLocatePluginArtifactErrorNamesEveryPath keeps the failure actionable: the
// message must list every candidate so a user can see where it looked.
func TestLocatePluginArtifactErrorNamesEveryPath(t *testing.T) {
	old := hostGOOS
	t.Cleanup(func() { hostGOOS = old })
	hostGOOS = func() string { return "linux" }
	_, err := locatePluginArtifact(t.TempDir(), false, nil)
	if err == nil {
		t.Fatal("a tree without the plugin must fail")
	}
	msg := err.Error()
	for _, want := range []string{"plugin/ats_codriver.so", filepath.Join("bin", "plugin"), filepath.Join("Resources", "plugin")} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error must mention %q, got: %v", want, err)
		}
	}
}

// TestServerChildEnvCarriesMapPaths guards the dashboard map wiring: the frozen
// CLI only parses flags before the subcommand, so the sprite/tile/map dirs must
// travel in the environment. Without them /sprites 404s and the map renders
// without icons (the first supervisor build shipped exactly that).
func TestServerChildEnvCarriesMapPaths(t *testing.T) {
	home := t.TempDir()
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.Home = home
		c.ServerPort = 9099
		c.PluginWS = "ws://127.0.0.1:25555/ws"
		c.GameDocs = "/docs"
		c.WebDir = "/web"
		c.MapLibreDir = "/maplibre"
	})
	env := strings.Join(s.serverChildEnv(), " ")
	wants := []string{
		"CODRIVER_PORT=9099",
		"CODRIVER_PLUGIN_WS=ws://127.0.0.1:25555/ws",
		"CODRIVER_GAME_DOCS=/docs",
		"CODRIVER_SPRITE_DIR=" + filepath.Join(home, "map", "sprites"),
		"CODRIVER_TILE_DIR=" + filepath.Join(home, "map", "gen"),
		"CODRIVER_MAP_DIR=" + filepath.Join(home, "map", "parser"),
		"CODRIVER_GRAPH_DIR=" + filepath.Join(home, "map", "gen"),
		"CODRIVER_DATA_DIR=" + home,
		"CODRIVER_WEB_DIR=/web",
		"CODRIVER_MAPLIBRE_DIR=/maplibre",
		"CODRIVER_LIFELINE=1",
	}
	for _, w := range wants {
		if !strings.Contains(env, w) {
			t.Fatalf("server child env missing %q\nhave: %s", w, env)
		}
	}
}

func TestMapPathWithoutHome(t *testing.T) {
	// A serve-only supervisor has no home: map paths stay empty so the child
	// falls back to its own defaults instead of inheriting "map/sprites".
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Home = "" })
	if got := s.mapPath("sprites"); got != "" {
		t.Fatalf("no home must yield no path, got %q", got)
	}
	if got := s.mapPath(""); got != "" {
		t.Fatalf("empty sub must yield no path, got %q", got)
	}
	// With a home the joins are rooted under it.
	s2, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Home = "/data" })
	if got := s2.mapPath("sprites"); got != filepath.Join("/data", "map", "sprites") {
		t.Fatalf("mapPath = %q", got)
	}
}
