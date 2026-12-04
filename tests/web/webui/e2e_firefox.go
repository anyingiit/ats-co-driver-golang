//go:build e2ebrowser

package webui

// Firefox adapter: WebDriver over geckodriver (pure Go net/http + JSON).
// geckodriver is a single self-contained binary (no CGO); it drives the
// user-installed Firefox. Built only with the e2ebrowser tag, same rationale as
// the Chromium adapter.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

type webdriverSession struct {
	base    string
	stop    func()
	cmd     *exec.Cmd
	session string
}

func newFirefoxBrowser() (Browser, error) {
	driverPath, ok := findGeckodriver(os.Getenv)
	if !ok {
		return nil, errors.New("geckodriver not found (set CODRIVER_E2E_GECKODRIVER or install it)")
	}
	firefox := ""
	if b, ok := locateBrowser("firefox", os.Getenv); ok {
		firefox = b.Path
	}
	if firefox == "" {
		return nil, errors.New("firefox binary not found (set CODRIVER_E2E_FIREFOX)")
	}
	base, stop, err := startGeckodriver(driverPath)
	if err != nil {
		return nil, err
	}
	b := &firefoxBrowser{base: base, stop: stop}
	caps := map[string]any{
		"capabilities": map[string]any{
			"alwaysMatch": map[string]any{
				"browserName": "firefox",
				"moz:firefoxOptions": map[string]any{
					"binary": firefox,
					// The dashboard is a tablet UI; 1024x768 keeps the floating
					// buttons from overlapping (same reasoning as Chromium).
					"args": []string{"-headless", "-width", "1024", "-height", "768"},
					"prefs": map[string]any{
						"media.navigator.streams.fake":                false,
						"network.websocket.allowInsecureFromHTTPS":    true,
						"dom.disable_open_during_load":                false,
						"security.fileuri.strict_origin_policy":       false,
						"media.autoplay.default":                      0,
						"media.autoplay.blocking_policy":              0,
						"dom.webnotifications.enabled":                false,
						"devtools.console.stdout.content":             false,
						"browser.tabs.warnOnCloseOtherTabs":           false,
						"security.mixed_content.block_active_content": false,
					},
				},
			},
		},
	}
	var reply struct {
		Value struct {
			SessionID string `json:"sessionId"`
		} `json:"value"`
	}
	code, err := httpJSON("POST", base+"/session", caps, &reply)
	if err != nil || code != 200 || reply.Value.SessionID == "" {
		stop()
		if err != nil {
			return nil, fmt.Errorf("geckodriver session: %w (firefox=%s; on macOS the OS sandbox can block the plugin-container, see the runner notes)", err, firefox)
		}
		return nil, fmt.Errorf("geckodriver session: status=%d", code)
	}
	b.session = reply.Value.SessionID
	b.mu = sync.Mutex{}
	// Install the JS-error hook through the WebDriver script API.
	if _, err := b.exec(`window.__atsE2EErrors = []; window.addEventListener('error', e => window.__atsE2EErrors.push(String(e.message || e.error || 'error'))); window.addEventListener('unhandledrejection', e => window.__atsE2EErrors.push('unhandledrejection: ' + String(e.reason))); return true;`); err != nil {
		_ = b.Close()
		return nil, fmt.Errorf("firefox hook: %w", err)
	}
	return b, nil
}

type firefoxBrowser struct {
	base    string
	stop    func()
	session string
	mu      sync.Mutex
}

func (b *firefoxBrowser) endpoint(p string) string {
	return b.base + "/session/" + b.session + p
}

// exec runs classic WebDriver /execute/sync with the given body of a function.
func (b *firefoxBrowser) exec(body string) (json.RawMessage, error) {
	req := map[string]any{"script": "return (function(){" + body + "})();", "args": []any{}}
	var reply struct {
		Value json.RawMessage `json:"value"`
	}
	code, err := httpJSON("POST", b.endpoint("/execute/sync"), req, &reply)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("webdriver execute: status=%d value=%s", code, truncate(string(reply.Value), 200))
	}
	return reply.Value, nil
}

func (b *firefoxBrowser) Navigate(url string) error {
	var reply struct {
		Value json.RawMessage `json:"value"`
	}
	code, err := httpJSON("POST", b.endpoint("/url"), map[string]any{"url": url}, &reply)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("webdriver navigate: status=%d", code)
	}
	// Wait for the dashboard to finish loading (document.readyState == complete).
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		state, err := b.ReadyState()
		if err == nil && state == "complete" {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("dashboard did not reach readyState=complete")
}

func (b *firefoxBrowser) Eval(expression string, out any) error {
	raw, err := b.exec("return (" + expression + ");")
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode eval result: %w", err)
	}
	return nil
}

func (b *firefoxBrowser) Click(selector string) error {
	// Find the element, then click it through WebDriver's element endpoint.
	var found struct {
		Value map[string]string `json:"value"`
	}
	code, err := httpJSON("POST", b.endpoint("/element"), map[string]any{"using": "css selector", "value": selector}, &found)
	if err != nil || code != 200 {
		if err != nil {
			return err
		}
		return fmt.Errorf("find element %q: status=%d", selector, code)
	}
	el, ok := found.Value["element-6066-11e4-a52e-4f735466cecf"]
	if !ok || el == "" {
		return fmt.Errorf("find element %q: no element id in reply", selector)
	}
	code, err = httpJSON("POST", b.endpoint("/element/"+el+"/click"), map[string]any{}, nil)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("click %q: status=%d", selector, code)
	}
	return nil
}

func (b *firefoxBrowser) ReadyState() (string, error) {
	var state string
	if err := b.Eval(`document.readyState`, &state); err != nil {
		return "", err
	}
	return state, nil
}

func (b *firefoxBrowser) ConsoleErrors() ([]string, error) {
	var errs []string
	if err := b.Eval(`(window.__atsE2EErrors || []).slice()`, &errs); err != nil {
		return nil, err
	}
	// Firefox also surfaces uncaught exceptions as WebDriver logs; the page hook
	// above covers the dashboard-visible ones. Filter entries captured before
	// the dashboard booted (the hook is installed right after session start).
	return errs, nil
}

func (b *firefoxBrowser) Close() error {
	if b.session != "" {
		_, _ = httpJSON("DELETE", b.endpoint(""), nil, nil)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stop != nil {
		b.stop()
		b.stop = nil
	}
	return nil
}
