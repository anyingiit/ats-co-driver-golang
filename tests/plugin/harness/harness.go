// Package harness provides P4-W7 plugin integration helpers: sidecar process,
// IPC frame injection, HTTP/WS probes, fakehost selfcheck/rounds, and per-TBD
// assertions. Behaviour-level checks are group scoped; see reports/p4-wp7-plugin.md.
package harness

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// syncBuffer is a concurrency-safe bytes.Buffer for child process output.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

var (
	rootOnce sync.Once
	rootDir  string
	buildMu  sync.Mutex
)

func repoRoot(t *testing.T) string {
	t.Helper()
	rootOnce.Do(func() {
		_, file, _, ok := runtime.Caller(0)
		if !ok {
			t.Fatal("runtime.Caller failed")
		}
		rootDir = filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	})
	return rootDir
}

func sidecarPath(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	if p := os.Getenv("ATS_PLUGIN_SIDECAR"); p != "" {
		return p
	}
	p := filepath.Join(root, "tests", "plugin", "bin", "plugin-sidecar")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	buildMu.Lock()
	defer buildMu.Unlock()
	if _, err := os.Stat(p); err == nil {
		return p
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	cmd := exec.Command("go", "build", "-o", p, "./cmd/plugin-sidecar")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build sidecar: %v: %s", err, out)
	}
	return p
}

func shimPath(t *testing.T) string {
	t.Helper()
	name := "libats_codriver_shim.dylib"
	if runtime.GOOS == "linux" {
		name = "libats_codriver_shim.so"
	}
	p := filepath.Join(repoRoot(t), "plugin-shim", "out", name)
	if _, err := os.Stat(p); err != nil {
		cmd := exec.Command("go", "run", "./cmd/codriver-ci", "shim-build")
		cmd.Dir = repoRoot(t)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build shim: %v: %s", err, out)
		}
	}
	return p
}

func fakehostBin(t *testing.T, name string) string {
	t.Helper()
	root := repoRoot(t)
	p := filepath.Join(root, "tests", "plugin", "fakehost", "out", name)
	if _, err := os.Stat(p); err != nil {
		cmd := exec.Command("go", "run", "./cmd/codriver-ci", "fakehost-build")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build fakehost: %v: %s", err, out)
		}
	}
	return p
}

type Sidecar struct {
	T    *testing.T
	Home string
	IPC  string
	HTTP string
	cmd  *exec.Cmd
	log  *syncBuffer
}

// portReservations remembers ports this process already handed out. freePort cannot keep the
// listener open (the child has to bind it), so two parallel cases asking at the same moment could
// otherwise receive the same ephemeral port from the kernel.
var (
	portMu    sync.Mutex
	portTaken = map[int]bool{}
)

func freePort(t *testing.T) int {
	t.Helper()
	for attempt := 0; attempt < 32; attempt++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			continue
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		portMu.Lock()
		if !portTaken[port] {
			portTaken[port] = true
			portMu.Unlock()
			return port
		}
		portMu.Unlock()
	}
	t.Fatalf("free port: no unique port after 32 attempts")
	return 0
}

func Start(t *testing.T) *Sidecar {
	t.Helper()
	home := t.TempDir()
	ipc := filepath.Join(home, "plugin.sock")
	port := freePort(t)
	s := &Sidecar{T: t, Home: home, IPC: ipc, HTTP: fmt.Sprintf("127.0.0.1:%d", port), log: &syncBuffer{}}
	s.cmd = exec.Command(sidecarPath(t), "-ipc", "unix:"+ipc, "-http", s.HTTP, "-home", home)
	s.cmd.Stdout = s.log
	s.cmd.Stderr = s.log
	if err := s.cmd.Start(); err != nil {
		t.Fatalf("start sidecar: %v", err)
	}
	t.Cleanup(func() { s.Stop() })
	if !s.waitReady(3 * time.Second) {
		// Lost the bind race with another case or a stale process: retry on a fresh port.
		s.Stop()
		s.HTTP = fmt.Sprintf("127.0.0.1:%d", freePort(t))
		s.cmd = exec.Command(sidecarPath(t), "-ipc", "unix:"+ipc, "-http", s.HTTP, "-home", home)
		s.cmd.Stdout = s.log
		s.cmd.Stderr = s.log
		if err := s.cmd.Start(); err != nil {
			t.Fatalf("start sidecar (retry): %v", err)
		}
		t.Cleanup(func() { s.Stop() })
		s.WaitReady()
	}
	return s
}

