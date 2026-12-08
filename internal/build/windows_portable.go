package build

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

var (
	osCreate = os.Create
	// validateCmdContent is a seam over ValidateCmdContent so the defensive
	// guard below has a testable rejection path.
	validateCmdContent = ValidateCmdContent
)

// zipSink abstracts archive/zip for fault-injection tests.
type zipSink interface {
	CreateHeader(*zip.FileHeader) (io.Writer, error)
	Close() error
}

type realZipSink struct{ *zip.Writer }

func (z realZipSink) CreateHeader(h *zip.FileHeader) (io.Writer, error) {
	return z.Writer.CreateHeader(h)
}
func (z realZipSink) Close() error { return z.Writer.Close() }

var newZipSink = func(w io.Writer) zipSink { return realZipSink{zip.NewWriter(w)} }

// WinPortableOptions
// WinPortableOptions configures the user-level Windows portable ZIP (the default
// distribution; no administrator/installer required).
type WinPortableOptions struct {
	Version, Commit        string
	Out                    string
	Binary, Sidecar, Shim  string
	LicensePath, AssetsDir string
}

// WinPortableResult reports the produced portable ZIP.
type WinPortableResult struct {
	ZipPath, ManifestPath, ReadmePath string
	ZipSHA256                         string
}

// winPortableFile is one member of the portable ZIP.
type winPortableFile struct {
	name string
	data []byte
	mode os.FileMode
}

func windowsReadme(v string) string {
	return "ATS Co-Driver " + v + " (Windows x64, portable)\n\n" +
		"This is the portable, user-level build: unzip anywhere and double-click ats-co-driver.exe (or ats-co-driver.cmd). " +
		"No installer and no administrator rights are needed.\n\n" +
		"ats-co-driver.exe is a console program: a console window stays open while Co-Driver runs. " +
		"Keep the window open while you play. Closing the console window stops everything: " +
		"Co-Driver and all of its helper processes shut down.\n\n" +
		"Start American Truck Simulator before or after Co-Driver — the order does not matter.\n\n" +
		"The first run asks for the American Truck Simulator game folder and the browser opens the control page " +
		"with the dashboard. Windows may ask once to allow local-network access (private networks only).\n\n" +
		"Files: ats-co-driver.exe, ats-co-driver.cmd, plugin-sidecar.exe, plugin/ats_codriver.dll, " +
		"plugin/ats-codriver-sidecar.exe (compatibility copy), LICENSE.txt, THIRD-PARTY-NOTICES.txt, build-manifest.json.\n\n" +
		"An optional Inno Setup installer (admin, Start-menu/firewall/shortcuts) is provided separately and is not required. " +
		"Not affiliated with SCS Software.\n"
}

// readOptionalFile reads path, reporting false when the option is empty or the
// file cannot be read (an absent optional shim must not fail the portable ZIP).
func readOptionalFile(path string) ([]byte, bool) {
	if path == "" {
		return nil, false
	}
	b, err := osReadFile(path)
	if err != nil {
		return nil, false
	}
	return b, true
}

// winPortableManifest builds the portable build-manifest.json value. It records
// the console subsystem explicitly: that is the single switch by design.
func winPortableManifest(o WinPortableOptions, hasShim bool) map[string]any {
	artifacts := []map[string]any{
		{"id": "windows-binary", "path": "ats-co-driver.exe"},
		{"id": "cmd-wrapper", "path": "ats-co-driver.cmd"},
		{"id": "plugin-sidecar", "path": "plugin-sidecar.exe"},
		{"id": "plugin-sidecar-compat", "path": "plugin/ats-codriver-sidecar.exe"},
	}
	if hasShim {
		artifacts = append(artifacts, map[string]any{"id": "plugin-shim", "path": "plugin/ats_codriver.dll"})
	}
	return map[string]any{
		"schemaVersion": 1, "version": o.Version, "commit": o.Commit,
		"installMode": "portable-user", "requiresAdmin": false, "console": true,
		"builtAt":   time.Now().UTC().Format(time.RFC3339),
		"artifacts": artifacts,
	}
}

