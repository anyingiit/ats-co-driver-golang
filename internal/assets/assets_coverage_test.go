package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
)

func resetManifest() {
	manifestOnce = sync.Once{}
	manifest = nil
	manifestErr = nil
}

func TestAssetsManifestCoverage(t *testing.T) {
	resetManifest()
	entries, err := Manifest()
	if err != nil || len(entries) != 13 {
		t.Fatalf("manifest: %d %v", len(entries), err)
	}
	// Cached second call.
	if again, err := Manifest(); err != nil || len(again) != 13 {
		t.Fatal("cached manifest")
	}
	if err := Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
	// Web/Maplibre FS.
	if _, err := fs.ReadFile(Web(), "index.html"); err != nil {
		t.Fatalf("web: %v", err)
	}
	if _, err := fs.ReadFile(Maplibre(), "maplibre-gl.js"); err != nil {
		t.Fatalf("maplibre: %v", err)
	}
	// parseManifest: invalid JSON.
	if _, err := parseManifest([]byte("{")); err == nil {
		t.Fatal("invalid json")
	}
	// bad path.
	badPath := manifestDoc{Files: []Entry{{Path: "web/x", Category: "web"}}}
	b, _ := json.Marshal(badPath)
	if _, err := parseManifest(b); err == nil || !strings.Contains(err.Error(), "assets/") {
		t.Fatalf("bad path: %v", err)
	}
	// wrong count + filtered category.
	var files []Entry
	for i := 0; i < 12; i++ {
		files = append(files, Entry{Path: "assets/web/a" + string(rune('a'+i)), Category: "web"})
	}
	files = append(files, Entry{Path: "assets/maplibre/m", Category: "maplibre"})
	files = append(files, Entry{Path: "assets/other/o", Category: "other"})
	good, _ := json.Marshal(manifestDoc{Files: files})
	if out, err := parseManifest(good); err != nil || len(out) != 13 {
		t.Fatalf("good parse: %d %v", len(out), err)
	}
	files = files[:12]
	short, _ := json.Marshal(manifestDoc{Files: files})
	if _, err := parseManifest(short); err == nil || !strings.Contains(err.Error(), "want 13") {
		t.Fatalf("short: %v", err)
	}
	// Verify manifest read error via seam.
	resetManifest()
	oldRead := embeddedReadFile
	embeddedReadFile = func(string) ([]byte, error) { return nil, errors.New("read") }
	if _, err := Manifest(); err == nil {
		t.Fatal("manifest read error")
	}
	if err := Verify(); err == nil {
		t.Fatal("verify propagates manifest error")
	}
	embeddedReadFile = oldRead
	resetManifest()
	if _, err := Manifest(); err != nil {
		t.Fatalf("manifest after reset: %v", err)
	}
}

func TestAssetsVerifyEntriesCoverage(t *testing.T) {
	data := []byte("abc")
	sum := sha256.Sum256(data)
	entry := Entry{Path: "assets/web/x", Size: 3, SHA256: hex.EncodeToString(sum[:])}
	if err := verifyEntries([]Entry{entry}, func(string) ([]byte, error) { return data, nil }); err != nil {
		t.Fatalf("verify entry: %v", err)
	}
	if err := verifyEntries([]Entry{entry}, func(string) ([]byte, error) { return nil, errors.New("read") }); err == nil {
		t.Fatal("read error")
	}
	if err := verifyEntries([]Entry{{Path: "assets/web/x", Size: 99}}, func(string) ([]byte, error) { return data, nil }); err == nil {
		t.Fatal("size mismatch")
	}
	if err := verifyEntries([]Entry{{Path: "assets/web/x", Size: 3, SHA256: "deadbeef"}}, func(string) ([]byte, error) { return data, nil }); err == nil {
		t.Fatal("sha mismatch")
	}
}

func TestAssetsSubFSErrors(t *testing.T) {
	old := subFS
	subFS = func(fs.FS, string) (fs.FS, error) { return nil, errors.New("sub") }
	defer func() { subFS = old }()
	for _, fn := range []func() fs.FS{Web, Maplibre} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			_ = fn()
		}()
	}
}
