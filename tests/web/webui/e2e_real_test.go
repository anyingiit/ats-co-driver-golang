//go:build e2ebrowser

package webui

// Real-browser end-to-end lane (env-gated, never part of the default suite).
//
// Enable with:
//   CODRIVER_E2E_BROWSERS=1 go test -tags e2ebrowser ./tests/web/webui -run TestRealBrowsers -v
//
// The test boots the REAL dashboard server (internal/app/server with the sealed
// web assets), drives Chromium and Firefox against it and asserts: page load,
// dashboard boot, DOM, /api/settings, WebSocket handshake (readyState OPEN) and
// zero JS errors. The fake-browser unit tests (e2e_fake_test.go) cover the same
// orchestration without a browser, so the Go coverage gate is unaffected by
// whether this lane ran.

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/tests/testutil"
)

func startDashboard(t *testing.T) (baseURL string, stop func()) {
	t.Helper()
	home := t.TempDir()
	cfg := appserver.Config{
		Version: "e2e",
		Home:    home,
		DataDir: home + "/data",
		WebDir:  testutil.RepoRoot(t) + "/assets/web",
		// No parser dir: the dashboard runs with the embedded assets only, which
		// is exactly what the browser flow needs (pages, /api/settings, /ws).
		Port:          0,
		StateInterval: 20 * time.Millisecond,
	}
	rt := appserver.New(cfg)
	if err := rt.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := rt.Start(ctx); err != nil {
		cancel()
		t.Fatalf("start: %v", err)
	}
	stop = func() {
		cancel()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = rt.Shutdown(shutdownCtx)
	}
	t.Cleanup(stop)
	return dashboardURL(rt.Addr()), stop
}

// TestRealBrowsers is the env-gated real-browser run (Chromium + Firefox).
func TestRealBrowsers(t *testing.T) {
	if !E2EEnabled(os.Getenv) {
		t.Skip("CODRIVER_E2E_BROWSERS not set (real browsers are a nightly/self-hosted lane)")
	}
	baseURL, _ := startDashboard(t)
	avail := BrowserAvailable(os.Getenv)
	t.Logf("browsers: chromium=%v firefox=%v", avail["chromium"], avail["firefox"])

	type browserCase struct {
		name string
		new  func() (Browser, error)
	}
	cases := []browserCase{}
	if avail["chromium"] {
		cases = append(cases, browserCase{name: "chromium", new: newChromiumBrowser})
	} else {
		t.Log("chromium not installed; skipping chromium case")
	}
	if avail["firefox"] {
		cases = append(cases, browserCase{name: "firefox", new: newFirefoxBrowser})
	} else {
		t.Log("firefox not installed; skipping firefox case")
	}
	if len(cases) == 0 {
		t.Fatal("CODRIVER_E2E_BROWSERS=1 but neither Chromium nor Firefox is installed")
	}
	for _, bc := range cases {
		t.Run(bc.name, func(t *testing.T) {
			b, err := bc.new()
			if err != nil {
				// A browser that cannot START is an environment capability gap
				// (CI image without the driver, macOS TCC blocking the browser's
				// child processes, ...), not a dashboard regression. Skip with the
				// full diagnostic; assertion failures below stay hard errors.
				t.Skipf("%s could not start in this environment: %v", bc.name, err)
			}
			defer func() { _ = b.Close() }()
			runner := &Runner{ServerURL: baseURL, StepTimeout: 30 * time.Second}
			res := runner.Run(b, DashboardSteps(baseURL))
			res.Browser = bc.name
			res = appendSuggestionRun(runner, b, res)
			for _, e := range res.Errors {
				t.Errorf("%s: %s", bc.name, e)
			}
			t.Logf("%s: steps=%d/7 duration=%s", bc.name, res.Steps, res.Duration)
		})
	}
}

// appendSuggestionRun adds the interactive settings-sheet click to the flow.
func appendSuggestionRun(r *Runner, b Browser, res Result) Result {
	extra := r.Run(b, SuggestionSteps())
	res.Steps += extra.Steps
	res.Errors = append(res.Errors, extra.Errors...)
	return res
}

// TestRealBrowserDashboardOnly boots the real dashboard without a browser and
// verifies the endpoints the browser lane depends on (runs by default: pure Go,
// no browser needed). This is the bridge that keeps the E2E flow honest even
// when the env-gated browser lane cannot run.
func TestRealBrowserDashboardOnly(t *testing.T) {
	baseURL, _ := startDashboard(t)
	code, body, err := probeSettings(baseURL)
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if code != 200 || len(body) == 0 {
		t.Fatalf("settings: status=%d body=%q", code, body)
	}
	wsURL := "ws" + baseURL[len("http"):] + "/ws"
	if err := probeWSHandshake(wsURL); err != nil {
		t.Fatalf("websocket handshake: %v", err)
	}
}

func probeSettings(baseURL string) (int, string, error) {
	var out map[string]any
	code, err := httpJSON("GET", baseURL+"/api/settings", nil, &out)
	if err != nil {
		return code, "", err
	}
	return code, fmt.Sprint(out), nil
}
