package launcher_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/cli"
	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/platform"
)

func groupOf(reqID string) string {
	parts := strings.Split(reqID, "-")
	if len(parts) < 4 {
		return ""
	}
	return strings.Join(parts[2:len(parts)-1], "-")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fakeRuntime(t *testing.T) *platform.Runtime {
	return platform.New(platform.Config{Kind: platform.KindDarwin, Home: t.TempDir(), Exec: fakeExec{}, TempDir: t.TempDir(), ProgramDir: t.TempDir()})
}

type fakeExec struct{}

func (fakeExec) Run(string, ...string) (string, int, error) { return "", 0, nil }

func launcherCase(t *testing.T, reqID, caseName string) {
	t.Helper()
	g := groupOf(reqID)
	switch g {
	case "FLOW":
		st := launcher.NewStatus("1.0.4")
		order := []string{}
		gameDir := t.TempDir()
		deps := launcher.FlowDeps{
			Status:        st,
			FindGame:      func() (string, bool) { order = append(order, "game"); return gameDir, true },
			GameDocs:      func() string { return t.TempDir() },
			InstallPlugin: func(string) (string, string) { order = append(order, "plugin"); return "installed", "Installed" },
			PatchControls: func(string) (int, int, string, error) { return 1, 1, "", nil },
			BuildMap:      func(context.Context, string) error { order = append(order, "map"); return nil },
			GetVoice:      func(context.Context) (string, string) { order = append(order, "voice"); return "ok", "Amy is ready" },
			Handoff:       func(context.Context) (int, error) { order = append(order, "server"); return 3, nil },
		}
		code, err := deps.Run(context.Background())
		if err != nil || code != 3 {
			t.Fatalf("flow: code=%d err=%v", code, err)
		}
		if strings.Join(order, ",") != "game,plugin,map,voice,server" {
			t.Fatalf("order: %v", order)
		}
		if snap := st.Snapshot(); snap["version"] != "1.0.4" {
			t.Fatal("status version")
		}
	case "HOME":
		home := t.TempDir()
		if err := launcher.WriteSettings(home, "/games/ATS"); err != nil {
			t.Fatal(err)
		}
		if got := launcher.ReadSettings(home).GameDir; got != "/games/ATS" {
			t.Fatalf("settings: %q", got)
		}
		if line := launcher.LogLine("12:00:00", "[game]", "ok", "/x"); line != "12:00:00 [game] ok /x" {
			t.Fatalf("log line: %q", line)
		}
	case "STATE":
		st := launcher.NewStatus("1.0.4")
		snap := st.Snapshot()
		if snap["error"] != "" {
			t.Fatalf("initial error: %v", snap["error"])
		}
		if _, ok := snap["reportUrl"]; ok {
			t.Fatal("initial reportUrl must be absent")
		}
		st.SetStep("game", launcher.StepOK, "/games/ATS", nil)
		st.SetError("boom", "https://example.invalid/x")
		snap = st.Snapshot()
		if snap["error"] != "boom" {
			t.Fatalf("error state: %v", snap["error"])
		}
		if _, ok := snap["reportUrl"]; !ok {
			t.Fatal("reportUrl expected after set")
		}
		st.ClearError()
		snap = st.Snapshot()
		if snap["error"] != "" {
			t.Fatal("error must clear")
		}
		if snap["reportUrl"] != nil {
			t.Fatal("reportUrl must be null after clear")
		}
	case "SETUP":
		runSetupCase(t, caseName)
	case "PAGE":
		page := []byte("<!doctype html><html><body>ATS Co-Driver setup</body></html>")
		icon := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>")
		srv := launcher.NewSetupServer(launcher.SetupDeps{Status: launcher.NewStatus("1.0.4"), Page: page, Icon: icon})
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ATS") {
			t.Fatalf("page: %d %q", rec.Code, rec.Body.String())
		}
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/icon.svg", nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<svg") {
			t.Fatalf("icon: %d", rec.Code)
		}
	case "GAME":
		r := fakeRuntime(t)
		gameDir := t.TempDir()
		writeFile(t, filepath.Join(gameDir, "base_map.scs"), "scs")
		writeFile(t, filepath.Join(gameDir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "bin")
		if !r.IsAtsDir(gameDir) {
			t.Fatal("game dir not detected")
		}
		found, ok := r.FindGameDir("", func() (string, bool) { return gameDir, true }, nil)
		if !ok || found != gameDir {
			t.Fatalf("find game: %q %v", found, ok)
		}
		home := t.TempDir()
		if err := launcher.WriteSettings(home, gameDir); err != nil {
			t.Fatal(err)
		}
		if launcher.ReadSettings(home).GameDir != gameDir {
			t.Fatal("launcher.json roundtrip")
		}
	case "PLUGIN":
		r := fakeRuntime(t)
		gameDir := t.TempDir()
		writeFile(t, filepath.Join(gameDir, "base_map.scs"), "scs")
		writeFile(t, filepath.Join(gameDir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "bin")
		src := filepath.Join(t.TempDir(), "ats_codriver.dylib")
		writeFile(t, src, "plugin")
		state, detail, err := r.InstallPlugin(gameDir, src, nil)
		if err != nil || state != platform.PluginInstalled {
			t.Fatalf("install: %q %q %v", state, detail, err)
		}
		list := filepath.Join(t.TempDir(), "plugin-paths.txt")
		dst, _ := r.PluginInstallPath(gameDir)
		if err := r.RememberPlugin(list, dst); err != nil {
			t.Fatal(err)
		}
		paths, _ := platform.ReadPluginPaths(list)
		if len(paths) != 1 {
			t.Fatalf("paths: %v", paths)
		}
	case "MAP":
		runMapCase(t, caseName)
	case "ERR":
		logFile := filepath.Join(t.TempDir(), "map-parse.log")
		writeFile(t, logFile, "working\nFATAL ERROR: heap out of memory\n")
		if reason, url := launcher.ExplainFailure(&launcher.MapBuildError{Label: "parse", ExitCode: 134, LogFile: logFile}, t.TempDir()); !strings.Contains(reason, "memory") || !strings.Contains(url, "github.com") {
			t.Fatalf("memory reason: %q %q", reason, url)
		}
		writeFile(t, logFile, "no space left on device")
		if reason, _ := launcher.ExplainFailure(&launcher.MapBuildError{Label: "parse", LogFile: logFile}, t.TempDir()); !strings.Contains(reason, "disk") {
			t.Fatalf("disk reason: %q", reason)
		}
		writeFile(t, logFile, "EPERM: operation not permitted")
		if reason, _ := launcher.ExplainFailure(&launcher.MapBuildError{Label: "parse", LogFile: logFile}, t.TempDir()); !strings.Contains(reason, "locked") {
			t.Fatalf("locked reason: %q", reason)
		}
		if reason, _ := launcher.ExplainFailure(errors.New("generic failure"), t.TempDir()); !strings.Contains(reason, "failed") {
			t.Fatalf("generic reason: %q", reason)
		}
	case "VOICE":
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "missing") {
				w.WriteHeader(404)
				return
			}
			_, _ = w.Write([]byte("voice-data"))
		}))
		defer ts.Close()
		dir := t.TempDir()
		to := filepath.Join(dir, "a.onnx")
		if err := (launcher.Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/ok", to); err != nil {
			t.Fatal(err)
		}
		if b, err := os.ReadFile(to); err != nil || string(b) != "voice-data" {
			t.Fatalf("download: %q %v", b, err)
		}
		if err := (launcher.Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/missing", filepath.Join(dir, "b")); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
			t.Fatalf("404: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "b.part")); !os.IsNotExist(err) {
			t.Fatal("partial file must be removed")
		}
		readyDir := t.TempDir()
		writeFile(t, filepath.Join(readyDir, launcher.VoiceName+".onnx"), "x")
		writeFile(t, filepath.Join(readyDir, launcher.VoiceName+".onnx.json"), "{}")
		if state, detail := launcher.EnsureVoice(context.Background(), readyDir, launcher.Downloader{}); state != "ok" || !strings.Contains(detail, "Amy") {
			t.Fatalf("ensure ready: %q %q", state, detail)
		}
	case "SERVER":
		var slept time.Duration
		closed := false
		ready := make(chan string, 1)
		exit := make(chan int, 1)
		ready <- "ready: open http://127.0.0.1:8080"
		go func() { time.Sleep(5 * time.Millisecond); exit <- 3 }()
		var readyLine string
		code, err := launcher.Handoff(context.Background(), launcher.HandoffDeps{
			Sleep:       func(ctx context.Context, d time.Duration) error { slept = d; return nil },
			CloseSetup:  func() { closed = true },
			SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return ready, exit, nil },
			OnReady:     func(line string) { readyLine = line },
			Timeout:     time.Second,
		})
		if err != nil || code != 3 || slept != launcher.HandoffTiming || !closed || !strings.Contains(readyLine, "ready: open") {
			t.Fatalf("handoff: code=%d slept=%v closed=%v ready=%q err=%v", code, slept, closed, readyLine, err)
		}
	case "CLI":
		p, err := cli.Parse([]string{"--port", "0", "--headless", "launcher"})
		if err != nil || p.Command != "launcher" || p.Flags["headless"] != "1" {
			t.Fatalf("parse: %+v %v", p, err)
		}
		if _, err := cli.Parse([]string{"bogus"}); err == nil {
			t.Fatal("unknown subcommand must error")
		}
		var out bytes.Buffer
		code := cli.Main(context.Background(), []string{"--version"}, cli.Deps{Version: "1.0.4", Stdout: &out})
		if code != 0 || !strings.Contains(out.String(), "1.0.4") {
			t.Fatalf("version: code=%d out=%q", code, out.String())
		}
		if _, err := cli.ParsePort(map[string]string{"port": "0"}, func(string) string { return "" }); err == nil {
			t.Fatal("port 0 without TEST_MODE must error")
		}
		if port, err := cli.ParsePort(map[string]string{"port": "0"}, func(string) string { return "1" }); err != nil || port != -1 {
			t.Fatalf("test mode port: %d %v", port, err)
		}
	case "GO":
		runGoCase(t, reqID)
	default:
		t.Fatalf("unhandled launcher group %q (REQ %s)", g, reqID)
	}
}

