package main

// Supervised entry point coverage (ADR-037): runSupervise wiring, its helpers
// and the production `superviseDepsDefault` composition. Every external world
// (children, lock, listener, probe, browser, ports) is injected, so no child
// process is started and no real browser/port is touched.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/cli"
	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/supervisor"
)

func TestRunSuperviseDefaultsAndSkipPrepare(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	// Clear every product env var so the frozen defaults are actually used.
	for _, key := range []string{"CODRIVER_PROGRAM_DIR", "CODRIVER_SKIP_PREPARE", "CODRIVER_PORT",
		"CODRIVER_CONTROL_PORT", "CODRIVER_SIDECAR_PORT", "CODRIVER_GAME_DOCS",
		"CODRIVER_PLUGIN_IPC", "CODRIVER_NO_BROWSER", "CODRIVER_NO_PLUGIN"} {
		t.Setenv(key, "")
	}
	t.Setenv("CODRIVER_SKIP_PREPARE", "1")
	deps, cap := captureSuperviseDeps(t)
	programDir := t.TempDir()
	code, err := runSupervise(context.Background(), cli.Parsed{Flags: map[string]string{
		"home":            t.TempDir(),
		"program-dir":     programDir,
		"skip-prepare":    "1",
		"no-browser":      "1",
		"no-plugin":       "1",
		"game-docs":       "/games/ATS",
		"sidecar-ipc":     "unix:/tmp/x.sock",
		"control-port":    "9124",
		"sidecar-port":    "25566",
		"CODRIVER_NOPE_X": "ignored",
	}}, deps)
	if err != nil || code != 0 {
		t.Fatalf("skip-prepare run: code=%d err=%v", code, err)
	}
	if cap.cfg.SkipPrepare != true || cap.cfg.NoBrowser != true || cap.cfg.NoPlugin != true {
		t.Fatalf("skip/no flags not wired: %+v", cap.cfg)
	}
	if cap.cfg.GameDocs != "/games/ATS" || cap.cfg.SidecarIPC != "unix:/tmp/x.sock" || cap.cfg.ProgramDir != programDir {
		t.Fatalf("config not wired: %+v", cap.cfg)
	}
	if cap.deps.Prepare != nil {
		t.Fatal("--skip-prepare must not assemble first-run steps")
	}
	// No flags at all: the frozen defaults must be used.
	deps2, cap2 := captureSuperviseDeps(t)
	if code, err := runSupervise(context.Background(), cli.Parsed{}, deps2); err != nil || code != 0 {
		t.Fatalf("defaults: code=%d err=%v", code, err)
	}
	if cap2.cfg.ServerPort != supervisor.DefaultServerPort ||
		cap2.cfg.ControlPort != supervisor.DefaultControlPort ||
		cap2.cfg.SidecarPort != supervisor.DefaultSidecarPort {
		t.Fatalf("frozen port defaults not used: %+v", cap2.cfg)
	}
	if cap2.cfg.ProgramDir == "" {
		t.Fatal("program dir must resolve to a directory")
	}
}

func TestRunSupervisePortErrors(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("CODRIVER_PROGRAM_DIR", "")
	deps, _ := captureSuperviseDeps(t)
	cases := []map[string]string{
		{"port": "bad"},
		{"control-port": "-2"},
		{"sidecar-port": "70000"},
	}
	for _, flags := range cases {
		flags["home"] = t.TempDir()
		code, err := runSupervise(context.Background(), cli.Parsed{Flags: flags}, deps)
		if code != 2 || err == nil || !errors.Is(err, cli.ErrUsage) {
			t.Fatalf("flags %v: code=%d err=%v", flags, code, err)
		}
	}
}

func TestRunSupervisePrepareStepsError(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	deps, cap := captureSuperviseDeps(t)
	cap.prepareErr = errors.New("prepare assembly failed")
	code, err := runSupervise(context.Background(), cli.Parsed{Flags: map[string]string{"home": t.TempDir()}}, deps)
	if code != 1 || err == nil || !strings.Contains(err.Error(), "prepare assembly failed") {
		t.Fatalf("prepare error: code=%d err=%v", code, err)
	}
}

func TestPortFlag(t *testing.T) {
	t.Setenv("CODRIVER_TEST_PORT_X", "")
	if v, err := portFlag(cli.Parsed{Flags: map[string]string{}}, "port", "CODRIVER_TEST_PORT_X", 8080); err != nil || v != 8080 {
		t.Fatalf("default: %d %v", v, err)
	}
	if v, err := portFlag(cli.Parsed{Flags: map[string]string{"port": "9123"}}, "port", "CODRIVER_TEST_PORT_X", 8080); err != nil || v != 9123 {
		t.Fatalf("flag: %d %v", v, err)
	}
	t.Setenv("CODRIVER_TEST_PORT_X", "9300")
	if v, err := portFlag(cli.Parsed{Flags: map[string]string{}}, "port", "CODRIVER_TEST_PORT_X", 8080); err != nil || v != 9300 {
		t.Fatalf("env: %d %v", v, err)
	}
	if _, err := portFlag(cli.Parsed{Flags: map[string]string{"port": "nope"}}, "port", "CODRIVER_TEST_PORT_X", 8080); err == nil {
		t.Fatal("invalid flag accepted")
	}
}