// winPortableMembers assembles the deterministic portable ZIP members.
func winPortableMembers(o WinPortableOptions, licData, notices, manifest []byte, shimData []byte, hasShim bool) ([]winPortableFile, error) {
	if err := validateCmdContent(CmdContent); err != nil {
		return nil, err
	}
	files := []winPortableFile{
		{"ats-co-driver.exe", mustRead(o.Binary), 0o755},
		{"ats-co-driver.cmd", []byte(CmdContent), 0o644},
		{"plugin-sidecar.exe", mustRead(o.Sidecar), 0o755},
		{"plugin/ats-codriver-sidecar.exe", mustRead(o.Sidecar), 0o755},
		{"LICENSE.txt", licData, 0o644},
		{"THIRD-PARTY-NOTICES.txt", notices, 0o644},
		{"README-PORTABLE.txt", []byte(windowsReadme(o.Version)), 0o644},
		{"build-manifest.json", manifest, 0o644},
	}
	if hasShim {
		files = append(files, winPortableFile{"plugin/ats_codriver.dll", shimData, 0o644})
	}
	return files, nil
}

// BuildWindowsPortable creates a deterministic portable ZIP (console exe + cmd
// wrapper + sidecar + plugin shim + licence/notices/manifest). It never needs
// elevation and is the primary Windows artifact; the Inno installer remains
// optional.
func BuildWindowsPortable(o WinPortableOptions) (WinPortableResult, error) {
	var res WinPortableResult
	if _, err := ParseVersion(o.Version); err != nil {
		return res, err
	}
	if o.Binary == "" {
		return res, fmt.Errorf("%w: --binary required", ErrUsage)
	}
	if o.Sidecar == "" {
		return res, fmt.Errorf("%w: --sidecar required", ErrUsage)
	}
	if o.Out == "" {
		o.Out = "dist/windows-portable"
	}
	if err := osMkdirAll(o.Out, 0o755); err != nil {
		return res, err
	}
	lic := o.LicensePath
	if lic == "" {
		lic = "LICENSE"
	}
	licData, err := osReadFile(lic)
	if err != nil {
		licData = []byte("ATS Co-Driver is licensed under GPL-3.0-or-later.\n")
	}
	maplibreLic := "MapLibre GL JS, BSD-3-Clause."
	if b, err := osReadFile(filepath.Join(o.AssetsDir, "maplibre", "LICENSE.txt")); err == nil {
		maplibreLic = string(b)
	}
	notices := noticesMAC(runtime.Version(), maplibreLic)
	shimData, hasShim := readOptionalFile(o.Shim)
	manifest := winPortableManifest(o, hasShim)
	mb, _ := json.MarshalIndent(manifest, "", "  ")
	mb = append(mb, '\n')
	files, err := winPortableMembers(o, licData, notices, mb, shimData, hasShim)
	if err != nil {
		return res, err
	}
	res.ZipPath = filepath.Join(o.Out, fmt.Sprintf("ATS-Co-Driver-%s-win-x64.zip", o.Version))
	if err := writePortableZip(res.ZipPath, files); err != nil {
		return res, err
	}
	h := sha256.Sum256(mustRead(res.ZipPath))
	res.ZipSHA256 = hex.EncodeToString(h[:])
	osWriteFile(res.ZipPath+".sha256", []byte(res.ZipSHA256+"  "+filepath.Base(res.ZipPath)+"\n"), 0o644)
	res.ManifestPath = filepath.Join(o.Out, "build-manifest.json")
	_ = osWriteFile(res.ManifestPath, mb, 0o644)
	res.ReadmePath = filepath.Join(o.Out, "README-PORTABLE.txt")
	_ = osWriteFile(res.ReadmePath, []byte(windowsReadme(o.Version)), 0o644)
	return res, nil
}

func mustRead(p string) []byte {
	b, _ := osReadFile(p)
	return b
}

func writePortableZip(path string, files []winPortableFile) error {
	osRemoveAll(path)
	f, err := osCreate(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := newZipSink(f)
	for _, file := range files {
		hdr := &zip.FileHeader{Name: file.name, Method: zip.Deflate}
		hdr.SetMode(file.mode)
		hdr.Modified = time.Time{}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		if _, err := w.Write(file.data); err != nil {
			return err
		}
	}
	return zw.Close()
}
