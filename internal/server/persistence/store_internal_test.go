package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	home := t.TempDir()
	s := New(home)
	if s.DataDir() != filepath.Join(home, "data") {
		t.Fatal("data dir")
	}
	def := s.LoadSettings()
	if def == nil {
		t.Fatal("defaults")
	}
	if err := os.MkdirAll(s.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.DataDir(), "settings.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !sameSettings(s.LoadSettings(), def) {
		t.Fatal("corrupt settings should fall back")
	}
	if err := os.WriteFile(filepath.Join(s.DataDir(), "settings.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !sameSettings(s.LoadSettings(), def) {
		t.Fatal("empty settings should fall back")
	}
	merged, err := s.SaveSettings(map[string]any{"theme": "dark", "fuel": map[string]any{"enabled": true}})
	if err != nil {
		t.Fatal(err)
	}
	if merged["theme"] != "dark" {
		t.Fatalf("merged = %v", merged)
	}
	reloaded := s.LoadSettings()
	if reloaded["theme"] != "dark" {
		t.Fatalf("reloaded = %v", reloaded)
	}
	b, err := os.ReadFile(filepath.Join(s.DataDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "{\n  \"units\"") || !strings.Contains(string(b), "\"theme\": \"dark\"") {
		t.Fatalf("settings encoding = %s", b)
	}
}

func sameSettings(a, b map[string]any) bool {
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return string(ab) == string(bb)
}

func TestFavouritesLifecycle(t *testing.T) {
	s := New(t.TempDir())
	if list := s.Favourites(); list == nil || len(list) != 0 {
		t.Fatalf("empty favourites = %v", list)
	}
	f1, err := s.AddFavourite("Home", 35.0, -119.0)
	if err != nil {
		t.Fatal(err)
	}
	if f1.LngLat != [2]float64{-119, 35} || f1.CreatedAt == 0 || f1.ID == "" {
		t.Fatalf("favourite = %+v", f1)
	}
	f2, err := s.AddFavourite("", 34.0, -118.0)
	if err != nil {
		t.Fatal(err)
	}
	if f2.Name != "Favourite" || f2.ID == f1.ID {
		t.Fatalf("second = %+v", f2)
	}
	if f3, err := s.AddFavourite(strings.Repeat("x", 80), 1.0); err != nil || len(f3.Name) != 60 || f3.LngLat != [2]float64{1, 0} {
		t.Fatalf("third = %+v %v", f3, err)
	}
	if got := s.Favourites(); len(got) != 3 {
		t.Fatalf("list = %v", got)
	}
	if removed, err := s.RemoveFavourite(f1.ID); err != nil || removed.ID != f1.ID {
		t.Fatalf("remove = %+v %v", removed, err)
	}
	if deleted, err := s.DeleteFavourite(f2.ID); err != nil || !deleted {
		t.Fatalf("delete = %v %v", deleted, err)
	}
	if deleted, err := s.DeleteFavourite("missing"); !errors.Is(err, ErrNotFound) || deleted {
		t.Fatalf("missing delete = %v %v", deleted, err)
	}
	if _, err := s.RemoveFavourite("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing remove = %v", err)
	}
	if err := os.WriteFile(filepath.Join(s.DataDir(), "favourites.json"), []byte(`{"list":null}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if len(s.Favourites()) != 0 {
		t.Fatal("null list")
	}
}

func TestJobWindowsLifecycle(t *testing.T) {
	s := New(t.TempDir())
	if w := s.JobWindows(); w == nil || len(w) != 0 {
		t.Fatalf("empty windows = %v", w)
	}
	if s.JobWindow("a") != nil {
		t.Fatal("missing window")
	}
	if err := s.SetJobWindow("a", 10); err != nil {
		t.Fatal(err)
	}
	if err := s.SetJobWindow("b", 20); err != nil {
		t.Fatal(err)
	}
	if w := s.JobWindow("a"); w == nil || *w != 10 {
		t.Fatalf("window a = %v", w)
	}
	if err := s.DeleteJobWindow("a"); err != nil {
		t.Fatal(err)
	}
	if s.JobWindow("a") != nil || len(s.JobWindows()) != 1 {
		t.Fatal("delete window")
	}
	if err := os.WriteFile(filepath.Join(s.DataDir(), "job-windows.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if len(s.JobWindows()) != 0 {
		t.Fatal("corrupt windows")
	}
}

func TestAtomicWriteFailures(t *testing.T) {
	s := New(t.TempDir())
	oldCreate, oldWrite, oldSync, oldClose := createTemp, writeTemp, syncTemp, closeTemp
	t.Cleanup(func() { createTemp, writeTemp, syncTemp, closeTemp = oldCreate, oldWrite, oldSync, oldClose })
	boom := errors.New("boom")
	createTemp = func(string, string) (*os.File, error) { return nil, boom }
	if _, err := s.SaveSettings(nil); !errors.Is(err, boom) {
		t.Fatalf("create error = %v", err)
	}
	if _, err := (&Store{home: t.TempDir(), dataDir: "/proc/definitely/missing"}).SaveSettings(nil); err == nil {
		t.Fatal("mkdir error accepted")
	}
	fresh := New(t.TempDir())
	createTemp, writeTemp, syncTemp, closeTemp = oldCreate, oldWrite, oldSync, oldClose
	writeTemp = func(*os.File, []byte) (int, error) { return 0, boom }
	if _, err := fresh.SaveSettings(nil); !errors.Is(err, boom) {
		t.Fatalf("write error = %v", err)
	}
	createTemp, writeTemp, syncTemp, closeTemp = oldCreate, oldWrite, oldSync, oldClose
	syncTemp = func(*os.File) error { return boom }
	if _, err := fresh.AddFavourite("x"); !errors.Is(err, boom) {
		t.Fatalf("sync error = %v", err)
	}
	createTemp, writeTemp, syncTemp, closeTemp = oldCreate, oldWrite, oldSync, oldClose
	closeTemp = func(*os.File) error { return boom }
	if err := fresh.SetJobWindow("x", 1); !errors.Is(err, boom) {
		t.Fatalf("close error = %v", err)
	}
}

func TestLegacyJSONEncoding(t *testing.T) {
	if got := string(marshalLegacyJSON(nil)); got != "null" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(true)); got != "true" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(false)); got != "false" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(`quote"`)); got != `"quote\""` {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(int(-3))); got != "-3" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(int64(-4))); got != "-4" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(1.5)); got != "1.5" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON([2]float64{1, 2})); !strings.Contains(got, "1") || !strings.Contains(got, "2") {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON([]float64{1, 2})); !strings.Contains(got, "1") {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON([]any{})); got != "[]" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON([]Favourite{})); got != "[]" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(map[string]any{})); got != "{}" {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(struct{ A int }{1})); got != `{"A":1}` {
		t.Fatal(got)
	}
	if got := string(marshalLegacyJSON(make(chan int))); got != "null" {
		t.Fatal(got)
	}
	settings := map[string]any{
		"theme": "dark", "units": "imperial",
		"fuel":  map[string]any{"enabled": true, "prefer": "x", "nested": map[string]any{"a": 1}},
		"empty": map[string]any{},
	}
	out := string(marshalLegacySettings(settings))
	if !strings.HasPrefix(out, "{\n  \"units\"") || !strings.Contains(out, "\"enabled\": true") {
		t.Fatalf("settings = %s", out)
	}
	if got := string(marshalLegacySettings(nil)); got != "{}" {
		t.Fatal(got)
	}
	var nested bytes.Buffer
	writeLegacySettingsNested(&nested, nil, "", 0)
	if nested.String() != "{}" {
		t.Fatal(nested.String())
	}
}
