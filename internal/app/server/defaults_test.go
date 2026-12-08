package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewDerivesSpriteDirFromHome(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "map", "sprites")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt := New(Config{Home: home})
	if rt.cfg.SpriteDir != dir {
		t.Fatalf("SpriteDir = %q, want %q", rt.cfg.SpriteDir, dir)
	}
	rec := httptest.NewRecorder()
	rt.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/sprites.json", nil))
	if rec.Code != 200 {
		t.Fatalf("/sprites.json status = %d, want 200", rec.Code)
	}
}

func TestNewKeepsExplicitSpriteDir(t *testing.T) {
	explicit := t.TempDir()
	rt := New(Config{Home: t.TempDir(), SpriteDir: explicit})
	if rt.cfg.SpriteDir != explicit {
		t.Fatalf("SpriteDir = %q, want explicit %q", rt.cfg.SpriteDir, explicit)
	}
}
