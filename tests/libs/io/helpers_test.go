package io

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

// fixtureDir returns the sealed mini-map parser fixture directory.
func fixtureDir(t *testing.T) string {
	t.Helper()
	return libsGolden("fixtures/mini-map/parser")
}

// genDir returns the sealed mini-map generator fixture directory.
func genDir(t *testing.T) string {
	t.Helper()
	return libsGolden("fixtures/mini-map/gen")
}

// writeTempFile writes body under a fresh t.TempDir and returns the path.
func writeTempFile(t *testing.T, name string, body []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, body, 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

// copyFixtureDir copies the mini-map parser fixture into a temp directory with a
// per-file rename hook (e.g. usa- -> europe-).
func copyFixtureDir(t *testing.T, rename func(string) string) string {
	t.Helper()
	dst := t.TempDir()
	entries, err := os.ReadDir(fixtureDir(t))
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(fixtureDir(t), e.Name()))
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.Name(), err)
		}
		name := e.Name()
		if rename != nil {
			name = rename(name)
		}
		if err := os.WriteFile(filepath.Join(dst, name), body, 0o644); err != nil {
			t.Fatalf("write fixture copy %s: %v", name, err)
		}
	}
	return dst
}

// zipDir zips every file (recursively) under dir into a fresh archive path.
func zipDir(t *testing.T, dir string) string {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "data.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	err = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(filepath.Join("nested", rel)))
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
	if err != nil {
		t.Fatalf("zip walk: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return zipPath
}

// mustLibCode asserts err is a *base.LibError with code.
func mustLibCode(t *testing.T, err error, code base.LibErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected lib error %q, got nil", code)
	}
	var le *base.LibError
	if !errorsAs(err, &le) {
		t.Fatalf("expected *base.LibError, got %T: %v", err, err)
	}
	if le.Code != code {
		t.Fatalf("lib error code = %q, want %q (msg=%q)", le.Code, code, le.Message)
	}
}

// errorsAs is a tiny local alias so tests do not need the errors import in every file.
func errorsAs(err error, target **base.LibError) bool {
	var le *base.LibError
	if e, ok := err.(*base.LibError); ok {
		le = e
	} else if wrapped, ok := err.(interface{ Unwrap() error }); ok {
		if e, ok := wrapped.Unwrap().(*base.LibError); ok {
			le = e
		}
	}
	if le == nil {
		return false
	}
	*target = le
	return true
}

// loadJSONFile decodes a JSON file into out.
func loadJSONFile(t *testing.T, path string, out any) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
}

var _ = strings.Contains
var _ ioutil.FileSource

// FromDirFixture opens the sealed mini-map parser fixture directory.
func FromDirFixture(t *testing.T) ioutil.FileSource {
	t.Helper()
	return ioutil.FromDir(fixtureDir(t))
}

// ReadMapDataAll reads the mini-map fixture with the requested keys.
func ReadMapDataAll(src ioutil.FileSource, keys []string) (*mapdata.MappedData, error) {
	return mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: keys})
}

// ---- sealed golden helpers (local, to keep tests/libs independent of WIP packages) ----

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func libsGolden(rel string) string {
	return filepath.Join(repoRoot(), "assets", "golden", filepath.FromSlash(rel))
}

func loadGolden(t *testing.T, rel string, out any) {
	t.Helper()
	body, err := os.ReadFile(libsGolden(rel))
	if err != nil {
		t.Fatalf("read golden %s: %v", rel, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("decode golden %s: %v", rel, err)
	}
}

func loadGoldenBytes(t *testing.T, rel string) []byte {
	t.Helper()
	body, err := os.ReadFile(libsGolden(rel))
	if err != nil {
		t.Fatalf("read golden %s: %v", rel, err)
	}
	return body
}

func requireGoldenSealed(t *testing.T, domain string, files []string) {
	t.Helper()
	manifest := filepath.Join(repoRoot(), "assets", "golden", "MANIFEST.json")
	body, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatalf("golden manifest missing: %v", err)
	}
	var meta map[string]any
	if err := json.Unmarshal(body, &meta); err != nil || meta["$schema"] == nil {
		t.Fatalf("golden manifest invalid: %v", err)
	}
	for _, rel := range files {
		p := libsGolden(rel)
		info, err := os.Stat(p)
		if err != nil || info.Size() == 0 {
			t.Fatalf("sealed golden %s missing/empty", rel)
		}
		if strings.HasSuffix(rel, ".json") || strings.HasSuffix(rel, ".geojson") {
			b, err := os.ReadFile(p)
			if err != nil || !json.Valid(b) {
				t.Fatalf("sealed golden %s is not valid JSON", rel)
			}
		}
	}
	t.Logf("sealed golden v1 verified for domain %s: %d files", domain, len(files))
}
