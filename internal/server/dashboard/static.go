package dashboard

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"ats-co-driver/internal/assets"
)

// StaticConfig configures the dashboard static/page handler.
// The zero value serves the embedded sealed assets and reports sprites as
// unavailable (404); P4-W8a tests use both the zero value and a temporary
// SpriteDir.
type StaticConfig struct {
	// WebFS overrides the embedded web UI files when non-nil.
	WebFS fs.FS
	// WebDir overrides the embedded web UI files when WebFS is nil.
	WebDir string
	// MaplibreFS overrides the embedded MapLibre runtime when non-nil.
	MaplibreFS fs.FS
	// MaplibreDir overrides the embedded MapLibre runtime when MaplibreFS is nil.
	MaplibreDir string
	// SpriteDir points at HOME/map/sprites (sprites*.json/png). Empty means
	// sprites are not available in this handler instance.
	SpriteDir string
}

type staticHandler struct {
	web       fs.FS
	maplibre  fs.FS
	spriteDir string
}

// NewStatic returns the W8a static/page/MapLibre/sprites handler.
// It implements the P3-PREP-WEB-01 seam used by tests/web.
func NewStatic(cfg StaticConfig) http.Handler {
	h := &staticHandler{
		web:       cfg.WebFS,
		maplibre:  cfg.MaplibreFS,
		spriteDir: cfg.SpriteDir,
	}
	if h.web == nil {
		if cfg.WebDir != "" {
			h.web = os.DirFS(cfg.WebDir)
		} else {
			h.web = assets.Web()
		}
	}
	if h.maplibre == nil {
		if cfg.MaplibreDir != "" {
			h.maplibre = os.DirFS(cfg.MaplibreDir)
		} else {
			h.maplibre = assets.Maplibre()
		}
	}
	return h
}

func (h *staticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		// P1 static handler has no 405 dispatch: non-GET/HEAD falls through to
		// the unknown/static 404 path.
		writeNotFound(w, r)
		return
	}
	decoded := r.URL.Path
	if u, err := url.PathUnescape(decoded); err == nil {
		decoded = u
	}
	if esc := r.URL.EscapedPath(); esc != "" {
		if u, err := url.PathUnescape(esc); err == nil {
			decoded = u
		}
	}
	if decoded == "" {
		decoded = "/"
	}
	if containsTraversal(decoded) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	switch {
	case decoded == "/api/meta":
		writeJSON(w, r, map[string]any{
			"bounds":       []float64{-124.24982285020772, 31.398835111237997, -109.17129061537193, 41.997786426640666},
			"mapMPerGameM": 19.75531804889954,
			"laneM":        4.5,
		})
		return
	case decoded == "/api/connect":
		writeJSON(w, r, map[string]any{"urls": []string{}, "plugin": false})
		return
	case decoded == "/":
		h.serveWeb(w, r, "index.html")
		return
	case decoded == "/connect" || decoded == "/connect/":
		h.serveWeb(w, r, "connect.html")
		return
	case decoded == "/setup" || decoded == "/setup/":
		h.serveWeb(w, r, "setup.html")
		return
	case strings.HasPrefix(decoded, "/maplibre/"):
		h.serveFS(w, r, h.maplibre, strings.TrimPrefix(decoded, "/maplibre/"))
		return
	case decoded == "/sprites.json" || decoded == "/sprites.png" ||
		decoded == "/sprites@2x.json" || decoded == "/sprites@2x.png":
		h.serveSprite(w, r, strings.TrimPrefix(decoded, "/"))
		return
	}
	h.serveWeb(w, r, strings.TrimPrefix(decoded, "/"))
}

func (h *staticHandler) serveWeb(w http.ResponseWriter, r *http.Request, name string) {
	if name == "" {
		name = "index.html"
	}
	h.serveFS(w, r, h.web, name)
}

func (h *staticHandler) serveFS(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) {
	if !validAssetName(name) {
		writeNotFound(w, r)
		return
	}
	info, err := fs.Stat(fsys, name)
	if err != nil || info.IsDir() {
		writeNotFound(w, r)
		return
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		writeNotFound(w, r)
		return
	}
	writeBytes(w, r, contentTypeFor(name), data, true)
}

func (h *staticHandler) serveSprite(w http.ResponseWriter, r *http.Request, name string) {
	if h.spriteDir == "" {
		writeNotFound(w, r)
		return
	}
	fsys := os.DirFS(h.spriteDir)
	info, err := fs.Stat(fsys, name)
	if err != nil || info.IsDir() {
		writeNotFound(w, r)
		return
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		writeNotFound(w, r)
		return
	}
	writeBytes(w, r, contentTypeFor(name), data, true)
}

func containsTraversal(p string) bool {
	if strings.ContainsRune(p, '\\') || strings.ContainsRune(p, 0) {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func validAssetName(name string) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, 0) {
		return false
	}
	if path.Clean(name) != name {
		return false
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == ".." || seg == "." {
			return false
		}
	}
	return true
}

func contentTypeFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css"
	case ".json":
		return "application/json"
	case ".webmanifest":
		return "application/manifest+json"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".txt":
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

func writeJSON(w http.ResponseWriter, r *http.Request, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", intToString(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}

func writeBytes(w http.ResponseWriter, r *http.Request, ctype string, data []byte, cache bool) {
	if ctype != "" {
		w.Header().Set("Content-Type", ctype)
	}
	if cache {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("Content-Length", intToString(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}

func writeNotFound(w http.ResponseWriter, r *http.Request) {
	body := []byte("not found")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", intToString(len(body)))
	w.WriteHeader(http.StatusNotFound)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(body)
}

func intToString(n int) string {
	// small local helper keeps imports minimal and avoids fmt in hot path.
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
