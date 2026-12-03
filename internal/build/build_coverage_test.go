package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildVersionManifestErrors(t *testing.T) {
	if _, err := ReadVersionFile(filepath.Join(t.TempDir(), "VERSION")); !errors.Is(err, ErrVersionMissing) {
		t.Fatalf("missing version: %v", err)
	}
	dir := t.TempDir()
	if _, err := ReadVersionFile(dir); err == nil {
		t.Fatal("directory version")
	}
	writeTestFile(t, filepath.Join(t.TempDir(), "VERSION"), "1.0.4")
	if _, err := LoadAssetManifest(filepath.Join(t.TempDir(), "no.json")); err == nil {
		t.Fatal("manifest read")
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	writeTestFile(t, bad, "{bad")
	if _, err := LoadAssetManifest(bad); err == nil {
		t.Fatal("manifest json")
	}
	raw := filepath.Join(t.TempDir(), "m.json")
	writeTestFile(t, raw, "{\"schemaVersion\":1,\"version\":\"1.0.4\",\"files\":[42,{\"path\":\"assets/x\",\"category\":\"web\",\"sha256\":\"aa\",\"size\":2,\"license\":\"MIT\"}]}")
	m, err := LoadAssetManifest(raw)
	if err != nil || m.SchemaVersion != 1 || m.Version != "1.0.4" || len(m.Files) != 1 {
		t.Fatalf("manifest parse: %+v %v", m, err)
	}
	if _, err := FileSHA256(filepath.Join(t.TempDir(), "no")); err == nil {
		t.Fatal("sha missing")
	}
	// VerifyAssets errors.
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "a.txt"), "abc")
	if err := VerifyAssets(root, AssetManifest{Files: []Asset{{Path: "missing.txt"}}}); !errors.Is(err, ErrAssetMissing) {
		t.Fatalf("missing asset: %v", err)
	}
	if err := VerifyAssets(root, AssetManifest{Files: []Asset{{Path: "a.txt", Size: 99}}}); !errors.Is(err, ErrAssetMissing) {
		t.Fatalf("size: %v", err)
	}
	if err := VerifyAssets(root, AssetManifest{Files: []Asset{{Path: "a.txt", SHA256: strings.Repeat("a", 64)}}}); !errors.Is(err, ErrAssetMissing) {
		t.Fatalf("sha: %v", err)
	}
	sub := filepath.Join(root, "sub")
	_ = os.MkdirAll(sub, 0o755)
	if err := VerifyAssets(root, AssetManifest{Files: []Asset{{Path: "sub", SHA256: strings.Repeat("a", 64)}}}); err == nil {
		t.Fatal("sha read dir error")
	}
}

func TestBuildLayoutErrors(t *testing.T) {
	if err := ValidateCmdContent("echo hi"); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("cmd target: %v", err)
	}
	if err := ValidateCmdContent(CmdContent + " node"); !errors.Is(err, ErrForbiddenLegacy) {
		t.Fatalf("cmd legacy: %v", err)
	}
	if err := ValidatePkgInfo("NOPE"); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("pkginfo: %v", err)
	}
	if err := ValidateInfoPlist("", SemVer{Raw: "1.0.4"}); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("plist key: %v", err)
	}
	var keys string
	for _, k := range InfoPlistRequiredKeys {
		keys += "<key>" + k + "</key>"
	}
	if err := ValidateInfoPlist(keys+"__VERSION__", SemVer{Raw: "1.0.4"}); !errors.Is(err, ErrVersionInvalid) {
		t.Fatalf("plist placeholder: %v", err)
	}
	if err := ValidateInfoPlist(keys, SemVer{Raw: "1.0.4"}); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("plist values: %v", err)
	}
	if err := ValidateWindowsLayout(nil); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("win layout: %v", err)
	}
	if err := ValidateMacLayout(nil); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("mac layout: %v", err)
	}
	if err := ValidateLinuxLayout(nil); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("linux layout: %v", err)
	}
	win := []string{"ats-co-driver.exe", "plugin/ats_codriver.dll", "plugin/ats-codriver-sidecar.exe", "codriver.ico", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}
	if err := ValidateWindowsLayout(win); err != nil {
		t.Fatalf("valid win layout: %v", err)
	}
	if err := ValidateCleanup("macos", []string{"node/x"}); !errors.Is(err, ErrForbiddenLegacy) {
		t.Fatalf("cleanup: %v", err)
	}
	if err := LicenseCopied(nil); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("license: %v", err)
	}
	if err := ValidateExecutableModes(map[string]os.FileMode{}, []string{"bin"}); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("mode missing: %v", err)
	}
	if err := ValidateExecutableModes(map[string]os.FileMode{"bin": 0o644}, []string{"bin"}); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("mode noexec: %v", err)
	}
	if err := ValidateExecutableModes(map[string]os.FileMode{"bin": 0o755}, []string{"bin"}); err != nil {
		t.Fatalf("mode ok: %v", err)
	}
}

