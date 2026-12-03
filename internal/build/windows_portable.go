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
// WinPortableOptions configures the user-level Windows portable ZIP (P7 default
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

func windowsReadme(v string) string {
	return "ATS Co-Driver " + v + " (Windows x64, portable)\n\n" +
		"This is the portable, user-level build: unzip anywhere and run ats-co-driver.exe. No installation or administrator rights are required for the app itself.\n\n" +
		"First run: choose the American Truck Simulator game folder. The launcher may install the game plugin; if the game is in Program Files Windows may ask for elevation (the app guides you).\n\n" +
		"Dashboard: open the address shown in your browser; Windows may ask once to allow local-network access (private networks only).\n\n" +
		"Files: ats-co-driver.exe, plugin-sidecar.exe, plugin/ats_codriver.dll, LICENSE.txt, THIRD-PARTY-NOTICES.txt, build-manifest.json.\n\n" +
		"An optional Inno Setup installer (admin, Start-menu/firewall/shortcuts) is provided separately and is not required. Not affiliated with SCS Software.\n"
}

// BuildWindowsPortable creates a deterministic portable ZIP (exe + sidecar +
// plugin shim + licence/notices/manifest). It never needs elevation and is the
// primary P7 Windows artifact; the Inno installer remains optional.
func BuildWindowsPortable(o WinPortableOptions) (WinPortableResult, error) {
	var res WinPortableResult
	if _, err := ParseVersion(o.Version); err != nil {
		return res, err
	}
	if o.Binary == "" {
		return res, fmt.Errorf("%w: --binary required", ErrUsage)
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
	manifest := map[string]any{
		"schemaVersion": 1, "version": o.Version, "commit": o.Commit,
		"installMode": "portable-user", "requiresAdmin": false,
		"builtAt":   time.Now().UTC().Format(time.RFC3339),
		"artifacts": []map[string]any{{"id": "windows-binary", "path": "ats-co-driver.exe"}, {"id": "plugin-sidecar", "path": "plugin-sidecar.exe"}},
	}
	mb, _ := json.MarshalIndent(manifest, "", "  ")
	files := []struct {
		name string
		data []byte
		mode os.FileMode
	}{
		{"ats-co-driver.exe", mustRead(o.Binary), 0o755},
		{"plugin-sidecar.exe", mustRead(o.Sidecar), 0o755},
		{"LICENSE.txt", licData, 0o644},
		{"THIRD-PARTY-NOTICES.txt", notices, 0o644},
		{"README-PORTABLE.txt", []byte(windowsReadme(o.Version)), 0o644},
		{"build-manifest.json", append(mb, '\n'), 0o644},
	}
	if o.Shim != "" {
		if b, err := osReadFile(o.Shim); err == nil {
			files = append(files, struct {
				name string
				data []byte
				mode os.FileMode
			}{"plugin/ats_codriver.dll", b, 0o644})
		}
	}
	res.ZipPath = filepath.Join(o.Out, fmt.Sprintf("ATS-Co-Driver-%s-win-x64.zip", o.Version))
	if err := writePortableZip(res.ZipPath, files); err != nil {
		return res, err
	}
	h := sha256.Sum256(mustRead(res.ZipPath))
	res.ZipSHA256 = hex.EncodeToString(h[:])
	osWriteFile(res.ZipPath+".sha256", []byte(res.ZipSHA256+"  "+filepath.Base(res.ZipPath)+"\n"), 0o644)
	res.ManifestPath = filepath.Join(o.Out, "build-manifest.json")
	_ = osWriteFile(res.ManifestPath, append(mb, '\n'), 0o644)
	res.ReadmePath = filepath.Join(o.Out, "README-PORTABLE.txt")
	_ = osWriteFile(res.ReadmePath, []byte(windowsReadme(o.Version)), 0o644)
	return res, nil
}

func mustRead(p string) []byte {
	b, _ := osReadFile(p)
	return b
}

func writePortableZip(path string, files []struct {
	name string
	data []byte
	mode os.FileMode
}) error {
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
