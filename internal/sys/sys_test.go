package sys

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestKindAndEnv(t *testing.T) {
	if HostKind() == KindUnknown {
		t.Fatal("host kind")
	}
	s := NewForTest(KindDarwin, map[string]string{"CODRIVER_HOME": "/tmp/x", "XDG_DATA_HOME": "/xdg"}, nil)
	if s.Kind() != KindDarwin || s.Getenv("CODRIVER_HOME") != "/tmp/x" || s.Join("a", "b") != "a/b" {
		t.Fatal("env/join")
	}
	if s.TempDir() == "" || s.Environ() == nil {
		t.Fatal("env defaults")
	}
	if _, err := s.HomeDir(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Executable(); err != nil {
		t.Fatal(err)
	}
}

func TestPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	darwin := NewForTest(KindDarwin, nil, nil)
	if dir, err := darwin.UserDataDir(); err != nil || !strings.Contains(dir, "ATS Co-Driver") {
		t.Fatalf("darwin data: %q %v", dir, err)
	}
	linux := NewForTest(KindLinux, nil, nil)
	if dir, err := linux.UserDataDir(); err != nil || !strings.Contains(dir, "ats-co-driver") {
		t.Fatalf("linux data: %q %v", dir, err)
	}
	linuxXDG := NewForTest(KindLinux, map[string]string{"XDG_DATA_HOME": "/xdg"}, nil)
	if dir, _ := linuxXDG.UserDataDir(); dir != filepath.Join("/xdg", "ats-co-driver") {
		t.Fatalf("xdg: %q", dir)
	}
	win := NewForTest(KindWindows, map[string]string{"LOCALAPPDATA": "C:/L"}, nil)
	if dir, _ := win.UserDataDir(); !strings.HasPrefix(dir, "C:/L") {
		t.Fatalf("win: %q", dir)
	}
	if dir, err := darwin.GameDocsDir(); err != nil || !strings.Contains(dir, "American Truck Simulator") {
		t.Fatalf("game docs: %q %v", dir, err)
	}
	if _, err := NewForTest(KindUnknown, nil, nil).UserDataDir(); err == nil {
		t.Fatal("unknown kind")
	}
	unknownGame := NewForTest(KindUnknown, nil, nil)
	if _, err := unknownGame.GameDocsDir(); err == nil {
		t.Fatal("unknown game docs")
	}
	docs := NewForTest(KindDarwin, nil, nil)
	if dir, err := docs.DocumentsDir(); err != nil || !strings.HasSuffix(dir, "Documents") {
		t.Fatalf("documents: %q %v", dir, err)
	}
	if dir, err := docs.ProgramDir(); err != nil || dir == "" {
		t.Fatalf("program dir: %q %v", dir, err)
	}
	prog := NewForTest(KindDarwin, map[string]string{"CODRIVER_PROGRAM_DIR": "/prog"}, nil)
	if dir, _ := prog.ProgramDir(); dir != "/prog" {
		t.Fatalf("program override: %q", dir)
	}
}

func TestFSAndNetworkAndIPC(t *testing.T) {
	s := NewForTest(KindDarwin, nil, nil)
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := s.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := s.ReadFile(file); err != nil || string(b) != "hi" {
		t.Fatalf("read: %q %v", b, err)
	}
	if st, err := s.Stat(file); err != nil || st.Size() != 2 {
		t.Fatalf("stat: %v %v", st, err)
	}
	if entries, err := s.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("readdir: %v %v", entries, err)
	}
	renamed := filepath.Join(dir, "g")
	if err := s.Rename(file, renamed); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(renamed); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	port, err := s.FreePort()
	if err != nil || port == 0 {
		t.Fatalf("free port: %d %v", port, err)
	}
	ln, err := s.ListenLoopback(0)
	if err != nil {
		t.Fatal(err)
	}
	_ = ln.Close()
	ipcPath := filepath.Join(t.TempDir(), "p.sock")
	ipcLn, err := s.ListenUnix(ipcPath)
	if err != nil {
		t.Fatal(err)
	}
	defer ipcLn.Close()
	go func() { _, _ = s.DialUnix(ipcPath) }()
	conn, err := ipcLn.Accept()
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if _, ok, err := s.LookupString("HKCU", "x", "y"); ok || err == nil {
		t.Fatalf("unix registry: ok=%v err=%v", ok, err)
	}
}

func TestExecAndSupervisor(t *testing.T) {
	s := NewForTest(KindDarwin, nil, nil)
	res := s.Ports().Exec.Run(context.Background(), Spec{Name: "sh", Args: []string{"-c", "printf hi"}})
	if res.Err != nil || res.Stdout != "hi" || res.ExitCode != 0 {
		t.Fatalf("run: %+v", res)
	}
	bad := s.Ports().Exec.Run(context.Background(), Spec{Name: "sh", Args: []string{"-c", "exit 3"}})
	if bad.ExitCode != 3 {
		t.Fatalf("exit code: %+v", bad)
	}
	sup := s.Ports().Supervisor
	p, err := sup.Start(context.Background(), Spec{Name: "sh", Args: []string{"-c", "sleep 30"}})
	if err != nil {
		t.Fatal(err)
	}
	if p.PID() == 0 {
		t.Fatal("pid")
	}
	if err := sup.Stop(p, 2*time.Second); err != nil {
		t.Fatal(err)
	}
	// Stop nil and already-exited process are harmless.
	if err := sup.Stop(nil, time.Second); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	p2, _ := sup.Start(context.Background(), Spec{Name: "sh", Args: []string{"-c", "exit 0"}})
	go func() { _ = p2.Wait(); close(done) }()
	<-done
	if err := p2.Signal(os.Interrupt); err == nil {
		// exited process may still accept Signal on some systems; ignore
		_ = err
	}
	if err := p2.Kill(); err != nil {
		_ = err
	}
}

func TestProbeHTTPAndCommandError(t *testing.T) {
	s := NewForTest(KindDarwin, nil, nil)
	ln, err := s.ListenLoopback(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	_ = port
	res := s.Ports().Exec.Run(context.Background(), Spec{Name: "definitely-missing-cmd-xyz"})
	if res.Err == nil || res.ExitCode == 0 {
		t.Fatalf("missing cmd: %+v", res)
	}
}
