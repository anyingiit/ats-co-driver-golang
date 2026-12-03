package persistence

// P6-W1b-5 white-box coverage tests: legacy encoder branches, atomic write
// helpers, favourites/job-window variants. Added tests only; existing cases
// untouched (task-206).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestW1b5LegacyJSONEncoderAllTypes(t *testing.T) {
	// writeLegacyValue: every scalar/container arm plus the default arm that
	// marshals unknown types and the marshal-error fallback ("null").
	got := string(marshalLegacyJSON([]any{
		nil, true, false, "s", 7, int64(9), 1.5,
		[2]float64{1, 2}, []float64{3, 4}, []Favourite{{ID: "a", Name: "n"}},
		map[string]any{}, map[string]any{"k": "v"}, map[string]any{"a": 1, "b": 2},
	}))
	for _, want := range []string{"null", "true", "false", "\"s\"", "7", "9", "1.5", "[\n", "{}"} {
		if !strings.Contains(got, want) {
			t.Fatalf("encoder output %q missing %q", got, want)
		}
	}
	// default arm: struct value marshals through json.Marshal.
	if out := string(marshalLegacyJSON(struct{ A int }{A: 1})); !strings.Contains(out, "\"A\"") {
		t.Fatalf("struct default arm = %q", out)
	}
	// default arm error fallback: chans are unmarshalable -> null.
	if out := string(marshalLegacyJSON(make(chan int))); out != "null" {
		t.Fatalf("unmarshalable = %q", out)
	}
	// empty arrays/objects.
	if out := string(marshalLegacyJSON([]any{})); out != "[]" {
		t.Fatalf("empty array = %q", out)
	}
	if out := string(marshalLegacyJSON(map[string]any{})); out != "{}" {
		t.Fatalf("empty object = %q", out)
	}
}

func TestW1b5OrderedKeysDuplicateTemplate(t *testing.T) {
	got := orderedKeys(map[string]any{"a": 1, "b": 2, "c": 3}, []string{"b", "b", "a", "missing"})
	want := []string{"b", "a", "c"}
	if len(got) != len(want) {
		t.Fatalf("keys = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("keys = %v want %v", got, want)
		}
	}
}

func TestW1b5LegacySettingsEmptyAndNested(t *testing.T) {
	if out := string(marshalLegacySettings(map[string]any{})); out != "{}" {
		t.Fatalf("empty settings = %q", out)
	}
	// Nested map inside a nested settings object recurses (parent "").
	out := string(marshalLegacySettings(map[string]any{
		"fuel": map[string]any{
			"enabled": true,
			"extra":   map[string]any{"z": 1},
		},
		"plain": "x",
	}))
	if !strings.Contains(out, "\"extra\"") || !strings.Contains(out, "\"plain\"") {
		t.Fatalf("nested settings = %q", out)
	}
}

func TestW1b5AtomicWriteRawAndBytes(t *testing.T) {
	store := New(t.TempDir())
	// []byte arm of writeJSONAtomic delegates to the raw writer.
	if err := store.writeJSONAtomic("raw.bin", []byte("payload")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(store.DataDir(), "raw.bin"))
	if err != nil || string(b) != "payload" {
		t.Fatalf("raw write = %q err=%v", b, err)
	}
	// JSON arm appends the legacy trailing newline.
	if err := store.writeJSONAtomic("x.json", map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(store.DataDir(), "x.json"))
	if !strings.HasSuffix(string(b), "\n") || !strings.Contains(string(b), "\"a\"") {
		t.Fatalf("json write = %q", b)
	}
}

