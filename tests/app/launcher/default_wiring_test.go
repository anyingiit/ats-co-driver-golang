package launcher_test

// P5-GAP2 wiring tests: NewDefaultLauncher assembly drives the real five-step
// first-run flow (game -> plugin -> map -> voice -> 1800 ms handoff) with fake
// platform Runtime / tools exec / voice HTTP / server spawner, plus the real
// embedded setup.html + icon.svg assets.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/assets"
	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/platform"
)

// ---------------------------------------------------------------- fixtures

func makeSteamGame(t *testing.T, runtimeHome string) string {
	t.Helper()
	dir := filepath.Join(runtimeHome, "Library", "Application Support", "Steam", "steamapps", "common", "American Truck Simulator")
	writeFile(t, filepath.Join(dir, "base_map.scs"), "scs")
	writeFile(t, filepath.Join(dir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "bin")
	return dir
}

func makeStandaloneAtsDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "American Truck Simulator")
	writeFile(t, filepath.Join(dir, "base_map.scs"), "scs")
	writeFile(t, filepath.Join(dir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "bin")
	return dir
}

func makeControlsDocs(t *testing.T) string {
	t.Helper()
	docs := t.TempDir()
	writeFile(t, filepath.Join(docs, "profiles", "default", "controls.sii"),
		"SiiNunit\n{\n\"mix engine `keyboard.e`\"\n}\n")
	return docs
}

func makePluginSource(t *testing.T, programDir string) {
	t.Helper()
	writeFile(t, filepath.Join(programDir, "plugin", "ats_codriver.dylib"), "plugin-bytes")
}

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

// voiceRoundTripper answers the Piper voice URLs without network access.
type voiceRoundTripper struct{}

func (voiceRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	body := "voice-bytes"
	if strings.HasSuffix(r.URL.Path, ".json") {
		body = "{}"
	}
	return &http.Response{
		StatusCode:    200,
		Status:        "200 OK",
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Header:        make(http.Header),
		Request:       r,
	}, nil
}

// fakeMapTools emulates "tools parser" / "tools generator <cmd>" outputs.
func fakeMapTools(calls *int, failFirst bool) func(context.Context, []string, string) (int, error) {
	var mu sync.Mutex
	return func(_ context.Context, argv []string, logPath string) (int, error) {
		if len(argv) < 3 {
			return 2, fmt.Errorf("unexpected argv: %v", argv)
		}
		mu.Lock()
		*calls++
		n := *calls
		mu.Unlock()
		if failFirst && n == 1 {
			_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
			_ = os.WriteFile(logPath, []byte("working\nFATAL ERROR: heap out of memory\n"), 0o644)
			return 134, errors.New("exit status 134")
		}
		tool := argv[1]
		if tool == "parser" {
			_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
			_ = os.WriteFile(logPath, []byte("parser ok\n"), 0o644)
			return 0, nil
		}
		args := argv[2:]
		out := ""
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "-o" {
				out = args[i+1]
			}
		}
		switch args[0] {
		case "graph":
			_ = os.MkdirAll(out, 0o755)
			_ = os.WriteFile(filepath.Join(out, "usa-graph.json"), []byte("{}"), 0o644)
		case "map":
			_ = os.MkdirAll(out, 0o755)
			_ = os.WriteFile(filepath.Join(out, "ats.geojson"), []byte("{}"), 0o644)
		case "spritesheet":
			_ = os.MkdirAll(out, 0o755)
		}
		_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
		_ = os.WriteFile(logPath, []byte(args[0]+" ok\n"), 0o644)
		return 0, nil
	}
}

type wiring struct {
	t           *testing.T
	home        string
	runtimeHome string
	progDir     string
	docsDir     string
	gameDir     string
	port        int
	runtime     *platform.Runtime
	stdout      bytes.Buffer
	slept       time.Duration
	browser     []string
	stopCalls   int
	execCalls   int
	spawnExit   int
	cfg         launcher.DefaultConfig
}

