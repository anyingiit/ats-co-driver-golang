package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/internal/cli"
)

type readCloser struct{ io.Reader }

func (readCloser) Close() error { return nil }

type fakeProc struct {
	mu           sync.Mutex
	out          io.ReadCloser
	startErr     error
	waitErr      error
	sigErr       error
	waitCh       chan struct{}
	ignoreSignal bool
	killed       bool
}

func (f *fakeProc) StdoutPipe() (io.ReadCloser, error) { return f.out, nil }
func (f *fakeProc) Start() error                       { return f.startErr }
func (f *fakeProc) Wait() error {
	f.mu.Lock()
	ch := f.waitCh
	f.mu.Unlock()
	if ch != nil {
		<-ch
	}
	return f.waitErr
}
func (f *fakeProc) Signal(os.Signal) error {
	f.mu.Lock()
	if f.waitCh != nil && !f.ignoreSignal {
		close(f.waitCh)
		f.waitCh = nil
	}
	f.mu.Unlock()
	return f.sigErr
}
func (f *fakeProc) Kill() error {
	f.mu.Lock()
	f.killed = true
	if f.waitCh != nil {
		close(f.waitCh)
		f.waitCh = nil
	}
	f.mu.Unlock()
	return nil
}

func withVars(t *testing.T) (cleanup func()) {
	t.Helper()
	oldOut, oldErr := stdoutW, stderrW
	oldReady, oldExitTimeout := serverReadyTimeout, serverExitTimeout
	oldProc := newServerProcess
	oldExec := osExecutable
	oldListen := listenTCP
	oldGetenv := getenv
	var out, errb bytes.Buffer
	stdoutW, stderrW = &out, &errb
	cleanup = func() {
		stdoutW, stderrW = oldOut, oldErr
		serverReadyTimeout, serverExitTimeout = oldReady, oldExitTimeout
		newServerProcess = oldProc
		osExecutable = oldExec
		listenTCP = oldListen
		getenv = oldGetenv
	}
	return cleanup
}

func TestRunHeadlessBranches(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	// The no-port headless branch picks a free port only when neither the flag
	// nor CODRIVER_PORT is set; clear the host env so the case is deterministic.
	t.Setenv("CODRIVER_PORT", "")
	// ready then graceful exit.
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("ready: open http://x\n")}, waitCh: make(chan struct{})}, nil
	}
	code, err := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir())
	if err != nil || code != 0 {
		t.Fatalf("ready: %d %v", code, err)
	}
	// exit before ready with error and without.
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("")}, waitErr: errors.New("boom")}, nil
	}
	if code, err := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 1 || err == nil {
		t.Fatalf("exit before ready err: %d %v", code, err)
	}
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("")}}, nil
	}
	if code, err := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 0 || err != nil {
		t.Fatalf("exit before ready: %d %v", code, err)
	}
	// osExecutable error.
	osExecutable = func() (string, error) { return "", errors.New("no exe") }
	if code, err := runHeadless(context.Background(), cli.Parsed{}, t.TempDir()); code != 1 || err == nil {
		t.Fatalf("os executable: %d %v", code, err)
	}
	osExecutable = withVarsExecutable()
	// start error.
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("")}, startErr: errors.New("start")}, nil
	}
	if code, _ := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 1 {
		t.Fatal("start error")
	}
	// newServerProcess error.
	newServerProcess = func(string, []string, []string) (serverProcess, error) { return nil, errors.New("proc") }
	if code, _ := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 1 {
		t.Fatal("process error")
	}
	// context cancel then exit nil / error.
	for _, waitErr := range []error{nil, errors.New("wait")} {
		newServerProcess = func(string, []string, []string) (serverProcess, error) {
			return &fakeProc{out: readCloser{strings.NewReader("")}, waitCh: make(chan struct{}), waitErr: waitErr}, nil
		}
		ctx, cancel := context.WithCancel(context.Background())
		go func() { time.Sleep(50 * time.Millisecond); cancel() }()
		code, _ := runHeadless(ctx, cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir())
		if waitErr == nil && code != 0 {
			t.Fatalf("ctx nil: %d", code)
		}
		if waitErr != nil && code != 1 {
			t.Fatalf("ctx err: %d", code)
		}
	}
	// ready timeout.
	serverReadyTimeout = 20 * time.Millisecond
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("")}, waitCh: make(chan struct{})}, nil
	}
	if code, err := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 1 || err == nil {
		t.Fatalf("ready timeout: %d %v", code, err)
	}
	// exit timeout after signal.
	serverReadyTimeout, serverExitTimeout = time.Second, 20*time.Millisecond
	fp := &fakeProc{out: readCloser{strings.NewReader("ready: open http://x\n")}, waitCh: make(chan struct{}), ignoreSignal: true}
	newServerProcess = func(string, []string, []string) (serverProcess, error) { return fp, nil }
	if code, err := runHeadless(context.Background(), cli.Parsed{Flags: map[string]string{"port": "9"}}, t.TempDir()); code != 1 || err == nil || !fp.killed {
		t.Fatalf("exit timeout: %d %v killed=%v", code, err, fp.killed)
	}
	// freePort error and flags/env branches.
	listenTCP = func(string, string) (net.Listener, error) { return nil, errors.New("listen") }
	if code, _ := runHeadless(context.Background(), cli.Parsed{}, t.TempDir()); code != 1 {
		t.Fatal("free port error")
	}
}

