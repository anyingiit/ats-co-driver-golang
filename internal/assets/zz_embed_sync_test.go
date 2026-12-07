package assets

// Guards the duplicated web asset tree.
//
// The product embeds internal/assets/web (go:embed), but the clean-room asset
// manifest and the developer-facing copy live under <repo>/assets/web. The two
// silently diverged once: frontend fixes were applied to assets/web while the
// product kept serving the stale embedded copy, so a real bug fix appeared to do
// nothing even though the build succeeded. This test fails loudly on any drift.

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// TestEmbeddedWebAssetsMatchRepoCopy compares every embedded web asset against
// the repo-root copy of the same relative path.
func TestEmbeddedWebAssetsMatchRepoCopy(t *testing.T) {
	repoWeb := filepath.Join("..", "..", "assets", "web")
	entries, err := os.ReadDir(repoWeb)
	if err != nil {
		t.Fatalf("read repo web assets: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		t.Fatalf("no web assets found under %s", repoWeb)
	}
	for _, name := range names {
		embedded, err := fs.ReadFile(embedded, "web/"+name)
		if err != nil {
			t.Errorf("%s: not embedded (%v) — the go:embed tree is missing a shipped asset", name, err)
			continue
		}
		onDisk, err := os.ReadFile(filepath.Join(repoWeb, name))
		if err != nil {
			t.Errorf("%s: unreadable in the repo copy: %v", name, err)
			continue
		}
		if len(embedded) != len(onDisk) {
			t.Errorf("%s: embedded %d bytes, repo copy %d bytes — the copies drifted; "+
				"mirror the change into internal/assets/web", name, len(embedded), len(onDisk))
			continue
		}
		eh := sha256.Sum256(embedded)
		dh := sha256.Sum256(onDisk)
		if hex.EncodeToString(eh[:]) != hex.EncodeToString(dh[:]) {
			t.Errorf("%s: embedded and repo copies differ — mirror the change into internal/assets/web", name)
		}
	}
}

// TestEmbeddedWebAssetsAreNotStale additionally asserts the reverse direction:
// every embedded asset still exists in the repo copy, so a file deleted from the
// source tree cannot keep being served from a stale embed.
func TestEmbeddedWebAssetsAreNotStale(t *testing.T) {
	repoWeb := filepath.Join("..", "..", "assets", "web")
	err := fs.WalkDir(embedded, "web", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, relErr := filepath.Rel("web", p)
		if relErr != nil {
			return relErr
		}
		if _, statErr := os.Stat(filepath.Join(repoWeb, rel)); statErr != nil {
			t.Errorf("embedded asset web/%s has no counterpart in assets/web: %v", rel, statErr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk embedded web assets: %v", err)
	}
}