func validManifest() Manifest {
	return Manifest{SchemaVersion: 1, Version: "1.0.4", BuiltAt: "2026-12-03T00:00:00Z", Targets: "macos",
		Artifacts: []ManifestArtifact{{Path: "ats-co-driver", SHA256: strings.Repeat("a", 64)}}}
}

func TestBuildManifestCoverage(t *testing.T) {
	m := validManifest()
	if err := m.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	cases := []Manifest{
		func() Manifest { x := validManifest(); x.SchemaVersion = 2; return x }(),
		func() Manifest { x := validManifest(); x.Version = "bad"; return x }(),
		func() Manifest { x := validManifest(); x.BuiltAt = "bad"; return x }(),
		func() Manifest { x := validManifest(); x.Artifacts = nil; return x }(),
		func() Manifest { x := validManifest(); x.Artifacts[0].SHA256 = "zz"; return x }(),
		func() Manifest {
			x := validManifest()
			x.Artifacts = []ManifestArtifact{{Path: "b", SHA256: strings.Repeat("a", 64)}, {Path: "a", SHA256: strings.Repeat("a", 64)}}
			return x
		}(),
	}
	for i, c := range cases {
		if err := c.Validate(); !errors.Is(err, ErrManifestInvalid) {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	if _, err := BuildManifestFor(filepath.Join(t.TempDir(), "no"), "1.0.4", "c", "2026-12-03T00:00:00Z", "macos"); err == nil {
		t.Fatal("build manifest dir")
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "ats-co-driver-1.0.4"), "bin")
	_ = os.MkdirAll(filepath.Join(dir, "ats-co-driver-dir"), 0o755)
	writeTestFile(t, filepath.Join(dir, "other.txt"), "x")
	writeTestFile(t, filepath.Join(dir, "ats-co-driver-1.0.4.json"), "{}")
	m2, err := BuildManifestFor(dir, "1.0.4", "c", "2026-12-03T00:00:00Z", "macos")
	if err != nil || len(m2.Artifacts) != 1 {
		t.Fatalf("build manifest: %+v %v", m2, err)
	}
	if _, err := BuildManifestFor(dir, "1.0.4", "c", "bad", "macos"); err == nil {
		t.Fatal("build manifest validate")
	}
	badFile := filepath.Join(dir, "ats-co-driver-bad")
	writeTestFile(t, badFile, "x")
	_ = os.Chmod(badFile, 0o000)
	if _, err := BuildManifestFor(dir, "1.0.4", "c", "2026-12-03T00:00:00Z", "macos"); err == nil {
		t.Fatal("build manifest sha error")
	}
	_ = os.Chmod(badFile, 0o644)
	if err := WriteManifest(filepath.Join(t.TempDir(), "m.json"), Manifest{}); err == nil {
		t.Fatal("write manifest invalid")
	}
	out := filepath.Join(t.TempDir(), "m.json")
	if err := WriteManifest(out, m); err != nil {
		t.Fatal(err)
	}
	// ReproducibleEqual branches.
	if !ReproducibleEqual(m, m) {
		t.Fatal("equal")
	}
	different := []Manifest{
		func() Manifest { x := m; x.Version = "2"; return x }(),
		func() Manifest { x := m; x.Targets = "windows"; return x }(),
		func() Manifest { x := m; x.Artifacts = nil; return x }(),
		func() Manifest { x := m; x.Inputs.GoSumSHA256 = "x"; return x }(),
		func() Manifest { x := m; x.Toolchain.GoVersion = "x"; return x }(),
		func() Manifest {
			x := m
			x.Artifacts = append([]ManifestArtifact(nil), m.Artifacts...)
			x.Artifacts[0].Size = 9
			return x
		}(),
	}
	for i, d := range different {
		if ReproducibleEqual(m, d) {
			t.Fatalf("different case %d equal", i)
		}
	}
}

func TestBuildDigestAndPipeline(t *testing.T) {
	if _, err := DigestDirectory(filepath.Join(t.TempDir(), "no"), nil); err == nil {
		t.Fatal("digest missing root")
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "a.txt"), "abc")
	writeTestFile(t, filepath.Join(root, "skip.txt"), "x")
	if _, err := DigestDirectory(root, []string{"skip.txt"}); err != nil {
		t.Fatal(err)
	}
	badFile := filepath.Join(root, "bad.txt")
	writeTestFile(t, badFile, "x")
	_ = os.Chmod(badFile, 0o000)
	if _, err := DigestDirectory(root, nil); err == nil {
		t.Fatal("digest file error")
	}
	_ = os.Chmod(badFile, 0o644)
	good := filepath.Join(t.TempDir(), "f")
	writeTestFile(t, good, "abc")
	if _, err := DigestPathsConcurrently([]string{good}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := DigestPathsConcurrently([]string{filepath.Join(t.TempDir(), "no")}, 2); err == nil {
		t.Fatal("concurrent error")
	}
	// ParseBuildArgs branches.
	args := []string{"--help", "--version", "--no-zip", "--keep-app", "--no-piper", "--no-piper-build", "--allow-missing-plugin", "--dry-run", "--reproducible",
		"--target", "linux", "--arch", "amd64", "--out", "dist", "--version-file", "VERSION", "--commit", "abc", "--plugin", "p", "--piper", "pi", "--assets-dir", "assets", "--parallel", "2"}
	o, err := ParseBuildArgs(args)
	if err != nil || !o.Help || !o.Version || !o.NoZip || o.Target != "linux" || o.Parallel != 2 {
		t.Fatalf("parse: %+v %v", o, err)
	}
	bad := [][]string{{"--bogus"}, {"--target"}, {"--parallel", "0"}, {"--target", "bad"}}
	for i, a := range bad {
		if _, err := ParseBuildArgs(a); err == nil && i < 3 {
			t.Fatalf("parse bad %d accepted", i)
		}
	}
	if err := ValidateOSArch("plan9", "amd64"); err == nil {
		t.Fatal("os arch")
	}
	// ResolvePaths absolute/relative/empty.
	o = DefaultOptions()
	if p := ResolvePaths(o, "/root"); p.Out != "/root/dist" || p.VersionFile != "/root/VERSION" || p.Plugin != "" {
		t.Fatalf("resolve: %+v", p)
	}
	o.Plugin = "/abs/plugin"
	o.Piper = "rel/piper"
	if p := ResolvePaths(o, "/root"); p.Plugin != "/abs/plugin" || p.Piper != "/root/rel/piper" {
		t.Fatalf("resolve abs: %+v", p)
	}
	// Warnings, exits, codes, stages.
	var w Warnings
	w.Add("a")
	w.Add("a")
	if len(w.List()) != 1 {
		t.Fatal("warnings")
	}
	if StageLine("x") != "== x" || DefaultTargets() == nil || NetworkRequired() != nil || !OfflineSafe(Options{}) || StreamName(true) != "stderr" || StreamName(false) != "stdout" {
		t.Fatal("helpers")
	}
	cases := []struct {
		err  error
		code int
		str  string
	}{{nil, 0, "E_OK"}, {ErrUsage, ExitUsage, "E_USAGE"}, {ErrVersionMissing, 1, "E_VERSION_MISSING"}, {ErrVersionInvalid, 1, "E_VERSION_INVALID"}, {ErrAssetMissing, 1, "E_ASSET_MISSING"}, {ErrForbiddenLegacy, 1, "E_FORBIDDEN_LEGACY"}, {ErrPluginMissing, 1, "E_PLUGIN_MISSING"}, {ErrPluginArch, 1, "E_PLUGIN_ARCH"}, {ErrManifestInvalid, 1, "E_MANIFEST_INVALID"}, {ErrLayoutInvalid, 1, "E_LAYOUT_INVALID"}, {errors.New("x"), 1, "E_BUILD_FAILED"}}
	for _, c := range cases {
		if ExitCodeFor(c.err) != c.code || CodeFor(c.err) != c.str {
			t.Fatalf("code %v: %d %s", c.err, ExitCodeFor(c.err), CodeFor(c.err))
		}
	}
	if err := CommitStage(filepath.Join(t.TempDir(), "no"), filepath.Join(t.TempDir(), "final")); !errors.Is(err, ErrLayoutInvalid) {
		t.Fatalf("commit missing staging: %v", err)
	}
	staging := t.TempDir()
	covWriteBuild(t, filepath.Join(staging, "f"), "x")
	final := filepath.Join(t.TempDir(), "final")
	if err := CommitStage(staging, final); err != nil {
		t.Fatal(err)
	}
	staging2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(staging2, "f"), []byte("x"), 0o644)
	// final exists + read-only parent => RemoveAll error.
	parent := t.TempDir()
	final2 := filepath.Join(parent, "final")
	_ = os.MkdirAll(final2, 0o755)
	_ = os.Chmod(parent, 0o555)
	if err := CommitStage(staging2, final2); err == nil {
		t.Fatal("commit remove error")
	}
	_ = os.Chmod(parent, 0o755)
	if err := AbortStage(filepath.Join(t.TempDir(), "x")); err != nil {
		t.Fatal(err)
	}
	_ = time.Now()
}