func newWiring(t *testing.T) *wiring {
	t.Helper()
	w := &wiring{
		t:           t,
		home:        t.TempDir(),
		runtimeHome: t.TempDir(),
		progDir:     t.TempDir(),
		port:        freeLoopbackPort(t),
		spawnExit:   3,
	}
	w.docsDir = makeControlsDocs(t)
	makePluginSource(t, w.progDir)
	w.runtime = platform.New(platform.Config{
		Kind:       platform.KindDarwin,
		Home:       w.runtimeHome,
		Exec:       fakeExec{},
		TempDir:    t.TempDir(),
		ProgramDir: w.progDir,
	})
	w.cfg = launcher.DefaultConfig{
		Version:      "1.0.4",
		Home:         w.home,
		ProgramDir:   w.progDir,
		Port:         w.port,
		GameDocs:     w.docsDir,
		Runtime:      w.runtime,
		Stdout:       &w.stdout,
		HTTPClient:   &http.Client{Transport: voiceRoundTripper{}},
		ConnectProbe: func(context.Context) (bool, error) { return false, errors.New("connection refused") },
		OpenBrowser:  func(url string) error { w.browser = append(w.browser, url); return nil },
		Sleep:        func(_ context.Context, d time.Duration) error { w.slept = d; return nil },
		ExecTool:     fakeMapTools(&w.execCalls, false),
		SpawnServer: func(_ context.Context, gameDocs string) (<-chan string, <-chan int, error) {
			if gameDocs != w.docsDir {
				t.Errorf("spawn gameDocs = %q, want %q", gameDocs, w.docsDir)
			}
			ready := make(chan string, 1)
			exit := make(chan int, 1)
			ready <- "ready: open http://127.0.0.1:" + strconv.Itoa(w.port)
			go func() {
				time.Sleep(5 * time.Millisecond)
				exit <- w.spawnExit
			}()
			return ready, exit, nil
		},
		StopServer: func() { w.stopCalls++ },
	}
	return w
}

func (w *wiring) launcher(t *testing.T) *launcher.DefaultLauncher {
	t.Helper()
	l, err := launcher.NewDefaultLauncher(w.cfg)
	if err != nil {
		t.Fatalf("NewDefaultLauncher: %v", err)
	}
	return l
}

func snapshotSteps(t *testing.T, snap map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	switch raw := snap["steps"].(type) {
	case []map[string]any:
		for _, st := range raw {
			id, _ := st["id"].(string)
			out[id] = st
		}
	case []any:
		for _, item := range raw {
			st, ok := item.(map[string]any)
			if !ok {
				t.Fatalf("step type = %T", item)
			}
			id, _ := st["id"].(string)
			out[id] = st
		}
	default:
		t.Fatalf("steps type = %T", snap["steps"])
	}
	return out
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func setupRequest(l *launcher.DefaultLauncher, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	l.SetupServer().Handler().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func readLog(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, "logs", "launcher.log"))
	if err != nil {
		t.Fatalf("launcher.log: %v", err)
	}
	return string(data)
}

// ------------------------------------------------- real setup assets (P5-GAP2)

