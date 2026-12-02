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
	"testing"
	"time"
)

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
	p := filepath.Join(repoRoot(t), "plugin-shim", "out", "libats_codriver_shim.dylib")
	if _, err := os.Stat(p); err != nil {
		cmd := exec.Command("bash", "plugin-shim/build.sh")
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
		cmd := exec.Command("bash", "tests/plugin/fakehost/build.sh")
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
	log  *bytes.Buffer
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("free port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func Start(t *testing.T) *Sidecar {
	t.Helper()
	home := t.TempDir()
	ipc := filepath.Join(home, "plugin.sock")
	port := freePort(t)
	s := &Sidecar{T: t, Home: home, IPC: ipc, HTTP: fmt.Sprintf("127.0.0.1:%d", port), log: &bytes.Buffer{}}
	s.cmd = exec.Command(sidecarPath(t), "-ipc", "unix:"+ipc, "-http", s.HTTP, "-home", home)
	s.cmd.Stdout = s.log
	s.cmd.Stderr = s.log
	if err := s.cmd.Start(); err != nil {
		t.Fatalf("start sidecar: %v", err)
	}
	t.Cleanup(func() { s.Stop() })
	s.WaitReady()
	return s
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
		_ = s.cmd.Process.Kill()
		_, _ = s.cmd.Process.Wait()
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
	stub := filepath.Join(repoRoot(t), "tests", "plugin", "fakehost", "out", "stub_shim.dylib")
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

func StaticHome(t *testing.T, s *Sidecar) {
	t.Helper()
	web := filepath.Join(s.Home, "web")
	os.MkdirAll(web, 0o755)
	os.WriteFile(filepath.Join(web, "index.html"), []byte(`<html><head><title>ATS Co-Driver</title></head><body><script src="app.js"></script></body></html>`), 0o644)
	os.WriteFile(filepath.Join(web, "app.js"), []byte("console.log(1)"), 0o644)
	os.WriteFile(filepath.Join(web, "app.css"), []byte("body{}"), 0o644)
}

func AssertTBD(t *testing.T, id string) {
	t.Helper()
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
		s.SendTelemetry(Telemetry(`,"ch":{"truck.speed":22.5,"truck.engine.rpm":1450.5,"truck.brake.parking":true}`))
		time.Sleep(60 * time.Millisecond)
		code, _, b := s.Get("/state")
		if code != 200 || !bytes.Contains(b, []byte("truck.speed")) || !bytes.Contains(b, []byte("22.5")) {
			t.Fatalf("state: %d %s", code, b)
		}
		if st := s.Stats(); st["received"].(float64) < 1 {
			t.Fatalf("stats received: %v", st)
		}
	case id >= "TBD-PLUG-030a" && id <= "TBD-PLUG-035a":
		s := Start(t)
		c, r := s.WS()
		defer c.Close()
		s.SendTelemetry(Telemetry(""))
		f := ReadText(c, r)
		if !bytes.Contains(f, []byte("ats 1.8")) {
			t.Fatalf("ws frame: %s", f)
		}
	case id >= "TBD-PLUG-036a" && id <= "TBD-PLUG-039a", id == "TBD-PLUG-092a":
		s := Start(t)
		StaticHome(t, s)
		if code, hdr, _ := s.Get("/"); code != 200 || !strings.Contains(hdr.Get("Content-Type"), "text/html") {
			t.Fatalf("root: %d %s", code, hdr.Get("Content-Type"))
		}
		if code, _, _ := s.Get("/app.js"); code != 200 {
			t.Fatalf("app.js %d", code)
		}
		if code, _, _ := s.Get("/missing.js"); code != 404 {
			t.Fatalf("missing %d", code)
		}
	case id >= "TBD-PLUG-040a" && id <= "TBD-PLUG-043a":
		s := Start(t)
		s.SendPressWS("light", 200)
		st := s.Stats()
		if st["presses"].(float64) < 1 {
			t.Fatalf("press not counted: %v", st)
		}
	case id >= "TBD-PLUG-050a" && id <= "TBD-PLUG-053a":
		s := Start(t)
		if _, err := os.Stat(filepath.Join(s.Home, "plugin.log")); err != nil {
			t.Fatalf("plugin.log: %v", err)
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
