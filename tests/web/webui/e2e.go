package webui

// Real-browser end-to-end helpers for the Co-Driver dashboard (P6 G7 browser
// lane). The orchestrator (*Runner) is deliberately transport-agnostic: the
// Browser interface is driven by a fake in the default unit test (100 % logic
// coverage, no browser installed) and by the chromedp/Firefox adapters when
// CODRIVER_E2E_BROWSERS=1 and the e2ebrowser build tag are set.
//
// Two backends are supported without CGO:
//   - Chromium  : github.com/chromedp/chromedp (pure Go DevTools client)
//   - Firefox   : WebDriver over geckodriver (pure net/http + JSON)
//
// Neither import appears in this file: the adapters live behind the
// e2ebrowser build tag so the default host build stays lean.

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Browser is one headless browser session used by the E2E flow.
type Browser interface {
	// Navigate loads url and waits for the document to be ready.
	Navigate(url string) error
	// Eval runs expression in the page and decodes the JSON result into out.
	Eval(expression string, out any) error
	// Click clicks the element identified by a CSS selector.
	Click(selector string) error
	// ReadyState returns document.readyState.
	ReadyState() (string, error)
	// ConsoleErrors returns the JS errors/exceptions collected so far.
	ConsoleErrors() ([]string, error)
	// Close ends the session and releases the browser process.
	Close() error
}

// Step is one named E2E assertion.
type Step struct {
	Name  string
	Check func(Browser) error
}

// Result is the outcome of one browser run.
type Result struct {
	Browser  string
	Steps    int
	Errors   []string
	Duration time.Duration
}

// Runner drives a Browser through the dashboard flow.
type Runner struct {
	// NewBrowser starts a browser session; nil means "not configured" for the
	// orchestration unit tests (the real lane wires newChromiumBrowser /
	// newFirefoxBrowser).
	NewBrowser func() (Browser, error)
	// ServerURL is the dashboard base URL under test.
	ServerURL string
	// StepTimeout bounds one step's assertions (default: StepTimeout).
	StepTimeout time.Duration
}

// StepTimeout bounds one step's assertions.
const StepTimeout = 20 * time.Second

// Probes are the JS fragments the flow evaluates. Keeping them as constants
// lets the fake browser answer by exact match and documents the contract.
const (
	// ConnectProbe reports the live WebSocket state and the dashboard DOM.
	ConnectProbe = `(() => {
  const b = document.getElementById('connBadge');
  return {
    ws: typeof ws !== 'undefined' && ws ? ws.readyState : -1,
    badge: b ? b.textContent : null,
    dom: !!document.getElementById('map') && !!document.getElementById('app'),
  };
})()`

	// SettingsProbe fetches /api/settings through the page (same origin). It is
	// synchronous (XHR) so Runtime.evaluate returns the object instead of a
	// Promise that would serialise as {}.
	SettingsProbe = `(() => {
  try {
    const x = new XMLHttpRequest();
    x.open('GET', '/api/settings', false);
    x.send(null);
    const ok = x.status >= 200 && x.status < 300;
    return {ok: ok, status: x.status, error: ok ? '' : x.responseText};
  } catch (e) { return {ok: false, status: 0, error: String(e)}; }
})()`

	// SheetProbe reports whether the settings sheet is visible.
	SheetProbe = `(() => {
  const e = document.getElementById('settingsSheet');
  return !!(e && !e.hidden);
})()`

	// BootProbe reports whether the dashboard booted its WebSocket.
	BootProbe = `(() => typeof ws !== 'undefined' && !!ws && typeof connect === 'function')()`

	// BootstrapHook installs the page-level JS error collector.
	BootstrapHook = `(() => {
  if (window.__atsE2EErrors) return;
  window.__atsE2EErrors = [];
  window.addEventListener('error', e => window.__atsE2EErrors.push(String(e.message || e.error || 'error')));
  window.addEventListener('unhandledrejection', e => window.__atsE2EErrors.push('unhandledrejection: ' + String(e.reason)));
})();`
)

