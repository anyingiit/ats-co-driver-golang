package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// fs/exec seams (tests inject fakes; production uses os/os-exec).
var (
	osRemoveAll  = os.RemoveAll
	osMkdirAll   = os.MkdirAll
	osWriteFile  = os.WriteFile
	osReadFile   = os.ReadFile
	osStat       = os.Stat
	osCreateTemp = os.CreateTemp
	osMkdirTemp  = os.MkdirTemp
	osReadDir    = os.ReadDir
)

// exec seams (tests inject fakes; production uses os/exec).
var (
	execLookPath = exec.LookPath
	execCommand  = exec.Command
)

// MacOptions
// MacOptions configures macOS .app/zip packaging (BS-09, P5 M1-M4).
type MacOptions struct {
	Version, Commit                                                   string
	Out, Binary                                                       string
	Icon, PluginShim, PluginSidecar, PiperDir, AssetsDir, LicensePath string
	SkipSign, NoZip                                                   bool
}

// MacResult reports produced macOS artifacts.
type MacResult struct {
	AppDir, ZipPath, ManifestPath, NoticesPath, UninstallPath, ReadmePath string
	Warnings                                                              []string
	SignedSHA, UnsignedSHA                                                string
}

func infoPlistMAC(v string) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\"><dict>\n")
	kv := [][2]string{
		{"CFBundleDevelopmentRegion", "en"}, {"CFBundleDisplayName", "ATS Co-Driver"},
		{"CFBundleExecutable", "ATS Co-Driver"}, {"CFBundleIconFile", "icon.icns"},
		{"CFBundleIdentifier", "com.maxvel.codriver"}, {"CFBundleInfoDictionaryVersion", "6.0"},
		{"CFBundleName", "ATS Co-Driver"}, {"CFBundlePackageType", "APPL"},
		{"CFBundleShortVersionString", v}, {"CFBundleVersion", v},
		{"LSApplicationCategoryType", "public.app-category.utilities"}, {"LSMinimumSystemVersion", "12.0"},
	}
	for _, p := range kv {
		fmt.Fprintf(&b, "<key>%s</key><string>%s</string>\n", p[0], p[1])
	}
	b.WriteString("<key>LSUIElement</key><false/>\n")
	b.WriteString("<key>NSHighResolutionCapable</key><true/>\n")
	fmt.Fprintf(&b, "<key>NSHumanReadableCopyright</key><string>ATS Co-Driver %s, GNU GPL v3 or later. Not affiliated with SCS Software.</string>\n", v)
	b.WriteString("</dict></plist>\n")
	return b.String()
}

func readmeMAC(v string) string {
	return "ATS Co-Driver " + v + " for macOS (Apple Silicon)\n\n" +
		"Requirements\n- macOS 12 or newer (Apple Silicon)\n- American Truck Simulator from Steam\n\n" +
		"Install\n1. Unzip ATS-Co-Driver-" + v + "-macOS.zip.\n2. Drag \"ATS Co-Driver.app\" into /Applications.\n3. Open the app; the first start builds the map from your game files.\n\n" +
		"Uninstall\nRun \"Uninstall ATS Co-Driver.command\".\n\n" +
		"Licence: GNU GPL v3 or later. Third-party notices are in THIRD-PARTY-NOTICES.txt.\nNot affiliated with SCS Software.\n"
}

func uninstallMAC(v string) string {
	return "#!/bin/sh\n# ATS Co-Driver " + v + " uninstaller (macOS).\nset -u\n" +
		"HERE=$(cd \"$(dirname \"$0\")\" && pwd)\nAPP=\"$HERE/ATS Co-Driver.app\"\n" +
		"if [ ! -d \"$APP\" ]; then APP=\"/Applications/ATS Co-Driver.app\"; fi\n" +
		"echo \"ATS Co-Driver uninstaller\"\n" +
		"if [ \"$1\" != \"--yes\" ]; then printf \"Remove ATS Co-Driver.app? [y/N] \"; read -r a; case \"$a\" in y|Y) ;; *) echo cancelled; exit 0;; esac; fi\n" +
		"rm -rf \"$APP\"\necho \"Removed $APP (user data kept).\"\n"
}

