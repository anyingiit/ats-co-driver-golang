package ci

// Tests for exposePluginDir: `make build` must leave <out>/plugin next to the
// binaries so a bare ./bin/ats-co-driver is a complete installation (ADR-037
// program-directory layouts). Regression guard for the case where the plugin
// only existed inside the .app bundle and the supervisor refused to start from
// bin/ with "plugin artifact ats_codriver.dylib not found".

import (
	"strings"
	"testing"
)

func TestExposePluginDirCopiesShimAndSidecar(t *testing.T) {
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/bin/plugin-sidecar", []byte("sidecar-binary"), 0o755)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("shim"), 0o644)

	// Call the helper directly: the full build path shells out to `go`.
	var so, se strings.Builder
	d.Stdout, d.Stderr = &so, &se
	if got := exposePluginDir(NewCmd(d), "/repo/bin"); got != ExitOK {
		t.Fatalf("exposePluginDir = %d (stderr %s)", got, se.String())
	}
	for _, want := range []string{"/repo/bin/plugin/ats_codriver.dylib", "/repo/bin/plugin/ats-codriver-sidecar"} {
		if _, err := fs.Stat(want); err != nil {
			t.Fatalf("expected %s to be created: %v", want, err)
		}
	}
	if !strings.Contains(so.String(), "plugin/ exposed") {
		t.Fatalf("expected the success log line, got %q", so.String())
	}
}

func TestExposePluginDirWithoutShimWarnsButSucceeds(t *testing.T) {
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/bin/plugin-sidecar", []byte("sidecar-binary"), 0o755)
	// No plugin-shim/out dylib: the cross-compiled shim is built separately.

	var so, se strings.Builder
	d.Stdout, d.Stderr = &so, &se
	if got := exposePluginDir(NewCmd(d), "/repo/bin"); got != ExitOK {
		t.Fatalf("a missing shim must warn, not fail: %d (%s)", got, se.String())
	}
	if !strings.Contains(so.String(), "plugin shim not built") {
		t.Fatalf("expected the actionable warning, got %q", so.String())
	}
	if !strings.Contains(so.String(), "shim-build") {
		t.Fatalf("the warning must name the fix command, got %q", so.String())
	}
}

func TestExposePluginDirSidecarOnly(t *testing.T) {
	// No sidecar next to the binaries: nothing to copy, still a clean no-op.
	d, fs, _ := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("shim"), 0o644)

	d.Stdout, d.Stderr = &strings.Builder{}, &strings.Builder{}
	if got := exposePluginDir(NewCmd(d), "/repo/bin"); got != ExitOK {
		t.Fatalf("exposePluginDir = %d", got)
	}
	if _, err := fs.Stat("/repo/bin/plugin/ats-codriver-sidecar"); err == nil {
		t.Fatal("no sidecar source means no compat copy")
	}
}
