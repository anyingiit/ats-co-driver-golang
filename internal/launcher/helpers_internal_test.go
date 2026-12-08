package launcher

import (
	"ats-co-driver/internal/sys"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLockHelpers(t *testing.T) {
	got := FormatLockDebug(LockInfo{PID: 12, Port: 8080, Version: "1.2.3"})
	if got != "pid=12 port=8080 version=1.2.3" {
		t.Fatalf("FormatLockDebug = %q", got)
	}
	home := t.TempDir()
	info := LockInfo{PID: os.Getpid(), Port: 1, Version: "v", Started: "s"}
	ok, _, err := AcquireLock(home, info)
	if err != nil || !ok {
		t.Fatalf("AcquireLock = %v %v", ok, err)
	}
	read, err := ReadLock(LockPath(home))
	if err != nil || read.PID != info.PID || read.Port != 1 || read.Version != "v" || read.Started != "s" {
		t.Fatalf("ReadLock = %+v %v", read, err)
	}
	ok, existing, err := AcquireLock(home, LockInfo{PID: 999999})
	if err != nil || ok || existing.PID != info.PID {
		t.Fatalf("live lock = %v %+v %v", ok, existing, err)
	}
	if !IsPIDAlive(os.Getpid()) || IsPIDAlive(999999999) {
		t.Fatal("IsPIDAlive")
	}
	if _, err := ReadLock(filepath.Join(home, "missing")); err == nil {
		t.Fatal("missing lock accepted")
	}
	bad := filepath.Join(home, "launcher.lock")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadLock(bad); err == nil {
		t.Fatal("invalid lock accepted")
	}
	if got := str(map[string]any{"x": 1}, "x"); got != "" {
		t.Fatal("str non-string")
	}
}

func TestSetupListenAndPort(t *testing.T) {
	srv := NewSetupServer(SetupDeps{Status: NewStatus("1.0")})
	if srv.Addr() != "" || srv.Port() != 0 {
		t.Fatal("zero server addr")
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen("127.0.0.1", 0); err != nil {
		t.Fatal(err)
	}
	if srv.Addr() == "" || srv.Port() == 0 {
		t.Fatalf("listen addr = %q port %d", srv.Addr(), srv.Port())
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen("256.256.256.256", -1); err == nil {
		t.Fatal("invalid listen accepted")
	}
}

func TestMapBuildErrors(t *testing.T) {
	be := &MapBuildError{Label: "map", Err: errors.New("boom"), ExitCode: 1}
	if be.Error() != "map failed: boom" || !errors.Is(be.Unwrap(), be.Err) {
		t.Fatalf("MapBuildError = %q", be.Error())
	}
	plain := &MapBuildError{Label: "parse"}
	if plain.Error() != "parse failed" {
		t.Fatalf("plain = %q", plain.Error())
	}
	if urlEncode("a b:c/d?e&f=g#h\"") != "a%20b%3Ac%2Fd%3Fe%26f%3Dg%23h%22" {
		t.Fatal("urlEncode")
	}
	cases := []struct {
		tail string
		want string
	}{
		{"JavaScript heap out of memory", "Not enough memory"},
		{"ENOSPC: no space left on device", "The disk is full"},
		{"EPERM: operation not permitted", "A file was locked"},
		{"some error happened\nmore", "Drawing the map failed: some error happened"},
		{"all fine", "Drawing the map failed: map failed: boom"},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		log := filepath.Join(dir, "build.log")
		if err := os.WriteFile(log, []byte(tc.tail), 0o644); err != nil {
			t.Fatal(err)
		}
		reason, url := ExplainFailure(&MapBuildError{Label: "map", Err: errors.New("boom"), ExitCode: 1, LogFile: log}, dir)
		if !strings.Contains(reason, tc.want) || !strings.HasPrefix(url, "https://github.com/maxvel-coder/ats-co-driver/issues/new?") {
			t.Errorf("ExplainFailure(%q) = %q %q", tc.tail, reason, url)
		}
	}
	reason, _ := ExplainFailure(errors.New("plain"), "/x")
	if !strings.Contains(reason, "A step failed: plain") {
		t.Fatalf("plain reason = %q", reason)
	}
	reason, _ = ExplainFailure(&MapBuildError{Label: "parse", Err: errors.New("x"), ExitCode: 134}, "/x")
	if !strings.Contains(reason, "Not enough memory") {
		t.Fatalf("code 134 = %q", reason)
	}
}

func TestVoiceHelpers(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, VoiceName+".onnx"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, VoiceName+".onnx.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if step, detail := EnsureVoice(context.Background(), dir, Downloader{}); step != "ok" || !strings.Contains(detail, "Amy") {
		t.Fatalf("ready voice = %q %q", step, detail)
	}
	if got := fallbackMessage(errors.New("boom")); !strings.Contains(got, "boom") || !strings.Contains(got, "system voice") {
		t.Fatalf("fallbackMessage = %q", got)
	}
	if step, detail := EnsureVoice(context.Background(), filepath.Join(dir, "blocked"), Downloader{}); step != "warn" && step != "ok" {
		t.Fatalf("voice = %q %q", step, detail)
	}
}

func TestSupervisorStopNil(t *testing.T) {
	var s *ServerSupervisor
	if err := s.Stop(nil, time.Second); err == nil {
		t.Fatal("nil Stop")
	}
	if _, err := s.Start(context.Background(), sys.Spec{Name: "x"}); err == nil {
		t.Fatal("nil Start")
	}
}