func TestDefaultLauncherServesRealSetupAssets(t *testing.T) {
	home := t.TempDir()
	runtimeHome := t.TempDir()
	rt := platform.New(platform.Config{Kind: platform.KindDarwin, Home: runtimeHome, Exec: fakeExec{}, TempDir: t.TempDir()})
	l, err := launcher.NewDefaultLauncher(launcher.DefaultConfig{
		Version:      "1.0.4",
		Home:         home,
		Runtime:      rt,
		Port:         freeLoopbackPort(t),
		NoBrowser:    true,
		ConnectProbe: func(context.Context) (bool, error) { return false, errors.New("connection refused") },
	})
	if err != nil {
		t.Fatalf("NewDefaultLauncher: %v", err)
	}
	page, err := fs.ReadFile(assets.Web(), launcher.SetupPageName)
	if err != nil {
		t.Fatalf("embedded setup page: %v", err)
	}
	icon, err := fs.ReadFile(assets.Web(), launcher.SetupIconName)
	if err != nil {
		t.Fatalf("embedded icon: %v", err)
	}
	// T2 measured the legacy launcher's real assets as 5794/5806 B and 295 B;
	// the placeholders were 54 B / 46 B, so size is the regression guard.
	if len(page) < 5794 || len(icon) < 295 {
		t.Fatalf("setup assets are placeholders: setup.html=%d icon.svg=%d", len(page), len(icon))
	}
	handler := l.SetupServer().Handler()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), page) {
		t.Fatalf("setup page: status=%d bytes=%d want=%d", rec.Code, rec.Body.Len(), len(page))
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("setup page content-type: %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("setup page cache-control: %q", cc)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/icon.svg", nil))
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), icon) {
		t.Fatalf("icon: status=%d bytes=%d want=%d", rec.Code, rec.Body.Len(), len(icon))
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("icon content-type: %q", ct)
	}
	// Initial five-step status contract (REQ-LAUNCH-STATE-001/003).
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup/status", nil))
	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("status JSON: %v", err)
	}
	if doc["version"] != "1.0.4" || doc["done"] != false || doc["needGameDir"] != false || doc["error"] != "" {
		t.Fatalf("status root: %v", doc)
	}
	steps := snapshotSteps(t, doc)
	order := []string{"game", "plugin", "map", "voice", "server"}
	labels := []string{"Find American Truck Simulator", "Install the game plugin", "Build the map from your game", "Download the voice (Amy)", "Start Co-Driver"}
	rawSteps, _ := doc["steps"].([]any)
	if len(rawSteps) != 5 {
		t.Fatalf("step count: %d", len(rawSteps))
	}
	for i, id := range order {
		st, ok := steps[id]
		if !ok {
			t.Fatalf("missing step %q", id)
		}
		if st["state"] != "wait" || st["detail"] != "" || st["label"] != labels[i] {
			t.Fatalf("step %s = %v", id, st)
		}
	}
}

// ------------------------------------------------------- five-step happy path

