package persistence

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPersistenceWhitebox(t *testing.T) {
	home := t.TempDir()
	s := New(home)
	if s.DataDir() != filepath.Join(home, "data") {
		t.Fatal("datadir")
	}
	_ = s.writeJSONAtomic("x.json", map[string]any{"a": 1})
	if err := s.SetJobWindow("job", 5); err != nil {
		t.Fatal(err)
	}
	if s.JobWindow("job") != 5 {
		t.Fatal("jobwindow")
	}
	_ = s.DeleteJobWindow("job")
	if err := s.writeJSONAtomicRaw("legacy.json", map[string]any{"units": "imperial", "nested": map[string]any{"x": []any{1.0, "a", true, nil}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveSettings(map[string]any{"units": "imperial", "voice": map[string]any{"output": "pc"}}); err != nil {
		t.Fatal(err)
	}
	if s.LoadSettings()["units"] != "imperial" {
		t.Fatal("settings")
	}
	_ = s.Favourites()
	if _, err := s.RemoveFavourite("missing"); err == nil {
		t.Fatal("remove ok")
	}
	if _, err := s.AddFavourite("n", 1, 2); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "data", "favourites.json"), []byte("bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = s.Favourites()
	_ = s.readJSON("missing.json", &map[string]any{})
}
