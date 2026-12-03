package launcher

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type errTransport struct{ err error }

func (t errTransport) RoundTrip(*http.Request) (*http.Response, error) { return nil, t.err }

func TestCovVoiceAll(t *testing.T) {
	if err := (Downloader{}).Download(context.Background(), "http://%zz", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("bad url")
	}
	cl := &http.Client{Transport: errTransport{err: errors.New("net")}}
	if err := (Downloader{Client: cl}).Download(context.Background(), "http://example.invalid/x", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("client error")
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "bad") {
			w.WriteHeader(404)
			return
		}
		if strings.Contains(r.URL.Path, "short") {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("abc"))
			return
		}
		_, _ = w.Write([]byte("data"))
	}))
	defer ts.Close()
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/bad", filepath.Join(t.TempDir(), "x")); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("404: %v", err)
	}
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/ok", filepath.Join(t.TempDir(), "missing", "x")); err == nil {
		t.Fatal("create part error")
	}
	to := filepath.Join(t.TempDir(), "a.onnx")
	progress := 0
	if err := (Downloader{Client: ts.Client(), OnProgress: func(float64) { progress++ }}).Download(context.Background(), ts.URL+"/ok", to); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(to); string(b) != "data" {
		t.Fatalf("data: %q", b)
	}
	_ = progress
	dirTo := t.TempDir()
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/ok", dirTo); err == nil {
		t.Fatal("rename error")
	}
	if err := (Downloader{Client: ts.Client()}).Download(context.Background(), ts.URL+"/short", filepath.Join(t.TempDir(), "short")); err == nil {
		t.Fatal("short body should surface read error")
	}
	dir := t.TempDir()
	covWrite(t, filepath.Join(dir, VoiceName+".onnx"), "x")
	covWrite(t, filepath.Join(dir, VoiceName+".onnx.json"), "{}")
	if state, detail := EnsureVoice(context.Background(), dir, Downloader{}); state != "ok" || !strings.Contains(detail, "Amy") {
		t.Fatalf("existing: %q %q", state, detail)
	}
	block := filepath.Join(t.TempDir(), "file")
	covWrite(t, block, "x")
	if state, _ := EnsureVoice(context.Background(), filepath.Join(block, "voices"), Downloader{}); state != "warn" {
		t.Fatalf("mkdir: %q", state)
	}
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("voice"))
	}))
	defer base.Close()
	old := voiceBaseURL
	voiceBaseURL = base.URL + "/"
	defer func() { voiceBaseURL = old }()
	if state, detail := EnsureVoice(context.Background(), t.TempDir(), Downloader{Client: base.Client()}); state != "ok" {
		t.Fatalf("download ensure: %q %q", state, detail)
	}
	badBase := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer badBase.Close()
	voiceBaseURL = badBase.URL + "/"
	if state, detail := EnsureVoice(context.Background(), t.TempDir(), Downloader{Client: badBase.Client()}); state != "warn" || !strings.Contains(detail, "system voice") {
		t.Fatalf("first fail: %q %q", state, detail)
	}
	halfBase := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".onnx") {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer halfBase.Close()
	voiceBaseURL = halfBase.URL + "/"
	if state, _ := EnsureVoice(context.Background(), t.TempDir(), Downloader{Client: halfBase.Client()}); state != "warn" {
		t.Fatalf("model fail: %q", state)
	}
	if fileExists(filepath.Join(t.TempDir(), "no")) {
		t.Fatal("fileExists")
	}
	if fallbackMessage(errors.New("x")) == "" {
		t.Fatal("fallback message")
	}
}

func TestCovHandoffDefaults(t *testing.T) {
	ready := make(chan string, 1)
	exit := make(chan int, 1)
	ready <- "ready: open http://x"
	exit <- 0
	code, err := Handoff(context.Background(), HandoffDeps{
		SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return ready, exit, nil },
		Timeout:     5 * time.Second,
	})
	if err != nil || code != 0 {
		t.Fatalf("defaults: %d %v", code, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, err = Handoff(ctx, HandoffDeps{SpawnServer: func(context.Context) (<-chan string, <-chan int, error) { return nil, nil, nil }})
	if err == nil || code != 1 {
		t.Fatalf("default sleep ctx: %d %v", code, err)
	}
}

func TestCovMapExtras(t *testing.T) {
	if _, err := Fingerprint(filepath.Join(t.TempDir(), "no")); err == nil {
		t.Fatal("fingerprint missing dir")
	}
	game := t.TempDir()
	covWrite(t, filepath.Join(game, "base_map.scs"), "x")
	mapDir := t.TempDir()
	fp, _ := Fingerprint(game)
	writeFileJSON(filepath.Join(mapDir, "stamp.json"), Stamp{Fingerprint: fp})
	covWrite(t, filepath.Join(mapDir, "gen", "usa-map.geojson"), "{}")
	if ready, _ := MapReady(mapDir, game, "b"); ready {
		t.Fatal("missing graph artifact")
	}
	logf := filepath.Join(t.TempDir(), "empty.log")
	covWrite(t, logf, "")
	if reason, _ := ExplainFailure(&MapBuildError{Label: "parse", LogFile: logf}, game); reason == "" {
		t.Fatal("empty log reason")
	}
	long := strings.Repeat("line"+string(rune(10)), 40)
	logf2 := filepath.Join(t.TempDir(), "long.log")
	covWrite(t, logf2, long+"ERROR: final failure")
	if reason, _ := ExplainFailure(&MapBuildError{Label: "map", LogFile: logf2}, game); !strings.Contains(reason, "final failure") {
		t.Fatalf("long log: %q", reason)
	}
}

func TestCovMapReadyMismatch(t *testing.T) {
	game := t.TempDir()
	covWrite(t, filepath.Join(game, "base_map.scs"), "x")
	mapDir := t.TempDir()
	writeFileJSON(filepath.Join(mapDir, "stamp.json"), Stamp{Fingerprint: "different"})
	if ready, _ := MapReady(mapDir, game, "b"); ready {
		t.Fatal("fingerprint mismatch must not be ready")
	}
}