func TestDefaultLauncherFiveStepWiring(t *testing.T) {
	w := newWiring(t)
	w.gameDir = makeSteamGame(t, w.runtimeHome)
	l := w.launcher(t)
	code, err := l.Run(context.Background())
	if err != nil || code != 3 {
		t.Fatalf("Run: code=%d err=%v", code, err)
	}
	if w.slept != launcher.HandoffTiming {
		t.Fatalf("handoff sleep = %v, want %v", w.slept, launcher.HandoffTiming)
	}
	snap := l.Status().Snapshot()
	steps := snapshotSteps(t, snap)
	if got := steps["game"]["state"]; got != "ok" {
		t.Fatalf("game state = %v", got)
	}
	if got := steps["game"]["detail"]; got != w.gameDir {
		t.Fatalf("game detail = %v", got)
	}
	if got := steps["plugin"]["state"]; got != "ok" {
		t.Fatalf("plugin state = %v", got)
	}
	pluginDetail, _ := steps["plugin"]["detail"].(string)
	if !strings.Contains(pluginDetail, "Installed.") {
		t.Fatalf("plugin detail = %q", pluginDetail)
	}
	if !strings.Contains(pluginDetail, "Dashboard buttons enabled for 1 controls (1 profile)") {
		t.Fatalf("controls detail = %q", pluginDetail)
	}
	if got := steps["map"]["state"]; got != "ok" {
		t.Fatalf("map state = %v", got)
	}
	if detail, _ := steps["map"]["detail"].(string); !strings.HasPrefix(detail, "Built in ") {
		t.Fatalf("map detail = %q", detail)
	}
	if got := steps["voice"]["state"]; got != "ok" {
		t.Fatalf("voice state = %v", got)
	}
	if got := steps["voice"]["detail"]; got != "Amy is ready" {
		t.Fatalf("voice detail = %v", got)
	}
	if got := steps["server"]["state"]; got != "ok" {
		t.Fatalf("server state = %v", got)
	}
	if snap["needGameDir"] != false || snap["error"] != "" {
		t.Fatalf("status root: %v", snap)
	}
	// The real filesystem side effects of the wired steps.
	dst, err := w.runtime.PluginInstallPath(w.gameDir)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(dst); err != nil || string(data) != "plugin-bytes" {
		t.Fatalf("installed plugin: %q %v", data, err)
	}
	paths, err := platform.ReadPluginPaths(filepath.Join(w.home, "plugin-paths.txt"))
	if err != nil || len(paths) != 1 || paths[0] != dst {
		t.Fatalf("plugin-paths: %v %v", paths, err)
	}
	for _, name := range []string{launcher.VoiceName + ".onnx", launcher.VoiceName + ".onnx.json"} {
		if _, err := os.Stat(filepath.Join(w.home, "voice", name)); err != nil {
			t.Fatalf("voice %s: %v", name, err)
		}
	}
	for _, product := range []string{filepath.Join("map", "gen", "usa-map.geojson"), filepath.Join("map", "parser", "usa-graph.json"), filepath.Join("map", "stamp.json")} {
		if _, err := os.Stat(filepath.Join(w.home, product)); err != nil {
			t.Fatalf("map product %s: %v", product, err)
		}
	}
	if _, err := os.Stat(filepath.Join(w.docsDir, "profiles", "default", "controls.sii.codriver-backup")); err != nil {
		t.Fatalf("controls backup: %v", err)
	}
	// Logging contract (REQ-LAUNCH-HOME-002 / STATE-002).
	logText := readLog(t, w.home)
	for _, want := range []string{
		"[game] ok " + w.gameDir,
		"[plugin] ok ",
		"[map] ok Built in ",
		"[voice] ok Amy is ready",
		"[server] ok Running",
		"Co-Driver server stopped (exit 3)",
	} {
		if !strings.Contains(logText, want) {
			t.Fatalf("launcher.log missing %q:\n%s", want, logText)
		}
	}
	wantBanner := "\n  ATS Co-Driver 1.0.4\n  Keep this window open while you play, closing it stops Co-Driver.\n\n"
	if !strings.Contains(w.stdout.String(), wantBanner) {
		t.Fatalf("stdout banner missing: %q", w.stdout.String())
	}
	if !strings.Contains(w.stdout.String(), "setup: open http://127.0.0.1:") {
		t.Fatalf("setup URL line missing: %q", w.stdout.String())
	}
	if len(w.browser) != 1 || !strings.HasPrefix(w.browser[0], "http://localhost:") {
		t.Fatalf("browser URLs = %v", w.browser)
	}
	// The setup server has handed the port over: the listener is closed.
	if conn, err := net.DialTimeout("tcp", l.Addr(), 200*time.Millisecond); err == nil {
		_ = conn.Close()
		t.Fatalf("setup listener %s still open after handoff", l.Addr())
	}
}

// ---------------------------------------------------------- needGameDir path

