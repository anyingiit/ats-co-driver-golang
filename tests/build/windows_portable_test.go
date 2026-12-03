package build_test

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	b "ats-co-driver/internal/build"
)

func TestWindowsPortablePrimary(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "ats-co-driver.exe")
	_ = os.WriteFile(bin, []byte("exe"), 0o755)
	side := filepath.Join(tmp, "plugin-sidecar.exe")
	_ = os.WriteFile(side, []byte("side"), 0o755)
	shim := filepath.Join(tmp, "ats_codriver.dll")
	_ = os.WriteFile(shim, []byte("dll"), 0o644)
	lic := filepath.Join(tmp, "LICENSE")
	_ = os.WriteFile(lic, []byte("GPL"), 0o644)
	out := filepath.Join(tmp, "out")
	res, err := b.BuildWindowsPortable(b.WinPortableOptions{Version: "1.0.4", Out: out, Binary: bin, Sidecar: side, Shim: shim, LicensePath: lic})
	if err != nil {
		t.Fatalf("BuildWindowsPortable: %v", err)
	}
	z, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	defer z.Close()
	names := map[string]bool{}
	manifest := map[string]any{}
	for _, f := range z.File {
		names[f.Name] = true
		if f.Name == "build-manifest.json" {
			rc, _ := f.Open()
			_ = json.NewDecoder(rc).Decode(&manifest)
			rc.Close()
		}
	}
	for _, want := range []string{"ats-co-driver.exe", "plugin-sidecar.exe", "plugin/ats_codriver.dll", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "README-PORTABLE.txt", "build-manifest.json"} {
		if !names[want] {
			t.Fatalf("zip missing %s", want)
		}
	}
	if manifest["installMode"] != "portable-user" || manifest["requiresAdmin"] != false {
		t.Fatalf("manifest=%v", manifest)
	}
	if res.ZipSHA256 == "" {
		t.Fatal("missing zip sha256")
	}
	if _, err := b.BuildWindowsPortable(b.WinPortableOptions{Version: "bad", Binary: bin}); err == nil {
		t.Fatal("bad version should fail")
	}
	if _, err := b.BuildWindowsPortable(b.WinPortableOptions{Version: "1.0.4"}); err == nil {
		t.Fatal("missing binary should fail")
	}
}
