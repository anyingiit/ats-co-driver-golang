//go:build fixture

package web

import (
	"os"
	"path/filepath"
	"testing"
)

// REQ: ADR-016/BS-06, REQ-WEB-004
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBAsset_Manifest(t *testing.T) {
	m := sealedManifest(t)
	cats, _ := m["categories"].(map[string]any)
	for _, name := range []string{"web", "maplibre"} {
		if _, ok := cats[name]; !ok {
			t.Fatalf("missing category %s", name)
		}
	}
	files := manifestFiles(m)
	if len(files) < 13 {
		t.Fatalf("manifest files=%d, want >=13", len(files))
	}
	seen := 0
	for _, f := range files {
		cat, _ := f["category"].(string)
		if cat != "web" && cat != "maplibre" {
			continue
		}
		seen++
		for _, k := range []string{"path", "sha256", "size", "source", "license"} {
			if _, ok := f[k]; !ok {
				t.Fatalf("file entry missing %s: %v", k, f)
			}
		}
	}
	if seen != 13 {
		t.Fatalf("web+maplibre entries=%d, want 13", seen)
	}
}

// REQ: REQ-WEB-004
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBAsset_WebFiles(t *testing.T) {
	root := repoRoot(t)
	files := manifestFiles(sealedManifest(t))
	n := 0
	for _, f := range files {
		if cat, _ := f["category"].(string); cat != "web" {
			continue
		}
		p := filepath.Join(root, f["path"].(string))
		want := f["sha256"].(string)
		got := sha256File(t, p)
		if got != want {
			t.Fatalf("%s sha=%s want %s", p, got, want)
		}
		n++
	}
	if n != 9 {
		t.Fatalf("web files=%d, want 9", n)
	}
}

// REQ: REQ-WEB-008
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBAsset_Maplibre(t *testing.T) {
	root := repoRoot(t)
	files := manifestFiles(sealedManifest(t))
	n := 0
	for _, f := range files {
		if cat, _ := f["category"].(string); cat != "maplibre" {
			continue
		}
		p := filepath.Join(root, f["path"].(string))
		if sha256File(t, p) != f["sha256"].(string) {
			t.Fatalf("sha mismatch: %s", p)
		}
		if st, err := os.Stat(p); err != nil || st.Size() == 0 {
			t.Fatalf("empty/missing %s", p)
		}
		n++
	}
	if n != 4 {
		t.Fatalf("maplibre files=%d, want 4", n)
	}
}

// REQ: REQ-WEB-002,REQ-WEB-008
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBAsset_WidgetsContract(t *testing.T) {
	for _, rel := range []string{"assets/web/app.js", "assets/web/widgets.js", "assets/web/demo.js"} {
		st, err := os.Stat(filepath.Join(repoRoot(t), rel))
		if err != nil || st.Size() == 0 {
			t.Fatalf("missing/empty %s", rel)
		}
	}
}