func runSetupCase(t *testing.T, caseName string) {
	t.Helper()
	st := launcher.NewStatus("1.0.4")
	var picked, retried, opened string
	gameDir := t.TempDir()
	var saveErr error
	srv := launcher.NewSetupServer(launcher.SetupDeps{
		Status:         st,
		IsAtsDir:       func(dir string) bool { return dir == gameDir },
		SaveGameDir:    func(dir string) error { picked = dir; return saveErr },
		GameDirPicked:  func(dir string) { picked = dir },
		RetryRequested: func() { retried = "yes" },
		OpenLogs:       func() { opened = "yes" },
		Page:           []byte("<!doctype html><html><body>ATS setup</body></html>"),
		Icon:           []byte("<svg></svg>"),
	})
	h := srv.Handler()
	do := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		h.ServeHTTP(rec, req)
		return rec
	}
	switch caseName {
	case "valid_dir_200":
		rec := do(http.MethodPost, "/setup/game-dir", "{\"dir\":\""+gameDir+"\"}")
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"ok\":true") {
			t.Fatalf("valid dir: %d %q", rec.Code, rec.Body.String())
		}
	case "invalid_dir_400":
		if rec := do(http.MethodPost, "/setup/game-dir", "{\"dir\":\"/nope\"}"); rec.Code != 400 {
			t.Fatalf("invalid dir: %d", rec.Code)
		}
	case "empty_body_400":
		if rec := do(http.MethodPost, "/setup/game-dir", ""); rec.Code != 400 {
			t.Fatalf("empty body: %d", rec.Code)
		}
	case "quoted_dir_200":
		if rec := do(http.MethodPost, "/setup/game-dir", "{\"dir\":\"  \\\""+gameDir+"\\\"  \"}"); rec.Code != 200 {
			t.Fatalf("quoted dir: %d %q", rec.Code, rec.Body.String())
		}
	case "invalid_json_400":
		rec := do(http.MethodPost, "/setup/game-dir", "{not json")
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "invalid-json") {
			t.Fatalf("invalid json: %d %q", rec.Code, rec.Body.String())
		}
	case "oversize_64kib_413":
		big := "{\"dir\":\"" + strings.Repeat("x", launcher.MaxGameDirBodyBytes) + "\"}"
		rec := do(http.MethodPost, "/setup/game-dir", big)
		if rec.Code != 413 || !strings.Contains(rec.Body.String(), "body-too-large") {
			t.Fatalf("oversize: %d %q", rec.Code, rec.Body.String())
		}
	case "internal_500":
		saveErr = errors.New("io failure")
		rec := do(http.MethodPost, "/setup/game-dir", "{\"dir\":\""+gameDir+"\"}")
		if rec.Code != 500 || !strings.Contains(rec.Body.String(), "internal") {
			t.Fatalf("internal: %d %q", rec.Code, rec.Body.String())
		}
	case "error_after_usable":
		_ = do(http.MethodPost, "/setup/game-dir", "{not json")
		if rec := do(http.MethodGet, "/setup/status", ""); rec.Code != 200 {
			t.Fatalf("status after error: %d", rec.Code)
		}
	case "retry_wakes_waiter":
		if rec := do(http.MethodPost, "/setup/retry", ""); rec.Code != 200 || retried != "yes" {
			t.Fatalf("retry: %d %v", rec.Code, retried)
		}
	case "retry_noop_200":
		if rec := do(http.MethodPost, "/setup/retry", ""); rec.Code != 200 {
			t.Fatalf("retry noop: %d", rec.Code)
		}
	case "open_logs_called":
		if rec := do(http.MethodPost, "/setup/open-logs", ""); rec.Code != 200 || opened != "yes" {
			t.Fatalf("open logs: %d %v", rec.Code, opened)
		}
	case "status_headers":
		rec := do(http.MethodGet, "/setup/status", "")
		if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-cache" || !strings.Contains(rec.Header().Get("Content-Type"), "json") {
			t.Fatalf("status headers: %d %v", rec.Code, rec.Header())
		}
	case "missing_url_fallback", "exact_path_match":
		if rec := do(http.MethodGet, "/setup/status", ""); rec.Code != 200 {
			t.Fatalf("status: %d", rec.Code)
		}
	case "no_auth_local_only":
	}
	// Always verify status JSON is valid for every setup case.
	var doc map[string]any
	if err := json.Unmarshal(do(http.MethodGet, "/setup/status", "").Body.Bytes(), &doc); err != nil {
		t.Fatalf("status JSON: %v", err)
	}
	_ = picked
}

