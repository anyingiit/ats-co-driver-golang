package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sha = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestVersionHelpers(t *testing.T) {
	v, err := ParseVersion("v1.2.3-beta+build")
	if err != nil || v.Major != 1 || v.Minor != 2 || v.Patch != 3 || v.Pre != "beta" || v.Build != "build" {
		t.Fatalf("ParseVersion = %+v %v", v, err)
	}
	if _, err := ParseVersion("nope"); err == nil {
		t.Fatal("invalid version error = nil")
	}
	dir := t.TempDir()
	if _, err := ReadVersionFile(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing version error = nil")
	}
	p := filepath.Join(dir, "VERSION")
	if err := os.WriteFile(p, []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadVersionFile(p); err != nil || got.Raw != "1.2.3" {
		t.Fatalf("ReadVersionFile = %+v %v", got, err)
	}
	if DeriveNames(v).WindowsSetup != "ATS-Co-Driver-Setup-v1.2.3-beta+build.exe" {
		t.Fatalf("names = %+v", DeriveNames(v))
	}
	if !strings.Contains(Ldflags(v, "c", "t"), "main.version=") {
		t.Fatalf("ldflags = %s", Ldflags(v, "c", "t"))
	}
	if out, _ := RenderVersionTemplate("v__VERSION__", v); out != "vv1.2.3-beta+build" {
		t.Fatalf("template = %s", out)
	}
	if PlistVersionFields(v)["CFBundleVersion"] != v.Raw {
		t.Fatal("plist fields")
	}
}

func TestAssetManifestAndVerify(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(file)
	if err != nil || sum != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("sha = %s %v", sum, err)
	}
	manifest := AssetManifest{SchemaVersion: 1, Version: "1.2.3", Files: []Asset{
		{Path: "a.txt", Category: "web", Size: 3, SHA256: sum, License: "MIT"},
	}}
	if err := VerifyAssets(dir, manifest); err != nil {
		t.Fatal(err)
	}
	bad := manifest
	bad.Files = append([]Asset{}, manifest.Files...)
	bad.Files[0].Size = 4
	if err := VerifyAssets(dir, bad); err == nil {
		t.Fatal("size mismatch error = nil")
	}
	bad.Files[0].Size = 3
	bad.Files[0].SHA256 = sha
	if err := VerifyAssets(dir, bad); err == nil {
		t.Fatal("sha mismatch error = nil")
	}
	if err := VerifyAssets(dir, AssetManifest{Files: []Asset{{Path: "missing"}}}); err == nil {
		t.Fatal("missing asset error = nil")
	}
	p := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(p, []byte(`{"schemaVersion":1,"version":"1.2.3","files":[{"path":"a.txt","category":"web","sha256":"`+sha+`","size":3,"license":"MIT"},{"bad":true}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := LoadAssetManifest(p)
	if err != nil || len(m.Files) != 2 || m.Files[0].Size != 3 {
		t.Fatalf("LoadAssetManifest = %+v %v", m, err)
	}
	if err := os.WriteFile(p, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAssetManifest(p); err == nil {
		t.Fatal("bad manifest error = nil")
	}
	if _, err := LoadAssetManifest(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing manifest error = nil")
	}
}

func TestLayoutValidators(t *testing.T) {
	if got := ForbiddenLegacyEntries([]string{"node/x", "app/y", "native/z", "tools/a", "x.node", "node.exe", "a.mjs", "ok"}); len(got) != 7 {
		t.Fatalf("forbidden = %v", got)
	}
	if CheckForbidden([]string{"ok"}) != nil || CheckForbidden([]string{"node/x"}) == nil {
		t.Fatal("CheckForbidden")
	}
	if ValidateCmdContent(CmdContent) != nil || ValidateCmdContent("node app\\launcher") == nil {
		t.Fatal("ValidateCmdContent")
	}
	if ValidatePkgInfo(PkgInfo) != nil || ValidatePkgInfo("x") == nil {
		t.Fatal("ValidatePkgInfo")
	}
	if err := ValidateWindowsLayout([]string{"ats-co-driver.exe", "plugin/ats_codriver.dll", "plugin/ats-codriver-sidecar.exe", "codriver.ico", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}); err != nil {
		t.Fatal(err)
	}
	if ValidateWindowsLayout([]string{"node/x"}) == nil {
		t.Fatal("windows forbidden = nil")
	}
	if ValidateMacLayout([]string{"ATS Co-Driver.app/Contents/Info.plist", "ATS Co-Driver.app/Contents/PkgInfo", "ATS Co-Driver.app/Contents/MacOS/ATS Co-Driver",
		"ATS Co-Driver.app/Contents/Resources/plugin/ats_codriver.dylib", "ATS Co-Driver.app/Contents/Resources/LICENSE.txt",
		"ATS Co-Driver.app/Contents/Resources/THIRD-PARTY-NOTICES.txt", "Uninstall ATS Co-Driver.command", "README-macOS.txt", "build-manifest.json"}) != nil {
		t.Fatal("mac layout")
	}
	if ValidateLinuxLayout([]string{"ats-co-driver", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}) != nil {
		t.Fatal("linux layout")
	}
	if len(ManagedArtifacts("windows")) != 3 || len(ManagedArtifacts("macos")) != 3 || len(ManagedArtifacts("linux")) != 3 {
		t.Fatal("managed artifacts")
	}
	if ValidateCleanup("linux", []string{"node/x"}) == nil {
		t.Fatal("cleanup forbidden = nil")
	}
	if LicenseCopied([]string{"LICENSE.txt"}) != nil || LicenseCopied(nil) == nil {
		t.Fatal("license copied")
	}
	if ValidateExecutableModes(map[string]os.FileMode{"a": 0o755}, []string{"a"}) != nil || ValidateExecutableModes(nil, []string{"a"}) == nil {
		t.Fatal("executable modes")
	}
	if ValidateExecutableModes(map[string]os.FileMode{"a": 0o644}, []string{"a"}) == nil {
		t.Fatal("non executable = nil")
	}
}

func TestInfoPlist(t *testing.T) {
	v := SemVer{Raw: "1.2.3"}
	var b strings.Builder
	for _, k := range InfoPlistRequiredKeys {
		b.WriteString("<key>" + k + "</key>\n")
	}
	for _, val := range PlistVersionFields(v) {
		b.WriteString(val + "\n")
	}
	if err := ValidateInfoPlist(b.String(), v); err != nil {
		t.Fatal(err)
	}
	if ValidateInfoPlist("<key>CFBundleIdentifier</key>", v) == nil {
		t.Fatal("missing keys = nil")
	}
	if ValidateInfoPlist(b.String()+"__VERSION__", v) == nil {
		t.Fatal("placeholder = nil")
	}
	if ValidateInfoPlist(strings.ReplaceAll(b.String(), "1.2.3", "x"), v) == nil {
		t.Fatal("missing value = nil")
	}
}

func validManifest() Manifest {
	return NewManifest("1.2.3", "c", "2024-01-02T03:04:05Z", "linux", []ManifestArtifact{
		{ID: "b", Path: "b", SHA256: sha, Size: 1},
		{ID: "a", Path: "a", SHA256: sha, Size: 1},
	}, ManifestInputs{AssetsManifestSHA256: sha, GoSumSHA256: sha, VersionFileSHA256: sha}, Toolchain{GoVersion: "go1", OS: "linux", Arch: "amd64"})
}

func TestManifestLifecycle(t *testing.T) {
	m := validManifest()
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	if m.Artifacts[0].Path != "a" {
		t.Fatal("artifacts not sorted")
	}
	bad := m
	bad.SchemaVersion = 2
	if bad.Validate() == nil {
		t.Fatal("schema error = nil")
	}
	bad = m
	bad.Version = "x"
	if bad.Validate() == nil {
		t.Fatal("version error = nil")
	}
	bad = m
	bad.BuiltAt = "x"
	if bad.Validate() == nil {
		t.Fatal("builtAt error = nil")
	}
	bad = m
	bad.Artifacts = nil
	if bad.Validate() == nil {
		t.Fatal("artifacts error = nil")
	}
	bad = m
	bad.Artifacts = []ManifestArtifact{{Path: "a", SHA256: "x"}}
	if bad.Validate() == nil {
		t.Fatal("sha error = nil")
	}
	bad = m
	bad.Artifacts = []ManifestArtifact{{Path: "b", SHA256: sha}, {Path: "a", SHA256: sha}}
	if bad.Validate() == nil {
		t.Fatal("unsorted error = nil")
	}
	if !ReproducibleEqual(m, validManifest()) {
		t.Fatal("manifests differ")
	}
	other := validManifest()
	other.Artifacts[0].Size = 9
	if ReproducibleEqual(m, other) {
		t.Fatal("changed manifests equal")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "manifest.json")
	if err := WriteManifest(p, m); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(p); err != nil || !strings.Contains(string(b), `"schemaVersion": 1`) {
		t.Fatalf("manifest file = %s %v", b, err)
	}
	if err := WriteManifest(p, bad); err == nil {
		t.Fatal("invalid manifest written")
	}
	mm := m.ManifestMap()
	if mm["schemaVersion"] != 1 || len(mm["artifacts"].([]map[string]any)) != 2 {
		t.Fatalf("ManifestMap = %v", mm)
	}
}

func TestBuildManifestForAndDigests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ats-co-driver-linux"), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ats-co-driver.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := BuildManifestFor(dir, "1.2.3", "c", "2024-01-02T03:04:05Z", "linux")
	if err != nil || len(m.Artifacts) != 1 {
		t.Fatalf("BuildManifestFor = %+v %v", m, err)
	}
	if _, err := BuildManifestFor(filepath.Join(dir, "missing"), "1.2.3", "c", "2024-01-02T03:04:05Z", "linux"); err == nil {
		t.Fatal("missing dir error = nil")
	}
	d1, err := DigestDirectory(dir, []string{"ats-co-driver.json"})
	if err != nil || d1 == "" {
		t.Fatalf("DigestDirectory = %s %v", d1, err)
	}
	if _, err := DigestDirectory(filepath.Join(dir, "missing"), nil); err == nil {
		t.Fatal("missing digest dir error = nil")
	}
	d2, err := DigestPathsConcurrently([]string{filepath.Join(dir, "ats-co-driver-linux")}, 0)
	if err != nil || d2 == "" {
		t.Fatalf("DigestPathsConcurrently = %s %v", d2, err)
	}
	if _, err := DigestPathsConcurrently([]string{filepath.Join(dir, "missing")}, 2); err == nil {
		t.Fatal("missing digest path error = nil")
	}
	if TreeDigest(nil) == "" {
		t.Fatal("empty tree digest")
	}
}
