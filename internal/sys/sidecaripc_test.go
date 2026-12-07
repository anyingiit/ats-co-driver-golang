package sys

// Sidecar IPC endpoint coverage: one source of truth for the plugin IPC address
// per host kind, with the user-data home as the unix root and the shim's
// loopback TCP default on Windows.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultSidecarIPC(t *testing.T) {
	home := filepath.Join(string(filepath.Separator)+"data", "ATS Co-Driver")
	cases := []struct {
		kind Kind
		home string
		want string
	}{
		{KindDarwin, home, "unix:" + filepath.Join(home, "run", "plugin.sock")},
		{KindLinux, home, "unix:" + filepath.Join(home, "run", "plugin.sock")},
		{KindUnknown, home, "unix:" + filepath.Join(home, "run", "plugin.sock")},
		{KindWindows, home, "tcp:127.0.0.1:25556"},
		{KindWindows, "", "tcp:127.0.0.1:25556"},
	}
	for _, c := range cases {
		if got := DefaultSidecarIPC(c.kind, c.home); got != c.want {
			t.Errorf("DefaultSidecarIPC(%q, %q) = %q, want %q", c.kind, c.home, got, c.want)
		}
	}
}

func TestDefaultSidecarIPCEndpointPrefixes(t *testing.T) {
	home := t.TempDir()
	for _, kind := range []Kind{KindDarwin, KindLinux, KindUnknown} {
		got := DefaultSidecarIPC(kind, home)
		if !strings.HasPrefix(got, "unix:") {
			t.Fatalf("%s: endpoint must be unix: %q", kind, got)
		}
		path := strings.TrimPrefix(got, "unix:")
		if !filepath.IsAbs(path) {
			t.Fatalf("%s: socket path must be absolute: %q", kind, path)
		}
		if !strings.HasSuffix(path, "plugin.sock") {
			t.Fatalf("%s: socket name: %q", kind, path)
		}
		if filepath.Base(filepath.Dir(path)) != "run" {
			t.Fatalf("%s: socket must live under run/: %q", kind, path)
		}
	}
}

// TestDefaultSidecarIPCEmptyHome covers the fallback when the user-data root is
// unknown: a per-user temporary path, still absolute and still a unix endpoint.
func TestDefaultSidecarIPCEmptyHome(t *testing.T) {
	for _, kind := range []Kind{KindDarwin, KindLinux, KindUnknown} {
		got := DefaultSidecarIPC(kind, "")
		if !strings.HasPrefix(got, "unix:") {
			t.Fatalf("%s: endpoint must be unix: %q", kind, got)
		}
		path := strings.TrimPrefix(got, "unix:")
		if !filepath.IsAbs(path) {
			t.Fatalf("%s: fallback must be absolute: %q", kind, path)
		}
		if filepath.Dir(path) != filepath.Clean(os.TempDir()) {
			t.Fatalf("%s: fallback dir = %q, want os.TempDir() %q", kind, filepath.Dir(path), filepath.Clean(os.TempDir()))
		}
		if filepath.Base(path) != "ats-codriver-plugin.sock" {
			t.Fatalf("%s: fallback name: %q", kind, path)
		}
	}
}

// TestDefaultSidecarIPCWindowsDefault pins the plugin shim's Windows default so
// the Go side and plugin-shim/shim.cpp cannot drift.
func TestDefaultSidecarIPCWindowsDefault(t *testing.T) {
	const shimDefault = "tcp:127.0.0.1:25556"
	if got := DefaultSidecarIPC(KindWindows, filepath.Join("C:", "home")); got != shimDefault {
		t.Fatalf("windows endpoint = %q, want the shim default %q", got, shimDefault)
	}
}

// TestDefaultSidecarIPCHostKindMatchesHost proves the production call site
// (supervisor: DefaultSidecarIPC(HostKind(), home)) yields the platform-correct
// shape on this host.
func TestDefaultSidecarIPCHostKindMatchesHost(t *testing.T) {
	home := t.TempDir()
	got := DefaultSidecarIPC(HostKind(), home)
	if runtime.GOOS == "windows" {
		if got != "tcp:127.0.0.1:25556" {
			t.Fatalf("windows host endpoint: %q", got)
		}
		return
	}
	if !strings.HasPrefix(got, "unix:") {
		t.Fatalf("unix host endpoint: %q", got)
	}
}