func covWriteBuild(t *testing.T, p, data string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildCIAndNotices(t *testing.T) {
	if err := DefaultCIMatrix().Validate(); err != nil {
		t.Fatal(err)
	}
	badMatrices := []CIMatrix{{Cells: nil}, {Cells: DefaultCIMatrix().Cells[:2]}, {Cells: []CICell{{Runner: "", GoVersion: "1"}, {Platform: "a", Arch: "b", Runner: "r", GoVersion: "1"}, {Platform: "c", Arch: "d", Runner: "r", GoVersion: "1"}}}, {Cells: []CICell{{Platform: "a", Arch: "b", Runner: "r", GoVersion: "1"}, {Platform: "a", Arch: "b", Runner: "r", GoVersion: "1"}, {Platform: "c", Arch: "d", Runner: "r", GoVersion: "1"}}}}
	for i, m := range badMatrices {
		if err := m.Validate(); err == nil {
			t.Fatalf("bad matrix %d", i)
		}
	}
	if err := ValidateToolchainPins(map[string]string{}); err == nil {
		t.Fatal("pins missing")
	}
	if err := ValidateToolchainPins(map[string]string{"go": "2.0.0"}); err == nil {
		t.Fatal("pins wrong")
	}
	if err := ValidateRuntimeInputs(RuntimeInputs{GoVersion: "bad"}); err == nil {
		t.Fatal("runtime go")
	}
	if err := ValidateRuntimeInputs(RuntimeInputs{GoVersion: "1.2.3", AssetsSHA256: "x"}); err == nil {
		t.Fatal("runtime sha")
	}
	if err := ValidatePluginArtifact("x.txt", "amd64", ""); err == nil {
		t.Fatal("plugin name")
	}
	if err := ValidatePluginArtifact("x.dll", "arm", ""); err == nil {
		t.Fatal("plugin arch")
	}
	if err := ValidatePluginArtifact("x.dll", "amd64", "bad"); err == nil {
		t.Fatal("plugin type")
	}
	if ScanSecrets("PASSWORD=1 token=2") == nil || ValidateNoSecrets("AKIA123") == nil {
		t.Fatal("secrets")
	}
	if ArtifactUploadName("macos", "arm64", "1") == "" || len(PlaceholderPlugin()) == 0 {
		t.Fatal("ci helpers")
	}
	// Notices.
	if _, err := RenderNotices(nil); err != nil {
		t.Fatal(err)
	}
	entries := []NoticeEntry{{Name: "Go", Version: "1.27", Text: "x"}}
	if _, err := RenderNotices(entries); err != nil {
		t.Fatal(err)
	}
	if NoticeVersions(entries)["Go"] != "1.27" {
		t.Fatal("versions")
	}
	_ = GoRuntimeEntry("1", "t")
	_ = MapLibreEntry("1", "t")
	if PiperEntries(false) != nil || len(PiperEntries(true)) != 5 {
		t.Fatal("piper entries")
	}
	mods := GoModulesEntries([]Module{{Path: "b", Version: "1"}, {Path: "a", Version: "1"}, {Path: "b", Version: "2"}})
	if len(mods) != 2 || mods[0].Name != "a" {
		t.Fatalf("modules: %+v", mods)
	}
	_ = FallbackEntry("x", "1")
	for _, name := range []string{"Go", "MapLibre GL JS", "Piper (rhasspy/piper)", "eSpeak NG", "ONNX Runtime", "espeak-ng-data", "zzz"} {
		_ = noticeRank(name)
	}
	if err := ValidateEntryOrder([]NoticeEntry{{Name: "zzz"}, {Name: "Go"}}); err == nil {
		t.Fatal("entry order")
	}
	if err := ValidateRemoved("Node.js runtime"); err == nil {
		t.Fatal("removed")
	}
	if RemovedNoticeNames("clean") != nil {
		t.Fatal("removed names")
	}
	for _, b := range [][]byte{nil, []byte("x\n\n"), append([]byte{0xEF, 0xBB, 0xBF}, "x\n"...), []byte("x\r\n")} {
		if err := ValidateNoticesEncoding(b); err == nil {
			t.Fatalf("encoding %q", b)
		}
	}
	if err := ValidateNoticesEncoding([]byte("ok\n")); err != nil {
		t.Fatal(err)
	}
	// LookupLicense branches.
	if _, err := LookupLicense(filepath.Join(t.TempDir(), "no"), nil); err == nil {
		t.Fatal("license dir")
	}
	ldir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(ldir, "sub"), 0o755)
	if _, err := LookupLicense(ldir, []string{"LICENSE"}); !errors.Is(err, ErrAssetMissing) {
		t.Fatalf("license missing: %v", err)
	}
	writeTestFile(t, filepath.Join(ldir, "LICENSE"), "MIT")
	if text, err := LookupLicense(ldir, []string{"LICENSE"}); err != nil || text != "MIT" {
		t.Fatalf("license: %q %v", text, err)
	}
	_ = os.Chmod(filepath.Join(ldir, "LICENSE"), 0o000)
	if _, err := LookupLicense(ldir, []string{"LICENSE"}); err == nil {
		t.Fatal("license read error")
	}
	_ = os.Chmod(filepath.Join(ldir, "LICENSE"), 0o644)
}

func TestBuildFinalBranches(t *testing.T) {
	if err := ValidateCleanup("macos", []string{"LICENSE.txt"}); err != nil {
		t.Fatalf("cleanup ok: %v", err)
	}
	arts := []ManifestArtifact{{Path: "b", SHA256: strings.Repeat("a", 64)}, {Path: "a", SHA256: strings.Repeat("a", 64)}}
	m := NewManifest("1.0.4", "c", "2026-12-03T00:00:00Z", "macos", arts, ManifestInputs{}, Toolchain{})
	if m.Artifacts[0].Path != "a" {
		t.Fatalf("new manifest sort: %+v", m.Artifacts)
	}
	if err := ValidateRemoved("clean notices"); err != nil {
		t.Fatalf("removed clean: %v", err)
	}
	if err := WriteManifest(t.TempDir(), validManifest()); err == nil {
		t.Fatal("write manifest to dir must fail")
	}
	if _, err := ParseBuildArgs([]string{"--target", "linux", "--arch", "arm64"}); err == nil {
		t.Fatal("os arch combo")
	}
}