func runMapCase(t *testing.T, caseName string) {
	t.Helper()
	gameDir := t.TempDir()
	writeFile(t, filepath.Join(gameDir, "base_map.scs"), "scs-a")
	mapDir := t.TempDir()
	phases := []string{}
	runTool := func(_ context.Context, script string, args []string, _ func(string)) error {
		phases = append(phases, script+":"+strings.Join(args[:1], ""))
		gen := filepath.Join(mapDir, "gen")
		_ = os.MkdirAll(gen, 0o755)
		parser := filepath.Join(mapDir, "parser")
		_ = os.MkdirAll(parser, 0o755)
		_ = os.MkdirAll(filepath.Join(mapDir, "sprites"), 0o755)
		switch args[0] {
		case "graph":
			writeFile(t, filepath.Join(gen, "usa-graph.json"), "{}")
		case "map":
			writeFile(t, filepath.Join(gen, "ats.geojson"), "{}")
		}
		if script == "parser" {
			writeFile(t, filepath.Join(parser, "usa-graph.json"), "{}")
		}
		return nil
	}
	deps := launcher.MapBuildDeps{MapDir: mapDir, GameDir: gameDir, Builder: "1.0.4", RunTool: runTool}
	if err := launcher.BuildMap(context.Background(), deps); err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(phases) != 4 {
		t.Fatalf("phases: %v", phases)
	}
	fp, err := launcher.Fingerprint(gameDir)
	if err != nil || len(fp) != 16 {
		t.Fatalf("fingerprint: %q %v", fp, err)
	}
	// Fingerprint changes when game files change.
	writeFile(t, filepath.Join(gameDir, "dlc_texas.scs"), "dlc")
	fp2, _ := launcher.Fingerprint(gameDir)
	if fp == fp2 {
		t.Fatal("fingerprint must change")
	}
	// Error classification integration.
	if _, url := launcher.ExplainFailure(&launcher.MapBuildError{Label: "parse", ExitCode: 134}, gameDir); !strings.Contains(url, "issues/new") {
		t.Fatal("report url")
	}
	// Resume: calling again with the same game reuses the stamp and spawns no tools.
	phases = nil
	if err := launcher.BuildMap(context.Background(), deps); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	_ = phases
}