func TestDefaultLauncherNeedGameDir(t *testing.T) {
	w := newWiring(t)
	// No Steam install in the fake runtime home: the player must pick the folder.
	gameDir := makeStandaloneAtsDir(t)
	l := w.launcher(t)
	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		code, err := l.Run(context.Background())
		done <- result{code, err}
	}()
	waitFor(t, "needGameDir", func() bool {
		return l.Status().Snapshot()["needGameDir"] == true
	})
	steps := snapshotSteps(t, l.Status().Snapshot())
	if steps["game"]["state"] != "warn" || !strings.Contains(steps["game"]["detail"].(string), "enter the game folder") {
		t.Fatalf("game step while waiting: %v", steps["game"])
	}
	// Poll the page endpoint exactly like the browser does.
	rec := setupRequest(l, http.MethodPost, "/setup/game-dir", "{\"dir\":\""+gameDir+"\"}")
	if rec.Code != 200 {
		t.Fatalf("game-dir status = %d body=%q", rec.Code, rec.Body.String())
	}
	select {
	case res := <-done:
		if res.err != nil || res.code != 3 {
			t.Fatalf("Run after game dir: code=%d err=%v", res.code, res.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("flow did not resume after /setup/game-dir")
	}
	snap := l.Status().Snapshot()
	steps = snapshotSteps(t, snap)
	if snap["needGameDir"] != false {
		t.Fatalf("needGameDir not cleared: %v", snap)
	}
	if steps["game"]["state"] != "ok" || steps["game"]["detail"] != gameDir {
		t.Fatalf("game step after pick: %v", steps["game"])
	}
	if w.slept != launcher.HandoffTiming {
		t.Fatalf("handoff sleep = %v", w.slept)
	}
	if saved := launcher.ReadSettings(w.home).GameDir; saved != gameDir {
		t.Fatalf("launcher.json gameDir = %q", saved)
	}
}

// ----------------------------------------- error classification + retry loop

func TestDefaultLauncherMapFailureClassificationAndRetry(t *testing.T) {
	w := newWiring(t)
	w.gameDir = makeSteamGame(t, w.runtimeHome)
	w.cfg.ExecTool = fakeMapTools(&w.execCalls, true)
	l := w.launcher(t)
	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		code, err := l.Run(context.Background())
		done <- result{code, err}
	}()
	waitFor(t, "classified map error", func() bool {
		return l.Status().Snapshot()["error"] != ""
	})
	// The error string and the per-step detail are published by two separate writes; wait for the
	// step too (this sampled a half-written snapshot on a slower runner and failed as a flake).
	waitFor(t, "map step failure detail", func() bool {
		steps := snapshotSteps(t, l.Status().Snapshot())
		d, _ := steps["map"]["detail"].(string)
		return steps["map"]["state"] == "fail" && strings.Contains(d, "memory")
	})
	snap := l.Status().Snapshot()
	reason, _ := snap["error"].(string)
	if !strings.Contains(reason, "memory") {
		t.Fatalf("error classification = %q", reason)
	}
	reportURL, ok := snap["reportUrl"].(string)
	if !ok || !strings.Contains(reportURL, "issues/new") {
		t.Fatalf("reportUrl = %v", snap["reportUrl"])
	}
	steps := snapshotSteps(t, snap)
	if steps["map"]["state"] != "fail" || !strings.Contains(steps["map"]["detail"].(string), "memory") {
		t.Fatalf("map step on failure: %v", steps["map"])
	}
	logText := readLog(t, w.home)
	if !strings.Contains(logText, "map build failed:") || !strings.Contains(logText, "[map] fail") {
		t.Fatalf("failure log lines missing:\n%s", logText)
	}
	// The page's "Try again" button resumes the build (REQ-LAUNCH-MAP-012).
	rec := setupRequest(l, http.MethodPost, "/setup/retry", "")
	if rec.Code != 200 {
		t.Fatalf("retry status = %d", rec.Code)
	}
	select {
	case res := <-done:
		if res.err != nil || res.code != 3 {
			t.Fatalf("Run after retry: code=%d err=%v", res.code, res.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("retry did not wake the map build")
	}
	if w.execCalls < 5 {
		t.Fatalf("map tool executions = %d, want retried build", w.execCalls)
	}
	snap = l.Status().Snapshot()
	if snap["error"] != "" || snap["reportUrl"] != nil {
		t.Fatalf("error not cleared after retry: %v", snap)
	}
	steps = snapshotSteps(t, snap)
	if steps["map"]["state"] != "ok" {
		t.Fatalf("map step after retry: %v", steps["map"])
	}
	if w.slept != launcher.HandoffTiming {
		t.Fatalf("handoff sleep = %v", w.slept)
	}
}

// ------------------------------------------------------ handoff / lifecycle

func TestDefaultLauncherAlreadyRunning(t *testing.T) {
	w := newWiring(t)
	w.cfg.ConnectProbe = func(context.Context) (bool, error) { return true, nil }
	w.cfg.Listen = func(string, string) (net.Listener, error) {
		t.Error("setup listener must not start when already running")
		return nil, errors.New("unexpected listen")
	}
	l := w.launcher(t)
	code, err := l.Run(context.Background())
	if err != nil || code != 0 {
		t.Fatalf("Run: code=%d err=%v", code, err)
	}
	if len(w.browser) != 1 || !strings.HasSuffix(w.browser[0], "/connect") {
		t.Fatalf("browser URLs = %v", w.browser)
	}
	if logText := readLog(t, w.home); !strings.Contains(logText, "already running, opening the connect page") {
		t.Fatalf("already-running log missing:\n%s", logText)
	}
}

func TestDefaultLauncherListenError(t *testing.T) {
	w := newWiring(t)
	w.cfg.Listen = func(string, string) (net.Listener, error) {
		return nil, errors.New("listen tcp 127.0.0.1:8080: bind: address already in use")
	}
	l := w.launcher(t)
	code, err := l.Run(context.Background())
	if code != 1 || err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Fatalf("Run: code=%d err=%v", code, err)
	}
	if reason, _ := l.Status().Snapshot()["error"].(string); !strings.Contains(reason, "address already in use") {
		t.Fatalf("status error = %q", reason)
	}
	if logText := readLog(t, w.home); !strings.Contains(logText, "ERROR") {
		t.Fatalf("ERROR log line missing:\n%s", logText)
	}
	if len(w.browser) != 0 {
		t.Fatalf("browser must not open: %v", w.browser)
	}
}

func TestDefaultLauncherContextCancelDuringHandoff(t *testing.T) {
	w := newWiring(t)
	w.gameDir = makeSteamGame(t, w.runtimeHome)
	w.cfg.SpawnServer = func(context.Context, string) (<-chan string, <-chan int, error) {
		ready := make(chan string, 1)
		ready <- "ready: open http://127.0.0.1:1"
		return ready, make(chan int), nil // server keeps running
	}
	l := w.launcher(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := l.Run(ctx)
		done <- err
	}()
	waitFor(t, "server step running", func() bool {
		steps := snapshotSteps(t, l.Status().Snapshot())
		return steps["server"]["state"] == "ok"
	})
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run on SIGTERM: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop on context cancellation")
	}
	if w.stopCalls != 1 {
		t.Fatalf("server stop calls = %d, want 1", w.stopCalls)
	}
}

