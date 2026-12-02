package launcher

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type failingWriter struct{ writeErr, closeErr error }

func (f failingWriter) Write([]byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return 0, nil
}
func (f failingWriter) Close() error { return f.closeErr }

func TestCovFinalLauncher(t *testing.T) {
	// WriteSettings mkdir error.
	block := filepath.Join(t.TempDir(), "block")
	covWrite(t, block, "x")
	if err := WriteSettings(filepath.Join(block, "sub"), "/g"); err == nil {
		t.Fatal("write settings error")
	}
	// Handoff first-loop ctx cancellation.
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(10 * time.Millisecond); cancel() }()
	_, err := Handoff(ctx, HandoffDeps{
		Sleep: func(context.Context, time.Duration) error { return nil },
		SpawnServer: func(context.Context) (<-chan string, <-chan int, error) {
			return make(chan string), make(chan int), nil
		},
		Timeout: time.Second,
	})
	if err == nil {
		t.Fatal("handoff ctx cancel")
	}
	// Fingerprint stat error via dangling symlink.
	game := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), filepath.Join(game, "base_map.scs")); err != nil {
		t.Skip("symlink unsupported")
	}
	if _, err := Fingerprint(game); err == nil {
		t.Fatal("fingerprint dangling symlink")
	}
	// writeFileJSON marshal error.
	if writeFileJSON(filepath.Join(t.TempDir(), "x.json"), make(chan int)) == nil {
		t.Fatal("marshal error")
	}
	// MapReady gen stat error (permission denied).
	game2 := t.TempDir()
	covWrite(t, filepath.Join(game2, "base_map.scs"), "x")
	mapDir := t.TempDir()
	fp, _ := Fingerprint(game2)
	writeFileJSON(filepath.Join(mapDir, "stamp.json"), Stamp{Fingerprint: fp})
	_ = os.MkdirAll(filepath.Join(mapDir, "gen"), 0o755)
	_ = os.Chmod(filepath.Join(mapDir, "gen"), 0o000)
	if ready, _ := MapReady(mapDir, game2, "b"); ready {
		t.Fatal("gen stat error")
	}
	_ = os.Chmod(filepath.Join(mapDir, "gen"), 0o755)
	// Listen with empty host.
	srv := NewSetupServer(SetupDeps{Status: NewStatus("1")})
	if err := srv.Listen("", 0); err != nil {
		t.Fatal(err)
	}
	_ = srv.Close()
	// Close before listen.
	if err := NewSetupServer(SetupDeps{Status: NewStatus("1")}).Close(); err != nil {
		t.Fatal("close nil")
	}
	// Downloader write error.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("data")) }))
	defer ts.Close()
	oldCreate := downloadCreatePart
	downloadCreatePart = func(path string) (io.WriteCloser, error) { return failingWriter{writeErr: errors.New("write")}, nil }
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("write error branch")
	}
	downloadCreatePart = func(path string) (io.WriteCloser, error) {
		_ = os.WriteFile(path, nil, 0o644)
		f, _ := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
		return closeFailFile{f}, nil
	}
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("close error branch")
	}
	downloadCreatePart = oldCreate
}

type closeFailFile struct{ *os.File }

func (closeFailFile) Close() error { return errors.New("close") }

func TestCovPIDFindProcessError(t *testing.T) {
	old := findProcess
	findProcess = func(int) (*os.Process, error) { return nil, errors.New("find") }
	if IsPIDAlive(os.Getpid()) {
		t.Fatal("findProcess error must be false")
	}
	findProcess = old
}
