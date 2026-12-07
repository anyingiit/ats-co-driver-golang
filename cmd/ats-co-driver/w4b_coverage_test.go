package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/cli"
	pl "ats-co-driver/internal/launcher"
)

func TestW4bLauncherFactoryAndClamp(t *testing.T) {
	old := newDefaultLauncher
	defer func() { newDefaultLauncher = old }()
	newDefaultLauncher = func(pl.DefaultConfig) (*pl.DefaultLauncher, error) { return nil, errors.New("factory") }
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "")
	t.Setenv("CODRIVER_PORT", "")
	// --legacy-launcher pins the pre-supervisor interactive flow (ADR-037).
	if code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{"home": t.TempDir(), "legacy-launcher": "1"}}); code != 1 || err == nil {
		t.Fatalf("factory error code=%d err=%v", code, err)
	}
	if clampParserPct(101) != 100 || clampParserPct(50) != 50 {
		t.Fatalf("clampParserPct")
	}
	if got := launcherServerCmd("true", []string{"x"}, []string{"A=1"}); got == nil || got.Env == nil {
		t.Fatalf("launcherServerCmd default")
	}
	p := cli.Parsed{Flags: map[string]string{"piper-exe": "/piper", "maplibre-dir": "/ml", "web-dir": "/web"}}
	env := strings.Join(handoffForwardEnv(p), " ")
	for _, want := range []string{"CODRIVER_PIPER_EXE=/piper", "CODRIVER_MAPLIBRE_DIR=/ml", "CODRIVER_WEB_DIR=/web"} {
		if !strings.Contains(env, want) {
			t.Fatalf("env %q missing %q", env, want)
		}
	}
}

func TestW4bSpawnPipeError(t *testing.T) {
	oldPipe, oldCmd := osPipe, launcherServerCmd
	defer func() { osPipe, launcherServerCmd = oldPipe, oldCmd }()
	osPipe = func() (*os.File, *os.File, error) { return nil, nil, errors.New("pipe") }
	launcherServerCmd = func(string, []string, []string) *exec.Cmd { return exec.Command("true") }
	s := &launcherServer{home: t.TempDir(), port: 1}
	if _, _, err := s.spawn(context.Background(), ""); err == nil {
		t.Fatal("pipe error expected")
	}
}

func TestW4bStopKillTimeout(t *testing.T) {
	oldWait := serverStopWait
	defer func() { serverStopWait = oldWait }()
	serverStopWait = 20 * time.Millisecond
	cmd := exec.Command("sh", "-c", "trap '' TERM; sleep 5")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	time.Sleep(100 * time.Millisecond)
	s := &launcherServer{cmd: cmd, done: done}
	start := time.Now()
	s.stop()
	if time.Since(start) > 2*time.Second {
		t.Fatal("stop did not kill promptly")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("process not reaped after kill")
	}
}

func TestW4bTeeLogOpenError(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "logs", "server.log"), 0o755); err != nil {
		t.Fatal(err)
	}
	teeServerOutput(io.NopCloser(strings.NewReader("")), home, make(chan string, 1))
}
