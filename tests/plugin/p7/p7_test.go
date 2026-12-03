package p7

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"ats-co-driver/tests/plugin/harness"
)

func q() string { return string([]byte{34}) }

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func hostPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "tests", "plugin", "p7", "host", "out", "realplugin_host")
	if _, err := os.Stat(p); err != nil {
		cmd := exec.Command("bash", filepath.Join(repoRoot(t), "tests", "plugin", "p7", "host", "build.sh"))
		cmd.Dir = repoRoot(t)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build host: %v: %s", err, out)
		}
	}
	return p
}

func shimPath(t *testing.T) string {
	t.Helper()
	name := "libats_codriver_shim.dylib"
	if runtime.GOOS == "linux" {
		name = "libats_codriver_shim.so"
	}
	return filepath.Join(repoRoot(t), "plugin-shim", "out", name)
}

func realPluginPath(t *testing.T) string {
	if p := os.Getenv("P7_REAL_PLUGIN"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "Steam", "steamapps", "common", "American Truck Simulator", "American Truck Simulator.app", "Contents", "MacOS", "plugins", "ats_codriver.dylib")
}

func fixture(t *testing.T) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "tests", "plugin", "p7", "testdata", "real-trace.jsonl")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return p
}

func tsvFixture(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "tests", "plugin", "p7", "testdata", "real-trace.tsv")
}

func portFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

func runHost(t *testing.T, lib string, port int, extra ...string) string {
	t.Helper()
	args := []string{"--lib", lib, "--http-port", fmt.Sprintf("%d", port), "--wait-ms", "1200"}
	args = append(args, extra...)
	cmd := exec.Command(hostPath(t), args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("host: %v: %s", err, out)
	}
	return string(out)
}

func TestRealPluginHostLoad(t *testing.T) {
	plugin := realPluginPath(t)
	if _, err := os.Stat(plugin); err != nil {
		t.Skipf("real plugin not installed: %v", err)
	}
	if !portFree(25555) {
		t.Skip("port 25555 busy")
	}
	out := runHost(t, plugin, 25555)
	for _, want := range []string{"SYMBOLS telemetry_init=1", "INIT telemetry=0 channels=43 events=4", "INPUT result=0 devices=1 inputs=53", "LOG [ATS Co-Driver] telemetry ready", "HTTP result=0 status=200", q() + "game" + q() + ":" + q() + "ats"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in host output:%s", want, out)
		}
	}
}

func TestRealPluginTraceReplay(t *testing.T) {
	plugin := realPluginPath(t)
	if _, err := os.Stat(plugin); err != nil {
		t.Skipf("real plugin not installed: %v", err)
	}
	if !portFree(25555) {
		t.Skip("port 25555 busy")
	}
	out := runHost(t, plugin, 25555, "--trace-tsv", tsvFixture(t))
	for _, want := range []string{"REPLAY frames=41 called=1763 skipped=0", "HTTP result=0 status=200", q() + "truck.speed" + q() + ":8.599", q() + "truck.world.placement" + q(), q() + "truck.fuel.amount" + q() + ":755.1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in replay output:%s", want, out)
		}
	}
	var frames []map[string]any
	for _, ln := range readLines(t, fixture(t)) {
		var m map[string]any
		if err := json.Unmarshal([]byte(ln), &m); err != nil {
			t.Fatal(err)
		}
		frames = append(frames, m)
	}
	ch := frames[len(frames)-1]["ch"].(map[string]any)
	for name := range ch {
		if !strings.Contains(out, q()+name+q()) {
			t.Fatalf("replayed state missing channel %s", name)
		}
	}
}

func TestShimHostLoadReplay(t *testing.T) {
	if _, err := os.Stat(shimPath(t)); err != nil {
		t.Skipf("shim missing: %v", err)
	}
	s := harness.Start(t)
	cmd := exec.Command(hostPath(t), "--lib", shimPath(t), "--http-port", fmt.Sprintf("%d", portOf(t, s.HTTP)), "--wait-ms", "1200", "--trace-tsv", tsvFixture(t))
	cmd.Env = append(os.Environ(), "CODRIVER_PLUGIN_IPC=unix:"+s.IPC)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("host shim: %v: %s", err, b)
	}
	out := string(b)
	for _, want := range []string{"SYMBOLS telemetry_init=1", "INIT telemetry=0 channels=43 events=4", "INPUT result=0 devices=1 inputs=53", "REPLAY frames=41 called=1763 skipped=0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in shim host output:%s", want, out)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s.Stats()["received"].(float64) > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := s.Stats()["received"].(float64); got <= 0 {
		t.Fatalf("sidecar received no frames: %v", got)
	}
	code, _, body := s.Get("/state")
	if code != 200 || !strings.Contains(string(body), q()+"truck.speed"+q()) {
		t.Fatalf("sidecar state: %d %s", code, body)
	}
}

func portOf(t *testing.T, httpAddr string) int {
	t.Helper()
	parts := strings.Split(httpAddr, ":")
	if len(parts) != 2 {
		t.Fatalf("bad addr %s", httpAddr)
	}
	var p int
	fmt.Sscanf(parts[1], "%d", &p)
	return p
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, ln := range strings.Split(string(b), string([]byte{10})) {
		if strings.TrimSpace(ln) != "" {
			out = append(out, ln)
		}
	}
	return out
}