func noticesMAC(goVersion, maplibreLicense string) []byte {
	entries := []NoticeEntry{
		GoRuntimeEntry(goVersion, "Go standard library, BSD-3-Clause."),
		{Name: "github.com/Microsoft/go-winio", Version: "v0.6.2", License: "MIT", Text: "MIT licence."},
		{Name: "golang.org/x/sys", Version: "v0.10.0", License: "BSD-3-Clause", Text: "BSD-3-Clause licence."},
		{Name: "cityhash (vendored)", Version: "port", License: "MIT", Text: "CityHash, MIT licence."},
		{Name: "gdeflate (vendored)", Version: "port", License: "Apache-2.0", Text: "GDeflate, Apache-2.0 licence."},
		MapLibreEntry("5.18.0", maplibreLicense),
		{Name: "ATS Co-Driver", License: "GPL-3.0-or-later", Text: "GNU GPL v3 or later."},
	}
	out, _ := RenderNotices(entries)
	return out
}

func fileSHA(p string) string {
	b, err := osReadFile(p)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// BuildMacPackage assembles ATS Co-Driver.app, uninstaller/README, notices,
// build-manifest.json and optionally the macOS zip.
func BuildMacPackage(o MacOptions) (MacResult, error) {
	var res MacResult
	if _, err := ParseVersion(o.Version); err != nil {
		return res, err
	}
	if o.Binary == "" {
		return res, fmt.Errorf("%w: --binary required", ErrUsage)
	}
	if o.Out == "" {
		o.Out = "dist"
	}
	if o.Icon == "" {
		cand := filepath.Join(o.AssetsDir, "icon.icns")
		if _, err := osStat(cand); err == nil {
			o.Icon = cand
		}
	}
	if err := osRemoveAll(o.Out); err != nil {
		return res, err
	}
	app := filepath.Join(o.Out, "ATS Co-Driver.app")
	contents := filepath.Join(app, "Contents")
	for _, d := range []string{filepath.Join(contents, "MacOS"), filepath.Join(contents, "Resources")} {
		if err := osMkdirAll(d, 0o755); err != nil {
			return res, err
		}
	}
	binDst := filepath.Join(contents, "MacOS", "ATS Co-Driver")
	if err := copyFile(o.Binary, binDst, 0o755); err != nil {
		return res, err
	}
	osWriteFile(filepath.Join(contents, "Info.plist"), []byte(infoPlistMAC(o.Version)), 0o644)
	osWriteFile(filepath.Join(contents, "PkgInfo"), []byte(PkgInfo), 0o644)
	license := o.LicensePath
	if license == "" {
		license = "LICENSE"
	}
	if b, err := osReadFile(license); err == nil {
		osWriteFile(filepath.Join(contents, "Resources", "LICENSE.txt"), b, 0o644)
	} else {
		res.Warnings = append(res.Warnings, "LICENSE missing: "+license)
	}
	maplibreLic := "MapLibre GL JS, BSD-3-Clause."
	if b, err := osReadFile(filepath.Join(o.AssetsDir, "maplibre", "LICENSE.txt")); err == nil {
		maplibreLic = string(b)
	}
	notices := noticesMAC(runtime.Version(), maplibreLic)
	noticesDst := filepath.Join(contents, "Resources", "THIRD-PARTY-NOTICES.txt")
	osWriteFile(noticesDst, notices, 0o644)
	if o.Icon != "" {
		if err := copyFile(o.Icon, filepath.Join(contents, "Resources", "icon.icns"), 0o644); err != nil {
			res.Warnings = append(res.Warnings, "icon: "+err.Error())
		}
	} else {
		res.Warnings = append(res.Warnings, "icon.icns not provided (M1 icon gap)")
	}
	pluginDir := filepath.Join(contents, "Resources", "plugin")
	if o.PluginShim != "" || o.PluginSidecar != "" {
		osMkdirAll(pluginDir, 0o755)
		if o.PluginShim != "" {
			copyFile(o.PluginShim, filepath.Join(pluginDir, "ats_codriver.dylib"), 0o755)
		}
		if o.PluginSidecar != "" {
			copyFile(o.PluginSidecar, filepath.Join(pluginDir, "ats-codriver-sidecar"), 0o755)
		}
	}
	if o.PiperDir != "" {
		copyTree(o.PiperDir, filepath.Join(contents, "Resources", "piper"))
	}
	res.AppDir = app
	res.UninstallPath = filepath.Join(o.Out, "Uninstall ATS Co-Driver.command")
	res.ReadmePath = filepath.Join(o.Out, "README-macOS.txt")
	osWriteFile(res.UninstallPath, []byte(uninstallMAC(o.Version)), 0o755)
	osWriteFile(res.ReadmePath, []byte(readmeMAC(o.Version)), 0o644)
	res.NoticesPath = noticesDst
	if !o.SkipSign {
		if err := signMacApp(app); err != nil {
			res.Warnings = append(res.Warnings, "codesign: "+err.Error())
		} else {
			res.SignedSHA = fileSHA(binDst)
			res.UnsignedSHA = unsignedSHA(binDst)
		}
	}
	appDigest, _ := MacTreeDigestUnsigned(app)
	manifest := map[string]any{
		"schemaVersion": 1, "version": o.Version, "commit": o.Commit, "builtAt": time.Now().UTC().Format(time.RFC3339),
		"artifacts": []map[string]any{{"id": "macos-app", "path": "ATS Co-Driver.app", "treeDigestUnsigned": appDigest}, {"id": "binary", "path": "ATS Co-Driver.app/Contents/MacOS/ATS Co-Driver", "sha256": fileSHA(binDst)}},
		"notices":   fileSHA(noticesDst),
		"plugins":   map[string]any{"shim": fileSHA(filepath.Join(pluginDir, "ats_codriver.dylib")), "sidecar": fileSHA(filepath.Join(pluginDir, "ats-codriver-sidecar"))},
		"sign":      map[string]any{"signedSHA": res.SignedSHA, "unsignedSHA": res.UnsignedSHA},
	}
	res.ManifestPath = filepath.Join(o.Out, "build-manifest.json")
	b, _ := json.MarshalIndent(manifest, "", "  ")
	osWriteFile(res.ManifestPath, append(b, '\n'), 0o644)
	if !o.NoZip {
		res.ZipPath = filepath.Join(o.Out, fmt.Sprintf("ATS-Co-Driver-%s-macOS.zip", o.Version))
		if err := zipDir(o.Out, res.ZipPath, o.Version); err != nil {
			return res, err
		}
	}
	return res, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	b, err := osReadFile(src)
	if err != nil {
		return err
	}
	if err := osMkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return osWriteFile(dst, b, mode)
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if info.IsDir() {
			return osMkdirAll(t, 0o755)
		}
		return copyFile(p, t, info.Mode().Perm())
	})
}

