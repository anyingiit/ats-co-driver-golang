// Package build implements P4 build-domain contracts (REQ-BUILD P3-testable subset).
package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrVersionMissing  = errors.New("E_VERSION_MISSING")
	ErrVersionInvalid  = errors.New("E_VERSION_INVALID")
	ErrAssetMissing    = errors.New("E_ASSET_MISSING")
	ErrForbiddenLegacy = errors.New("E_FORBIDDEN_LEGACY")
	ErrUsage           = errors.New("E_USAGE")
	ErrManifestInvalid = errors.New("E_MANIFEST_INVALID")
	ErrLayoutInvalid   = errors.New("E_LAYOUT_INVALID")
	ErrPluginMissing   = errors.New("E_PLUGIN_MISSING")
	ErrPluginArch      = errors.New("E_PLUGIN_ARCH")
)

var semverRe = regexp.MustCompile("^v?([0-9]+)\\.([0-9]+)\\.([0-9]+)(?:-([0-9A-Za-z.-]+))?(?:\\+([0-9A-Za-z.-]+))?$")

type SemVer struct {
	Raw                 string
	Major, Minor, Patch int
	Pre, Build          string
}

func ParseVersion(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	m := semverRe.FindStringSubmatch(s)
	if m == nil {
		return SemVer{}, fmt.Errorf("%w: %q", ErrVersionInvalid, raw)
	}
	maj, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	pat, _ := strconv.Atoi(m[3])
	return SemVer{Raw: s, Major: maj, Minor: min, Patch: pat, Pre: m[4], Build: m[5]}, nil
}

func ReadVersionFile(path string) (SemVer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return SemVer{}, fmt.Errorf("%w: %s", ErrVersionMissing, path)
		}
		return SemVer{}, err
	}
	return ParseVersion(string(b))
}

type DerivedNames struct {
	Version, WindowsSetup, MacZip, MacStagingDir, ReadmeZip, LinuxArchive, InfoPlist, InstallerBase string
}

func DeriveNames(v SemVer) DerivedNames {
	ver := v.Raw
	return DerivedNames{
		Version: ver, WindowsSetup: "ATS-Co-Driver-Setup-" + ver + ".exe",
		MacZip: "ATS-Co-Driver-" + ver + "-macOS.zip", MacStagingDir: "ATS Co-Driver " + ver,
		ReadmeZip: "ATS-Co-Driver-" + ver + "-macOS.zip", LinuxArchive: "ats-co-driver-" + ver + "-linux-amd64.tar.gz",
		InfoPlist: ver, InstallerBase: "ATS-Co-Driver-Setup-" + ver,
	}
}

func Ldflags(v SemVer, commit, builtAt string) string {
	return "-s -w -X main.version=" + v.Raw + " -X main.commit=" + commit + " -X main.buildTime=" + builtAt
}

func RenderVersionTemplate(tmpl string, v SemVer) (string, error) {
	out := strings.ReplaceAll(tmpl, "__VERSION__", v.Raw)
	if strings.Contains(out, "__VERSION__") {
		return "", fmt.Errorf("%w: substitute __VERSION__", ErrVersionInvalid)
	}
	return out, nil
}

func PlistVersionFields(v SemVer) map[string]string {
	return map[string]string{
		"CFBundleShortVersionString": v.Raw,
		"CFBundleVersion":            v.Raw,
		"NSHumanReadableCopyright":   "ATS Co-Driver " + v.Raw + ", GNU GPL v3 or later. Not affiliated with SCS Software.",
	}
}

type Asset struct {
	Path, Category, SHA256, License string
	Size                            int64
}

type AssetManifest struct {
	SchemaVersion int
	Version       string
	Files         []Asset
}

func LoadAssetManifest(path string) (AssetManifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return AssetManifest{}, err
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return AssetManifest{}, fmt.Errorf("asset manifest: %w", err)
	}
	m := AssetManifest{}
	if v, ok := raw["schemaVersion"].(float64); ok {
		m.SchemaVersion = int(v)
	}
	if v, ok := raw["version"].(string); ok {
		m.Version = v
	}
	files, _ := raw["files"].([]any)
	for _, it := range files {
		e, _ := it.(map[string]any)
		if e == nil {
			continue
		}
		a := Asset{}
		if v, ok := e["path"].(string); ok {
			a.Path = v
		}
		if v, ok := e["category"].(string); ok {
			a.Category = v
		}
		if v, ok := e["sha256"].(string); ok {
			a.SHA256 = v
		}
		if v, ok := e["size"].(float64); ok {
			a.Size = int64(v)
		}
		if v, ok := e["license"].(string); ok {
			a.License = v
		}
		m.Files = append(m.Files, a)
	}
	return m, nil
}

func FileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func VerifyAssets(root string, m AssetManifest) error {
	for _, a := range m.Files {
		p := filepath.Join(root, filepath.FromSlash(a.Path))
		st, err := os.Stat(p)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrAssetMissing, a.Path)
		}
		if a.Size > 0 && st.Size() != a.Size {
			return fmt.Errorf("%w: %s size=%d want %d", ErrAssetMissing, a.Path, st.Size(), a.Size)
		}
		if a.SHA256 != "" {
			got, err := FileSHA256(p)
			if err != nil {
				return err
			}
			if got != a.SHA256 {
				return fmt.Errorf("%w: %s sha256", ErrAssetMissing, a.Path)
			}
		}
	}
	return nil
}

func ForbiddenLegacyEntries(paths []string) []string {
	var out []string
	for _, p := range paths {
		s := filepath.ToSlash(strings.TrimPrefix(p, "./"))
		if strings.HasPrefix(s, "node/") || strings.HasPrefix(s, "app/") || strings.HasPrefix(s, "native/") || strings.HasPrefix(s, "tools/") ||
			strings.HasSuffix(s, ".node") || strings.HasSuffix(s, "node.exe") || strings.HasSuffix(s, ".mjs") {
			out = append(out, p)
		}
	}
	return out
}

func CheckForbidden(paths []string) error {
	if bad := ForbiddenLegacyEntries(paths); len(bad) > 0 {
		return fmt.Errorf("%w: %s", ErrForbiddenLegacy, strings.Join(bad, ", "))
	}
	return nil
}

const CmdContent = "@echo off\r\ntitle ATS Co-Driver\r\nrem Starts ATS Co-Driver. Keep this window open while you play.\r\ncd /d \"%~dp0\"\r\n\"%~dp0ats-co-driver.exe\" launcher\r\nif errorlevel 1 pause\r\n"

func ValidateCmdContent(s string) error {
	if !strings.Contains(s, "\"%~dp0ats-co-driver.exe\" launcher") {
		return fmt.Errorf("%w: cmd target", ErrLayoutInvalid)
	}
	if strings.Contains(s, "node") || strings.Contains(s, "app\\launcher") || strings.Contains(s, ".mjs") {
		return fmt.Errorf("%w: cmd legacy", ErrForbiddenLegacy)
	}
	return nil
}

const PkgInfo = "APPL????"

func ValidatePkgInfo(s string) error {
	if s != PkgInfo {
		return fmt.Errorf("%w: PkgInfo=%q", ErrLayoutInvalid, s)
	}
	return nil
}

var InfoPlistRequiredKeys = []string{"CFBundleIdentifier", "CFBundleExecutable", "CFBundlePackageType", "CFBundleShortVersionString", "CFBundleVersion", "LSMinimumSystemVersion"}

func ValidateInfoPlist(text string, v SemVer) error {
	for _, k := range InfoPlistRequiredKeys {
		if !strings.Contains(text, "<key>"+k+"</key>") {
			return fmt.Errorf("%w: missing key %s", ErrLayoutInvalid, k)
		}
	}
	if strings.Contains(text, "__VERSION__") {
		return fmt.Errorf("%w: placeholder", ErrVersionInvalid)
	}
	for _, kv := range PlistVersionFields(v) {
		if !strings.Contains(text, kv) {
			return fmt.Errorf("%w: missing value", ErrLayoutInvalid)
		}
	}
	return nil
}

func containsAll(files []string, required ...string) []string {
	set := map[string]bool{}
	for _, f := range files {
		set[filepath.ToSlash(f)] = true
	}
	var missing []string
	for _, r := range required {
		if !set[r] {
			missing = append(missing, r)
		}
	}
	return missing
}

