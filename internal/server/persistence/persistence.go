// Package persistence implements the dashboard data files
// (settings.json, favourites.json, job-windows.json; REQ-UIAPI §2.2/§2.3/§2.10).
package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ats-co-driver/internal/protocol"
)

// Favourite is one saved map favourite (REQ-UIAPI-010..012).
type Favourite struct {
	ID        string     `json:"id"`
	CreatedAt int64      `json:"createdAt"`
	LngLat    [2]float64 `json:"lngLat"`
	Name      string     `json:"name"`
}

// Store owns the per-user data directory.
type Store struct {
	mu      sync.Mutex
	home    string
	dataDir string
	nextID  uint64
}

// New returns a Store rooted at home (CODRIVER_HOME).
func New(home string) *Store {
	return &Store{home: home, dataDir: filepath.Join(home, "data")}
}

// DataDir returns the data directory path.
func (s *Store) DataDir() string { return s.dataDir }

func (s *Store) path(name string) string { return filepath.Join(s.dataDir, name) }

// Test seams (P4-W6f-1 coverage): defaults are the os functions, so production
// behavior is unchanged; tests inject failures for the atomic-write error paths.
var (
	createTemp = os.CreateTemp
	writeTemp  = func(f *os.File, b []byte) (int, error) { return f.Write(b) }
	syncTemp   = func(f *os.File) error { return f.Sync() }
	closeTemp  = func(f *os.File) error { return f.Close() }
)

func (s *Store) readJSON(name string, out any) error {
	b, err := os.ReadFile(s.path(name))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return errors.New("empty json file")
	}
	return json.Unmarshal(b, out)
}

func (s *Store) writeJSONAtomic(name string, v any) error {
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp, err := createTemp(s.dataDir, "."+name+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := writeTemp(tmp, b); err != nil {
		_ = closeTemp(tmp)
		return err
	}
	if err := syncTemp(tmp); err != nil {
		_ = closeTemp(tmp)
		return err
	}
	if err := closeTemp(tmp); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path(name))
}

// LoadSettings reads settings.json and deep-merges it onto the defaults.
// Missing/corrupt files fall back to defaults (REQ-UIAPI-006/125).
func (s *Store) LoadSettings() map[string]any {
	var loaded map[string]any
	if err := s.readJSON("settings.json", &loaded); err != nil || loaded == nil {
		return protocol.DefaultSettings()
	}
	return protocol.MergeDeep(protocol.DefaultSettings(), loaded)
}

// SaveSettings atomically writes settings.json and returns the merged value.
func (s *Store) SaveSettings(in map[string]any) (map[string]any, error) {
	merged := protocol.MergeDeep(protocol.DefaultSettings(), in)
	if err := s.writeJSONAtomic("settings.json", merged); err != nil {
		return nil, err
	}
	return merged, nil
}

// Favourites reads the favourites list (empty when the file is missing).
func (s *Store) Favourites() []Favourite {
	var list []Favourite
	if err := s.readJSON("favourites.json", &list); err != nil {
		return []Favourite{}
	}
	if list == nil {
		return []Favourite{}
	}
	return list
}

// AddFavourite appends a favourite and returns it.
func (s *Store) AddFavourite(name string, lat, lng float64) (Favourite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.Favourites()
	s.nextID++
	f := Favourite{ID: fmt.Sprintf("%d", s.nextID), CreatedAt: nowMillis(), LngLat: [2]float64{lng, lat}, Name: name}
	list = append(list, f)
	if err := s.writeJSONAtomic("favourites.json", list); err != nil {
		return Favourite{}, err
	}
	return f, nil
}

// DeleteFavourite removes one favourite by id; reports whether it existed.
func (s *Store) DeleteFavourite(id string) (bool, error) {
	_, err := s.RemoveFavourite(id)
	return err == nil, err
}

// RemoveFavourite deletes and returns the removed favourite (legacy DELETE body).
func (s *Store) RemoveFavourite(id string) (Favourite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.Favourites()
	out := make([]Favourite, 0, len(list))
	var removed Favourite
	found := false
	for _, f := range list {
		if f.ID == id {
			found = true
			removed = f
			continue
		}
		out = append(out, f)
	}
	if !found {
		return Favourite{}, errNotFound
	}
	if err := s.writeJSONAtomic("favourites.json", out); err != nil {
		return Favourite{}, err
	}
	return removed, nil
}

// JobWindows reads the earliest-delivery map (job key -> game minute).
func (s *Store) JobWindows() map[string]int64 {
	out := map[string]int64{}
	_ = s.readJSON("job-windows.json", &out)
	return out
}

// SetJobWindow stores one earliest-delivery value.
func (s *Store) SetJobWindow(jobKey string, minute int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.JobWindows()
	w[jobKey] = minute
	return s.writeJSONAtomic("job-windows.json", w)
}

var errNotFound = errors.New("favourite not found")

func nowMillis() int64 { return time.Now().UnixMilli() }
