// Package tiles implements the dashboard tile endpoint: sealed/synthetic PBF
// serving, ETag/304, 204 for missing tiles and a bounded cache (REQ-UIAPI-023,
// REQ-MAP; ADR-002).
package tiles

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

// Entry is a cached tile.
type Entry struct {
	Key  string
	Data []byte
	ETag string
}

// Cache is a bounded tile cache.
type Cache struct {
	mu      sync.Mutex
	max     int
	entries map[string]Entry
	order   []string
}

// NewCache returns a cache with the given maximum entry count (4000 in prod).
func NewCache(max int) *Cache {
	if max <= 0 {
		max = 4000
	}
	return &Cache{max: max, entries: map[string]Entry{}}
}

// Get returns a cached tile.
func (c *Cache) Get(key string) (Entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	return e, ok
}

// Put stores a tile, evicting the oldest entry beyond max.
func (c *Cache) Put(key string, data []byte) Entry {
	sum := sha256.Sum256(data)
	e := Entry{Key: key, Data: data, ETag: hex.EncodeToString(sum[:8])}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = e
	for len(c.entries) > c.max && len(c.order) > 0 {
		old := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, old)
	}
	return e
}

// Len returns the number of cached tiles.
func (c *Cache) Len() int { c.mu.Lock(); defer c.mu.Unlock(); return len(c.entries) }

var tilePath = regexp.MustCompile(`^/tiles/([0-9]+)/([0-9]+)/([0-9]+)\.pbf$`)

// Handler serves /tiles/{z}/{x}/{y}.pbf from dir (files z-x-y.pbf).
func (c *Cache) Handler(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		m := tilePath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		key := m[1] + "/" + m[2] + "/" + m[3]
		entry, ok := c.Get(key)
		if !ok {
			file := filepath.Join(dir, m[1]+"-"+m[2]+"-"+m[3]+".pbf")
			data, err := os.ReadFile(file)
			if err != nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			entry = c.Put(key, data)
		}
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("ETag", "\""+entry.ETag+"\"")
		if r.Header.Get("If-None-Match") == "\""+entry.ETag+"\"" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(entry.Data)
	})
}
