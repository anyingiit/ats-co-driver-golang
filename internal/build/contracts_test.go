package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCIMatrixContract(t *testing.T) {
	m := DefaultCIMatrix()
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	if ArtifactUploadName("windows", "amd64", "7") != "codriver-windows-amd64-7" {
		t.Fatal("upload name")
	}
	pins := ToolchainPins()
	if err := ValidateToolchainPins(pins); err != nil {
		t.Fatal(err)
	}
	pins["go"] = "1.0"
	if ValidateToolchainPins(pins) == nil {
		t.Fatal("bad go pin accepted")
	}
	delete(pins, "go")
	if ValidateToolchainPins(pins) == nil {
		t.Fatal("missing go pin accepted")
	}
	bad := CIMatrix{Cells: []CICell{{Platform: "x", Arch: "y", Runner: "r", GoVersion: "g"}, {Platform: "x", Arch: "y", Runner: "r", GoVersion: "g"}, {Platform: "z", Arch: "w", Runner: "r", GoVersion: "g"}}}
	if bad.Validate() == nil {
		t.Fatal("duplicate cell accepted")
	}
	if (CIMatrix{Cells: []CICell{{Platform: "x", Arch: "y"}, {}, {}}}).Validate() == nil {
		t.Fatal("incomplete cell accepted")
	}
	if (CIMatrix{}).Validate() == nil {
		t.Fatal("short matrix accepted")
	}
	if err := ValidateRuntimeInputs(RuntimeInputs{GoVersion: "1.2.3", AssetsSHA256: sha, PluginSHA256: sha}); err != nil {
		t.Fatal(err)
	}
	if ValidateRuntimeInputs(RuntimeInputs{GoVersion: "x", AssetsSHA256: sha, PluginSHA256: sha}) == nil {
		t.Fatal("bad runtime go accepted")
	}
	if ValidateRuntimeInputs(RuntimeInputs{GoVersion: "1.2.3", AssetsSHA256: "x", PluginSHA256: sha}) == nil {
		t.Fatal("bad runtime sha accepted")
	}
	if !strings.Contains(string(PlaceholderPlugin()), "PLACEHOLDER") {
		t.Fatal("placeholder")
	}
	for _, tc := range []struct {
		name, arch, typ string
		ok              bool
	}{
		{"a.dll", "amd64", "PE32+", true},
		{"a.dylib", "x86_64", "Mach-O", true},
		{"a.so", "amd64", "", true},
		{"sidecar.exe", "amd64", "executable", true},
		{"a.exe", "amd64", "", false},
		{"a.dll", "arm64", "", false},
		{"a.dll", "amd64", "script", false},
	} {
		if err := ValidatePluginArtifact(tc.name, tc.arch, tc.typ); (err == nil) != tc.ok {
			t.Errorf("ValidatePluginArtifact(%q,%q,%q) = %v", tc.name, tc.arch, tc.typ, err)
		}
	}
	if bad := ScanSecrets("PASSWORD=x TOKEN=y AKIA"); len(bad) != 3 {
		t.Fatalf("ScanSecrets = %v", bad)
	}
	if ScanSecrets("clean") != nil || ValidateNoSecrets("clean") != nil {
		t.Fatal("clean text flagged")
	}
	if ValidateNoSecrets("api_key=1") == nil {
		t.Fatal("secret accepted")
	}
}

func TestNoticesContract(t *testing.T) {
	entries := []NoticeEntry{GoRuntimeEntry("1.2.3", "go text"), MapLibreEntry("4.0", "ml text")}
	entries = append(entries, PiperEntries(true)...)
	mods := GoModulesEntries([]Module{{Path: "b", Version: "1"}, {Path: "a"}, {Path: "b"}})
	if len(mods) != 2 || mods[0].Name != "a" || mods[1].Name != "b" {
		t.Fatalf("GoModulesEntries = %+v", mods)
	}
	entries = append(entries, mods...)
	entries = append(entries, FallbackEntry("unknown", "1"))
	if err := ValidateEntryOrder(entries); err != nil {
		t.Fatal(err)
	}
	if ValidateEntryOrder([]NoticeEntry{{Name: "MapLibre GL JS"}, {Name: "Go"}}) == nil {
		t.Fatal("bad order accepted")
	}
	if !strings.Contains(strings.Join(RemovedNoticeNames("Node.js esbuild ajv"), ","), "Node.js") {
		t.Fatal("removed names")
	}
	if ValidateRemoved("Node.js") == nil || ValidateRemoved("Go") != nil {
		t.Fatal("ValidateRemoved")
	}
	b, err := RenderNotices(entries)
	if err != nil || !strings.HasPrefix(string(b), NoticesTitle) {
		t.Fatalf("RenderNotices = %s %v", b, err)
	}
	if err := ValidateNoticesEncoding(b); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, []byte("x"), []byte("x\n\n"), {0xEF, 0xBB, 0xBF, '\n'}, []byte("x\r\n")} {
		if ValidateNoticesEncoding(bad) == nil {
			t.Errorf("encoding accepted %q", bad)
		}
	}
	if NoticeVersions(entries)["Go"] != "1.2.3" {
		t.Fatal("versions")
	}
	if PiperEntries(false) != nil {
		t.Fatal("piper disabled")
	}
	dir := t.TempDir()
	if _, err := LookupLicense(dir, nil); err == nil {
		t.Fatal("missing licence found")
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE.md"), []byte(" text \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := LookupLicense(dir, nil); err != nil || got != "text" {
		t.Fatalf("LookupLicense = %q %v", got, err)
	}
	if got, err := LookupLicense(dir, []string{"COPYING"}); err == nil || got != "" {
		t.Fatal("custom candidates should miss")
	}
	if _, err := LookupLicense(filepath.Join(dir, "missing"), nil); err == nil {
		t.Fatal("missing dir error = nil")
	}
}