func TestDefaultProgramDir(t *testing.T) {
	old := osExecutable
	defer func() { osExecutable = old }()
	osExecutable = func() (string, error) { return "/opt/codriver/bin/ats-co-driver", nil }
	if got := defaultProgramDir(); got != "/opt/codriver/bin" {
		t.Fatalf("program dir = %q", got)
	}
	osExecutable = func() (string, error) { return "", errors.New("no exe") }
	if got := defaultProgramDir(); got != "." {
		t.Fatalf("fallback = %q", got)
	}
}

func TestControlListener(t *testing.T) {
	ln, err := controlListener(0)
	if err != nil {
		t.Fatalf("control listener: %v", err)
	}
	addr := ln.Addr().(*net.TCPAddr)
	if addr.IP.String() != "127.0.0.1" || addr.Port == 0 {
		t.Fatalf("control listener not loopback: %v", addr)
	}
	_ = ln.Close()
}

func TestPickDashboardPort(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	// Port 0 asks for an ephemeral free port.
	if p, err := pickDashboardPort(0); err != nil || p == 0 {
		t.Fatalf("ephemeral: %d %v", p, err)
	}
	// A free port is kept as-is.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	free := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	if p, err := pickDashboardPort(free); err != nil || p != free {
		t.Fatalf("free port changed: %d %v", p, err)
	}
	// An occupied port falls back to a free ephemeral one.
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	taken := occupied.Addr().(*net.TCPAddr).Port
	p, err := pickDashboardPort(taken)
	if err != nil || p == taken || p == 0 {
		t.Fatalf("occupied port fallback: %d %v", p, err)
	}
	// A failing listen on the preferred port falls back to the ephemeral
	// freePort path (which listens on :0 and therefore still succeeds).
	listenTCP = func(network, addr string) (net.Listener, error) {
		if strings.HasSuffix(addr, ":0") {
			return net.Listen(network, addr)
		}
		return nil, errors.New("listen")
	}
	if p, err := pickDashboardPort(8080); err != nil || p == 0 || p == 8080 {
		t.Fatalf("listen failure fallback: %d %v", p, err)
	}
}

func TestSysProberGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	status, body, err := sysProber{}.Get(context.Background(), srv.URL)
	if err != nil || status != http.StatusOK || !strings.Contains(string(body), `"ok"`) {
		t.Fatalf("probe: status=%d body=%q err=%v", status, body, err)
	}
}

func TestSysLockAdapter(t *testing.T) {
	lock, err := sysLock(filepath.Join(t.TempDir(), "supervisor.lock"))
	if err != nil {
		t.Fatalf("sys lock: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	// An empty path is a caller bug reported by internal/sys (not ErrLocked).
	if _, err := sysLock(""); err == nil {
		t.Fatal("empty lock path must fail")
	}
}

func TestOpenBrowserHonoursNoBrowser(t *testing.T) {
	// CODRIVER_NO_BROWSER short-circuits before any platform command runs, so
	// this proves the production opener wiring without launching a browser.
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	if err := openBrowser("http://127.0.0.1:8080/"); err != nil {
		t.Fatalf("no-browser open: %v", err)
	}
}

func TestSuperviseDepsDefaultWiring(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	deps := superviseDepsDefault()
	if deps.spawner == nil || deps.prober == nil || deps.lock == nil || deps.listen == nil || deps.open == nil || deps.pickPort == nil {
		t.Fatalf("default wiring has nil ports: %+v", deps)
	}
	// newSupervisor closure: building the supervisor is pure (no I/O).
	sup := deps.newSupervisor(supervisor.Config{Home: t.TempDir()}, supervisor.Deps{})
	if sup == nil {
		t.Fatal("newSupervisor returned nil")
	}
	// prepareSteps closure: assembles the headless first-run steps.
	home := t.TempDir()
	steps, err := deps.prepareSteps(launcher.PrepareConfig{Version: "test", Home: home, ProgramDir: t.TempDir()})
	if err != nil {
		t.Fatalf("prepare steps: %v", err)
	}
	if steps == nil {
		t.Fatal("prepare steps nil")
	}
	if ps, ok := steps.(interface{ Stop() }); ok {
		ps.Stop()
	}
}

func TestRunSuperviseCommand(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("CODRIVER_SKIP_PREPARE", "1")
	old := superviseCommandDeps
	superviseCommandDeps = func() superviseDeps {
		d, cap := captureSuperviseDeps(t)
		cap.ran = true
		return d
	}
	defer func() { superviseCommandDeps = old }()
	code, err := runSuperviseCommand(context.Background(), cli.Parsed{Flags: map[string]string{
		"home":         t.TempDir(),
		"skip-prepare": "1",
		"no-browser":   "1",
	}})
	if err != nil || code != 0 {
		t.Fatalf("explicit supervise: code=%d err=%v", code, err)
	}
	if superviseCommandDeps == nil {
		t.Fatal("deps factory must be wired")
	}
}
