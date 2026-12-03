package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	b "ats-co-driver/internal/build"
)

// TestBuildDomainCoverageMechanical covers remaining build helpers/error paths
// (P4-W9d coverage closure; mechanical, no behaviour change).
func TestBuildDomainCoverageMechanical(t *testing.T) {
	root := filepath.Join("..", "..")
	m, err := b.LoadAssetManifest(filepath.Join(root, "assets", "asset-manifest.json"))
	if err != nil || len(m.Files) == 0 {
		t.Fatalf("asset manifest: %v files=%d", err, len(m.Files))
	}
	if err := b.VerifyAssets(root, m); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := b.AbortStage(stage); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stage); !os.IsNotExist(err) {
		t.Fatalf("abort left staging: %v", err)
	}
	for _, target := range []string{"windows", "macos", "linux"} {
		if len(b.ManagedArtifacts(target)) == 0 {
			t.Fatalf("no managed artifacts for %s", target)
		}
	}
	if b.ExitCodeFor(errors.New("boom")) != b.ExitBuildFailed || b.CodeFor(errors.New("boom")) != "E_BUILD_FAILED" {
		t.Fatal("unknown error mapping")
	}
	if b.StreamName(true) != "stderr" {
		t.Fatal("stream")
	}
	if err := b.ValidatePluginArtifact("plugin.so", "amd64", "bad-type"); !errors.Is(err, b.ErrPluginArch) {
		t.Fatal("bad plugin type")
	}
	if got := b.ArtifactUploadName("linux", "amd64", "42"); got == "" {
		t.Fatal("artifact name")
	}
	if err := b.ValidateToolchainPins(b.ToolchainPins()); err != nil {
		t.Fatal(err)
	}
	sha := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := b.ValidateRuntimeInputs(b.RuntimeInputs{GoVersion: "1.27.4", AssetsSHA256: sha, PluginSHA256: sha}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := b.DigestDirectory(dir, nil); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateNoticesEncoding([]byte("x\n")); err != nil {
		t.Fatal(err)
	}
	if b.RemovedNoticeNames("Node.js")[0] != "Node.js" {
		t.Fatal("removed notices")
	}
}
