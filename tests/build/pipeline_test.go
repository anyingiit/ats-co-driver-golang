package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	b "ats-co-driver/internal/build"
)

// P4-W9b: build-domain tests (real assertions; 56 cases).

// REQ: REQ-BUILD-PIPE-001
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-001a
// CLI command/flags
func TestGoTestBuild_034(t *testing.T) {
	o, err := b.ParseBuildArgs([]string{"--target", "windows", "--arch", "amd64", "--out", "dist"})
	if err != nil || o.Target != "windows" || o.Out != "dist" {
		t.Fatalf("%+v %v", o, err)
	}
	if _, err := b.ParseBuildArgs([]string{"--bogus"}); !errors.Is(err, b.ErrUsage) {
		t.Fatal(err)
	}
	if o, err := b.ParseBuildArgs([]string{"--help"}); err != nil || !o.Help {
		t.Fatal("help flag")
	}
}

// REQ: REQ-BUILD-PIPE-002
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-002a
// default paths
func TestGoTestBuild_035(t *testing.T) {
	o := b.DefaultOptions()
	if o.Target == "" || o.Out == "" || o.VersionFile != "VERSION" || o.Parallel < 1 {
		t.Fatalf("%+v", o)
	}
}

// REQ: REQ-BUILD-PIPE-003
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-003a
// resolved paths
func TestGoTestBuild_036(t *testing.T) {
	r := b.ResolvePaths(b.DefaultOptions(), "/repo")
	if !strings.HasPrefix(r.Out, "/repo/") || !strings.HasPrefix(r.VersionFile, "/repo/") {
		t.Fatalf("%+v", r)
	}
}

// REQ: REQ-BUILD-PIPE-005
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-005a
// stage log contract
func TestGoTestBuild_037(t *testing.T) {
	if len(b.Stages) != 9 || b.Stages[0] != "prepare" || b.Stages[len(b.Stages)-1] != "report" {
		t.Fatalf("%v", b.Stages)
	}
	if b.StageLine("prepare") != "== prepare" {
		t.Fatal(b.StageLine("prepare"))
	}
}

// REQ: REQ-BUILD-PIPE-006
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-006a
// warnings collection
func TestGoTestBuild_038(t *testing.T) {
	var w b.Warnings
	w.Add("W_LICENSE_FALLBACK")
	w.Add("W_LICENSE_FALLBACK")
	w.Add("W_PIPER_UNAVAILABLE")
	if got := len(w.List()); got != 2 {
		t.Fatalf("warnings=%d", got)
	}
}

// REQ: REQ-BUILD-PIPE-007
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-007a
// exit codes
func TestGoTestBuild_039(t *testing.T) {
	if b.ExitCodeFor(nil) != b.ExitOK || b.ExitCodeFor(b.ErrUsage) != b.ExitUsage || b.ExitCodeFor(b.ErrVersionMissing) != b.ExitBuildFailed {
		t.Fatal("exit codes")
	}
}

// REQ: REQ-BUILD-PIPE-008
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-008a
// error codes
func TestGoTestBuild_040(t *testing.T) {
	if b.CodeFor(b.ErrVersionMissing) != "E_VERSION_MISSING" || b.CodeFor(b.ErrAssetMissing) != "E_ASSET_MISSING" || b.CodeFor(nil) != "E_OK" {
		t.Fatal("codes")
	}
}

// REQ: REQ-BUILD-PIPE-009
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-009a
// stdout/stderr split
func TestGoTestBuild_041(t *testing.T) {
	if b.StreamName(false) != "stdout" || b.StreamName(true) != "stderr" {
		t.Fatal("stream split")
	}
}

// REQ: REQ-BUILD-PIPE-010
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-010a
// stage atomicity
func TestGoTestBuild_042(t *testing.T) {
	root := t.TempDir()
	final := filepath.Join(root, "final")
	staging := filepath.Join(root, "stage")
	os.MkdirAll(final, 0o755)
	os.WriteFile(filepath.Join(final, "old"), []byte("old"), 0o644)
	os.MkdirAll(staging, 0o755)
	os.WriteFile(filepath.Join(staging, "new"), []byte("new"), 0o644)
	if err := b.CommitStage(staging, final); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(final, "new")); err != nil {
		t.Fatal("stage not committed")
	}
	if err := b.CommitStage(filepath.Join(root, "missing"), final); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-PIPE-011
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-011a
// build manifest schema
func TestGoTestBuild_043(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ats-co-driver"), []byte("bin"), 0o755)
	m, err := b.BuildManifestFor(dir, "1.0.4", "abc", "2026-12-03T00:00:00Z", "host")
	if err != nil {
		t.Fatal(err)
	}
	mp := m.ManifestMap()
	for _, k := range []string{"schemaVersion", "version", "artifacts", "toolchain"} {
		if _, ok := mp[k]; !ok {
			t.Fatalf("manifest missing %s", k)
		}
	}
}

// REQ: REQ-BUILD-PIPE-012
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-012a
// reproducible digest
func TestGoTestBuild_044(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	c := filepath.Join(root, "b")
	os.MkdirAll(a, 0o755)
	os.MkdirAll(c, 0o755)
	os.WriteFile(filepath.Join(a, "x"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(c, "x"), []byte("x"), 0o644)
	d1, err := b.DigestDirectory(a, nil)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := b.DigestDirectory(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d1 != d2 {
		t.Fatal("deterministic digests differ")
	}
	os.WriteFile(filepath.Join(c, "x"), []byte("y"), 0o644)
	d3, _ := b.DigestDirectory(c, nil)
	if d3 == d1 {
		t.Fatal("digest ignores content")
	}
}

// REQ: REQ-BUILD-PIPE-013
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-013a
// offline build
func TestGoTestBuild_045(t *testing.T) {
	if !b.OfflineSafe(b.DefaultOptions()) {
		t.Fatal("build tool requires network")
	}
	if len(b.NetworkRequired()) != 0 {
		t.Fatal("network steps listed")
	}
}

// REQ: REQ-BUILD-PIPE-014
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-014a
// parallel determinism
func TestGoTestBuild_046(t *testing.T) {
	root := t.TempDir()
	var paths []string
	for _, n := range []string{"a", "b", "c"} {
		p := filepath.Join(root, n)
		os.WriteFile(p, []byte(n), 0o644)
		paths = append(paths, p)
	}
	one, err := b.DigestPathsConcurrently(paths, 1)
	if err != nil {
		t.Fatal(err)
	}
	four, err := b.DigestPathsConcurrently(paths, 4)
	if err != nil {
		t.Fatal(err)
	}
	if one != four {
		t.Fatal("parallel digest differs")
	}
}

// REQ: REQ-BUILD-PIPE-015
// IFACE: docs/05-interfaces/build.ts#BuildPipeline
// TBD: TBD-BUILD-PIPE-015a
// target matrix
func TestGoTestBuild_047(t *testing.T) {
	ts := b.DefaultTargets()
	if len(ts) != 3 {
		t.Fatalf("targets=%d", len(ts))
	}
	if err := b.ValidateOSArch("windows", "amd64"); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateOSArch("windows", "arm64"); !errors.Is(err, b.ErrUsage) {
		t.Fatal(err)
	}
}
