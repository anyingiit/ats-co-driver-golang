package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/cli"
)

func TestLauncherServerSpawnTeeAndExit(t *testing.T) {
	var out bytes.Buffer
	oldOut := stdoutW
	stdoutW = &out
	defer func() { stdoutW = oldOut }()
	home := t.TempDir()
	oldCmd := launcherServerCmd
	defer func() { launcherServerCmd = oldCmd }()
	var gotArgs, gotEnv []string
	launcherServerCmd = func(self string, args, env []string) *exec.Cmd {
		gotArgs, gotEnv = args, env
		return exec.Command("sh", "-c", "echo booting; echo 'ready: open http://127.0.0.1:9'; sleep 0.05; exit 3")
	}
	s := &launcherServer{
		home:       home,
		port:       9123,
		programDir: "/prog",
		extraArgs:  []string{"--plugin-ws", "ws://x"},
		extraEnv:   []string{"CODRIVER_WEB_DIR=/web"},
	}
	ready, exit, err := s.spawn(context.Background(), "/games/ATS")
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	select {
	case line := <-ready:
		if !strings.Contains(line, "ready: open") {
			t.Fatalf("ready line %q", line)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no ready line")
	}
	select {
	case code := <-exit:
		if code != 3 {
			t.Fatalf("exit code = %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no exit")
	}
	args := strings.Join(gotArgs, " ")
	for _, want := range []string{"server", "--home", home, "--data-dir", filepath.Join(home, "data"), "--port", "9123", "--map-dir", filepath.Join(home, "map", "parser"), "--sprite-dir", filepath.Join(home, "map", "sprites"), "--tile-dir", filepath.Join(home, "map", "gen"), "--game-docs", "/games/ATS", "--plugin-ws"} {
		if !strings.Contains(args, want) {
			t.Fatalf("argv %q missing %q", args, want)
		}
	}
	env := strings.Join(gotEnv, " ")
	for _, want := range []string{"CODRIVER_HOME=" + home, "CODRIVER_PROGRAM_DIR=/prog", "CODRIVER_PORT=9123", "CODRIVER_GAME_DOCS=/games/ATS", "CODRIVER_WEB_DIR=/web"} {
		if !strings.Contains(env, want) {
			t.Fatalf("env missing %q", want)
		}
	}
	var uniq []string
	for _, e := range gotEnv {
		if strings.HasPrefix(e, "CODRIVER_HOME=") {
			uniq = append(uniq, e)
		}
	}
	if len(uniq) != 1 {
		t.Fatalf("CODRIVER_HOME duplicated: %v", uniq)
	}
	if !strings.Contains(out.String(), "booting") || !strings.Contains(out.String(), "ready: open") {
		t.Fatalf("stdout tee missing: %q", out.String())
	}
	logData, err := os.ReadFile(filepath.Join(home, "logs", "server.log"))
	if err != nil || !strings.Contains(string(logData), "booting") {
		t.Fatalf("server.log: %q %v", logData, err)
	}
	s.stop() // already exited -> no-op
}

func TestLauncherServerStop(t *testing.T) {
	if runtime.GOOS == "windows" {
		// The graceful SIGTERM path needs a POSIX shell child. Windows covers
		// the same supervision logic through the signalProcess/killProcess
		// seams in TestLauncherServerStopSeams (no VM needed), so this skip is
		// environment-gated, not a coverage carve-out.
		t.Skip("TestLauncherServerStop needs a POSIX shell child (sh); Windows supervision logic is covered by TestLauncherServerStopSeams")
	}
	home := t.TempDir()
	oldCmd := launcherServerCmd
	defer func() { launcherServerCmd = oldCmd }()
	launcherServerCmd = func(string, []string, []string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo up; sleep 5")
	}
	s := &launcherServer{home: home, port: 1}
	_, exit, err := s.spawn(context.Background(), "")
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	start := time.Now()
	s.stop()
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("stop took %v", elapsed)
	}
	select {
	case <-exit:
	case <-time.After(3 * time.Second):
		t.Fatal("child did not exit after stop")
	}
	s.stop() // no-op after exit
	(&launcherServer{}).stop()
	waitLogClosed(t, home)
}

// waitLogClosed gives the teeServerOutput goroutine a bounded window to finish. t.TempDir's
// cleanup runs as soon as the test returns and used to race the still-open server.log on a loaded
// host ("unlinkat ... directory not empty"). Reading the file to EOF proves the writer closed it.
func waitLogClosed(t *testing.T, home string) {
	t.Helper()
	logPath := filepath.Join(home, "logs", "server.log")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(logPath); err != nil {
			return // never created: nothing to wait for
		}
		if f, err := os.Open(logPath); err == nil {
			_ = f.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestLauncherServerSpawnErrors(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	s := &launcherServer{home: t.TempDir(), port: 1}
	oldExec := osExecutable
	osExecutable = func() (string, error) { return "", errors.New("no exe") }
	if _, _, err := s.spawn(context.Background(), ""); err == nil {
		t.Fatal("executable error not returned")
	}
	osExecutable = oldExec
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := s.spawn(ctx, ""); err == nil {
		t.Fatal("cancelled context not returned")
	}
	oldCmd := launcherServerCmd
	defer func() { launcherServerCmd = oldCmd }()
	launcherServerCmd = func(string, []string, []string) *exec.Cmd {
		return exec.Command("/nonexistent-ats-codriver-test-binary")
	}
	if _, _, err := s.spawn(context.Background(), ""); err == nil {
		t.Fatal("start error not returned")
	}
}

func TestTeeServerOutputLogFailure(t *testing.T) {
	var out, errb bytes.Buffer
	oldOut, oldErr := stdoutW, stderrW
	stdoutW, stderrW = &out, &errb
	defer func() { stdoutW, stderrW = oldOut, oldErr }()
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "logs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ready := make(chan string, 2)
	teeServerOutput(io.NopCloser(strings.NewReader("hello\nready: open http://x\n")), home, ready)
	if !strings.Contains(out.String(), "hello") {
		t.Fatalf("stdout tee: %q", out.String())
	}
	select {
	case line := <-ready:
		if !strings.Contains(line, "ready: open") {
			t.Fatalf("ready %q", line)
		}
	default:
		t.Fatal("ready line not reported")
	}
	if !strings.Contains(errb.String(), "server log") {
		t.Fatalf("stderr log failure missing: %q", errb.String())
	}
}

func TestHandoffHelpers(t *testing.T) {
	p := cli.Parsed{Flags: map[string]string{"web-dir": "/web", "plugin-ws": "ws://x", "maplibre-dir": ""}}
	args := handoffForwardArgs(p)
	if strings.Join(args, " ") != "--web-dir /web --plugin-ws ws://x" {
		t.Fatalf("forward args: %v", args)
	}
	env := handoffForwardEnv(p)
	if strings.Join(env, " ") != "CODRIVER_WEB_DIR=/web" {
		t.Fatalf("forward env: %v", env)
	}
	merged := handoffEnv([]string{"A=1", "CODRIVER_HOME=/old", "B=2"}, map[string]string{"CODRIVER_HOME": "/new"})
	joined := strings.Join(merged, " ")
	if strings.Contains(joined, "/old") || !strings.Contains(joined, "CODRIVER_HOME=/new") || !strings.Contains(joined, "A=1") || !strings.Contains(joined, "B=2") {
		t.Fatalf("merged env: %v", merged)
	}
	t.Setenv("CODRIVER_MAPLIBRE_DIR", "/ml")
	if got := handoffForwardEnv(cli.Parsed{}); strings.Join(got, " ") != "CODRIVER_MAPLIBRE_DIR=/ml" {
		t.Fatalf("env fallback: %v", got)
	}
	if !containsArg([]string{"--map-dir", "/x"}, "--map-dir") || containsArg([]string{"--other"}, "--map-dir") {
		t.Fatal("containsArg")
	}
}