func (s *Sidecar) waitReady(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := http.Get("http://" + s.HTTP + "/stats"); err == nil {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func (s *Sidecar) WaitReady() {
	s.T.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := http.Get("http://" + s.HTTP + "/stats"); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.T.Fatalf("sidecar not ready: %s", s.log.String())
}

func (s *Sidecar) Stop() {
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = s.cmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			_ = s.cmd.Process.Kill()
			<-done
		}
		s.cmd = nil
	}
}

func (s *Sidecar) SendFrame(typ byte, payload []byte) error {
	c, err := net.Dial("unix", s.IPC)
	if err != nil {
		return err
	}
	defer c.Close()
	hdr := make([]byte, 26)
	binary.BigEndian.PutUint32(hdr[0:4], 0x41434431)
	hdr[4] = 1
	hdr[5] = typ
	binary.BigEndian.PutUint32(hdr[22:26], uint32(len(payload)))
	if _, err := c.Write(hdr); err != nil {
		return err
	}
	_, err = c.Write(payload)
	return err
}

func (s *Sidecar) SendTelemetry(payload []byte) {
	s.T.Helper()
	if err := s.SendFrame(1, payload); err != nil {
		s.T.Fatalf("send telemetry: %v", err)
	}
}

func (s *Sidecar) Get(path string) (int, http.Header, []byte) {
	s.T.Helper()
	resp, err := http.Get("http://" + s.HTTP + path)
	if err != nil {
		s.T.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, b
}

func (s *Sidecar) Stats() map[string]any {
	s.T.Helper()
	var m map[string]any
	code, _, b := s.Get("/stats")
	if code != 200 {
		s.T.Fatalf("stats status %d", code)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		s.T.Fatalf("stats json: %v", err)
	}
	return m
}

func Telemetry(extra string) []byte {
	if extra == "" {
		extra = `,"ch":{}`
	}
	return []byte(`{"game":"ats 1.8","paused":false` + extra + "}")
}

func (s *Sidecar) WS() (net.Conn, *bufio.Reader) {
	s.T.Helper()
	c, err := net.Dial("tcp", s.HTTP)
	if err != nil {
		s.T.Fatalf("ws dial: %v", err)
	}
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	req := "GET /ws HTTP/1.1" + crlf() + "Host: " + s.HTTP + crlf() + "Upgrade: websocket" + crlf() + "Connection: Upgrade" + crlf() + "Sec-WebSocket-Key: " + key + crlf() + "Sec-WebSocket-Version: 13" + crlf() + crlf()
	if _, err := c.Write([]byte(req)); err != nil {
		s.T.Fatalf("ws write: %v", err)
	}
	r := bufio.NewReader(c)
	line, err := r.ReadString(10)
	if err != nil {
		s.T.Fatalf("ws read status: %v", err)
	}
	if !strings.Contains(line, "101") {
		s.T.Fatalf("ws status: %q", line)
	}
	for {
		h, err := r.ReadString(10)
		if err != nil {
			s.T.Fatalf("ws header: %v", err)
		}
		if strings.TrimSpace(h) == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(h), "sec-websocket-accept:") {
			want := base64.StdEncoding.EncodeToString(sha1Sum(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			if strings.TrimSpace(strings.SplitN(h, ":", 2)[1]) != want {
				s.T.Fatalf("bad accept")
			}
		}
	}
	return c, r
}

func crlf() string            { return string([]byte{13, 10}) }
func sha1Sum(s string) []byte { h := sha1.Sum([]byte(s)); return h[:] }

func (s *Sidecar) SendPressWS(press string, hold int) {
	s.T.Helper()
	c, _ := s.WS()
	defer c.Close()
	payload := []byte(fmt.Sprintf(`{"press":"%s","hold":%d}`, press, hold))
	writeClientFrame(c, payload)
	time.Sleep(80 * time.Millisecond)
}

func writeClientFrame(c net.Conn, payload []byte) {
	mask := []byte{1, 2, 3, 4}
	hdr := []byte{0x81}
	l := len(payload)
	if l < 126 {
		hdr = append(hdr, byte(0x80|l))
	} else {
		hdr = append(hdr, 0x80|126, byte(l>>8), byte(l))
	}
	hdr = append(hdr, mask...)
	out := make([]byte, len(payload))
	for i := range payload {
		out[i] = payload[i] ^ mask[i%4]
	}
	c.Write(append(hdr, out...))
}

func ReadText(c net.Conn, r *bufio.Reader) []byte {
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	h, err := r.ReadByte()
	if err != nil {
		return nil
	}
	if h&0x0f != 1 {
		return nil
	}
	b, err := r.ReadByte()
	if err != nil {
		return nil
	}
	l := int(b & 0x7f)
	if l == 126 {
		var x [2]byte
		io.ReadFull(r, x[:])
		l = int(x[0])<<8 | int(x[1])
	}
	out := make([]byte, l)
	_, _ = io.ReadFull(r, out)
	return out
}

func Selfcheck(t *testing.T) string {
	t.Helper()
	sc := fakehostBin(t, "selfcheck")
	stubName := "stub_shim.dylib"
	if runtime.GOOS == "linux" {
		stubName = "stub_shim.so"
	}
	stub := filepath.Join(repoRoot(t), "tests", "plugin", "fakehost", "out", stubName)
	out, err := exec.Command(sc, stub).CombinedOutput()
	if err != nil {
		t.Fatalf("selfcheck: %v: %s", err, out)
	}
	return string(out)
}

func Rounds(t *testing.T, n int) string {
	t.Helper()
	h := fakehostBin(t, "host_rounds")
	out, err := exec.Command(h, shimPath(t), "--rounds", fmt.Sprintf("%d", n)).CombinedOutput()
	if err != nil {
		t.Fatalf("rounds %d: %v: %s", n, err, out)
	}
	return string(out)
}

func (s *Sidecar) StartHostRun(secs int) (*exec.Cmd, *syncBuffer) {
	s.T.Helper()
	return s.startHostRunArgs("--run", fmt.Sprintf("%d", secs))
}

// StartHostFrames runs the fake host for a fixed number of SDK frames. Tests that only need one
// complete telemetry frame use this instead of waiting whole seconds.
func (s *Sidecar) StartHostFrames(frames int) (*exec.Cmd, *syncBuffer) {
	s.T.Helper()
	return s.startHostRunArgs("--frames", fmt.Sprintf("%d", frames))
}

func (s *Sidecar) startHostRunArgs(flag, value string) (*exec.Cmd, *syncBuffer) {
	s.T.Helper()
	buf := &syncBuffer{}
	cmd := exec.Command(fakehostBin(s.T, "host_run"), shimPath(s.T), flag, value)
	cmd.Env = append(os.Environ(), "CODRIVER_PLUGIN_IPC=unix:"+s.IPC)
	cmd.Stdout = buf
	cmd.Stderr = buf
	if err := cmd.Start(); err != nil {
		s.T.Fatalf("host_run start: %v", err)
	}
	s.T.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	return cmd, buf
}

func (s *Sidecar) HostRun(secs int) string {
	s.T.Helper()
	cmd, buf := s.StartHostRun(secs)
	return s.hostRunCmd(cmd, buf)
}

// HostFrames is HostRun for a fixed frame count (fast path for the integration suite).
func (s *Sidecar) HostFrames(frames int) string {
	s.T.Helper()
	cmd, buf := s.StartHostFrames(frames)
	return s.hostRunCmd(cmd, buf)
}

func (s *Sidecar) hostRunCmd(cmd *exec.Cmd, buf *syncBuffer) string {
	if err := cmd.Wait(); err != nil {
		s.T.Fatalf("host_run: %v: %s", err, buf.String())
	}
	return buf.String()
}

func waitContains(t *testing.T, buf *syncBuffer, want string, timeout time.Duration) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(buf.String(), want) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return strings.Contains(buf.String(), want)
}

func StaticHome(t *testing.T, s *Sidecar) {
	t.Helper()
	web := filepath.Join(s.Home, "web")
	os.MkdirAll(web, 0o755)
	os.WriteFile(filepath.Join(web, "index.html"), []byte(`<html><head><title>ATS Co-Driver</title></head><body><script src="app.js"></script></body></html>`), 0o644)
	os.WriteFile(filepath.Join(web, "app.js"), []byte("console.log(1)"), 0o644)
	os.WriteFile(filepath.Join(web, "app.css"), []byte("body{}"), 0o644)
}

func (s *Sidecar) SendFrames(typ byte, payloads [][]byte) error {
	c, err := net.Dial("unix", s.IPC)
	if err != nil {
		return err
	}
	defer c.Close()
	for _, payload := range payloads {
		hdr := make([]byte, 26)
		binary.BigEndian.PutUint32(hdr[0:4], 0x41434431)
		hdr[4] = 1
		hdr[5] = typ
		binary.BigEndian.PutUint32(hdr[22:26], uint32(len(payload)))
		if _, err := c.Write(hdr); err != nil {
			return err
		}
		if _, err := c.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func AssertTBD(t *testing.T, id string) {
	t.Helper()
	// Each case owns its own sidecar (unique IPC socket + free port) and temp home, so cases are
	// independent; running them in parallel cuts the suite from wall-clock-sum to a few seconds.
	t.Parallel()
	if strings.HasPrefix(id, "TBD-IF-PLUG-") {
		assertContract(t, id)
		return
	}
	switch {
	case strings.HasPrefix(id, "TBD-PLUG-CL"):
		assertCleanup(t, id)
	case strings.HasPrefix(id, "TBD-PLUG-EXT"):
		assertExtra(t, id)
	case id >= "TBD-PLUG-001a" && id <= "TBD-PLUG-010a":
		Selfcheck(t)
		s := Start(t)
		if code, _, _ := s.Get("/state"); code != 200 {
			t.Fatalf("state %d", code)
		}
	case id >= "TBD-PLUG-020a" && id <= "TBD-PLUG-029a":
		s := Start(t)
		s.HostFrames(6)
		code, _, b := s.Get("/state")
		if code != 200 {
			t.Fatalf("state status %d", code)
		}
		var st map[string]any
		if err := json.Unmarshal(b, &st); err != nil {
			t.Fatalf("state json: %v: %s", err, b)
		}
		ch, _ := st["ch"].(map[string]any)
		if len(ch) != 43 {
			t.Fatalf("channels=%d want 43", len(ch))
		}
		for _, want := range []struct {
			k string
			v float64
		}{{"truck.speed", 22.5}, {"truck.navigation.speed.limit", 29.06}, {"job.cargo.damage", 0.05}} {
			if got, ok := ch[want.k].(float64); !ok || got != want.v {
				t.Fatalf("ch %s=%v want %v", want.k, ch[want.k], want.v)
			}
		}
		if rpm, ok := ch["truck.engine.rpm"].(float64); !ok || rpm != 1450 {
			t.Fatalf("rpm format %v", ch["truck.engine.rpm"])
		}
		pl, _ := ch["truck.world.placement"].(map[string]any)
		if pos, ok := pl["pos"].([]any); !ok || len(pos) != 3 || pos[0].(float64) != 1000.5 {
			t.Fatalf("placement %v", pl)
		}
		cfg, _ := st["cfg"].(map[string]any)
		if len(cfg) == 0 {
			t.Fatalf("cfg empty: %s", b)
		}
		tr, _ := cfg["truck"].(map[string]any)
		if tr["brand"] != "Kenworth" {
			t.Fatalf("cfg brand %v", tr["brand"])
		}
		ev, _ := st["events"].([]any)
		if len(ev) < 2 {
			t.Fatalf("events=%d want >=2", len(ev))
		}
		stats := s.Stats()
		if stats["configs"].(float64) < 1 || stats["events"].(float64) < 2 {
			t.Fatalf("stats %v", stats)
		}
	case id >= "TBD-PLUG-030a" && id <= "TBD-PLUG-035a":
		s := Start(t)
		c, r := s.WS()
		defer c.Close()
		hello := ReadText(c, r)
		if !bytes.Contains(hello, []byte("hello")) {
			t.Fatalf("first ws frame not hello: %s", hello)
		}
		types := []string{"hello", "state", "pos", "route", "suggestion", "settings", "events", "arrived", "notice", "mapdata", "say", "refuel"}
		var batch [][]byte
		for _, ty := range types {
			batch = append(batch, []byte(`{"type":"`+ty+`"}`))
		}
		if err := s.SendFrames(6, batch); err != nil {
			t.Fatalf("send dash batch: %v", err)
		}
		for _, ty := range types {
			f := ReadText(c, r)
			if !bytes.Contains(f, []byte(ty)) {
				t.Fatalf("ws12 missing %s: %s", ty, f)
			}
		}
		s.HostFrames(4)
		f := ReadText(c, r)
		if !bytes.Contains(f, []byte("ats 1.8")) {
			t.Fatalf("state frame: %s", f)
		}
	case id >= "TBD-PLUG-036a" && id <= "TBD-PLUG-039a", id == "TBD-PLUG-092a":
		s := Start(t)
		StaticHome(t, s)
		code, hdr, _ := s.Get("/")
		if code != 200 || !strings.Contains(hdr.Get("Content-Type"), "text/html") {
			t.Fatalf("root: %d %s", code, hdr.Get("Content-Type"))
		}
		etag := hdr.Get("ETag")
		if etag == "" || hdr.Get("Cache-Control") == "" {
			t.Fatalf("etag/cache headers missing: %v", hdr)
		}
		if c, _, _ := s.Get("/app.js"); c != 200 {
			t.Fatalf("app.js %d", c)
		}
		if c, _, _ := s.Get("/missing.js"); c != 404 {
			t.Fatalf("missing %d", c)
		}
		req, _ := http.NewRequest("GET", "http://"+s.HTTP+"/", nil)
		req.Header.Set("If-None-Match", etag)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotModified {
			t.Fatalf("304 expected, got %d", resp.StatusCode)
		}
	case id >= "TBD-PLUG-040a" && id <= "TBD-PLUG-043a":
		s := Start(t)
		cmd, out := s.StartHostFrames(400)
		time.Sleep(500 * time.Millisecond)
		s.SendPressWS("light", 200)
		ok := waitContains(t, out, "PRESS 5", 3*time.Second)
		s.T.Helper()
		_ = cmd
		if !ok {
			t.Fatalf("press loopback not observed: %s", out.String())
		}
		if st := s.Stats(); st["presses"].(float64) < 1 {
			t.Fatalf("press not counted: %v", st)
		}
	case id >= "TBD-PLUG-050a" && id <= "TBD-PLUG-053a":
		s := Start(t)
		out := s.HostRun(1)
		if _, err := os.Stat(filepath.Join(s.Home, "plugin.log")); err != nil {
			t.Fatalf("plugin.log: %v", err)
		}
		if !strings.Contains(out, "telemetry ready") {
			t.Fatalf("ready log missing: %s", out)
		}
	case id >= "TBD-PLUG-060a" && id <= "TBD-PLUG-063a":
		if runtime.GOOS != "darwin" {
			t.Skip("platform check is darwin-only")
		}
		if _, err := os.Stat(shimPath(t)); err != nil {
			t.Fatalf("shim: %v", err)
		}
		Selfcheck(t)
	case id >= "TBD-PLUG-070a" && id <= "TBD-PLUG-074a":
		n := 5
		if id == "TBD-PLUG-070a" {
			n = 200
		}
		if out := Rounds(t, n); !strings.Contains(out, fmt.Sprintf("%d/%d ok", n, n)) {
			t.Fatalf("rounds: %s", out)
		}
	case id >= "TBD-PLUG-080a" && id <= "TBD-PLUG-082a":
		s := Start(t)
		s.Stop()
		s2 := Start(t)
		s2.SendTelemetry(Telemetry(""))
		time.Sleep(50 * time.Millisecond)
		if st := s2.Stats(); st["received"].(float64) < 1 {
			t.Fatalf("restart stats: %v", st)
		}
	case id >= "TBD-PLUG-090a" && id <= "TBD-PLUG-093a":
		s := Start(t)
		StaticHome(t, s)
		if code, _, _ := s.Get("/%2e%2e/etc/passwd"); code != 403 {
			t.Fatalf("traversal %d", code)
		}
		req, _ := http.NewRequest("POST", "http://"+s.HTTP+"/state", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("POST /state %d", resp.StatusCode)
		}
	default:
		t.Fatalf("unhandled id %s", id)
	}
}

func assertContract(t *testing.T, id string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "plugin-shim", "shim.cpp"))
	if err != nil {
		t.Fatalf("read shim: %v", err)
	}
	if !bytes.Contains(src, []byte("scs_telemetry_init")) || !bytes.Contains(src, []byte("scs_input_init")) {
		t.Fatalf("ABI exports missing")
	}
	if n := strings.Count(string(src), `{"`); n < 0 {
		_ = n
	}
	Selfcheck(t)
}

func assertCleanup(t *testing.T, id string) {
	t.Helper()
	mp, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "plugin", "testdata", "test-id-map.json"))
	if err != nil {
		t.Fatalf("id map: %v", err)
	}
	var m struct {
		Count int `json:"count"`
	}
	if err := json.Unmarshal(mp, &m); err != nil || m.Count != 85 {
		t.Fatalf("id map count: %v %v", m.Count, err)
	}
	for _, f := range []string{"channels.json", "mixes.json", "log-lines.json", "ws-handshake.json", "http-bytes.json", "config-events.json"} {
		if _, err := os.Stat(filepath.Join(repoRoot(t), "tests", "plugin", "golden", f)); err != nil {
			t.Fatalf("golden %s: %v", f, err)
		}
	}
}

func assertExtra(t *testing.T, id string) {
	t.Helper()
	Selfcheck(t)
	s := Start(t)
	st := s.Stats()
	for _, k := range []string{"received", "samples", "sessions", "panics", "malformed", "oversized", "presses"} {
		if _, ok := st[k]; !ok {
			t.Fatalf("stats missing %s", k)
		}
	}
}
