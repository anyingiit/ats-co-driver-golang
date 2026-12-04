package launcher

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/platform"
)

type noopExec struct{}

func (noopExec) Run(string, ...string) (string, int, error) { return "", 0, nil }

func TestLogger(t *testing.T) {
	home := t.TempDir()
	var out bytes.Buffer
	lg, err := NewLogger(home, &out)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.Log("hello", 42)
	lg.Logf("fmt", "a", "b")
	if !regexp.MustCompile("^[0-9]{2}:[0-9]{2}:[0-9]{2} hello 42\n").MatchString(out.String()) {
		t.Fatalf("log line: %q", out.String())
	}
	if !strings.Contains(out.String(), "fmt a b") {
		t.Fatalf("logf line missing: %q", out.String())
	}
	data, err := os.ReadFile(filepath.Join(home, "logs", "launcher.log"))
	if err != nil || !strings.Contains(string(data), "hello 42") {
		t.Fatalf("launcher.log: %q %v", data, err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	lg.Log("after close") // nil file branch
	var nilLogger *Logger
	nilLogger.Log("ignored")
	nilLogger.Logf("ignored")
	if err := nilLogger.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
	// Discard output and a non-directory home error branch.
	discard, err := NewLogger(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("NewLogger discard: %v", err)
	}
	discard.Log("discarded")
	_ = discard.Close()
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLogger(blocked, nil); err == nil {
		t.Fatal("NewLogger on a file must fail")
	}
}

func TestSetupServerListenOn(t *testing.T) {
	srv := NewSetupServer(SetupDeps{Status: NewStatus("1.0.4")})
	if err := srv.ListenOn(nil); err == nil {
		t.Fatal("nil listener must fail")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.ListenOn(ln); err != nil {
		t.Fatalf("ListenOn: %v", err)
	}
	resp, err := http.Get("http://" + srv.Addr() + "/setup/status")
	if err != nil {
		t.Fatalf("GET status: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln2.Close()
	if err := srv.ListenOn(ln2); err == nil {
		t.Fatal("second ListenOn must fail")
	}
	if err := srv.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestHandoffNegativeTimeout(t *testing.T) {
	sleep := func(context.Context, time.Duration) error { return nil }
	ready := make(chan string, 1)
	exit := make(chan int, 1)
	ready <- "ready: open http://x"
	exit <- 7
	code, err := Handoff(context.Background(), HandoffDeps{
		Sleep:       sleep,
		SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return ready, exit, nil },
		Timeout:     -1,
	})
	if err != nil || code != 7 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	// Exit before ready with no timeout.
	exitOnly := make(chan int, 1)
	exitOnly <- 5
	code, err = Handoff(context.Background(), HandoffDeps{
		Sleep:       sleep,
		SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return make(chan string), exitOnly, nil },
		Timeout:     -1,
	})
	if err != nil || code != 5 {
		t.Fatalf("exit first: code=%d err=%v", code, err)
	}
	// Cancellation while the server runs terminates the wait.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready2 := make(chan string, 1)
	ready2 <- "ready: open http://x"
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()
	if _, err := Handoff(ctx, HandoffDeps{
		Sleep:       sleep,
		SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return ready2, make(chan int), nil },
		Timeout:     -1,
	}); err == nil {
		t.Fatal("cancelled handoff must error")
	}
}

func TestStatusSetErrorText(t *testing.T) {
	st := NewStatus("1.0.4")
	st.SetErrorText("boom")
	snap := st.Snapshot()
	if snap["error"] != "boom" {
		t.Fatalf("error = %v", snap["error"])
	}
	if _, ok := snap["reportUrl"]; ok {
		t.Fatal("reportUrl must stay absent")
	}
	st.ClearError()
	if snap := st.Snapshot(); snap["error"] != "" || snap["reportUrl"] != nil {
		t.Fatalf("cleared: %v", snap)
	}
}

func TestFlowLogsAndMapDetail(t *testing.T) {
	var lines []string
	attempts := 0
	d := FlowDeps{
		Status:   NewStatus("1.0.4"),
		FindGame: func() (string, bool) { return "/games/ATS", true },
		BuildMap: func(context.Context, string) error {
			attempts++
			if attempts == 1 {
				return &MapBuildError{Label: "parse", Err: errors.New("boom")}
			}
			return nil
		},
		WaitRetry: func(context.Context) error { return nil },
		GetVoice:  func(context.Context) (string, string) { return "ok", "Amy is ready" },
		Handoff:   func(context.Context) (int, error) { return 0, nil },
		Log:       func(line string) { lines = append(lines, line) },
		MapDetail: func() string { return "Built in 2.0 min" },
	}
	if _, err := d.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{
		"[game] ok /games/ATS",
		"map build failed: parse failed: boom",
		"[map] fail",
		"[map] ok Built in 2.0 min",
		"[voice] ok Amy is ready",
		"[server] ok Running",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("log lines missing %q:\n%s", want, joined)
		}
	}
	// Empty MapDetail falls back to the default detail.
	d.MapDetail = func() string { return "" }
	d.Status = NewStatus("1.0.4")
	lines = nil
	if _, err := d.Run(context.Background()); err != nil {
		t.Fatalf("Run 2: %v", err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "[map] ok Up to date") {
		t.Fatalf("fallback map detail:\n%s", strings.Join(lines, "\n"))
	}
}

func TestAssembledLauncherHelpers(t *testing.T) {
	home := t.TempDir()
	rt := platform.New(platform.Config{Kind: platform.KindDarwin, Home: t.TempDir(), Exec: noopExec{}, TempDir: t.TempDir()})
	l, err := NewDefaultLauncher(DefaultConfig{Version: "1.0.4", Home: home, Runtime: rt, Port: 1234, NoBrowser: true})
	if err != nil {
		t.Fatalf("NewDefaultLauncher: %v", err)
	}
	if l.Status() == nil || l.SetupServer() == nil || l.FlowDeps() == nil || l.Logger() == nil {
		t.Fatal("launcher accessors")
	}
	if l.FlowDeps().InstallPlugin == nil || l.FlowDeps().PatchControls == nil {
		t.Fatal("default flow must install the plugin")
	}
	if got := l.resolveGameDocs(); got != filepath.Join(rt.HomeDir(), "Library", "Application Support", "American Truck Simulator") {
		t.Fatalf("default game docs = %q", got)
	}
	l.setError("bad")
	if snap := l.Status().Snapshot(); snap["error"] != "bad" {
		t.Fatalf("setError: %v", snap)
	}
	l.stopServer() // no server yet: no-op
	l.Close()
	l.Close() // second Close is a no-op
	// NoPlugin leaves both plugin hooks nil.
	l2, err := NewDefaultLauncher(DefaultConfig{Version: "1.0.4", Home: t.TempDir(), Runtime: rt, NoPlugin: true})
	if err != nil {
		t.Fatal(err)
	}
	if l2.FlowDeps().InstallPlugin != nil || l2.FlowDeps().PatchControls != nil {
		t.Fatal("NoPlugin must skip plugin hooks")
	}
	l2.Close()
	// Asset read failure branches.
	if _, err := NewDefaultLauncher(DefaultConfig{Home: t.TempDir(), Runtime: rt, ReadAsset: func(string) ([]byte, error) {
		return nil, errors.New("page")
	}}); err == nil {
		t.Fatal("page asset error must fail assembly")
	}
	calls := 0
	if _, err := NewDefaultLauncher(DefaultConfig{Home: t.TempDir(), Runtime: rt, ReadAsset: func(string) ([]byte, error) {
		calls++
		if calls == 1 {
			return []byte("<html></html>"), nil
		}
		return nil, errors.New("icon")
	}}); err == nil {
		t.Fatal("icon asset error must fail assembly")
	}
	// Home fallback failure on an unsupported platform.
	if _, err := NewDefaultLauncher(DefaultConfig{Runtime: platform.New(platform.Config{Kind: platform.KindUnknown})}); err == nil {
		t.Fatal("unsupported home must fail assembly")
	}
	// Logger creation failure.
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDefaultLauncher(DefaultConfig{Home: blocked, Runtime: rt}); err == nil {
		t.Fatal("logger home failure must fail assembly")
	}
}

func TestInstalledPluginStates(t *testing.T) {
	home := t.TempDir()
	prog := t.TempDir()
	gameDir := filepath.Join(t.TempDir(), "American Truck Simulator")
	rt := platform.New(platform.Config{Kind: platform.KindDarwin, Home: t.TempDir(), Exec: noopExec{}, TempDir: t.TempDir(), ProgramDir: prog})
	lg, err := NewLogger(home, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer lg.Close()
	l := &DefaultLauncher{cfg: DefaultConfig{Home: home, ProgramDir: prog, Version: "1.0.4"}, runtime: rt, logger: lg}
	// Missing plugin source -> failed state (generic message branch).
	state, detail := l.installPlugin(gameDir)
	if state != platform.PluginFailed || detail == "" {
		t.Fatalf("missing source: %q %q", state, detail)
	}
	// Copy the artifact -> installed, then up to date.
	writeTestFile(t, filepath.Join(prog, "plugin", rt.PluginArtifactName()), "plugin")
	state, detail = l.installPlugin(gameDir)
	if state != platform.PluginInstalled || !strings.Contains(detail, "macOS") {
		t.Fatalf("installed: %q %q", state, detail)
	}
	state, detail = l.installPlugin(gameDir)
	if state != platform.PluginUpToDateStatus || detail != "Already installed" {
		t.Fatalf("up to date: %q %q", state, detail)
	}
	paths, err := platform.ReadPluginPaths(filepath.Join(home, "plugin-paths.txt"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("plugin-paths: %v %v", paths, err)
	}
}

func TestExecToolDefault(t *testing.T) {
	oldExe, oldCmd := launcherExecutable, launcherCommandContext
	defer func() { launcherExecutable, launcherCommandContext = oldExe, oldCmd }()
	home := t.TempDir()
	lg, err := NewLogger(home, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer lg.Close()
	l := &DefaultLauncher{cfg: DefaultConfig{Home: home, ProgramDir: "/prog"}, logger: lg}
	logPath := filepath.Join(home, "logs", "map-parse.log")
	launcherExecutable = func() (string, error) { return "/bin/sh", nil }
	launcherCommandContext = func(context.Context, string, ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo map-tool-output")
	}
	code, err := l.execTool(context.Background(), []string{"tools", "parser"}, logPath)
	if err != nil || code != 0 {
		t.Fatalf("execTool: code=%d err=%v", code, err)
	}
	data, err := os.ReadFile(logPath)
	if err != nil || !strings.Contains(string(data), "map-tool-output") {
		t.Fatalf("tool log: %q %v", data, err)
	}
	launcherCommandContext = func(context.Context, string, ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "exit 3")
	}
	if code, err := l.execTool(context.Background(), []string{"tools", "parser"}, logPath); code != 3 || err == nil {
		t.Fatalf("exit code: %d %v", code, err)
	}
	launcherCommandContext = func(context.Context, string, ...string) *exec.Cmd {
		return exec.Command("/nonexistent-ats-codriver-tool")
	}
	if code, err := l.execTool(context.Background(), []string{"tools", "parser"}, logPath); code != -1 || err == nil {
		t.Fatalf("run error: %d %v", code, err)
	}
	launcherExecutable = func() (string, error) { return "", errors.New("no exe") }
	if code, err := l.execTool(context.Background(), []string{"tools", "parser"}, logPath); code != -1 || err == nil {
		t.Fatalf("executable error: %d %v", code, err)
	}
	// Unwritable log path must not block the tool (REQ-LAUNCH-GO-005).
	launcherExecutable = func() (string, error) { return "/bin/sh", nil }
	launcherCommandContext = func(context.Context, string, ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "exit 0")
	}
	blocked := filepath.Join(home, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := l.execTool(context.Background(), []string{"tools", "parser"}, filepath.Join(blocked, "x.log")); code != 0 || err != nil {
		t.Fatalf("log failure: %d %v", code, err)
	}
}

func TestBuildMapUpToDate(t *testing.T) {
	home := t.TempDir()
	gameDir := t.TempDir()
	writeTestFile(t, filepath.Join(gameDir, "base_map.scs"), "scs")
	mapDir := filepath.Join(home, "map")
	fp, err := Fingerprint(gameDir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(mapDir, "stamp.json"), "{\"fingerprint\":\""+fp+"\",\"builder\":\"1.0.4\"}")
	writeTestFile(t, filepath.Join(mapDir, "gen", "usa-map.geojson"), "{}")
	writeTestFile(t, filepath.Join(mapDir, "parser", "usa-graph.json"), "{}")
	lg, err := NewLogger(home, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer lg.Close()
	l := &DefaultLauncher{cfg: DefaultConfig{Home: home, Version: "1.0.4"}, logger: lg, clock: time.Now}
	if err := l.buildMap(context.Background(), gameDir); err != nil {
		t.Fatalf("buildMap: %v", err)
	}
	if !l.mapUpToDate || l.mapDetail() != "Up to date" {
		t.Fatalf("up-to-date flags: %v %q", l.mapUpToDate, l.mapDetail())
	}
}

func TestPhaseLabelAndMergeEnv(t *testing.T) {
	cases := []struct {
		script string
		args   []string
		want   string
	}{
		{"parser", []string{"-i", "x"}, "parse"},
		{"generator", []string{"graph"}, "graph"},
		{"generator", []string{"map"}, "map"},
		{"generator", []string{"spritesheet"}, "icons"},
		{"generator", nil, "generator"},
	}
	for _, c := range cases {
		if got := phaseLabel(c.script, c.args); got != c.want {
			t.Fatalf("phaseLabel(%q, %v) = %q want %q", c.script, c.args, got, c.want)
		}
	}
	// Force the variable into the process environment so the "replace an existing key" branch is
	// deterministic: it used to depend on whether the host happened to export NO_COLOR.
	t.Setenv("CODRIVER_MERGE_ENV_PROBE", "old")
	merged := mergeEnv(map[string]string{"NO_COLOR": "1", "CODRIVER_MERGE_ENV_PROBE": "new"})
	probeSeen := 0
	for _, entry := range merged {
		if entry == "CODRIVER_MERGE_ENV_PROBE=new" {
			probeSeen++
		}
		if entry == "CODRIVER_MERGE_ENV_PROBE=old" {
			t.Fatalf("stale env entry kept: %q", entry)
		}
	}
	if probeSeen != 1 {
		t.Fatalf("replaced env entries = %d want 1", probeSeen)
	}
	seen := 0
	for _, entry := range merged {
		if strings.HasPrefix(entry, "NO_COLOR=") {
			seen++
			if entry != "NO_COLOR=1" {
				t.Fatalf("NO_COLOR = %q", entry)
			}
		}
	}
	if seen != 1 {
		t.Fatalf("NO_COLOR entries = %d", seen)
	}
	if _, err := ReadAsset(SetupPageName); err != nil {
		t.Fatalf("ReadAsset: %v", err)
	}
	if _, err := ReadAsset("does-not-exist"); err == nil {
		t.Fatal("missing asset must error")
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