// ------------------------------------------------------------- fake FlowDeps

func TestDefaultLauncherInjectedFlowDeps(t *testing.T) {
	w := newWiring(t)
	var seen map[string]any
	w.cfg.Flow = &launcher.FlowDeps{
		FindGame: func() (string, bool) { return t.TempDir(), true },
		Handoff: func(context.Context) (int, error) {
			// The setup page must be live while the flow runs.
			resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(w.port) + "/setup/status")
			if err == nil {
				defer resp.Body.Close()
				var doc map[string]any
				if json.NewDecoder(resp.Body).Decode(&doc) == nil {
					seen = doc
				}
			}
			return 42, nil
		},
	}
	l := w.launcher(t)
	code, err := l.Run(context.Background())
	if err != nil || code != 42 {
		t.Fatalf("Run: code=%d err=%v", code, err)
	}
	if seen == nil || seen["version"] != "1.0.4" {
		t.Fatalf("setup status during flow: %v", seen)
	}
	if logText := readLog(t, w.home); !strings.Contains(logText, "Co-Driver server stopped (exit 42)") {
		t.Fatalf("exit log missing:\n%s", logText)
	}
}

func TestDefaultLauncherInjectedFlowError(t *testing.T) {
	w := newWiring(t)
	w.cfg.Flow = &launcher.FlowDeps{
		FindGame: func() (string, bool) { return t.TempDir(), true },
		Handoff:  func(context.Context) (int, error) { return 1, errors.New("flow boom") },
	}
	l := w.launcher(t)
	code, err := l.Run(context.Background())
	if code != 1 || err == nil || !strings.Contains(err.Error(), "flow boom") {
		t.Fatalf("Run: code=%d err=%v", code, err)
	}
	if reason, _ := l.Status().Snapshot()["error"].(string); reason != "flow boom" {
		t.Fatalf("status error = %q", reason)
	}
	if logText := readLog(t, w.home); !strings.Contains(logText, "ERROR flow boom") {
		t.Fatalf("ERROR log line missing:\n%s", logText)
	}
}