// Run executes steps on b. It never panics: every failure is collected and
// returned so the caller can report it uniformly.
func (r *Runner) Run(b Browser, steps []Step) (res Result) {
	if b == nil {
		res.Errors = append(res.Errors, "nil browser")
		return res
	}
	start := time.Now()
	defer func() { res.Duration = time.Since(start) }()
	timeout := r.StepTimeout
	if timeout <= 0 {
		timeout = StepTimeout
	}
	for _, step := range steps {
		if err := runWithTimeout(step.Check, b, timeout); err != nil {
			res.Errors = append(res.Errors, step.Name+": "+err.Error())
			continue
		}
		res.Steps++
	}
	return res
}

// runWithTimeout runs check in a goroutine and fails when it exceeds d.
func runWithTimeout(check func(Browser) error, b Browser, d time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- check(b) }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		return fmt.Errorf("step timed out after %s", d)
	}
}

// connectProbe is the decoded ConnectProbe payload.
type connectProbe struct {
	WS    int    `json:"ws"`
	Badge string `json:"badge"`
	DOM   bool   `json:"dom"`
}

type settingsProbe struct {
	OK     bool   `json:"ok"`
	Status int    `json:"status"`
	Error  string `json:"error"`
}

// DashboardSteps is the shared E2E flow: load, boot, DOM, settings API, WS
// handshake and "no JS errors" (REQ-WEB-091/092, REQ-UIAPI-102..104).
func DashboardSteps(baseURL string) []Step {
	return []Step{
		{Name: "navigate", Check: func(b Browser) error {
			if err := b.Navigate(baseURL + "/"); err != nil {
				return err
			}
			state, err := b.ReadyState()
			if err != nil {
				return err
			}
			if state != "complete" && state != "interactive" {
				return fmt.Errorf("document.readyState=%q", state)
			}
			return nil
		}},
		{Name: "boot", Check: func(b Browser) error {
			var booted bool
			if err := b.Eval(BootProbe, &booted); err != nil {
				return err
			}
			if !booted {
				return errors.New("dashboard did not boot its WebSocket client")
			}
			return nil
		}},
		{Name: "dom", Check: func(b Browser) error {
			var probe connectProbe
			if err := b.Eval(ConnectProbe, &probe); err != nil {
				return err
			}
			if !probe.DOM {
				return errors.New("dashboard DOM (#app/#map) missing")
			}
			return nil
		}},
		{Name: "settings-api", Check: func(b Browser) error {
			var api settingsProbe
			if err := b.Eval(SettingsProbe, &api); err != nil {
				return err
			}
			if !api.OK {
				return fmt.Errorf("/api/settings failed (status=%d, %s)", api.Status, api.Error)
			}
			return nil
		}},
		{Name: "websocket", Check: func(b Browser) error {
			var probe connectProbe
			if err := b.Eval(ConnectProbe, &probe); err != nil {
				return err
			}
			if probe.WS != 1 {
				return fmt.Errorf("dashboard websocket not open (readyState=%d, badge=%q)", probe.WS, probe.Badge)
			}
			return nil
		}},
		{Name: "no-js-errors", Check: func(b Browser) error {
			raw, err := b.ConsoleErrors()
			if err != nil {
				return err
			}
			// The dashboard may legitimately toast "Server not reachable" when
			// the first fetch races startup; that is a DOM notice, never a JS
			// exception, so it cannot appear in this list.
			if len(raw) > 0 {
				return fmt.Errorf("JS errors: %s", strings.Join(raw, "; "))
			}
			return nil
		}},
	}
}

// SuggestionSteps exercises the dashboard's interactive path: open the
// settings sheet (a real click that must not raise) and confirm it appeared.
func SuggestionSteps() []Step {
	return []Step{
		{Name: "open-settings", Check: func(b Browser) error {
			if err := b.Click("#btnSettings"); err != nil {
				return err
			}
			var visible bool
			if err := b.Eval(SheetProbe, &visible); err != nil {
				return err
			}
			if !visible {
				return errors.New("settings sheet did not open")
			}
			return nil
		}},
	}
}

// browserBinary describes a detected browser binary.
type browserBinary struct {
	Kind string // "chromium" | "firefox"
	Path string
}

