package webui

// Fake-browser unit tests: every orchestration branch of Runner/steps/locate is
// covered without a real browser, so the Go coverage gate stays 100 % on hosts
// that cannot install Chromium/Firefox. The real-browser lanes live behind
// CODRIVER_E2E_BROWSERS=1 and the e2ebrowser build tag (e2e_real_test.go).

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeBrowser answers probes from a canned expression->JSON map.
type fakeBrowser struct {
	navigateErr error
	evalErr     error
	clickErr    error
	state       string
	stateErr    error
	console     []string
	consoleErr  error
	answers     map[string]string
	closed      bool
	clicked     []string
	navURLs     []string
}

func (f *fakeBrowser) Navigate(url string) error {
	f.navURLs = append(f.navURLs, url)
	return f.navigateErr
}

func (f *fakeBrowser) Eval(expr string, out any) error {
	if f.evalErr != nil {
		return f.evalErr
	}
	raw, ok := f.answers[expr]
	if !ok {
		return nil
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal([]byte(raw), out)
}
func (f *fakeBrowser) Click(sel string) error {
	f.clicked = append(f.clicked, sel)
	return f.clickErr
}
func (f *fakeBrowser) ReadyState() (string, error) { return f.state, f.stateErr }
func (f *fakeBrowser) ConsoleErrors() ([]string, error) {
	return f.console, f.consoleErr
}
func (f *fakeBrowser) Close() error { f.closed = true; return nil }

// passingFake is a browser whose dashboard flow succeeds.
func passingFake() *fakeBrowser {
	return &fakeBrowser{
		state: "complete",
		answers: map[string]string{
			BootProbe:     "true",
			ConnectProbe:  `{"ws":1,"badge":"ok","dom":true}`,
			SettingsProbe: `{"ok":true,"status":200,"error":""}`,
			SheetProbe:    "true",
		},
	}
}

func TestE2EEnabled(t *testing.T) {
	cases := map[string]bool{"1": true, "true": true, "TRUE": true, "": false, "0": false, "yes": false}
	for v, want := range cases {
		if got := E2EEnabled(func(string) string { return v }); got != want {
			t.Fatalf("E2EEnabled(%q)=%v want %v", v, got, want)
		}
	}
}

func TestDashboardURL(t *testing.T) {
	if got := dashboardURL("127.0.0.1:8080"); got != "http://127.0.0.1:8080" {
		t.Fatalf("dashboardURL: %q", got)
	}
	if got := dashboardURL("http://127.0.0.1:9"); got != "http://127.0.0.1:9" {
		t.Fatalf("dashboardURL http: %q", got)
	}
	if got := dashboardURL("https://x/"); got != "https://x/" {
		t.Fatalf("dashboardURL https: %q", got)
	}
}

func TestBrowserCandidatesFor(t *testing.T) {
	darwin := browserCandidatesFor("darwin", "")
	if len(darwin) != 3 || darwin[0].Kind != "chromium" || darwin[2].Kind != "firefox" {
		t.Fatalf("darwin candidates: %+v", darwin)
	}
	linux := browserCandidatesFor("linux", "")
	if len(linux) != 5 {
		t.Fatalf("linux candidates: %+v", linux)
	}
	windows := browserCandidatesFor("windows", "C:/Users/u/AppData/Local")
	if len(windows) != 5 || !strings.Contains(windows[0].Path, "Google") {
		t.Fatalf("windows candidates: %+v", windows)
	}
	if got := browserCandidatesFor("freebsd", ""); len(got) != 0 {
		t.Fatalf("unsupported OS candidates: %+v", got)
	}
}

func TestLocateBrowser(t *testing.T) {
	dir := t.TempDir()
	chrome := filepath.Join(dir, "chrome")
	if err := os.WriteFile(chrome, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := func(k string) string {
		if k == "CODRIVER_E2E_CHROME" {
			return chrome
		}
		return ""
	}
	b, ok := locateBrowser("chromium", env)
	if !ok || b.Path != chrome || b.Kind != "chromium" {
		t.Fatalf("locate chromium: %+v %v", b, ok)
	}
	// A missing override falls through to the platform candidates (which may or
	// may not exist on this host); the call must not panic and must report a
	// consistent availability map.
	avail := BrowserAvailable(func(string) string { return filepath.Join(dir, "nope") })
	if len(avail) != 2 {
		t.Fatalf("BrowserAvailable: %v", avail)
	}
	if _, ok := locateBrowser("webkit", func(string) string { return "" }); ok {
		t.Fatal("unknown kind must not resolve")
	}
}

func TestDetectBrowserBinaryRejectsDirectories(t *testing.T) {
	dir := t.TempDir()
	if _, ok := detectBrowserBinary("chromium", []string{dir}); ok {
		t.Fatal("directory must not be a browser binary")
	}
	if _, ok := detectBrowserBinary("chromium", []string{"", "/nonexistent/nope"}); ok {
		t.Fatal("missing file must not resolve")
	}
	file := filepath.Join(dir, "b")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, ok := detectBrowserBinary("chromium", []string{file}); !ok || b.Path != file {
		t.Fatalf("regular file: %+v %v", b, ok)
	}
}

func TestFindGeckodriver(t *testing.T) {
	dir := t.TempDir()
	driver := filepath.Join(dir, "geckodriver")
	if err := os.WriteFile(driver, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, ok := findGeckodriver(func(k string) string {
		if k == "CODRIVER_E2E_GECKODRIVER" {
			return driver
		}
		return ""
	}); !ok || got != driver {
		t.Fatalf("env geckodriver: %q %v", got, ok)
	}
	// A missing override must fall through to PATH/known dirs without panicking.
	_, _ = findGeckodriver(func(string) string { return filepath.Join(dir, "nope") })
}

func TestRunnerNilBrowser(t *testing.T) {
	res := (&Runner{}).Run(nil, DashboardSteps("http://127.0.0.1:1"))
	if len(res.Errors) != 1 || res.Steps != 0 {
		t.Fatalf("nil browser result: %+v", res)
	}
}

func TestRunnerAllStepsPass(t *testing.T) {
	f := passingFake()
	r := &Runner{ServerURL: "http://127.0.0.1:9", StepTimeout: time.Second}
	res := r.Run(f, DashboardSteps("http://127.0.0.1:9"))
	if len(res.Errors) != 0 || res.Steps != 6 {
		t.Fatalf("steps=%d errors=%v", res.Steps, res.Errors)
	}
	if len(f.navURLs) != 1 || f.navURLs[0] != "http://127.0.0.1:9/" {
		t.Fatalf("navigate urls: %v", f.navURLs)
	}
	if res.Duration <= 0 {
		t.Fatalf("duration not measured: %v", res.Duration)
	}
}

func TestRunnerStepFailures(t *testing.T) {
	// navigate error -> the remaining steps still run and are reported (only
	// no-js-errors passes: it does not touch the browser transport).
	f := &fakeBrowser{navigateErr: errors.New("nav")}
	res := (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 5 || !strings.Contains(res.Errors[0], "nav") {
		t.Fatalf("nav error: %v", res.Errors)
	}
	// readyState error
	f = &fakeBrowser{stateErr: errors.New("state")}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 5 || !strings.Contains(res.Errors[0], "state") {
		t.Fatalf("readyState error: %v", res.Errors)
	}
	// incomplete readyState
	f = &fakeBrowser{state: "loading"}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 5 || !strings.Contains(res.Errors[0], "readyState") {
		t.Fatalf("loading state: %v", res.Errors)
	}
	// eval error (each probe reports it; navigate still passes)
	f = &fakeBrowser{state: "complete", evalErr: errors.New("eval")}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 4 || res.Steps != 2 {
		t.Fatalf("eval error: steps=%d %v", res.Steps, res.Errors)
	}
	// boot probe false
	f = &fakeBrowser{state: "complete", answers: map[string]string{BootProbe: "false"}}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 4 || res.Steps != 2 || !strings.Contains(res.Errors[0], "did not boot") {
		t.Fatalf("boot failure: steps=%d %v", res.Steps, res.Errors)
	}
	// dom probe false
	f = &fakeBrowser{state: "complete", answers: map[string]string{BootProbe: "true", ConnectProbe: `{"ws":1,"dom":false}`, SettingsProbe: `{"ok":true}`}}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 1 || res.Steps != 5 || !strings.Contains(res.Errors[0], "DOM") {
		t.Fatalf("dom failure: steps=%d %v", res.Steps, res.Errors)
	}
	// settings API failure + closed websocket
	f = &fakeBrowser{state: "complete", answers: map[string]string{BootProbe: "true", ConnectProbe: `{"ws":0,"dom":true}`, SettingsProbe: `{"ok":false,"status":500,"error":"boom"}`}}
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	var hasSettings, hasWS bool
	for _, e := range res.Errors {
		if strings.Contains(e, "/api/settings failed (status=500") {
			hasSettings = true
		}
		if strings.Contains(e, "websocket not open") {
			hasWS = true
		}
	}
	if !hasSettings || !hasWS {
		t.Fatalf("settings/ws failures: %v", res.Errors)
	}
}

func TestRunnerConsoleErrors(t *testing.T) {
	f := passingFake()
	f.console = []string{"TypeError: x"}
	res := (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "JS errors") {
		t.Fatalf("console errors: %v", res.Errors)
	}
	// reading the error list fails
	f = passingFake()
	f.consoleErr = errors.New("console")
	res = (&Runner{}).Run(f, DashboardSteps("http://x"))
	if len(res.Errors) != 1 {
		t.Fatalf("console read failure: %v", res.Errors)
	}
}

func TestRunnerStepTimeout(t *testing.T) {
	f := passingFake()
	r := &Runner{StepTimeout: 10 * time.Millisecond}
	res := r.Run(f, []Step{{Name: "slow", Check: func(Browser) error {
		time.Sleep(200 * time.Millisecond)
		return nil
	}}})
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "timed out") {
		t.Fatalf("timeout result: %+v", res)
	}
	// default timeout path (StepTimeout <= 0)
	res = (&Runner{}).Run(f, []Step{{Name: "ok", Check: func(Browser) error { return nil }}})
	if len(res.Errors) != 0 || res.Steps != 1 {
		t.Fatalf("default timeout: %+v", res)
	}
}

func TestSuggestionSteps(t *testing.T) {
	f := passingFake()
	res := (&Runner{StepTimeout: time.Second}).Run(f, SuggestionSteps())
	if len(res.Errors) != 0 {
		t.Fatalf("suggestion steps: %v", res.Errors)
	}
	if len(f.clicked) != 1 || f.clicked[0] != "#btnSettings" {
		t.Fatalf("clicked: %v", f.clicked)
	}
	// click error
	f = &fakeBrowser{clickErr: errors.New("click")}
	res = (&Runner{}).Run(f, SuggestionSteps())
	if len(res.Errors) != 1 {
		t.Fatalf("click error: %v", res.Errors)
	}
	// eval error after the click
	f = &fakeBrowser{evalErr: errors.New("eval")}
	res = (&Runner{}).Run(f, SuggestionSteps())
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "eval") {
		t.Fatalf("eval error: %v", res.Errors)
	}
	// sheet did not open
	f = &fakeBrowser{answers: map[string]string{SheetProbe: "false"}}
	res = (&Runner{}).Run(f, SuggestionSteps())
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "did not open") {
		t.Fatalf("sheet not open: %v", res.Errors)
	}
}

func TestHTTPJSON(t *testing.T) {
	if _, err := httpJSON("GET", "http://%zz", nil, nil); err == nil {
		t.Fatal("invalid URL must fail")
	}
	if _, err := httpJSON("GET", "http://127.0.0.1:1/x", nil, nil); err == nil {
		t.Fatal("unreachable must fail")
	}
	// JSON body marshal failure (chan cannot be marshalled)
	if _, err := httpJSON("POST", "http://127.0.0.1:1/x", make(chan int), nil); err == nil {
		t.Fatal("unmarshalable body must fail")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"value":42}`))
		case "/bad":
			_, _ = w.Write([]byte("not json"))
		case "/empty":
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	var out struct {
		Value int `json:"value"`
	}
	code, err := httpJSON("GET", srv.URL+"/ok", nil, &out)
	if err != nil || code != 200 || out.Value != 42 {
		t.Fatalf("ok json: %d %v %+v", code, err, out)
	}
	if code, err := httpJSON("GET", srv.URL+"/empty", nil, &out); err != nil || code != 204 {
		t.Fatalf("empty body: %d %v", code, err)
	}
	if code, err := httpJSON("GET", srv.URL+"/bad", nil, &out); err == nil || code != 200 {
		t.Fatalf("bad json: %d %v", code, err)
	}
}

func TestWaitPortReady(t *testing.T) {
	if err := waitPortReady("127.0.0.1:1", 100*time.Millisecond); err == nil {
		t.Fatal("closed port must not be ready")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := waitPortReady(ln.Addr().String(), time.Second); err != nil {
		t.Fatalf("listening port must be ready: %v", err)
	}
}

func TestFreePortAndTruncate(t *testing.T) {
	p, err := freePort()
	if err != nil || p <= 0 {
		t.Fatalf("freePort: %d %v", p, err)
	}
	if truncate("abcd", 2) != "ab…" || truncate("ab", 2) != "ab" {
		t.Fatalf("truncate: %q %q", truncate("abcd", 2), truncate("ab", 2))
	}
}

func TestStartGeckodriverSeams(t *testing.T) {
	// Happy path: fake driver binary (sleep) + stub readiness + fake stop.
	oldPort, oldStart, oldReady, oldStop := freePortFn, startDriver, driverReady, driverStopFn
	t.Cleanup(func() { freePortFn, startDriver, driverReady, driverStopFn = oldPort, oldStart, oldReady, oldStop })
	var stopped bool
	freePortFn = func() (int, error) { return 6553, nil }
	startDriver = func(path string, port int) (*execCmd, error) {
		if path != "/fake/geckodriver" || port != 6553 {
			return nil, errors.New("bad driver args")
		}
		return startDriverProcess("sh", port)
	}
	driverReady = func(addr string, d time.Duration) error {
		if addr != "127.0.0.1:6553" {
			return errors.New("bad addr")
		}
		return nil
	}
	driverStopFn = func(cmd *execCmd) { stopped = true; oldStop(cmd) }
	base, stop, err := startGeckodriver("/fake/geckodriver")
	if err != nil || base != "http://127.0.0.1:6553" {
		t.Fatalf("startGeckodriver: %q %v", base, err)
	}
	stop()
	if !stopped {
		t.Fatal("stop hook not called")
	}
	// freePort failure
	freePortFn = func() (int, error) { return 0, errors.New("no port") }
	if _, _, err := startGeckodriver("/x"); err == nil {
		t.Fatal("freePort error must propagate")
	}
	// driver start failure
	freePortFn = func() (int, error) { return 6554, nil }
	startDriver = func(string, int) (*execCmd, error) { return nil, errors.New("start") }
	if _, _, err := startGeckodriver("/x"); err == nil {
		t.Fatal("driver start error must propagate")
	}
	// readiness failure kills the process
	startDriver = func(string, int) (*execCmd, error) { return startDriverProcess("sh", 0) }
	driverReady = func(string, time.Duration) error { return errors.New("not ready") }
	stopped = false
	driverStopFn = func(cmd *execCmd) { stopped = true; oldStop(cmd) }
	if _, _, err := startGeckodriver("/x"); err == nil {
		t.Fatal("readiness error must propagate")
	}
	if !stopped {
		t.Fatal("driver not killed after readiness failure")
	}
}
func TestStartDriverProcessMissingBinary(t *testing.T) {
	if _, err := startDriverProcess("/nonexistent/geckodriver-e2e", 1); err == nil {
		t.Fatal("missing driver binary must fail to start")
	}
}

func TestHTTPJSONBodyAndReadError(t *testing.T) {
	var gotBody, gotType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		gotType = r.Header.Get("Content-Type")
		_, _ = w.Write([]byte(`{"value":7}`))
	}))
	defer srv.Close()
	var out struct {
		Value int `json:"value"`
	}
	code, err := httpJSON("POST", srv.URL, map[string]any{"a": 1}, &out)
	if err != nil || code != 200 || out.Value != 7 {
		t.Fatalf("post body: %d %v %+v", code, err, out)
	}
	if gotType != "application/json" || !strings.Contains(gotBody, `"a":1`) {
		t.Fatalf("request body/header: %q %q", gotBody, gotType)
	}

	// A server that promises more bytes than it sends makes io.ReadAll fail.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_, _ = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\nshort"))
		_ = conn.Close()
	}()
	if _, err := httpJSON("GET", "http://"+ln.Addr().String()+"/x", nil, &out); err == nil {
		t.Fatal("truncated body must surface a read error")
	}
}

func TestFreePortListenError(t *testing.T) {
	oldListen := listenFn
	t.Cleanup(func() { listenFn = oldListen })
	listenFn = func(string, string) (net.Listener, error) { return nil, errors.New("no sockets") }
	if _, err := freePort(); err == nil {
		t.Fatal("listen failure must propagate")
	}
}

func TestFindGeckodriverSearchOrder(t *testing.T) {
	oldLook, oldDirs := lookPathFn, geckoDirs
	t.Cleanup(func() { lookPathFn, geckoDirs = oldLook, oldDirs })
	dir := t.TempDir()
	known := filepath.Join(dir, "geckodriver")
	if err := os.WriteFile(known, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	// PATH hit
	lookPathFn = func(string) (string, error) { return "/from/path/geckodriver", nil }
	geckoDirs = nil
	if p, ok := findGeckodriver(func(string) string { return "" }); !ok || p != "/from/path/geckodriver" {
		t.Fatalf("PATH lookup: %q %v", p, ok)
	}
	// known-dir hit
	lookPathFn = func(string) (string, error) { return "", errors.New("not in PATH") }
	geckoDirs = []string{filepath.Join(dir, "missing"), known}
	if p, ok := findGeckodriver(func(string) string { return "" }); !ok || p != known {
		t.Fatalf("known dir: %q %v", p, ok)
	}
	// nothing
	geckoDirs = []string{filepath.Join(dir, "missing")}
	if p, ok := findGeckodriver(func(string) string { return "" }); ok {
		t.Fatalf("unexpected driver: %q", p)
	}
}

func TestFakeBrowserClose(t *testing.T) {
	f := passingFake()
	if err := f.Close(); err != nil || !f.closed {
		t.Fatal("close")
	}
}

// wsFakeServer accepts one connection, writes the given raw HTTP response bytes,
// then the given frames, and closes.
func wsFakeServer(t *testing.T, response string, frames ...[]byte) (addr string, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" || line == "\n" {
				break
			}
		}
		if response != "" {
			if _, err := conn.Write([]byte(response)); err != nil {
				return
			}
		}
		for _, f := range frames {
			if _, err := conn.Write(f); err != nil {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}()
	return ln.Addr().String(), func() { _ = ln.Close(); <-done }
}

func wsFramePayload(payload string) []byte {
	var buf bytes.Buffer
	_ = writeFrame(&buf, 0x1, []byte(payload))
	return buf.Bytes()
}

func TestProbeWSHandshake(t *testing.T) {
	handshake := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"
	// happy path: 101 + hello frame
	addr, stop := wsFakeServer(t, handshake, wsFramePayload(`{"type":"hello","settings":{}}`))
	if err := probeWSHandshake("ws://" + addr + "/ws"); err != nil {
		t.Fatalf("handshake: %v", err)
	}
	stop()
	// non-101 status
	addr, stop = wsFakeServer(t, "HTTP/1.1 400 Bad Request\r\n\r\n")
	if err := probeWSHandshake("ws://" + addr + "/ws"); err == nil || !strings.Contains(err.Error(), "handshake status") {
		t.Fatalf("non-101: %v", err)
	}
	stop()
	// first frame is not hello
	addr, stop = wsFakeServer(t, handshake, wsFramePayload(`{"type":"state"}`))
	if err := probeWSHandshake("ws://" + addr + "/ws"); err == nil || !strings.Contains(err.Error(), "not hello") {
		t.Fatalf("non-hello: %v", err)
	}
	stop()
	// 16-bit length hello frame
	var big strings.Builder
	big.WriteString(`{"type":"hello","pad":"`)
	big.WriteString(strings.Repeat("x", 200))
	big.WriteString(`"}`)
	addr, stop = wsFakeServer(t, handshake, wsFramePayload(big.String()))
	if err := probeWSHandshake("ws://" + addr + "/ws"); err != nil {
		t.Fatalf("16-bit frame: %v", err)
	}
	stop()
	// server closes before sending a frame
	addr, stop = wsFakeServer(t, handshake)
	if err := probeWSHandshake("ws://" + addr + "/ws"); err == nil {
		t.Fatal("missing frame must error")
	}
	stop()
	// unreachable port
	if err := probeWSHandshake("ws://127.0.0.1:1/ws"); err == nil {
		t.Fatal("unreachable must error")
	}
	// malformed URL
	if err := probeWSHandshake("ws://%zz"); err == nil {
		t.Fatal("malformed URL must error")
	}
}

// writeFrame writes one unmasked server WebSocket frame.
func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	n := len(payload)
	if n < 126 {
		header = append(header, byte(n))
	} else {
		header = append(header, 126, byte(n>>8), byte(n))
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}
func TestProbeWSHandshakeTruncatedResponses(t *testing.T) {
	// Server closes immediately after accept (write fails / EOF).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_ = conn.Close()
	}()
	if err := probeWSHandshake("ws://" + ln.Addr().String() + "/ws"); err == nil {
		t.Fatal("closed connection must error")
	}
	_ = ln.Close()

	// Handshake without the terminating blank line: header loop hits EOF.
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := ln2.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" || line == "\n" {
				break
			}
		}
		_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n"))
	}()
	if err := probeWSHandshake("ws://" + ln2.Addr().String() + "/ws"); err == nil {
		t.Fatal("truncated header must error")
	}
	_ = ln2.Close()

	// 16-bit length marker but truncated extended length.
	ln3, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := ln3.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" || line == "\n" {
				break
			}
		}
		_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\n\r\n"))
		_, _ = conn.Write([]byte{0x81, 126, 0x00}) // truncated length
	}()
	if err := probeWSHandshake("ws://" + ln3.Addr().String() + "/ws"); err == nil {
		t.Fatal("truncated 16-bit length must error")
	}
	_ = ln3.Close()

	// Declared payload length longer than the bytes sent.
	ln4, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := ln4.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" || line == "\n" {
				break
			}
		}
		_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\n\r\n"))
		_, _ = conn.Write([]byte{0x81, 50, 'x'}) // 50-byte payload promised, 1 sent
	}()
	if err := probeWSHandshake("ws://" + ln4.Addr().String() + "/ws"); err == nil {
		t.Fatal("truncated payload must error")
	}
	_ = ln4.Close()
}

// failingConn fails every Write (covers probeWSHandshake's request-write error).
type failingConn struct{ net.Conn }

func (failingConn) Write([]byte) (int, error)   { return 0, errors.New("write failed") }
func (failingConn) Close() error                { return nil }
func (failingConn) SetDeadline(time.Time) error { return nil }

func TestProbeWSHandshakeWriteError(t *testing.T) {
	oldDial := wsDialFn
	t.Cleanup(func() { wsDialFn = oldDial })
	wsDialFn = func(string, time.Duration) (net.Conn, error) { return failingConn{}, nil }
	if err := probeWSHandshake("ws://127.0.0.1:1/ws"); err == nil || !strings.Contains(err.Error(), "write failed") {
		t.Fatalf("write error: %v", err)
	}
}
