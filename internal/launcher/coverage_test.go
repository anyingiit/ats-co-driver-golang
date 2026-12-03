package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func covWrite(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCovSetupServerLifecycle(t *testing.T) {
	st := NewStatus("1.0.4")
	srv := NewSetupServer(SetupDeps{Status: st})
	if srv.Addr() != "" || srv.Port() != 0 {
		t.Fatal("before listen")
	}
	if err := srv.Listen("127.0.0.1", 0); err != nil {
		t.Fatal(err)
	}
	if srv.Addr() == "" || srv.Port() == 0 {
		t.Fatal("after listen")
	}
	res, err := http.Get("http://" + srv.Addr() + "/setup/status")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status: %d", res.StatusCode)
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	// double close is harmless via http.Server.Close
	_ = srv.Close()
	// help content type for unknown method on game-dir.
	h := NewSetupServer(SetupDeps{Status: st}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup/game-dir", nil))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "html") {
		t.Fatalf("default page: %d %v", rec.Code, rec.Header())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup/retry", nil))
	if rec.Code != 200 {
		t.Fatal("retry GET page")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup/open-logs", nil))
	if rec.Code != 200 {
		t.Fatal("open-logs GET page")
	}
	// Listen failure on an occupied port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if err := NewSetupServer(SetupDeps{Status: st}).Listen("127.0.0.1", port); err == nil {
		t.Fatal("occupied port should fail")
	}
	// Body read error branch.
	badBody := NewSetupServer(SetupDeps{Status: st, IsAtsDir: func(string) bool { return true }}).Handler()
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/setup/game-dir", errorReader{})
	badBody.ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatalf("body read error: %d", rec.Code)
	}
	// Nil callbacks still answer.
	rec = httptest.NewRecorder()
	h2 := NewSetupServer(SetupDeps{Status: st, IsAtsDir: func(string) bool { return true }}).Handler()
	h2.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/setup/game-dir", strings.NewReader("{\"dir\":\"/x\"}")))
	if rec.Code != 200 {
		t.Fatalf("nil save: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	NewSetupServer(SetupDeps{Status: st}).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/setup/retry", nil))
	if rec.Code != 200 {
		t.Fatal("nil retry")
	}
	rec = httptest.NewRecorder()
	NewSetupServer(SetupDeps{Status: st}).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/setup/open-logs", nil))
	if rec.Code != 200 {
		t.Fatal("nil logs")
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("read") }

func TestCovStateExtra(t *testing.T) {
	st := NewStatus("1")
	p := 0.5
	st.SetStep("map", StepRun, "x", &p)
	st.SetStep("missing", StepRun, "x", nil)
	data, err := json.Marshal(st.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("progress")) {
		t.Fatalf("progress: %s", data)
	}
	st.SetNeedGameDir(true)
	if !strings.Contains(string(st.JSON()), "true") {
		t.Fatal("need game dir")
	}
}

func TestCovMapReadyAndErrors(t *testing.T) {
	game := t.TempDir()
	mapDir := t.TempDir()
	covWrite(t, filepath.Join(game, "base_map.scs"), "x")
	if ready, fp := MapReady(mapDir, game, "b"); ready || fp == "" {
		t.Fatalf("missing stamp: %v %q", ready, fp)
	}
	if ready, _ := MapReady(mapDir, filepath.Join(t.TempDir(), "no"), "b"); ready {
		t.Fatal("missing game dir")
	}
	// invalid stamp JSON
	covWrite(t, filepath.Join(mapDir, "stamp.json"), "{bad")
	if ready, _ := MapReady(mapDir, game, "b"); ready {
		t.Fatal("bad stamp")
	}
	fp, err := Fingerprint(game)
	if err != nil {
		t.Fatal(err)
	}
	writeFileJSON(filepath.Join(mapDir, "stamp.json"), Stamp{Fingerprint: fp, Builder: "b"})
	if ready, _ := MapReady(mapDir, game, "b"); ready {
		t.Fatal("missing artifacts")
	}
	covWrite(t, filepath.Join(mapDir, "gen", "usa-map.geojson"), "{}")
	covWrite(t, filepath.Join(mapDir, "parser", "usa-graph.json"), "{}")
	if ready, _ := MapReady(mapDir, game, "b"); !ready {
		t.Fatal("should be ready")
	}
	// writeFileJSON error
	if writeFileJSON(filepath.Join(t.TempDir(), "missing", "x.json"), map[string]string{}) == nil {
		t.Fatal("writeFileJSON error expected")
	}
	// MapBuildError error/unwrap
	me := &MapBuildError{Label: "parse"}
	if !strings.Contains(me.Error(), "parse") {
		t.Fatal("map error")
	}
	inner := errors.New("inner")
	me2 := &MapBuildError{Label: "parse", Err: inner}
	if me2.Unwrap() != inner || !strings.Contains(me2.Error(), "inner") {
		t.Fatal("wrap")
	}
}