func ValidateWindowsLayout(files []string) error {
	required := []string{"ats-co-driver.exe", "plugin/ats_codriver.dll", "plugin/ats-codriver-sidecar.exe", "codriver.ico", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}
	if missing := containsAll(files, required...); len(missing) > 0 {
		return fmt.Errorf("%w: missing %s", ErrLayoutInvalid, strings.Join(missing, ", "))
	}
	return CheckForbidden(files)
}

func ValidateMacLayout(files []string) error {
	required := []string{"ATS Co-Driver.app/Contents/Info.plist", "ATS Co-Driver.app/Contents/PkgInfo", "ATS Co-Driver.app/Contents/MacOS/ATS Co-Driver",
		"ATS Co-Driver.app/Contents/Resources/plugin/ats_codriver.dylib", "ATS Co-Driver.app/Contents/Resources/LICENSE.txt",
		"ATS Co-Driver.app/Contents/Resources/THIRD-PARTY-NOTICES.txt", "Uninstall ATS Co-Driver.command", "README-macOS.txt", "build-manifest.json"}
	if missing := containsAll(files, required...); len(missing) > 0 {
		return fmt.Errorf("%w: missing %s", ErrLayoutInvalid, strings.Join(missing, ", "))
	}
	return CheckForbidden(files)
}

func ValidateLinuxLayout(files []string) error {
	required := []string{"ats-co-driver", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}
	if missing := containsAll(files, required...); len(missing) > 0 {
		return fmt.Errorf("%w: missing %s", ErrLayoutInvalid, strings.Join(missing, ", "))
	}
	return CheckForbidden(files)
}

func ManagedArtifacts(target string) []string {
	switch target {
	case "windows":
		return []string{"ATS Co-Driver", "ATS-Co-Driver-Setup-*.exe", "build-manifest.json"}
	case "macos":
		return []string{"ATS Co-Driver.app", "ATS-Co-Driver-*-macOS.zip", "build-manifest.json"}
	default:
		return []string{"ats-co-driver-*-linux-amd64", "ats-co-driver-*-linux-amd64.tar.gz", "build-manifest.json"}
	}
}

func ValidateCleanup(target string, paths []string) error {
	if err := CheckForbidden(paths); err != nil {
		return err
	}
	_ = ManagedArtifacts(target)
	return nil
}

func LicenseCopied(files []string) error {
	if len(containsAll(files, "LICENSE.txt")) > 0 {
		return fmt.Errorf("%w: LICENSE.txt missing", ErrLayoutInvalid)
	}
	return nil
}

func ValidateExecutableModes(modes map[string]os.FileMode, executables []string) error {
	for _, p := range executables {
		m, ok := modes[p]
		if !ok {
			return fmt.Errorf("%w: missing mode %s", ErrLayoutInvalid, p)
		}
		if m&0o111 == 0 {
			return fmt.Errorf("%w: %s not executable", ErrLayoutInvalid, p)
		}
	}
	return nil
}

type ManifestArtifact struct {
	ID, Path, SHA256 string
	Size             int64
}

type ManifestInputs struct{ AssetsManifestSHA256, GoSumSHA256, VersionFileSHA256 string }

type Toolchain struct{ GoVersion, OS, Arch string }

type Manifest struct {
	SchemaVersion int
	Version       string
	Commit        string
	BuiltAt       string
	Targets       string
	Artifacts     []ManifestArtifact
	Inputs        ManifestInputs
	Toolchain     Toolchain
	Flags         map[string]string
	Warnings      []string
}

func NewManifest(version, commit, builtAt, targets string, artifacts []ManifestArtifact, in ManifestInputs, tc Toolchain) Manifest {
	sort.Slice(artifacts, func(i, j int) bool { return artifacts[i].Path < artifacts[j].Path })
	return Manifest{SchemaVersion: 1, Version: version, Commit: commit, BuiltAt: builtAt, Targets: targets, Artifacts: artifacts, Inputs: in, Toolchain: tc, Flags: map[string]string{}}
}

var hex64Re = regexp.MustCompile("^[0-9a-f]{64}$")