// detectBrowserBinary returns the first candidate that is an existing file.
func detectBrowserBinary(kind string, candidates []string) (browserBinary, bool) {
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return browserBinary{Kind: kind, Path: p}, true
		}
	}
	return browserBinary{}, false
}

// browserCandidatesFor lists browser locations per GOOS (pure for tests).
func browserCandidatesFor(goos, localAppData string) []browserBinary {
	var out []browserBinary
	switch goos {
	case "darwin":
		out = append(out,
			browserBinary{Kind: "chromium", Path: "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"},
			browserBinary{Kind: "chromium", Path: "/Applications/Chromium.app/Contents/MacOS/Chromium"},
			browserBinary{Kind: "firefox", Path: "/Applications/Firefox.app/Contents/MacOS/firefox"},
		)
	case "linux":
		out = append(out,
			browserBinary{Kind: "chromium", Path: "/usr/bin/google-chrome"},
			browserBinary{Kind: "chromium", Path: "/usr/bin/chromium"},
			browserBinary{Kind: "chromium", Path: "/usr/bin/chromium-browser"},
			browserBinary{Kind: "firefox", Path: "/usr/bin/firefox"},
			browserBinary{Kind: "firefox", Path: "/usr/bin/firefox-esr"},
		)
	case "windows":
		out = append(out,
			browserBinary{Kind: "chromium", Path: filepath.Join(localAppData, "Google", "Chrome", "Application", "chrome.exe")},
			browserBinary{Kind: "chromium", Path: `C:Program FilesGoogleChromeApplicationchrome.exe`},
			browserBinary{Kind: "chromium", Path: `C:Program Files (x86)GoogleChromeApplicationchrome.exe`},
			browserBinary{Kind: "firefox", Path: filepath.Join(localAppData, "Mozilla Firefox", "firefox.exe")},
			browserBinary{Kind: "firefox", Path: `C:Program FilesMozilla Firefoxirefox.exe`},
		)
	}
	return out
}

// defaultBrowserCandidates is browserCandidatesFor(runtime.GOOS).
func defaultBrowserCandidates() []browserBinary {
	return browserCandidatesFor(runtime.GOOS, os.Getenv("LOCALAPPDATA"))
}

// locateBrowser returns the browser for kind: explicit env override first, then
// the platform default candidates.
func locateBrowser(kind string, env func(string) string) (browserBinary, bool) {
	override := ""
	switch kind {
	case "chromium":
		override = env("CODRIVER_E2E_CHROME")
	case "firefox":
		override = env("CODRIVER_E2E_FIREFOX")
	}
	if override != "" {
		if b, ok := detectBrowserBinary(kind, []string{override}); ok {
			return b, true
		}
	}
	for _, cand := range defaultBrowserCandidates() {
		if cand.Kind == kind {
			if b, ok := detectBrowserBinary(kind, []string{cand.Path}); ok {
				return b, true
			}
		}
	}
	return browserBinary{}, false
}

// E2EEnabled reports whether the real-browser lane is on.
func E2EEnabled(env func(string) string) bool {
	v := env("CODRIVER_E2E_BROWSERS")
	return v == "1" || strings.EqualFold(v, "true")
}

// BrowserAvailable reports which browsers are installed, for skip messages.
func BrowserAvailable(env func(string) string) map[string]bool {
	out := map[string]bool{}
	for _, kind := range []string{"chromium", "firefox"} {
		_, ok := locateBrowser(kind, env)
		out[kind] = ok
	}
	return out
}

// --- shared HTTP/process plumbing (geckodriver / WebDriver) ---

// Test seams for the geckodriver launcher (kept minimal: the adapter itself is
// build-tagged, so these keep the launcher logic covered on the default host).
// execCmd aliases *exec.Cmd so the seam table above stays short.
type execCmd = exec.Cmd