func withVarsExecutable() func() (string, error) {
	return func() (string, error) { return "/bin/true", nil }
}

func TestRunLauncherBranches(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	home := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	// Since ADR-037 the no-arg entry point is the supervisor; these cases pin
	// the legacy interactive launcher, so opt in explicitly.
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "")
	t.Setenv("CODRIVER_PORT", "")
	legacy := func(flags map[string]string) cli.Parsed {
		flags["legacy-launcher"] = "1"
		return cli.Parsed{Flags: flags}
	}
	if code, err := runLauncher(context.Background(), legacy(map[string]string{"port": "bad", "home": home})); code != 2 || err == nil {
		t.Fatalf("bad port: %d %v", code, err)
	}
	listenTCP = func(string, string) (net.Listener, error) { return nil, errors.New("listen") }
	if code, err := runLauncher(context.Background(), legacy(map[string]string{"port": "0", "home": home})); code != 1 || err == nil {
		t.Fatalf("free port: %d %v", code, err)
	}
	if code, err := runLauncher(context.Background(), legacy(map[string]string{"port": "1234", "home": home})); code != 1 || err == nil {
		t.Fatalf("listen: %d %v", code, err)
	}
	// Headless dispatch via runLauncher.
	listenTCP = func(string, string) (net.Listener, error) { return nil, errors.New("x") }
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("ready: open http://x\n")}, waitCh: make(chan struct{})}, nil
	}
	if code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{"headless": "1", "port": "1234", "home": home}}); code != 0 || err != nil {
		t.Fatalf("headless dispatch: %d %v", code, err)
	}
}

func TestRunServerBranches(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	oldRun := serverRun
	defer func() { serverRun = oldRun }()
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "bad"}}); code != 2 || err == nil {
		t.Fatalf("bad port: %d %v", code, err)
	}
	t.Setenv("CODRIVER_TEST_MODE", "")
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "0"}}); code != 2 || err == nil {
		t.Fatalf("port0 guard: %d %v", code, err)
	}
	serverRun = func(context.Context, appserver.Config) error { return errors.New("boom") }
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "1234"}}); code != 1 || err == nil {
		t.Fatalf("runner error: %d %v", code, err)
	}
	serverRun = func(context.Context, appserver.Config) error { return nil }
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "1234"}}); code != 0 || err != nil {
		t.Fatalf("runner ok: %d %v", code, err)
	}
	// Default runner: validate error via bad plugin ws.
	serverRun = oldRun
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "1234", "plugin-ws": "bad", "home": t.TempDir()}}); code != 1 || err == nil {
		t.Fatalf("validate: %d %v", code, err)
	}
	// Default runner real start + shutdown.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		code, err := runServer(ctx, cli.Parsed{Flags: map[string]string{"port": "0", "home": t.TempDir()}})
		if code != 0 || err != nil {
			t.Errorf("real server: %d %v", code, err)
		}
	}()
	t.Setenv("CODRIVER_TEST_MODE", "1")
	time.Sleep(150 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("real server did not shut down")
	}
	// Default runner start error: occupied port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": strconv.Itoa(port), "home": t.TempDir()}}); code != 1 || err == nil {
		t.Fatalf("start error: %d %v", code, err)
	}
	// helper branches.
	oldHome := userHomeDir
	userHomeDir = func() (string, error) { return "", errors.New("home") }
	if defaultHome() != ".ats-co-driver" {
		t.Fatal("home fallback")
	}
	userHomeDir = oldHome
	if envOr("CODRIVER_NOPE_Z", "d") != "d" || flagOr(cli.Parsed{}, "x", "d") != "d" {
		t.Fatal("helpers")
	}
	_ = hasArg([]string{"-h"}, "-h")
}