func (m Manifest) Validate() error {
	if m.SchemaVersion != 1 {
		return fmt.Errorf("%w: schemaVersion", ErrManifestInvalid)
	}
	if _, err := ParseVersion(m.Version); err != nil {
		return fmt.Errorf("%w: version", ErrManifestInvalid)
	}
	if _, err := time.Parse(time.RFC3339, m.BuiltAt); err != nil {
		return fmt.Errorf("%w: builtAt", ErrManifestInvalid)
	}
	if len(m.Artifacts) == 0 {
		return fmt.Errorf("%w: no artifacts", ErrManifestInvalid)
	}
	prev := ""
	for _, a := range m.Artifacts {
		if !hex64Re.MatchString(a.SHA256) {
			return fmt.Errorf("%w: sha256", ErrManifestInvalid)
		}
		if prev != "" && a.Path < prev {
			return fmt.Errorf("%w: unsorted", ErrManifestInvalid)
		}
		prev = a.Path
	}
	return nil
}

func BuildManifestFor(dir, version, commit, builtAt, targets string) (Manifest, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Manifest{}, err
	}
	var arts []ManifestArtifact
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "ats-co-driver") || strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, _ := e.Info()
		sum, err := FileSHA256(filepath.Join(dir, e.Name()))
		if err != nil {
			return Manifest{}, err
		}
		arts = append(arts, ManifestArtifact{ID: e.Name(), Path: e.Name(), Size: info.Size(), SHA256: sum})
	}
	m := NewManifest(version, commit, builtAt, targets, arts, ManifestInputs{}, Toolchain{})
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func (m Manifest) ManifestMap() map[string]any {
	arts := make([]map[string]any, 0, len(m.Artifacts))
	for _, a := range m.Artifacts {
		arts = append(arts, map[string]any{"id": a.ID, "path": a.Path, "size": a.Size, "sha256": a.SHA256})
	}
	return map[string]any{
		"schemaVersion": m.SchemaVersion, "version": m.Version, "commit": m.Commit, "builtAt": m.BuiltAt, "targets": m.Targets,
		"artifacts": arts,
		"inputs":    map[string]any{"assetsManifestSHA256": m.Inputs.AssetsManifestSHA256, "goSumSHA256": m.Inputs.GoSumSHA256, "versionFileSHA256": m.Inputs.VersionFileSHA256},
		"toolchain": map[string]any{"goVersion": m.Toolchain.GoVersion, "os": m.Toolchain.OS, "arch": m.Toolchain.Arch},
		"flags":     m.Flags, "warnings": m.Warnings,
	}
}

func WriteManifest(path string, m Manifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m.ManifestMap(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func ReproducibleEqual(a, b Manifest) bool {
	if a.Version != b.Version || a.Targets != b.Targets || len(a.Artifacts) != len(b.Artifacts) || a.Inputs != b.Inputs || a.Toolchain != b.Toolchain {
		return false
	}
	for i := range a.Artifacts {
		if a.Artifacts[i] != b.Artifacts[i] {
			return false
		}
	}
	return true
}

type Digest struct {
	Path   string
	SHA256 string
	Mode   os.FileMode
}

func TreeDigest(entries []Digest) string {
	sorted := append([]Digest(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	h := sha256.New()
	for _, e := range sorted {
		fmt.Fprintf(h, "%s\x00%o\x00%s\n", e.Path, e.Mode.Perm(), e.SHA256)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func DigestDirectory(root string, ignore []string) (string, error) {
	ignoreSet := map[string]bool{}
	for _, p := range ignore {
		ignoreSet[filepath.ToSlash(p)] = true
	}
	var entries []Digest
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if ignoreSet[rel] {
			return nil
		}
		sum, err := FileSHA256(p)
		if err != nil {
			return err
		}
		entries = append(entries, Digest{Path: rel, SHA256: sum, Mode: info.Mode()})
		return nil
	})
	if err != nil {
		return "", err
	}
	return TreeDigest(entries), nil
}

func DigestPathsConcurrently(paths []string, workers int) (string, error) {
	if workers < 1 {
		workers = 1
	}
	results := make([]Digest, len(paths))
	sem := make(chan struct{}, workers)
	errCh := make(chan error, len(paths))
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func(i int, p string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			sum, err := FileSHA256(p)
			if err != nil {
				errCh <- err
				return
			}
			results[i] = Digest{Path: filepath.Base(p), SHA256: sum, Mode: 0o644}
		}(i, p)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		return "", err
	}
	return TreeDigest(results), nil
}