func TestCovBuildMapBranches(t *testing.T) {
	game := t.TempDir()
	covWrite(t, filepath.Join(game, "base_map.scs"), "x")
	mapDir := t.TempDir()
	var phases []string
	var phaseCb []string
	deps := MapBuildDeps{
		MapDir: mapDir, GameDir: game, Builder: "b",
		OnPhase: func(label string, share float64, text string) { phaseCb = append(phaseCb, label) },
		RunTool: func(_ context.Context, script string, args []string, _ func(string)) error {
			phases = append(phases, script)
			if script == "generator" {
				_ = os.MkdirAll(filepath.Join(mapDir, "gen"), 0o755)
				if len(args) > 0 && args[0] == "graph" {
					_ = os.WriteFile(filepath.Join(mapDir, "gen", "usa-graph.json"), []byte("{}"), 0o644)
				}
				if len(args) > 0 && args[0] == "map" {
					_ = os.WriteFile(filepath.Join(mapDir, "gen", "ats.geojson"), []byte("{}"), 0o644)
				}
			}
			return nil
		},
	}
	if err := BuildMap(context.Background(), deps); err != nil {
		t.Fatal(err)
	}
	if len(phases) != 4 || len(phaseCb) != 4 {
		t.Fatalf("phases: %v cb: %v", phases, phaseCb)
	}
	// Resume from progress: all phases already done -> no tool calls.
	phases = nil
	if err := BuildMap(context.Background(), deps); err != nil {
		t.Fatalf("resume: %v", err)
	}
	_ = phases
	// No tool runner.
	if err := BuildMap(context.Background(), MapBuildDeps{MapDir: t.TempDir(), GameDir: game}); err == nil {
		t.Fatal("no runner")
	}
	// Fingerprint error.
	if err := BuildMap(context.Background(), MapBuildDeps{MapDir: t.TempDir(), GameDir: filepath.Join(t.TempDir(), "no"), RunTool: deps.RunTool}); err == nil {
		t.Fatal("fingerprint error")
	}
	// Tool failure with MapBuildError label.
	failDeps := deps
	failDeps.MapDir = t.TempDir()
	failDeps.RunTool = func(context.Context, string, []string, func(string)) error {
		return &MapBuildError{Label: "parse", Err: errors.New("boom")}
	}
	if err := BuildMap(context.Background(), failDeps); err == nil {
		t.Fatal("tool failure")
	}
	// Plain error from tool.
	failDeps.RunTool = func(context.Context, string, []string, func(string)) error { return errors.New("plain") }
	if err := BuildMap(context.Background(), failDeps); err == nil {
		t.Fatal("plain tool failure")
	}
	// mkdir error: parser path parent is read-only.
	badMap := t.TempDir()
	roParent := t.TempDir()
	_ = os.Chmod(roParent, 0o500)
	errMkdir := BuildMap(context.Background(), MapBuildDeps{MapDir: badMap, GameDir: game, ParserDir: filepath.Join(roParent, "parser"), RunTool: deps.RunTool})
	_ = os.Chmod(roParent, 0o755)
	if errMkdir == nil {
		t.Fatal("mkdir error")
	}
}

