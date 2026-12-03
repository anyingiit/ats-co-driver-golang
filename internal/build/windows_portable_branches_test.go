package build

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type fakeZipSink struct{ createErr, writeErr, closeErr error }

func (f fakeZipSink) CreateHeader(*zip.FileHeader) (io.Writer, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return fakeZipWriter{err: f.writeErr}, nil
}
func (f fakeZipSink) Close() error { return f.closeErr }

type fakeZipWriter struct{ err error }

func (w fakeZipWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return len(p), nil
}

func TestWindowsPortableBranches(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "b.exe")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	side := filepath.Join(tmp, "s.exe")
	_ = os.WriteFile(side, []byte("s"), 0o755)
	lic := filepath.Join(tmp, "LIC")
	_ = os.WriteFile(lic, []byte("g"), 0o644)
	assets := filepath.Join(tmp, "assets", "maplibre")
	_ = os.MkdirAll(assets, 0o755)
	_ = os.WriteFile(filepath.Join(assets, "LICENSE.txt"), []byte("ml"), 0o644)
	// default Out + missing license fallback + mapLibre licence success
	t.Chdir(tmp)
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Binary: bin, Sidecar: side, AssetsDir: filepath.Join(tmp, "assets")}); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	// mkdir failure via out under file blocker
	blocker := filepath.Join(tmp, "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o644)
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(blocker, "out"), Binary: bin, Sidecar: side}); err == nil {
		t.Fatal("mkdir failure")
	}
	// zip create failure
	oldCreate := osCreate
	osCreate = func(string) (*os.File, error) { return nil, errors.New("create") }
	defer func() { osCreate = oldCreate }()
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(tmp, "o2"), Binary: bin, Sidecar: side, LicensePath: lic}); err == nil {
		t.Fatal("zip create failure")
	}
	osCreate = oldCreate
	// fake sink branches
	oldSink := newZipSink
	hf := []struct {
		name string
		data []byte
		mode os.FileMode
	}{{name: "h", data: []byte("h"), mode: 0o644}}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{createErr: errors.New("header")} }
	if err := writePortableZip(filepath.Join(tmp, "a.zip"), hf); err == nil {
		t.Fatal("header failure")
	}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{writeErr: errors.New("write")} }
	files := []struct {
		name string
		data []byte
		mode os.FileMode
	}{{name: "x", data: []byte("x"), mode: 0o644}}
	if err := writePortableZip(filepath.Join(tmp, "b.zip"), files); err == nil {
		t.Fatal("write failure")
	}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{closeErr: errors.New("close")} }
	if err := writePortableZip(filepath.Join(tmp, "c.zip"), nil); err == nil {
		t.Fatal("close failure")
	}
	newZipSink = oldSink
}
