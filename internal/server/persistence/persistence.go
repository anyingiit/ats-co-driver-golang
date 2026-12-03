// Package persistence implements the dashboard data files
// (settings.json, favourites.json, job-windows.json; REQ-UIAPI §2.2/§2.3/§2.10).
package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"ats-co-driver/internal/protocol"
)

// Favourite is one saved map favourite in the legacy field order
// {id, name, lngLat, createdAt} (REQ-UIAPI-010..012).
type Favourite struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	LngLat    [2]float64 `json:"lngLat"`
	CreatedAt int64      `json:"createdAt"`
}

// Store owns the per-user data directory.
type Store struct {
	mu      sync.Mutex
	home    string
	dataDir string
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

// writeJSONAtomic writes a pre-rendered payload (legacy JSON.stringify bytes).
func (s *Store) writeJSONAtomicRaw(name string, b []byte) error {
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return err
	}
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

// writeJSONAtomic marshals v with the standard indented encoder.
func (s *Store) writeJSONAtomic(name string, v any) error {
	if b, ok := v.([]byte); ok {
		return s.writeJSONAtomicRaw(name, b)
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return s.writeJSONAtomicRaw(name, append(b, '\n'))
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

// SaveSettings writes settings.json in the legacy key order and returns the merged value.
func (s *Store) SaveSettings(in map[string]any) (map[string]any, error) {
	merged := protocol.MergeDeep(s.LoadSettings(), in)
	b := marshalLegacySettings(merged)
	if err := s.writeJSONAtomicRaw("settings.json", b); err != nil {
		return nil, err
	}
	return merged, nil
}

// favouritesFile is the legacy persisted shape {list: Favourite[]}.
type favouritesFile struct {
	List []Favourite `json:"list"`
}

// Favourites reads the favourites list (empty when the file is missing).
func (s *Store) Favourites() []Favourite {
	var file favouritesFile
	if err := s.readJSON("favourites.json", &file); err != nil {
		return []Favourite{}
	}
	if file.List == nil {
		return []Favourite{}
	}
	return file.List
}

// AddFavourite appends a favourite (legacy id/createdAt = Date.now()) and returns it.
func (s *Store) AddFavourite(name string, coords ...float64) (Favourite, error) {
	var lngLat [2]float64
	if len(coords) >= 2 {
		lngLat = [2]float64{coords[1], coords[0]} // legacy callers pass lat,lng
	} else if len(coords) == 1 {
		lngLat = [2]float64{coords[0], 0}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.Favourites()
	now := nowMillis()
	// Legacy ids are Date.now() milliseconds. Two favourites added inside the same millisecond (a
	// double tap on the dashboards, or a burst from the API) would otherwise collide and the second
	// one could never be deleted; keep the numeric shape but bump past ids already in use.
	used := make(map[string]bool, len(list))
	for _, e := range list {
		used[e.ID] = true
	}
	for used[strconv.FormatInt(now, 10)] {
		now++
	}
	if name == "" {
		name = "Favourite"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	f := Favourite{ID: strconv.FormatInt(now, 10), Name: name, LngLat: lngLat, CreatedAt: now}
	list = append(list, f)
	if err := s.writeJSONAtomicRaw("favourites.json", marshalLegacyJSON(favouritesFile{List: list})); err != nil {
		return Favourite{}, err
	}
	return f, nil
}

// DeleteFavourite removes one favourite by id; reports whether it existed.
func (s *Store) DeleteFavourite(id string) (bool, error) {
	_, err := s.RemoveFavourite(id)
	return err == nil, err
}

// RemoveFavourite deletes and returns the removed favourite.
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
	if err := s.writeJSONAtomicRaw("favourites.json", marshalLegacyJSON(favouritesFile{List: out})); err != nil {
		return Favourite{}, err
	}
	return removed, nil
}

// jobWindowsFile is the legacy persisted shape {map: {jobKey: gameMinute}}.
type jobWindowsFile struct {
	Map map[string]int64 `json:"map"`
}

// JobWindows reads the earliest-delivery map (job key -> game minute).
func (s *Store) JobWindows() map[string]int64 {
	var file jobWindowsFile
	if err := s.readJSON("job-windows.json", &file); err != nil || file.Map == nil {
		return map[string]int64{}
	}
	return file.Map
}

// JobWindow returns one stored earliest delivery minute.
func (s *Store) JobWindow(key string) *int64 {
	w := s.JobWindows()
	if v, ok := w[key]; ok {
		return &v
	}
	return nil
}

// SetJobWindow stores one earliest-delivery value.
func (s *Store) SetJobWindow(jobKey string, minute int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.JobWindows()
	w[jobKey] = minute
	return s.writeJSONAtomicRaw("job-windows.json", marshalLegacyJSON(jobWindowsFile{Map: w}))
}

// DeleteJobWindow removes one stored earliest-delivery value.
func (s *Store) DeleteJobWindow(jobKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.JobWindows()
	delete(w, jobKey)
	return s.writeJSONAtomicRaw("job-windows.json", marshalLegacyJSON(jobWindowsFile{Map: w}))
}

// ErrNotFound reports a missing row (favourite/job window).
var ErrNotFound = errors.New("favourite not found")

var errNotFound = ErrNotFound

func nowMillis() int64 { return time.Now().UnixMilli() }

// ---- legacy JSON encoding ---------------------------------------------

// marshalLegacyJSON renders a value exactly like JSON.stringify(value, null, 2):
// two-space indentation and no trailing newline. Struct field order is kept.
func marshalLegacyJSON(v any) []byte {
	var buf bytes.Buffer
	writeLegacyValue(&buf, v, 0)
	return buf.Bytes()
}

func writeLegacyIndent(buf *bytes.Buffer, level int) {
	for i := 0; i < level; i++ {
		buf.WriteString("  ")
	}
}

func writeLegacyValue(buf *bytes.Buffer, v any, level int) {
	switch val := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if val {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		b, _ := json.Marshal(val)
		buf.Write(b)
	case int:
		buf.WriteString(strconv.Itoa(val))
	case int64:
		buf.WriteString(strconv.FormatInt(val, 10))
	case float64:
		writeLegacyNumber(buf, val)
	case [2]float64:
		writeLegacyArray(buf, []any{val[0], val[1]}, level, nil)
	case []float64:
		arr := make([]any, len(val))
		for i := range val {
			arr[i] = val[i]
		}
		writeLegacyArray(buf, arr, level, nil)
	case []any:
		writeLegacyArray(buf, val, level, nil)
	case []Favourite:
		arr := make([]any, len(val))
		for i := range val {
			arr[i] = val[i]
		}
		writeLegacyArray(buf, arr, level, nil)
	case map[string]any:
		writeLegacyObject(buf, val, level, nil)
	default:
		b, err := json.Marshal(val)
		if err != nil {
			buf.WriteString("null")
			return
		}
		buf.Write(b)
	}
}

func writeLegacyObject(buf *bytes.Buffer, m map[string]any, level int, order []string) {
	if len(m) == 0 {
		buf.WriteString("{}")
		return
	}
	keys := orderedKeys(m, order)
	buf.WriteString("{\n")
	for i, k := range keys {
		writeLegacyIndent(buf, level+1)
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteString(": ")
		writeLegacyValue(buf, m[k], level+1)
		if i != len(keys)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	writeLegacyIndent(buf, level)
	buf.WriteString("}")
}

func writeLegacyArray(buf *bytes.Buffer, arr []any, level int, _ any) {
	if len(arr) == 0 {
		buf.WriteString("[]")
		return
	}
	buf.WriteString("[\n")
	for i, item := range arr {
		writeLegacyIndent(buf, level+1)
		writeLegacyValue(buf, item, level+1)
		if i != len(arr)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	writeLegacyIndent(buf, level)
	buf.WriteString("]")
}

func writeLegacyNumber(buf *bytes.Buffer, f float64) {
	b, _ := json.Marshal(f)
	buf.Write(b)
}

// orderedKeys returns map keys in template order first, then the remaining keys
// sorted (legacy object spread keeps insertion order; unknown keys are appended).
func orderedKeys(m map[string]any, order []string) []string {
	keys := make([]string, 0, len(m))
	seen := map[string]bool{}
	for _, k := range order {
		if _, ok := m[k]; ok && !seen[k] {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var rest []string
	for k := range m {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(keys, rest...)
}

// settingsOrder is the legacy DEFAULT_SETTINGS key order.
var settingsOrder = []string{
	"units", "theme", "routeMode", "autoRouteJob", "suggestions", "fuel", "rest",
	"speeding", "damage", "actionPrompt", "keepAwake", "delivery", "voice",
	"mapDlc", "eta", "junction", "camera", "layouts", "telltales",
	"telltalesHideOff", "buttons",
}

var settingsNestedOrder = map[string][]string{
	"fuel":         {"enabled", "thresholdPct", "prefer"},
	"rest":         {"enabled", "thresholdMin", "prefer", "planOnRoute", "useSpareTime", "durationMin"},
	"speeding":     {"enabled", "toleranceMph"},
	"damage":       {"enabled", "thresholdPct"},
	"actionPrompt": {"enabled"},
	"delivery":     {"windowHours"},
	"voice":        {"output", "guidance", "stops", "suggestions", "rate", "volume", "pcVoice", "earlyM"},
	"eta":          {"fuelStopMin", "serviceStopMin", "pointStopMin", "lightWaitSec", "stopSignWaitSec"},
	"junction":     {"autoZoom", "leadSec", "lanes", "vibrate"},
	"camera":       {"enabled", "autoOnReverse"},
}

// marshalLegacySettings renders settings.json in the legacy DEFAULT_SETTINGS order.
func marshalLegacySettings(settings map[string]any) []byte {
	var buf bytes.Buffer
	writeLegacySettingsObject(&buf, settings, 0)
	return buf.Bytes()
}

func writeLegacySettingsObject(buf *bytes.Buffer, m map[string]any, level int) {
	if len(m) == 0 {
		buf.WriteString("{}")
		return
	}
	keys := orderedKeys(m, settingsOrder)
	buf.WriteString("{\n")
	for i, k := range keys {
		writeLegacyIndent(buf, level+1)
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteString(": ")
		if nested, ok := m[k].(map[string]any); ok {
			writeLegacySettingsNested(buf, nested, k, level+1)
		} else {
			writeLegacyValue(buf, m[k], level+1)
		}
		if i != len(keys)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	writeLegacyIndent(buf, level)
	buf.WriteString("}")
}

func writeLegacySettingsNested(buf *bytes.Buffer, m map[string]any, parent string, level int) {
	if len(m) == 0 {
		buf.WriteString("{}")
		return
	}
	order := settingsNestedOrder[parent]
	keys := orderedKeys(m, order)
	buf.WriteString("{\n")
	for i, k := range keys {
		writeLegacyIndent(buf, level+1)
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteString(": ")
		if nested, ok := m[k].(map[string]any); ok {
			writeLegacySettingsNested(buf, nested, "", level+1)
		} else {
			writeLegacyValue(buf, m[k], level+1)
		}
		if i != len(keys)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	writeLegacyIndent(buf, level)
	buf.WriteString("}")
}