func replayIPC(t *testing.T, ipcPath string, payloads [][]byte) {
	t.Helper()
	c, err := net.Dial("unix", ipcPath)
	if err != nil {
		t.Fatalf("ipc dial: %v", err)
	}
	defer c.Close()
	for _, payload := range payloads {
		hdr := make([]byte, 26)
		binary.BigEndian.PutUint32(hdr[0:4], 0x41434431)
		hdr[4] = 1
		hdr[5] = 1
		binary.BigEndian.PutUint32(hdr[22:26], uint32(len(payload)))
		if _, err := c.Write(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTraceReplayIPC(t *testing.T) {
	frames := readLines(t, fixture(t))
	s := harness.Start(t)
	var payloads [][]byte
	for _, ln := range frames {
		payloads = append(payloads, []byte(ln))
	}
	replayIPC(t, s.IPC, payloads)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s.Stats()["received"].(float64) >= float64(len(frames)) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	code, _, body := s.Get("/state")
	if code != 200 {
		t.Fatalf("state status %d", code)
	}
	var st map[string]any
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatalf("state json: %v", err)
	}
	ch := st["ch"].(map[string]any)
	if len(ch) != 43 {
		t.Fatalf("channels=%d want 43", len(ch))
	}
	if ch["truck.speed"].(float64) != 8.599 {
		t.Fatalf("truck.speed=%v", ch["truck.speed"])
	}
	pl := ch["truck.world.placement"].(map[string]any)
	pos := pl["pos"].([]any)
	if pos[0].(float64) != -111593.019 {
		t.Fatalf("placement=%v", pl)
	}
	c, r := s.WS()
	defer c.Close()
	if hello := harness.ReadText(c, r); !strings.Contains(string(hello), q()+"hello"+q()) {
		t.Fatalf("hello %s", hello)
	}
	replayIPC(t, s.IPC, payloads[:1])
	if frame := harness.ReadText(c, r); !strings.Contains(string(frame), q()+"truck.speed"+q()) {
		t.Fatalf("ws state %s", frame)
	}
}

func TestB2RegistrationParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "plugin", "p7", "testdata", "real-plugin-registration.json"))
	if err != nil {
		t.Fatal(err)
	}
	var reg map[string]any
	if err := json.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	wantCh := map[string][2]int{}
	for _, c := range reg["channels"].([]any) {
		m := c.(map[string]any)
		wantCh[m["name"].(string)] = [2]int{int(m["type"].(float64)), int(m["flags"].(float64))}
	}
	wantInputs := []string{}
	for _, c := range reg["inputs"].([]any) {
		m := c.(map[string]any)
		wantInputs = append(wantInputs, m["name"].(string))
	}
	if _, err := os.Stat(shimPath(t)); err != nil {
		t.Skipf("shim missing: %v", err)
	}
	out := runHost(t, shimPath(t), 25799, "--no-http")
	gotCh := map[string][2]int{}
	var gotInputs []string
	var gotEvents []int
	for _, ln := range strings.Split(out, string([]byte{10})) {
		if strings.HasPrefix(ln, "CH name=") {
			var name string
			var typ, flags int
			fmt.Sscanf(ln, "CH name=%s type=%d flags=%d", &name, &typ, &flags)
			gotCh[name] = [2]int{typ, flags}
		} else if strings.HasPrefix(ln, "INPUT idx=") {
			var idx, typ int
			var name string
			fmt.Sscanf(ln, "INPUT idx=%d name=%s type=%d", &idx, &name, &typ)
			gotInputs = append(gotInputs, name)
		} else if strings.HasPrefix(ln, "EVENT id=") {
			var e int
			fmt.Sscanf(ln, "EVENT id=%d", &e)
			gotEvents = append(gotEvents, e)
		}
	}
	if len(gotCh) != 43 || len(wantCh) != 43 {
		t.Fatalf("channels got=%d want=%d", len(gotCh), len(wantCh))
	}
	for name, wt := range wantCh {
		if gotCh[name] != wt {
			t.Fatalf("channel %s got=%v want=%v", name, gotCh[name], wt)
		}
	}
	if len(gotInputs) != 53 || len(wantInputs) != 53 {
		t.Fatalf("inputs got=%d want=%d", len(gotInputs), len(wantInputs))
	}
	for i := range wantInputs {
		if gotInputs[i] != wantInputs[i] {
			t.Fatalf("input %d got=%s want=%s", i, gotInputs[i], wantInputs[i])
		}
	}
	wantEvents := []int{}
	for _, e := range reg["events"].([]any) {
		wantEvents = append(wantEvents, int(e.(float64)))
	}
	if len(gotEvents) != len(wantEvents) {
		t.Fatalf("events got=%v want=%v", gotEvents, wantEvents)
	}
	for i := range wantEvents {
		if gotEvents[i] != wantEvents[i] {
			t.Fatalf("events got=%v want=%v", gotEvents, wantEvents)
		}
	}
}
