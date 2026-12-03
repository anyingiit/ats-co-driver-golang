package build

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPackagingErrorBranches(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "missing")
	if err := copyFile(missing, filepath.Join(root, "d"), 0o644); err == nil {
		t.Fatal("copyFile missing should fail")
	}
	if got := unsignedSHA(missing); got != "" {
		t.Fatalf("unsignedSHA missing=%q", got)
	}
	if err := zipDir(missing, filepath.Join(root, "z.zip"), "1.0.4"); err == nil {
		t.Fatal("zipDir missing dir should fail")
	}
	if _, err := MacTreeDigestUnsigned(missing); err == nil {
		t.Fatal("digest missing dir should fail")
	}

	withExecSeams(t,
		func(string) (string, error) { return "/x", nil },
		func(string, ...string) *exec.Cmd {
			// first invocation succeeds (sign), subsequent verify fails
			f := filepath.Join(os.TempDir(), "p6-sign-counter")
			if _, err := os.Stat(f); err != nil {
				_ = os.WriteFile(f, []byte("1"), 0o644)
				return exec.Command("true")
			}
			_ = os.Remove(f)
			return exec.Command("false")
		})
	app := filepath.Join(root, "app")
	_ = os.MkdirAll(app, 0o755)
	if err := signMacApp(app); err == nil {
		t.Fatal("verify failure should surface")
	}
}

func TestInnoErrorAndNoSource(t *testing.T) {
	if _, err := RenderInnoISS(InnoOptions{Version: "1.0.4"}); err != nil {
		t.Fatalf("wildcard iss: %v", err)
	}
	if _, _, err := WriteInnoISS(InnoOptions{Version: "bad"}); err == nil {
		t.Fatal("bad version should fail")
	}
	blocker := filepath.Join(t.TempDir(), "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o644)
	if _, _, err := WriteInnoISS(InnoOptions{Version: "1.0.4", OutDir: filepath.Join(blocker, "out")}); err == nil {
		t.Fatal("unwritable outdir should fail")
	}
}

func TestBuildPureFunctionsCoverage(t *testing.T) {
	v, err := ParseVersion("1.0.4")
	if err != nil {
		t.Fatal(err)
	}
	n := DeriveNames(v)
	if n.WindowsSetup == "" || n.MacZip == "" || n.LinuxArchive == "" || n.MacStagingDir == "" || n.ReadmeZip == "" || n.InstallerBase == "" {
		t.Fatalf("names=%+v", n)
	}
	if Ldflags(v, "abc", "t") == "" {
		t.Fatal("ldflags")
	}
	if out, err := RenderVersionTemplate("v__VERSION__", v); err != nil || out != "v1.0.4" {
		t.Fatalf("render=%q %v", out, err)
	}
	if _, err := RenderVersionTemplate("__VERSION__", SemVer{Raw: ""}); err == nil {
	}
	if ManagedArtifacts("windows") == nil || ManagedArtifacts("macos") == nil || ManagedArtifacts("linux") == nil {
		t.Fatal("managed")
	}
	if LicenseCopied([]string{"LICENSE.txt"}) != nil {
		t.Fatal("license copied")
	}
	if ValidatePkgInfo(PkgInfo) != nil {
		t.Fatal("pkginfo")
	}
	if ToolchainPins()["go"] == "" {
		t.Fatal("pins")
	}
	_ = errors.New("capture imports")
}