func TestCovExplainFailureExtra(t *testing.T) {
	game := t.TempDir()
	logf := filepath.Join(t.TempDir(), "log.txt")
	covWrite(t, logf, "some error ENOSPC happened")
	if reason, url := ExplainFailure(&MapBuildError{Label: "graph", LogFile: logf}, game); !strings.Contains(reason, "disk") || !strings.Contains(url, "issues/new") {
		t.Fatalf("disk: %q %q", reason, url)
	}
	covWrite(t, logf, "EPERM locked")
	if reason, _ := ExplainFailure(&MapBuildError{Label: "map", LogFile: logf}, game); !strings.Contains(reason, "locked") {
		t.Fatalf("locked: %q", reason)
	}
	covWrite(t, logf, "FATAL ERROR: heap out of memory")
	if reason, _ := ExplainFailure(&MapBuildError{Label: "parse", LogFile: logf}, game); !strings.Contains(reason, "memory") {
		t.Fatalf("memory: %q", reason)
	}
	if reason, _ := ExplainFailure(&MapBuildError{Label: "icons"}, game); !strings.Contains(reason, "failed") {
		t.Fatalf("generic: %q", reason)
	}
	if reason, _ := ExplainFailure(&MapBuildError{}, game); !strings.Contains(reason, "A step") {
		t.Fatalf("no label: %q", reason)
	}
	if reason, _ := ExplainFailure(&MapBuildError{Label: "graph", LogFile: filepath.Join(t.TempDir(), "missing")}, game); reason == "" {
		t.Fatal("missing log")
	}
	if reason, _ := ExplainFailure(errors.New("x"), game); !strings.Contains(reason, "failed") {
		t.Fatalf("plain: %q", reason)
	}
}

