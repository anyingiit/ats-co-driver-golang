package persistence

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestDataDirAndEmptyJSON(t *testing.T) {
	store := New(t.TempDir())
	if store.DataDir() != filepath.Join(store.home, "data") {
		t.Fatalf("data dir = %q", store.DataDir())
	}
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.DataDir(), "settings.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := store.LoadSettings(); got["routeMode"] != "fastest" {
		t.Fatalf("empty settings fallback = %v", got)
	}
}

func TestWriteJSONAtomicSeamFailures(t *testing.T) {
	origCreate, origWrite, origSync, origClose := createTemp, writeTemp, syncTemp, closeTemp
	t.Cleanup(func() { createTemp, writeTemp, syncTemp, closeTemp = origCreate, origWrite, origSync, origClose })
	store := New(t.TempDir())

	createTemp = func(dir, pattern string) (*os.File, error) { return nil, errors.New("create failed") }
	if err := store.writeJSONAtomic("x.json", map[string]any{}); err == nil {
		t.Fatal("createTemp failure not propagated")
	}
	createTemp = origCreate

	writeTemp = func(f *os.File, b []byte) (int, error) { return 0, errors.New("write failed") }
	if err := store.writeJSONAtomic("x.json", map[string]any{}); err == nil {
		t.Fatal("writeTemp failure not propagated")
	}
	writeTemp = origWrite

	syncTemp = func(f *os.File) error { return errors.New("sync failed") }
	if err := store.writeJSONAtomic("x.json", map[string]any{}); err == nil {
		t.Fatal("syncTemp failure not propagated")
	}
	syncTemp = origSync

	closeTemp = func(f *os.File) error { return errors.New("close failed") }
	if err := store.writeJSONAtomic("x.json", map[string]any{}); err == nil {
		t.Fatal("closeTemp failure not propagated")
	}
	closeTemp = origClose

	if err := store.writeJSONAtomic("x.json", make(chan int)); err == nil {
		t.Fatal("marshal failure not propagated")
	}
}

func TestMkdirAllFailure(t *testing.T) {
	homeFile := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(homeFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := New(homeFile)
	if err := store.writeJSONAtomic("x.json", map[string]any{}); err == nil {
		t.Fatal("MkdirAll failure not propagated")
	}
}

func TestFavouritesNilAndDeleteBranches(t *testing.T) {
	store := New(t.TempDir())
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.DataDir(), "favourites.json"), []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := store.Favourites(); got == nil || len(got) != 0 {
		t.Fatalf("null favourites = %v", got)
	}
	first, err := store.AddFavourite("Home", 1, 2)
	if err != nil || first.ID == "" || first.CreatedAt == 0 {
		t.Fatalf("add favourite = %+v/%v", first, err)
	}
	second, err := store.AddFavourite("Work", 3, 4)
	if err != nil || second.ID == "" || second.ID == first.ID {
		t.Fatalf("second favourite = %+v/%v", second, err)
	}
	if ok, err := store.DeleteFavourite("missing"); ok || !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing = %v/%v", ok, err)
	}
	if ok, err := store.DeleteFavourite(second.ID); !ok || err != nil {
		t.Fatalf("delete existing = %v/%v", ok, err)
	}
	if got := store.Favourites(); len(got) != 1 || got[0].ID != first.ID {
		t.Fatalf("favourites after delete = %v", got)
	}
	if got := store.JobWindows(); len(got) != 0 {
		t.Fatalf("empty job windows = %v", got)
	}
	if err := store.SetJobWindow("job", 12); err != nil {
		t.Fatalf("set job window: %v", err)
	}
	if got := store.JobWindows()["job"]; got != 12 {
		t.Fatalf("job window = %v", got)
	}
}

func TestWriteFailureBranches(t *testing.T) {
	store := New(t.TempDir())
	dataDir := store.DataDir()
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "favourites.json"), []byte("[{\"id\":\"fav-9\",\"name\":\"x\",\"lat\":1,\"lng\":2}]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dataDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dataDir, 0o755) })

	if _, err := store.SaveSettings(map[string]any{"routeMode": "shortest"}); err == nil {
		t.Fatal("SaveSettings write failure not propagated")
	}
	if _, err := store.AddFavourite("Nope", 0, 0); err == nil {
		t.Fatal("AddFavourite write failure not propagated")
	}
	if ok, err := store.DeleteFavourite("fav-9"); ok || err == nil {
		t.Fatalf("DeleteFavourite write failure = %v/%v", ok, err)
	}
	if err := store.SetJobWindow("job", 1); err == nil {
		t.Fatal("SetJobWindow write failure not propagated")
	}
}

// TestFavouritesSameMillisecondKeepUniqueIDs pins the legacy Date.now() id shape while guaranteeing
// uniqueness: adding favourites back to back (possibly inside one millisecond) must never reuse an
// id, otherwise the second favourite cannot be deleted and the dashboard shows a phantom entry.
func TestFavouritesSameMillisecondKeepUniqueIDs(t *testing.T) {
	store := New(t.TempDir())
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		f, err := store.AddFavourite("F"+strconv.Itoa(i), float64(i), float64(i))
		if err != nil {
			t.Fatalf("add %d: %v", i, err)
		}
		if f.ID == "" || f.CreatedAt == 0 {
			t.Fatalf("add %d: empty id/createdAt: %+v", i, f)
		}
		if seen[f.ID] {
			t.Fatalf("add %d: duplicate favourite id %s", i, f.ID)
		}
		seen[f.ID] = true
	}
	if got := len(store.Favourites()); got != 200 {
		t.Fatalf("favourites = %d want 200", got)
	}
}

// TestFavouritesBumpPastExistingID covers the collision branch deterministically: favourites.json is
// seeded with ids for the current millisecond and the next 500 ms, so adding a favourite has to walk
// forward until it finds a free numeric id instead of reusing one.
func TestFavouritesBumpPastExistingID(t *testing.T) {
	store := New(t.TempDir())
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UnixMilli()
	var list []Favourite
	for i := int64(0); i <= 500; i++ {
		id := strconv.FormatInt(base+i, 10)
		list = append(list, Favourite{ID: id, Name: "seed-" + id, CreatedAt: base + i})
	}
	if err := os.WriteFile(filepath.Join(store.DataDir(), "favourites.json"), marshalLegacyJSON(favouritesFile{List: list}), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := store.AddFavourite("AfterSeeds", 1, 2)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	gotID, err := strconv.ParseInt(got.ID, 10, 64)
	if err != nil {
		t.Fatalf("id %q not numeric: %v", got.ID, err)
	}
	if gotID <= base+500 {
		t.Fatalf("id %d did not bump past the seeded range (last seed %d)", gotID, base+500)
	}
	for _, e := range store.Favourites() {
		if e.Name == "AfterSeeds" && e.ID != got.ID {
			t.Fatalf("stored favourite id %s != returned %s", e.ID, got.ID)
		}
	}
}
