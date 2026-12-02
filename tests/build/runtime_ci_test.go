package build_test

import (
	"errors"
	"strings"
	"testing"

	b "ats-co-driver/internal/build"
)

// P4-W9b: build-domain tests (real assertions; 56 cases).

// REQ: REQ-BUILD-RT-006
// IFACE: docs/05-interfaces/build.ts#PlatformPackager
// TBD: TBD-BUILD-RT-006a
// plugin placeholder
func TestGoTestBuild_048(t *testing.T) {
	ph := b.PlaceholderPlugin()
	if !strings.Contains(string(ph), "PLACEHOLDER") || !strings.HasSuffix(string(ph), "\n") {
		t.Fatalf("%q", ph)
	}
}

// REQ: REQ-BUILD-RT-010
// IFACE: docs/05-interfaces/build.ts#PlatformPackager
// TBD: TBD-BUILD-RT-010a
// plugin arch contract
func TestGoTestBuild_049(t *testing.T) {
	if err := b.ValidatePluginArtifact("ats_codriver.dll", "x86_64", "PE32+"); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidatePluginArtifact("ats_codriver.dll", "arm64", ""); !errors.Is(err, b.ErrPluginArch) {
		t.Fatal(err)
	}
	if err := b.ValidatePluginArtifact("ats-codriver-sidecar.exe", "x86_64", "PE32+"); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-RT-012
// IFACE: docs/05-interfaces/build.ts#PlatformPackager
// TBD: TBD-BUILD-RT-012a
// runtime manifest metadata
func TestGoTestBuild_050(t *testing.T) {
	sha := strings.Repeat("a", 64)
	if err := b.ValidateRuntimeInputs(b.RuntimeInputs{GoVersion: "1.27.4", AssetsSHA256: sha, PluginSHA256: sha}); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateRuntimeInputs(b.RuntimeInputs{GoVersion: "1.27.4", AssetsSHA256: "bad", PluginSHA256: sha}); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-CI-001
// IFACE: docs/05-interfaces/build.ts#CiMatrix
// TBD: TBD-BUILD-CI-001a
// CI matrix model
func TestGoTestBuild_051(t *testing.T) {
	m := b.DefaultCIMatrix()
	if len(m.Cells) != 3 || m.Validate() != nil {
		t.Fatalf("%+v", m)
	}
	seen := map[string]bool{}
	for _, c := range m.Cells {
		seen[c.Platform] = true
	}
	if !seen["windows"] || !seen["macos"] || !seen["linux"] {
		t.Fatal("matrix platforms")
	}
}

// REQ: REQ-BUILD-CI-005
// IFACE: docs/05-interfaces/build.ts#CiMatrix
// TBD: TBD-BUILD-CI-005a
// artifact upload contract
func TestGoTestBuild_052(t *testing.T) {
	n := b.ArtifactUploadName("windows", "amd64", "run7")
	if !strings.Contains(n, "windows") || !strings.Contains(n, "amd64") || !strings.Contains(n, "run7") {
		t.Fatal(n)
	}
}

// REQ: REQ-BUILD-CI-007
// IFACE: docs/05-interfaces/build.ts#CiMatrix
// TBD: TBD-BUILD-CI-007a
// toolchain pinning
func TestGoTestBuild_053(t *testing.T) {
	if err := b.ValidateToolchainPins(b.ToolchainPins()); err != nil {
		t.Fatal(err)
	}
	bad := b.ToolchainPins()
	bad["go"] = "latest"
	if err := b.ValidateToolchainPins(bad); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-CI-009
// IFACE: docs/05-interfaces/build.ts#CiMatrix
// TBD: TBD-BUILD-CI-009a
// CI reproducibility
func TestGoTestBuild_054(t *testing.T) {
	sha := strings.Repeat("a", 64)
	a := b.NewManifest("1.0.4", "abc", "2026-12-03T00:00:00Z", "host", []b.ManifestArtifact{{ID: "bin", Path: "bin", SHA256: sha, Size: 1}}, b.ManifestInputs{}, b.Toolchain{})
	c := a
	c.BuiltAt = "2026-12-04T00:00:00Z"
	if !b.ReproducibleEqual(a, c) {
		t.Fatal("builtAt should be ignored")
	}
	c.Artifacts = []b.ManifestArtifact{{ID: "bin", Path: "bin", SHA256: strings.Repeat("b", 64), Size: 1}}
	if b.ReproducibleEqual(a, c) {
		t.Fatal("artifact change not detected")
	}
}

// REQ: REQ-BUILD-SEC-001
// IFACE: docs/05-interfaces/build.ts#BuildManifest
// TBD: TBD-BUILD-SEC-001a
// offline/no-network
func TestGoTestBuild_055(t *testing.T) {
	if !b.OfflineSafe(b.DefaultOptions()) {
		t.Fatal("offline build should not require network")
	}
	if len(b.NetworkRequired()) != 0 {
		t.Fatal("network required")
	}
}

// REQ: REQ-BUILD-SEC-005
// IFACE: docs/05-interfaces/build.ts#BuildManifest
// TBD: TBD-BUILD-SEC-005a
// no secrets
func TestGoTestBuild_056(t *testing.T) {
	if len(b.ScanSecrets("password=hunter2 token=abc")) == 0 {
		t.Fatal("secrets not detected")
	}
	if err := b.ValidateNoSecrets("clean log"); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateNoSecrets("token=abc"); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}