func TestMainSeams(t *testing.T) {
	oldExit, oldArgs, oldOut, oldErr, oldVerify := exitFn, mainArgs, mainStdout, mainStderr, verifyAssets
	defer func() {
		exitFn, mainArgs, mainStdout, mainStderr, verifyAssets = oldExit, oldArgs, oldOut, oldErr, oldVerify
	}()
	var code int
	gotExit := false
	exitFn = func(c int) { code = c; gotExit = true }
	mainArgs = []string{"--version"}
	var out, errb bytes.Buffer
	mainStdout, mainStderr = &out, &errb
	main()
	if !gotExit || code != 0 || !strings.Contains(out.String(), "ATS Co-Driver") {
		t.Fatalf("main version: code=%d out=%q err=%q", code, out.String(), errb.String())
	}
	verifyAssets = func() error { return errors.New("assets") }
	exitFn = func(c int) { code = c; gotExit = true }
	code = -1
	main()
	if code != 1 || !strings.Contains(errb.String(), "assets") {
		t.Fatalf("main asset error: code=%d", code)
	}
}

func TestG4bFinalCmdAndBuild(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	// Headless without --port/CODRIVER_PORT: free port + TEST_MODE set.
	listenTCP = net.Listen
	t.Setenv("CODRIVER_PORT", "")
	os.Unsetenv("CODRIVER_TEST_MODE")
	var gotArgs []string
	origProc := newServerProcess
	newServerProcess = func(_ string, args, _ []string) (serverProcess, error) {
		gotArgs = args
		return &fakeProc{out: readCloser{strings.NewReader("ready: open http://x" + string(rune(10)))}, waitCh: make(chan struct{})}, nil
	}
	if code, err := runHeadless(context.Background(), cli.Parsed{}, t.TempDir()); code != 0 || err != nil {
		t.Fatalf("headless free port: %d %v", code, err)
	}
	joined := strings.Join(gotArgs, " ")
	if !strings.Contains(joined, "--port") || os.Getenv("CODRIVER_TEST_MODE") != "1" {
		t.Fatalf("headless args=%v testmode=%q", gotArgs, os.Getenv("CODRIVER_TEST_MODE"))
	}
	// Real execServerProcess methods.
	cmdProc := exec.Command("sh", "-c", "exit 0")
	p := execServerProcess{cmd: cmdProc}
	if _, err := p.StdoutPipe(); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	_ = p.Signal(os.Interrupt)
	_ = p.Kill()
	_ = p.Wait()
	// Default newServerProcess seam.
	newServerProcess = origProc
	proc, err := newServerProcess("sh", []string{"-c", "exit 0"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	_ = proc.Wait()
	// runServer freePort error branch (TEST_MODE + port 0).
	listenTCP = func(string, string) (net.Listener, error) { return nil, errors.New("listen") }
	t.Setenv("CODRIVER_TEST_MODE", "1")
	if code, err := runServer(context.Background(), cli.Parsed{Flags: map[string]string{"port": "0"}}); code != 1 || err == nil {
		t.Fatalf("runServer freeport: %d %v", code, err)
	}
}

func TestG4bMainNilArgsAndEnvOr(t *testing.T) {
	oldExit, oldArgs := exitFn, mainArgs
	defer func() { exitFn, mainArgs = oldExit, oldArgs }()
	called := false
	exitFn = func(int) { called = true }
	mainArgs = nil
	main()
	if !called {
		t.Fatal("main with nil args")
	}
	t.Setenv("CODRIVER_NOPE_Z", "value")
	if envOr("CODRIVER_NOPE_Z", "d") != "value" {
		t.Fatal("envOr defined")
	}
}