func TestBuildArgsAndPaths(t *testing.T) {
	o, err := ParseBuildArgs([]string{"--target", "linux", "--arch", "amd64", "--out", "d", "--version-file", "V", "--commit", "c",
		"--plugin", "p", "--piper", "pi", "--assets-dir", "a", "--parallel", "4", "--no-zip", "--keep-app", "--no-piper",
		"--no-piper-build", "--allow-missing-plugin", "--dry-run", "--reproducible"})
	if err != nil || o.Target != "linux" || o.Arch != "amd64" || o.Parallel != 4 || !o.NoZip || !o.KeepApp || !o.NoPiper || !o.NoPiperBuild || !o.AllowMissingPlugin || !o.DryRun || !o.Reproducible {
		t.Fatalf("ParseBuildArgs = %+v %v", o, err)
	}
	if o, err := ParseBuildArgs([]string{"-h"}); err != nil || !o.Help {
		t.Fatal("help")
	}
	if o, err := ParseBuildArgs([]string{"--version"}); err != nil || !o.Version {
		t.Fatal("version")
	}
	for _, args := range [][]string{
		{"--unknown"}, {"--target"}, {"--target", "beos"}, {"--target", "linux", "--arch", "arm64"}, {"--parallel", "0"}, {"--parallel", "x"},
	} {
		if _, err := ParseBuildArgs(args); !errors.Is(err, ErrUsage) {
			t.Errorf("ParseBuildArgs(%v) = %v", args, err)
		}
	}
	p := ResolvePaths(Options{Out: "dist", Plugin: "/abs/p", AssetsDir: "assets"}, "/root")
	if p.Out != "/root/dist" || p.Plugin != "/abs/p" || p.Piper != "" || p.VersionFile != "" {
		t.Fatalf("ResolvePaths = %+v", p)
	}
	if StageLine("verify") != "== verify" || !OfflineSafe(Options{DryRun: false}) || OfflineSafe(Options{DryRun: true}) || NetworkRequired() != nil {
		t.Fatal("stage helpers")
	}
	if StreamName(true) != "stderr" || StreamName(false) != "stdout" {
		t.Fatal("stream names")
	}
	var w Warnings
	w.Add("a")
	w.Add("a")
	w.Add("b")
	if got := w.List(); len(got) != 2 {
		t.Fatalf("warnings = %v", got)
	}
	w.List()[0] = "changed"
	if w.List()[0] != "a" {
		t.Fatal("warnings not copied")
	}
	if ExitCodeFor(nil) != ExitOK || ExitCodeFor(ErrUsage) != ExitUsage || ExitCodeFor(errors.New("x")) != ExitBuildFailed {
		t.Fatal("exit codes")
	}
	if CodeFor(nil) != "E_OK" || CodeFor(ErrUsage) != "E_USAGE" || CodeFor(ErrLayoutInvalid) != "E_LAYOUT_INVALID" || CodeFor(ErrForbiddenLegacy) != "E_FORBIDDEN_LEGACY" || CodeFor(errors.New("x")) != "E_BUILD_FAILED" {
		t.Fatal("code mapping")
	}
	if len(DefaultTargets()) != len(Targets) || ValidateOSArch("linux", "amd64") != nil || ValidateOSArch("linux", "arm64") == nil {
		t.Fatal("targets")
	}
	dir := t.TempDir()
	staging, final := filepath.Join(dir, "s"), filepath.Join(dir, "f")
	if err := CommitStage(staging, final); err == nil {
		t.Fatal("missing staging accepted")
	}
	if err := os.MkdirAll(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(final, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(final, "old"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CommitStage(staging, final); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(final); err != nil {
		t.Fatal(err)
	}
	if err := AbortStage(final); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(final); !os.IsNotExist(err) {
		t.Fatal("abort left path")
	}
}