var (
	freePortFn   = freePort
	startDriver  = startDriverProcess
	driverReady  = waitPortReady
	driverStopFn = func(cmd *exec.Cmd) {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
	// listenFn/lookPathFn/geckoDirs keep the failure paths of freePort and the
	// geckodriver search deterministic on any host (no browser install).
	listenFn   = net.Listen
	lookPathFn = exec.LookPath
	geckoDirs  = []string{"/opt/homebrew/bin/geckodriver", "/usr/local/bin/geckodriver", "/usr/bin/geckodriver"}
)

// startDriverProcess launches geckodriver on the given loopback port.
func startDriverProcess(path string, port int) (*exec.Cmd, error) {
	cmd := exec.Command(path, "--port", strconv.Itoa(port), "--host", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// httpJSON performs one JSON request and decodes the reply.
func httpJSON(method, endpoint string, body any, out any) (int, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = strings.NewReader(string(raw))
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return res.StatusCode, err
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return res.StatusCode, fmt.Errorf("decode %s: %w (%s)", endpoint, err, truncate(string(raw), 200))
		}
	}
	return res.StatusCode, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// waitPortReady polls addr until a TCP connect succeeds or the deadline passes.
func waitPortReady(addr string, deadline time.Duration) error {
	start := time.Now()
	for {
		conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		if time.Since(start) > deadline {
			return fmt.Errorf("port %s not ready after %s: %w", addr, deadline, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// freePort asks the kernel for an unused loopback port.
func freePort() (int, error) {
	ln, err := listenFn("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// findGeckodriver locates geckodriver from env/PATH/common install dirs.
func findGeckodriver(env func(string) string) (string, bool) {
	if p := env("CODRIVER_E2E_GECKODRIVER"); p != "" {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
	}
	if p, err := lookPathFn("geckodriver"); err == nil {
		return p, true
	}
	for _, p := range geckoDirs {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
	}
	return "", false
}

// startGeckodriver launches geckodriver on an ephemeral port and waits for it.
func startGeckodriver(path string) (baseURL string, stop func(), err error) {
	port, err := freePortFn()
	if err != nil {
		return "", nil, err
	}
	cmd, err := startDriver(path, port)
	if err != nil {
		return "", nil, err
	}
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	if err := driverReady("127.0.0.1:"+strconv.Itoa(port), 15*time.Second); err != nil {
		driverStopFn(cmd)
		return "", nil, err
	}
	return base, func() { driverStopFn(cmd) }, nil
}

// wsDialFn dials the dashboard WebSocket endpoint (test seam for write errors).
var wsDialFn = func(host string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("tcp", host, timeout)
}

// probeWSHandshake performs a raw WebSocket upgrade against the dashboard and
// asserts the 101 handshake plus the first frame (the hello message). It is the
// browser-independent proof that the WS endpoint the page connects to works.
func probeWSHandshake(wsURL string) error {
	u, err := url.Parse(wsURL)
	if err != nil {
		return err
	}
	host := u.Host
	conn, err := wsDialFn(host, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	crlf := "\r\n"
	req := "GET " + u.RequestURI() + " HTTP/1.1" + crlf +
		"Host: " + host + crlf +
		"Upgrade: websocket" + crlf +
		"Connection: Upgrade" + crlf +
		"Sec-WebSocket-Key: " + key + crlf +
		"Sec-WebSocket-Version: 13" + crlf + crlf
	if _, err := conn.Write([]byte(req)); err != nil {
		return err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		return err
	}
	if !strings.Contains(status, "101") {
		return fmt.Errorf("websocket handshake status: %q", strings.TrimSpace(status))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return err
		}
		if line == crlf || line == "\n" {
			break
		}
	}
	var hdr [2]byte
	if _, err := io.ReadFull(br, hdr[:]); err != nil {
		return fmt.Errorf("websocket hello frame: %w", err)
	}
	n := int(hdr[1] & 0x7F)
	if n == 126 {
		var b [2]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return err
		}
		n = int(b[0])<<8 | int(b[1])
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(br, payload); err != nil {
		return err
	}
	if !strings.Contains(string(payload), "\"type\":\"hello\"") {
		return fmt.Errorf("first frame is not hello: %s", truncate(string(payload), 120))
	}
	return nil
}

// dashboardURL normalises the server base URL used by the e2e flow.
func dashboardURL(addr string) string {
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	return "http://" + addr
}
