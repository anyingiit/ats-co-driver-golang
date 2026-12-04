//go:build e2ebrowser

package webui

// Chromium adapter: github.com/chromedp/chromedp (pure Go DevTools client, no
// CGO). Built only with the e2ebrowser tag so the default host build/test run
// does not compile the DevTools dependency graph.
//
// Why a build tag: the P6 host coverage gate runs the default build; keeping the
// adapter optional means the real-browser lane can be installed/run on the
// self-hosted Mac (and the ubuntu CI job) without affecting the 100 % coverage
// contract or the `go build ./...` acceptance command.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// chromiumBrowser is a headless Chromium session driven over DevTools.
type chromiumBrowser struct {
	allocCancel context.CancelFunc
	ctxCancel   context.CancelFunc
	ctx         context.Context
	mu          sync.Mutex
	jsErrors    []string // uncaught exceptions / unhandled rejections (fatal for the flow)
	consoleErrs []string // console.error lines (resource 404s are normal in the minimal E2E server)
}

// newChromiumBrowser starts headless Chromium with the page-error hook.
func newChromiumBrowser() (Browser, error) {
	path, ok := locateBrowser("chromium", os.Getenv)
	if !ok {
		return nil, errors.New("chromium not found (set CODRIVER_E2E_CHROME)")
	}
	// Always use a throwaway profile: the developer's default Chrome profile is
	// locked by a running browser (SingletonLock) and may be protected by TCC,
	// which makes headless startup fail with "Failed to create SingletonLock".
	profileDir, err := os.MkdirTemp("", "codriver-e2e-chrome-")
	if err != nil {
		return nil, fmt.Errorf("chromium profile: %w", err)
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(path.Path),
		chromedp.Flag("headless", "new"),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("allow-insecure-localhost", true),
		chromedp.Flag("ignore-certificate-errors", true),
		// Headless Chrome has no hardware GPU; MapLibre needs WebGL, so force the
		// software rasterizer (SwiftShader). Without this the map constructor
		// throws and the dashboard never reaches connect().
		chromedp.Flag("use-gl", "swiftshader"),
		chromedp.Flag("use-angle", "swiftshader"),
		chromedp.Flag("enable-unsafe-swiftshader", true),
		chromedp.Flag("enable-webgl", true),
		chromedp.Flag("ignore-gpu-blocklist", true),
		chromedp.UserDataDir(profileDir),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, ctxCancel := chromedp.NewContext(allocCtx)
	b := &chromiumBrowser{allocCancel: allocCancel, ctxCancel: ctxCancel, ctx: ctx}
	chromedp.ListenTarget(ctx, func(ev any) {
		switch e := ev.(type) {
		case *runtime.EventExceptionThrown:
			if e.ExceptionDetails != nil {
				msg := e.ExceptionDetails.Text
				if e.ExceptionDetails.Exception != nil && e.ExceptionDetails.Exception.Description != "" {
					msg = e.ExceptionDetails.Exception.Description
				}
				if e.ExceptionDetails.URL != "" {
					msg = fmt.Sprintf("%s (%s:%d)", msg, e.ExceptionDetails.URL, e.ExceptionDetails.LineNumber)
				}
				b.addError(msg)
			}
		case *runtime.EventConsoleAPICalled:
			if e.Type == runtime.APITypeError {
				for _, arg := range e.Args {
					b.addConsoleError("console.error: " + string(arg.Value))
				}
			}
		}
	})
	// Install the page-level hook before any script runs on each navigation.
	// The dashboard is a tablet UI: 800x600 (headless default) puts the floating
	// panel button on top of the settings button, so use a realistic viewport.
	if err := chromedp.Run(ctx,
		chromedp.EmulateViewport(1024, 768),
		chromedp.Navigate("about:blank"),
		chromedp.Evaluate(BootstrapHook, nil),
	); err != nil {
		ctxCancel()
		allocCancel()
		return nil, fmt.Errorf("chromium bootstrap: %w", err)
	}
	return b, nil
}

func (b *chromiumBrowser) addError(msg string) {
	b.mu.Lock()
	b.jsErrors = append(b.jsErrors, msg)
	b.mu.Unlock()
}

func (b *chromiumBrowser) addConsoleError(msg string) {
	b.mu.Lock()
	b.consoleErrs = append(b.consoleErrs, msg)
	b.mu.Unlock()
}

func (b *chromiumBrowser) Navigate(url string) error {
	return chromedp.Run(b.ctx,
		chromedp.Navigate(url),
		chromedp.ActionFunc(func(c context.Context) error {
			// Reinstall the hook (page scripts run after this action returns
			// only on the next navigation; the hook is idempotent).
			return chromedp.Evaluate(BootstrapHook, nil).Do(c)
		}),
		chromedp.WaitReady("body", chromedp.ByQuery),
	)
}

func (b *chromiumBrowser) Eval(expression string, out any) error {
	var raw json.RawMessage
	if err := chromedp.Run(b.ctx, chromedp.Evaluate(expression, &raw)); err != nil {
		return err
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode eval result: %w", err)
	}
	return nil
}

func (b *chromiumBrowser) Click(selector string) error {
	return chromedp.Run(b.ctx, chromedp.Click(selector, chromedp.ByQuery))
}

func (b *chromiumBrowser) ReadyState() (string, error) {
	var state string
	if err := b.Eval(`document.readyState`, &state); err != nil {
		return "", err
	}
	return state, nil
}

func (b *chromiumBrowser) ConsoleErrors() ([]string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.jsErrors))
	copy(out, b.jsErrors)
	return out, nil
}

func (b *chromiumBrowser) Close() error {
	// Give DevTools a moment to flush queued events (the hook reports async).
	time.Sleep(50 * time.Millisecond)
	b.ctxCancel()
	b.allocCancel()
	return nil
}