func TestW1b5LoadSettingsFallsBack(t *testing.T) {
	store := New(t.TempDir())
	if got := store.LoadSettings(); got["units"] == nil {
		t.Fatalf("defaults missing units: %v", got)
	}
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	// Valid file -> merge path.
	if err := os.WriteFile(filepath.Join(store.DataDir(), "settings.json"), []byte("{\"units\":\"metric\"}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := store.LoadSettings(); got["units"] != "metric" {
		t.Fatalf("merge path = %v", got)
	}
	// Success path of SaveSettings.
	merged, err := store.SaveSettings(map[string]any{"theme": "dark"})
	if err != nil || merged["theme"] != "dark" {
		t.Fatalf("SaveSettings = %v err=%v", merged, err)
	}
	// Missing file -> defaults (covers the readJSON error arm).
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	// Corrupt file -> defaults.
	if err := os.WriteFile(filepath.Join(store.DataDir(), "settings.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := store.LoadSettings(); got["units"] == nil {
		t.Fatalf("corrupt fallback: %v", got)
	}
	// JSON null -> loaded == nil -> defaults.
	if err := os.WriteFile(filepath.Join(store.DataDir(), "settings.json"), []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := store.LoadSettings(); got["units"] == nil {
		t.Fatalf("null fallback: %v", got)
	}
}

func TestW1b5WriteErrorPaths(t *testing.T) {
	// Override the atomic-write seams to force write failures.
	oldCreate, oldWrite := createTemp, writeTemp
	defer func() { createTemp, writeTemp = oldCreate, oldWrite }()

	home := t.TempDir()
	store := New(home)
	if _, err := store.AddFavourite("ok"); err != nil {
		t.Fatal(err)
	}
	failCreate := func(dir, pattern string) (*os.File, error) { return nil, os.ErrPermission }
	createTemp = failCreate
	if _, err := store.SaveSettings(map[string]any{"units": "metric"}); err == nil {
		t.Fatal("SaveSettings write error not reported")
	}
	if _, err := store.RemoveFavourite("nope"); err == nil {
		// Removing a missing row fails before the write; still exercise.
		t.Fatal("missing favourite accepted")
	}
	list := store.Favourites()
	if len(list) != 1 {
		t.Fatalf("favourites = %v", list)
	}
	if _, err := store.RemoveFavourite(list[0].ID); err == nil {
		t.Fatal("RemoveFavourite write error not reported")
	}
	// writeTemp seam failure after a successful temp create.
	createTemp = oldCreate
	failWrite := func(f *os.File, b []byte) (int, error) { return 0, os.ErrClosed }
	writeTemp = failWrite
	if err := store.SetJobWindow("j", 1); err == nil {
		t.Fatal("SetJobWindow write error not reported")
	}
	writeTemp = oldWrite
}

func TestW1b5AddFavouriteVariants(t *testing.T) {
	store := New(t.TempDir())
	long := strings.Repeat("x", 70)
	f2, err := store.AddFavourite("Two", 1, 2) // legacy lat,lng -> {lng,lat}
	if err != nil {
		t.Fatal(err)
	}
	if f2.LngLat != [2]float64{2, 1} {
		t.Fatalf("2-coord favourite = %v", f2.LngLat)
	}
	f1, err := store.AddFavourite("One", 3)
	if err != nil {
		t.Fatal(err)
	}
	if f1.LngLat != [2]float64{3, 0} {
		t.Fatalf("1-coord favourite = %v", f1.LngLat)
	}
	f0, err := store.AddFavourite("")
	if err != nil {
		t.Fatal(err)
	}
	if f0.Name != "Favourite" || f0.LngLat != [2]float64{} {
		t.Fatalf("default favourite = %+v", f0)
	}
	fl, err := store.AddFavourite(long)
	if err != nil {
		t.Fatal(err)
	}
	if len(fl.Name) != 60 {
		t.Fatalf("long name len = %d", len(fl.Name))
	}
	if list := store.Favourites(); len(list) != 4 {
		t.Fatalf("favourites = %d", len(list))
	}
}

func TestW1b5JobWindowLookups(t *testing.T) {
	store := New(t.TempDir())
	if got := store.JobWindow("missing"); got != nil {
		t.Fatalf("missing window = %v", got)
	}
	if err := store.SetJobWindow("job-1", 42); err != nil {
		t.Fatal(err)
	}
	got := store.JobWindow("job-1")
	if got == nil || *got != 42 {
		t.Fatalf("window = %v", got)
	}
	if windows := store.JobWindows(); len(windows) != 1 {
		t.Fatalf("windows = %v", windows)
	}
	if err := store.DeleteJobWindow("job-1"); err != nil {
		t.Fatal(err)
	}
	if got := store.JobWindow("job-1"); got != nil {
		t.Fatalf("deleted window = %v", got)
	}
}