func signMacApp(app string) error {
	if _, err := execLookPath("codesign"); err != nil {
		return err
	}
	if out, err := execCommand("codesign", "--force", "--deep", "--sign", "-", app).CombinedOutput(); err != nil {
		return fmt.Errorf("codesign: %s: %w", strings.TrimSpace(string(out)), err)
	}
	if out, err := execCommand("codesign", "--verify", "--deep", "--strict", app).CombinedOutput(); err != nil {
		return fmt.Errorf("codesign verify: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

func unsignedSHA(bin string) string {
	tmp, err := osCreateTemp("", "codriver-unsigned-*")
	if err != nil {
		return ""
	}
	name := tmp.Name()
	tmp.Close()
	defer os.Remove(name)
	if err := copyFile(bin, name, 0o755); err != nil {
		return ""
	}
	_ = execCommand("codesign", "--remove-signature", name).Run()
	return fileSHA(name)
}

func zipDir(dir, zipPath, version string) error {
	parent, err := osMkdirTemp("", "codriver-zip-")
	if err != nil {
		return err
	}
	defer osRemoveAll(parent)
	stage := filepath.Join(parent, "ATS Co-Driver "+version)
	if err := osMkdirAll(stage, 0o755); err != nil {
		return err
	}
	entries, err := osReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		src := filepath.Join(dir, e.Name())
		dst := filepath.Join(stage, e.Name())
		if e.IsDir() {
			if err := copyTree(src, dst); err != nil {
				return err
			}
		} else {
			info, ierr := e.Info()
			if ierr != nil {
				return ierr
			}
			if err := copyFile(src, dst, info.Mode().Perm()); err != nil {
				return err
			}
		}
	}
	os.Remove(zipPath)
	cmd := execCommand("ditto", "-c", "-k", "--norsrc", "--keepParent", stage, zipPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ditto: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// MacTreeDigestUnsigned digests an app tree excluding signature files (DB-04).
func MacTreeDigestUnsigned(appDir string) (string, error) {
	var entries []Digest
	err := filepath.Walk(appDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || strings.Contains(p, "_CodeSignature") {
			return nil
		}
		rel, _ := filepath.Rel(appDir, p)
		entries = append(entries, Digest{Path: filepath.ToSlash(rel), SHA256: fileSHA(p), Mode: info.Mode().Perm()})
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return TreeDigest(entries), nil
}
