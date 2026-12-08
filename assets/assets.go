package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"
)

//go:embed web maplibre generator-resources asset-manifest.json
var embedded embed.FS

// Entry is one sealed web/maplibre asset from assets/asset-manifest.json.
type Entry struct {
	Path     string `json:"path"`
	Category string `json:"category"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
}

type manifestDoc struct {
	Files []Entry `json:"files"`
}

var (
	manifestOnce sync.Once
	manifest     []Entry
	manifestErr  error
)

// Test seams (P4-G4b): embedded reads and fs.Sub are injected so error
// branches can be exercised without corrupting the sealed manifest.
var (
	embeddedReadFile = embedded.ReadFile
	subFS            = fs.Sub
)

// Manifest returns the embedded web+maplibre entries from the sealed manifest.
// It is filtered from assets/asset-manifest.json: only categories web and
// maplibre are part of the W8a dashboard payload.
func Manifest() ([]Entry, error) {
	manifestOnce.Do(func() {
		data, err := embeddedReadFile("asset-manifest.json")
		if err != nil {
			manifestErr = fmt.Errorf("assets: read embedded manifest: %w", err)
			return
		}
		manifest, manifestErr = parseManifest(data)
	})
	if manifestErr != nil {
		return nil, manifestErr
	}
	return append([]Entry(nil), manifest...), nil
}

// parseManifest filters and validates the sealed manifest payload.
func parseManifest(data []byte) ([]Entry, error) {
	var doc manifestDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("assets: parse embedded manifest: %w", err)
	}
	out := make([]Entry, 0, 13)
	for _, e := range doc.Files {
		if e.Category != "web" && e.Category != "maplibre" {
			continue
		}
		if !strings.HasPrefix(e.Path, "assets/") {
			return nil, fmt.Errorf("assets: manifest path %q does not start with assets/", e.Path)
		}
		out = append(out, e)
	}
	if len(out) != 13 {
		return nil, fmt.Errorf("assets: manifest has %d web/maplibre entries, want 13", len(out))
	}
	return out, nil
}

// Verify recomputes sha256/size of every embedded web/maplibre entry and
// compares it with the sealed asset manifest.
func Verify() error {
	entries, err := Manifest()
	if err != nil {
		return err
	}
	return verifyEntries(entries, embeddedReadFile)
}

func verifyEntries(entries []Entry, read func(string) ([]byte, error)) error {
	for _, e := range entries {
		rel := strings.TrimPrefix(e.Path, "assets/")
		data, err := read(rel)
		if err != nil {
			return fmt.Errorf("assets: embedded %s: %w", rel, err)
		}
		if int64(len(data)) != e.Size {
			return fmt.Errorf("assets: %s size=%d want %d", rel, len(data), e.Size)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != e.SHA256 {
			return fmt.Errorf("assets: %s sha256=%s want %s", rel, got, e.SHA256)
		}
	}
	return nil
}

// Web returns the embedded web UI files (index.html, app.js, ...).
func Web() fs.FS {
	sub, err := subFS(embedded, "web")
	if err != nil {
		panic("assets: web subfs: " + err.Error())
	}
	return sub
}

// Maplibre returns the embedded MapLibre GL runtime files.
func Maplibre() fs.FS {
	sub, err := subFS(embedded, "maplibre")
	if err != nil {
		panic("assets: maplibre subfs: " + err.Error())
	}
	return sub
}

// Resources returns the embedded generator resources (built-in sprites and
// geodata) used by the generator CLI.
func Resources() fs.FS {
	sub, err := subFS(embedded, "generator-resources")
	if err != nil {
		panic("assets: generator-resources subfs: " + err.Error())
	}
	return sub
}

// Resource reads one embedded generator resource by file name.
func Resource(name string) ([]byte, error) {
	return embedded.ReadFile("generator-resources/" + name)
}