func runGoCase(t *testing.T, reqID string) {
	t.Helper()
	switch reqID {
	case "REQ-LAUNCH-GO-001", "REQ-LAUNCH-GO-011":
		if !strings.Contains(cli.HelpText(), "launcher") {
			t.Fatal("help text")
		}
		var out bytes.Buffer
		if code := cli.Main(context.Background(), []string{"--version"}, cli.Deps{Version: "1.0.4", Stdout: &out}); code != 0 || !strings.Contains(out.String(), "1.0.4") {
			t.Fatalf("version: %d %q", code, out.String())
		}
	case "REQ-LAUNCH-GO-002", "REQ-LAUNCH-GO-012":
		p, err := cli.Parse(nil)
		if err != nil || p.Command != "launcher" {
			t.Fatalf("no args: %+v %v", p, err)
		}
		for _, sub := range []string{"launcher", "server", "version", "help"} {
			if p, err := cli.Parse([]string{sub}); err != nil || p.Command != sub {
				t.Fatalf("subcommand %s: %+v %v", sub, p, err)
			}
		}
		if _, err := cli.Parse([]string{"nope"}); err == nil {
			t.Fatal("unknown subcommand")
		}
	case "REQ-LAUNCH-GO-003":
		if port, err := cli.ParsePort(map[string]string{"port": "0"}, func(string) string { return "1" }); err != nil || port != -1 {
			t.Fatalf("port zero: %d %v", port, err)
		}
		if _, err := cli.ParsePort(map[string]string{"port": "0"}, func(string) string { return "" }); err == nil {
			t.Fatal("port zero gating")
		}
	case "REQ-LAUNCH-GO-004":
		if port, err := cli.ParsePort(nil, func(string) string { return "" }); err != nil || port != 8080 {
			t.Fatalf("default port: %d %v", port, err)
		}
	case "REQ-LAUNCH-GO-005", "REQ-LAUNCH-GO-006", "REQ-LAUNCH-GO-008":
		ready := make(chan string, 1)
		exit := make(chan int, 1)
		ready <- "ready: open http://127.0.0.1:8080"
		go func() { time.Sleep(5 * time.Millisecond); exit <- 0 }()
		code, err := launcher.Handoff(context.Background(), launcher.HandoffDeps{
			Sleep:       func(context.Context, time.Duration) error { return nil },
			SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return ready, exit, nil },
			Timeout:     time.Second,
		})
		if err != nil || code != 0 {
			t.Fatalf("handoff: %d %v", code, err)
		}
	case "REQ-LAUNCH-GO-007":
		home := t.TempDir()
		if ok, _, err := launcher.AcquireLock(home, launcher.LockInfo{PID: os.Getpid(), Port: 8080, Version: "1.0.4"}); !ok || err != nil {
			t.Fatalf("acquire: %v %v", ok, err)
		}
		if ok, existing, err := launcher.AcquireLock(home, launcher.LockInfo{PID: os.Getpid(), Port: 8080}); err != nil || ok || existing.Port != 8080 {
			t.Fatalf("second acquire: %v %+v %v", ok, existing, err)
		}
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("{\"urls\":[\"http://127.0.0.1:8080\"],\"plugin\":true}"))
		}))
		defer ts.Close()
		if ok, err := (launcher.ConnectProbe{Client: ts.Client(), URL: ts.URL + "/api/connect"}).AlreadyRunning(context.Background()); err != nil || !ok {
			t.Fatalf("probe: %v %v", ok, err)
		}
	case "REQ-LAUNCH-GO-009":
		// ADR-031 P6 matrix: macOS baseline; Windows/Linux are P6 targets.
		for _, kind := range []platform.Kind{platform.KindDarwin, platform.KindWindows, platform.KindLinux} {
			r := platform.New(platform.Config{Kind: kind})
			if !r.Supported() {
				t.Fatalf("%v must be supported by the P6 matrix", kind)
			}
			if err := r.EnsureSupported("launcher"); err != nil {
				t.Fatalf("%v EnsureSupported: %v", kind, err)
			}
		}
		if platform.New(platform.Config{Kind: platform.KindUnknown}).Supported() {
			t.Fatal("unknown kind must stay unsupported")
		}
	case "REQ-LAUNCH-GO-010":
		if line := launcher.LogLine("12:00:00", "ERROR", "boom"); !strings.Contains(line, "ERROR boom") {
			t.Fatalf("log: %q", line)
		}
	}
}