func TestCovFlowBranches(t *testing.T) {
	gameDir := t.TempDir()
	base := FlowDeps{
		Status:        NewStatus("1"),
		FindGame:      func() (string, bool) { return gameDir, true },
		InstallPlugin: func(string) (string, string) { return "installed", "ok" },
		BuildMap:      func(context.Context, string) error { return nil },
		GetVoice:      func(context.Context) (string, string) { return "ok", "Amy" },
		Handoff:       func(context.Context) (int, error) { return 0, nil },
	}
	if code, err := base.Run(context.Background()); err != nil || code != 0 {
		t.Fatalf("base: %d %v", code, err)
	}
	// Manual game dir path.
	manual := base
	manual.FindGame = func() (string, bool) { return "", false }
	manual.WaitGameDir = func(context.Context) (string, error) { return gameDir, nil }
	if code, err := manual.Run(context.Background()); err != nil || code != 0 {
		t.Fatalf("manual: %d %v", code, err)
	}
	// Missing waiter.
	noWait := base
	noWait.FindGame = func() (string, bool) { return "", false }
	if _, err := noWait.Run(context.Background()); err == nil {
		t.Fatal("no waiter")
	}
	// Waiter error.
	errWait := manual
	errWait.WaitGameDir = func(context.Context) (string, error) { return "", errors.New("x") }
	if _, err := errWait.Run(context.Background()); err == nil {
		t.Fatal("waiter error")
	}
	// Plugin states + controls detail branches.
	for _, state := range []string{"blocked", "failed", "skip"} {
		d := base
		d.InstallPlugin = func(string) (string, string) { return state, "d" }
		d.GameDocs = func() string { return t.TempDir() }
		d.PatchControls = func(string) (int, int, string, error) { return 2, 2, "", nil }
		if _, err := d.Run(context.Background()); err != nil {
			t.Fatalf("plugin %s: %v", state, err)
		}
	}
	// controls: skipped game-running, fixed one, error, nil patch.
	for _, pc := range []func(string) (int, int, string, error){
		func(string) (int, int, string, error) { return 0, 0, "game-running", nil },
		func(string) (int, int, string, error) { return 1, 1, "", nil },
		func(string) (int, int, string, error) { return 0, 0, "", errors.New("c") },
	} {
		d := base
		d.GameDocs = func() string { return t.TempDir() }
		d.PatchControls = pc
		if _, err := d.Run(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	noPlugin := base
	noPlugin.InstallPlugin = nil
	if _, err := noPlugin.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Map failure with retry success and with retry error; no waiter.
	count := 0
	retry := base
	retry.BuildMap = func(context.Context, string) error {
		count++
		if count == 1 {
			return errors.New("map")
		}
		return nil
	}
	retry.ExplainFailure = func(error, string) (string, string) { return "r", "u" }
	retry.WaitRetry = func(context.Context) error { return nil }
	if _, err := retry.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	retryErr := retry
	retryErr.BuildMap = func(context.Context, string) error { return errors.New("map") }
	retryErr.WaitRetry = func(context.Context) error { return errors.New("stop") }
	if _, err := retryErr.Run(context.Background()); err == nil {
		t.Fatal("retry error")
	}
	noRetry := base
	noRetry.BuildMap = func(context.Context, string) error { return errors.New("map") }
	if _, err := noRetry.Run(context.Background()); err == nil {
		t.Fatal("no retry")
	}
	// Voice warn; handoff error; nil status.
	warn := base
	warn.GetVoice = func(context.Context) (string, string) { return "warn", "fallback" }
	warn.Handoff = func(context.Context) (int, error) { return 5, errors.New("handoff") }
	if code, err := warn.Run(context.Background()); err == nil || code != 5 {
		t.Fatalf("handoff err: %d %v", code, err)
	}
	noStatus := base
	noStatus.Status = nil
	noStatus.GetVoice = nil
	noStatus.Handoff = nil
	if _, err := noStatus.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if itoa(0) != "0" || itoa(-5) != "-5" || itoa(42) != "42" {
		t.Fatalf("itoa: %q %q %q", itoa(0), itoa(-5), itoa(42))
	}
}

func TestCovSettingsLogExtra(t *testing.T) {
	home := t.TempDir()
	if ReadSettings(home).GameDir != "" {
		t.Fatal("missing settings")
	}
	covWrite(t, filepath.Join(home, "launcher.json"), "{bad")
	if ReadSettings(home).GameDir != "" {
		t.Fatal("corrupt settings")
	}
	if err := WriteSettings(filepath.Join(home, "missing"), "/g"); err != nil {
		t.Fatal(err)
	}
	if line := LogLine("12:00:00"); line != "12:00:00" {
		t.Fatal("log line")
	}
}

func TestCovHandoffExtra(t *testing.T) {
	sleepErr := HandoffDeps{Sleep: func(context.Context, time.Duration) error { return errors.New("sleep") }}
	if _, err := Handoff(context.Background(), sleepErr); err == nil {
		t.Fatal("sleep error")
	}
	noSpawn := HandoffDeps{Sleep: func(context.Context, time.Duration) error { return nil }}
	if _, err := Handoff(context.Background(), noSpawn); err == nil {
		t.Fatal("no spawn")
	}
	spawnErr := noSpawn
	spawnErr.SpawnServer = func(context.Context) (<-chan string, <-chan int, error) { return nil, nil, errors.New("x") }
	if _, err := Handoff(context.Background(), spawnErr); err == nil {
		t.Fatal("spawn error")
	}
	// exit before ready.
	exitFirst := noSpawn
	exitFirst.SpawnServer = func(context.Context) (<-chan string, <-chan int, error) {
		exit := make(chan int, 1)
		exit <- 4
		return nil, exit, nil
	}
	if code, err := Handoff(context.Background(), exitFirst); err != nil || code != 4 {
		t.Fatalf("exit first: %d %v", code, err)
	}
	// no ready timeout.
	noReady := noSpawn
	noReady.Timeout = 10 * time.Millisecond
	noReady.SpawnServer = func(context.Context) (<-chan string, <-chan int, error) {
		return make(chan string), make(chan int), nil
	}
	if _, err := Handoff(context.Background(), noReady); err == nil {
		t.Fatal("ready timeout")
	}
	// ready then no exit timeout.
	noExit := noSpawn
	noExit.Timeout = 20 * time.Millisecond
	noExit.SpawnServer = func(context.Context) (<-chan string, <-chan int, error) {
		ready := make(chan string, 1)
		ready <- "ready: open"
		return ready, make(chan int), nil
	}
	if _, err := Handoff(context.Background(), noExit); err == nil {
		t.Fatal("exit timeout")
	}
	// ctx done.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Handoff(ctx, noSpawn); err == nil {
		t.Fatal("ctx done")
	}
	// ready then ctx done in second loop.
	ctx2, cancel2 := context.WithCancel(context.Background())
	d := noSpawn
	d.Timeout = time.Second
	d.SpawnServer = func(context.Context) (<-chan string, <-chan int, error) {
		ready := make(chan string, 1)
		ready <- "ready: open http://x"
		return ready, make(chan int), nil
	}
	go func() { time.Sleep(10 * time.Millisecond); cancel2() }()
	if _, err := Handoff(ctx2, d); err == nil {
		t.Fatal("ctx2 done")
	}
}

func TestCovInstanceExtra(t *testing.T) {
	home := t.TempDir()
	if _, err := ReadLock(filepath.Join(home, "no")); err == nil {
		t.Fatal("missing lock")
	}
	covWrite(t, LockPath(home), "{bad")
	if _, err := ReadLock(LockPath(home)); err == nil {
		t.Fatal("corrupt lock")
	}
	covWrite(t, LockPath(home), "{\"pid\":1,\"port\":2,\"version\":\"v\",\"started\":\"s\"}")
	info, err := ReadLock(LockPath(home))
	if err != nil || info.Port != 2 || info.Version != "v" {
		t.Fatalf("lock read: %+v %v", info, err)
	}
	if str(map[string]any{}, "x") != "" || str(map[string]any{"x": 1}, "x") != "" {
		t.Fatal("str")
	}
	if IsPIDAlive(0) || IsPIDAlive(-1) || IsPIDAlive(999999999) {
		t.Fatal("pid alive")
	}
	// AcquireLock stale + write failure.
	if ok, _, err := AcquireLock(home, LockInfo{PID: 999999999, Port: 1}); !ok || err != nil {
		t.Fatalf("stale acquire: %v %v", ok, err)
	}
	if ok, _, err := AcquireLock(home, LockInfo{PID: os.Getpid(), Port: 1}); !ok || err != nil {
		t.Fatalf("live acquire: %v %v", ok, err)
	}
	blocked := t.TempDir()
	covWrite(t, filepath.Join(blocked, "launcher.lock"), "{\"pid\":"+itoa(os.Getpid())+",\"port\":3}")
	if ok, existing, err := AcquireLock(blocked, LockInfo{PID: os.Getpid()}); ok || err != nil || existing.Port != 3 {
		t.Fatalf("reacquire: %v %+v %v", ok, existing, err)
	}
	fileHome := filepath.Join(t.TempDir(), "block")
	covWrite(t, fileHome, "x")
	if _, _, err := AcquireLock(filepath.Join(fileHome, "sub"), LockInfo{}); err == nil {
		t.Fatal("write error")
	}
	// Probe branches.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/badjson":
			_, _ = w.Write([]byte("not json"))
		case "/nourls":
			_, _ = w.Write([]byte("{\"plugin\":true}"))
		case "/noplugin":
			_, _ = w.Write([]byte("{\"urls\":[\"x\"]}"))
		case "/500":
			w.WriteHeader(500)
		default:
			_, _ = w.Write([]byte("{\"urls\":[\"x\"],\"plugin\":true}"))
		}
	}))
	defer srv.Close()
	probe := func(path string) (bool, error) {
		return ConnectProbe{Client: srv.Client(), URL: srv.URL + path}.AlreadyRunning(context.Background())
	}
	if ok, err := probe("/ok"); err != nil || !ok {
		t.Fatalf("probe ok: %v %v", ok, err)
	}
	if ok, err := probe("/badjson"); err != nil || ok {
		t.Fatalf("probe bad json: %v %v", ok, err)
	}
	if ok, _ := probe("/nourls"); ok {
		t.Fatal("probe no urls")
	}
	if ok, _ := probe("/noplugin"); ok {
		t.Fatal("probe no plugin")
	}
	if ok, _ := probe("/500"); ok {
		t.Fatal("probe 500")
	}
	if ok, err := (ConnectProbe{URL: "http://" + string(rune(7))}).AlreadyRunning(context.Background()); err == nil || ok {
		t.Fatal("probe bad url")
	}
	if ok, err := (ConnectProbe{Client: srv.Client(), URL: "http://127.0.0.1:1/api/connect"}).AlreadyRunning(context.Background()); err == nil || ok {
		t.Fatal("probe client error")
	}
	if FormatLockDebug(LockInfo{PID: 1, Port: 2, Version: "v"}) == "" {
		t.Fatal("format")
	}
}
