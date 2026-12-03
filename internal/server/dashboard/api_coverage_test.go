package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/server/tiles"
)

func newCoverageServer(t *testing.T) *Server {
	t.Helper()
	return New(Config{Version: "coverage", Home: t.TempDir()})
}

func serveCoverage(t *testing.T, s *Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestAPIMethodNotAllowed(t *testing.T) {
	s := newCoverageServer(t)
	cases := []struct{ method, path string }{
		{http.MethodPost, "/api/meta"},
		{http.MethodPost, "/api/connect"},
		{http.MethodPost, "/api/qr.svg"},
		{http.MethodPost, "/api/cities"},
		{http.MethodDelete, "/api/settings"},
		{http.MethodGet, "/api/voice/test"},
		{http.MethodDelete, "/api/favourites"},
		{http.MethodPost, "/api/favourites/x"},
		{http.MethodGet, "/api/job/earliest"},
		{http.MethodPut, "/api/route"},
		{http.MethodGet, "/api/route/stop/x"},
	}
	for _, tc := range cases {
		rec := serveCoverage(t, s, tc.method, tc.path, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: code=%d want 405", tc.method, tc.path, rec.Code)
		}
	}
}

func TestAPIInvalidJSON(t *testing.T) {
	s := newCoverageServer(t)
	// legacy: /api/voice/test ignores the body; job/earliest fails with 409
	// before reading the body when there is no active job.
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodPut, "/api/settings", "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/voice/test", "{bad", http.StatusOK},
		{http.MethodPost, "/api/favourites", "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/route", "{bad", http.StatusBadRequest},
		{http.MethodPut, "/api/job/earliest", "{bad", http.StatusConflict},
		{http.MethodPut, "/api/job/earliest", "{}", http.StatusConflict},
	}
	for _, tc := range cases {
		rec := serveCoverage(t, s, tc.method, tc.path, tc.body)
		if rec.Code != tc.want {
			t.Fatalf("%s %s: code=%d want %d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestAPIQRValidation(t *testing.T) {
	s := newCoverageServer(t)
	for _, target := range []string{
		"/api/qr.svg?u=",
		"/api/qr.svg?u=not-a-url",
		"/api/qr.svg?u=" + url.QueryEscape("http://example.com/x"),
		"/api/qr.svg?u=" + url.QueryEscape("http://127.0.0.1/"+strings.Repeat("a", 64)),
	} {
		rec := serveCoverage(t, s, http.MethodGet, target, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: code=%d want 400", target, rec.Code)
		}
	}
	rec := serveCoverage(t, s, http.MethodGet, "/api/qr.svg?u="+url.QueryEscape("http://192.168.1.2:8080"), "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("valid qr: code=%d ctype=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestAPISettingsFavouritesVoice(t *testing.T) {
	s := newCoverageServer(t)
	if rec := serveCoverage(t, s, http.MethodGet, "/api/settings", ""); rec.Code != 200 {
		t.Fatalf("GET settings: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPut, "/api/settings", "{\"routeMode\":\"shortest\"}"); rec.Code != 200 {
		t.Fatalf("PUT settings: %d", rec.Code)
	}
	for _, body := range []string{"{\"text\":\"hello\"}"} {
		if rec := serveCoverage(t, s, http.MethodPost, "/api/voice/test", body); rec.Code != 200 {
			t.Fatalf("POST voice/test: %d", rec.Code)
		}
	}
	if got := s.VoiceSink(); len(got) != 1 || !strings.Contains(got[0], "keep right") {
		t.Fatalf("voice sink = %v", got)
	}
	if rec := serveCoverage(t, s, http.MethodPost, "/api/voice/test", "{\"text\":\"   \"}"); rec.Code != http.StatusOK {
		t.Fatalf("empty voice text: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPost, "/api/favourites", "{\"name\":\"Home\",\"lat\":1,\"lng\":2}"); rec.Code != 200 {
		t.Fatalf("add favourite: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPost, "/api/favourites", "{\"lat\":1,\"lng\":2}"); rec.Code != http.StatusOK {
		t.Fatalf("favourite without name: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/api/favourites", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Home") {
		t.Fatalf("GET favourites: code=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := serveCoverage(t, s, http.MethodDelete, "/api/favourites/fav-1", ""); rec.Code != http.StatusOK {
		t.Fatalf("delete favourite: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodDelete, "/api/favourites/nope", ""); rec.Code != http.StatusOK {
		t.Fatalf("delete missing favourite: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPut, "/api/job/earliest", "{\"jobKey\":\"j1\",\"minute\":10}"); rec.Code != http.StatusConflict {
		t.Fatalf("job earliest: %d", rec.Code)
	}

	if rec := serveCoverage(t, s, http.MethodGet, "/api/mapdlc", ""); rec.Code != 200 {
		t.Fatalf("mapdlc: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/api/voices", ""); rec.Code != 200 {
		t.Fatalf("voices: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/api/search?q=", ""); rec.Code != 200 {
		t.Fatalf("empty search: %d", rec.Code)
	}
}

func TestAPIWriteFailures(t *testing.T) {
	home := t.TempDir()
	dataDir := filepath.Join(home, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "favourites.json"), []byte("{\"list\":[{\"id\":\"fav-1\",\"name\":\"x\",\"lngLat\":[2,1],\"createdAt\":1}]}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dataDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dataDir, 0o755) })
	s := New(Config{Version: "coverage", Home: home})
	if rec := serveCoverage(t, s, http.MethodPut, "/api/settings", "{\"routeMode\":\"shortest\"}"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("settings write failure: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPost, "/api/favourites", "{\"name\":\"Home\",\"lat\":1,\"lng\":2}"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("favourite write failure: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodDelete, "/api/favourites/fav-1", ""); rec.Code != http.StatusInternalServerError {
		t.Fatalf("favourite delete write failure: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPut, "/api/job/earliest", "{\"jobKey\":\"j1\",\"minute\":10}"); rec.Code != http.StatusConflict {
		t.Fatalf("job window without job: %d", rec.Code)
	}
}

func TestAPIPropertiesAndSearch(t *testing.T) {
	s := newCoverageServer(t)
	if s.Persist.DataDir() != filepath.Join(s.cfg.Home, "data") {
		t.Fatalf("data dir = %q", s.Persist.DataDir())
	}
	s.AddCity(City{Token: "springfield", Name: "Springfield", Country: "US"})
	if len(s.Cities()) != 1 {
		t.Fatalf("cities = %v", s.Cities())
	}
	rec := serveCoverage(t, s, http.MethodGet, "/api/search?q=spring", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Springfield") {
		t.Fatalf("search match: code=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/api/search?q=zzz", ""); rec.Code != 200 || strings.Contains(rec.Body.String(), "springfield") {
		t.Fatalf("search miss: code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = serveCoverage(t, s, http.MethodGet, "/api/cities", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Springfield") {
		t.Fatalf("cities: code=%d body=%s", rec.Code, rec.Body.String())
	}
	s.BroadcastState(protocol.DashboardState{Type: "state"})
}

func TestRouteErrorPaths(t *testing.T) {
	s := newCoverageServer(t)
	rec := serveCoverage(t, s, http.MethodGet, "/api/route", "")
	if rec.Code != 200 {
		t.Fatalf("GET route: %d", rec.Code)
	}
	rec = serveCoverage(t, s, http.MethodPost, "/api/route", "{\"stops\":[{\"id\":\"a\"},{\"id\":\"b\"}]}")
	if rec.Code != 200 {
		t.Fatalf("POST route: %d", rec.Code)
	}
	rec = serveCoverage(t, s, http.MethodDelete, "/api/route", "")
	if rec.Code != 200 {
		t.Fatalf("DELETE route: %d", rec.Code)
	}
	rec = serveCoverage(t, s, http.MethodDelete, "/api/route/stop/x", "")
	if rec.Code != 200 {
		t.Fatalf("route sub delete: %d", rec.Code)
	}
	s.Routes.Close()
	if rec := serveCoverage(t, s, http.MethodPost, "/api/route", "{\"stops\":[{\"id\":\"a\"}]}"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("closed POST route: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodDelete, "/api/route", ""); rec.Code != http.StatusInternalServerError {
		t.Fatalf("closed DELETE route: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodDelete, "/api/route/stop/x", ""); rec.Code != http.StatusInternalServerError {
		t.Fatalf("closed route sub: %d", rec.Code)
	}
}

func TestTilesHandlerBranches(t *testing.T) {
	s := newCoverageServer(t)
	geo := filepath.Join(t.TempDir(), "map.geojson")
	if err := os.WriteFile(geo, []byte("{\"type\":\"FeatureCollection\",\"features\":[]}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.TileGen = tiles.NewGenerator(geo, tiles.DefaultPlan())
	rec := serveCoverage(t, s, http.MethodGet, "/tiles/0/0/0.pbf", "")
	if rec.Code != 200 {
		t.Fatalf("generated tile: %d", rec.Code)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	req := httptest.NewRequest(http.MethodGet, "/tiles/0/0/0.pbf", nil)
	req.Header.Set("If-None-Match", etag)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("generated tile 304: %d", rec.Code)
	}
	for _, p := range []string{"/tiles/x/0/0.pbf", "/tiles/0/0/0.txt", "/tiles/0/0.pbf"} {
		if rec := serveCoverage(t, s, http.MethodGet, p, ""); rec.Code != http.StatusNotFound {
			t.Fatalf("%s: code=%d want 404", p, rec.Code)
		}
	}
	s.TileGen = tiles.NewGenerator(filepath.Join(t.TempDir(), "missing.geojson"), tiles.DefaultPlan())
	if rec := serveCoverage(t, s, http.MethodGet, "/tiles/1/1/1.pbf", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("fallback missing tile: %d", rec.Code)
	}
	s.TileGen = nil
	if rec := serveCoverage(t, s, http.MethodGet, "/tiles/1/1/1.pbf", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("cache fallback tile: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodPost, "/tiles/1/1/1.pbf", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("cache fallback method: %d", rec.Code)
	}
}

func TestSpritesHandlerBranches(t *testing.T) {
	s := newCoverageServer(t)
	if rec := serveCoverage(t, s, http.MethodGet, "/sprites", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("sprites without dir: %d", rec.Code)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sprites.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.cfg.SpriteDir = dir
	if rec := serveCoverage(t, s, http.MethodGet, "/sprites", ""); rec.Code != 200 {
		t.Fatalf("sprites default name: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/sprites/sprites.png", ""); rec.Code != 200 {
		t.Fatalf("sprites png: %d", rec.Code)
	}
	if rec := serveCoverage(t, s, http.MethodGet, "/sprites/missing.png", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("sprites missing: %d", rec.Code)
	}
}

func TestHandleClientMessageBranches(t *testing.T) {
	s := newCoverageServer(t)
	oldSink, oldEngine, oldRefuel := PluginSink, EngineAction, RefuelAction
	t.Cleanup(func() { PluginSink, EngineAction, RefuelAction = oldSink, oldEngine, oldRefuel })
	PluginSink = nil
	EngineAction = nil
	RefuelAction = nil
	s.handleClientMessage(map[string]any{"type": "press", "key": "enter"})
	s.handleClientMessage(map[string]any{"type": "action:engine"})
	s.handleClientMessage(map[string]any{"type": "action:refuel"})
	var gotKey string
	var gotHold int
	var engine, refuel bool
	PluginSink = func(key string, hold int) { gotKey, gotHold = key, hold }
	EngineAction = func() { engine = true }
	RefuelAction = func() { refuel = true }
	s.handleClientMessage(map[string]any{"type": "press", "key": "enter", "hold": 99999.0})
	if gotKey != "enter" || gotHold != 6000 {
		t.Fatalf("press sink = %q/%d", gotKey, gotHold)
	}
	s.handleClientMessage(map[string]any{"type": "press", "key": "enter", "hold": "slow"})
	if gotHold != 0 {
		t.Fatalf("non-numeric hold = %d", gotHold)
	}
	s.handleClientMessage(map[string]any{"type": "action:engine"})
	s.handleClientMessage(map[string]any{"type": "action:refuel"})
	if !engine || !refuel {
		t.Fatalf("actions = engine:%v refuel:%v", engine, refuel)
	}
}

func TestLoadWorldFallbacks(t *testing.T) {
	// ParserDir empty: nothing to do.
	if s := New(Config{Version: "coverage", Home: t.TempDir()}); len(s.Cities()) != 0 {
		t.Fatalf("empty parser dir cities = %v", s.Cities())
	}

	// JSON-only parser dir: LoadAll fails but raw files are readable.
	dir := t.TempDir()
	cities := "[{\"token\":\"springfield\",\"name\":\"Springfield\",\"countryToken\":\"us\",\"x\":1,\"y\":2}]"
	companies := "[{\"uid\":\"0x1\",\"prefabUid\":\"0x2\",\"nodeUid\":\"0x3\",\"x\":1,\"y\":2,\"token\":\"ACME\"}]"
	if err := os.WriteFile(filepath.Join(dir, "usa-cities.json"), []byte(cities), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "usa-companies.json"), []byte(companies), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(Config{Version: "coverage", Home: t.TempDir(), ParserDir: dir})
	if len(s.Cities()) != 1 || s.Cities()[0].Token != "springfield" {
		t.Fatalf("fallback cities = %v", s.Cities())
	}
	if len(s.companies) != 1 || s.companies[0].Token != "ACME" {
		t.Fatalf("fallback companies = %v", s.companies)
	}

	// Unreadable parser dir: both loader and raw fallback fail.
	s = New(Config{Version: "coverage", Home: t.TempDir(), ParserDir: t.TempDir()})
	if len(s.Cities()) != 0 {
		t.Fatalf("missing files cities = %v", s.Cities())
	}
}

func TestDefaultExecutor(t *testing.T) {
	res, err := defaultExecutor(t.Context(), routing.Request{Kind: "route", Stops: []routing.Stop{{ID: "a"}, {ID: "b"}}})
	if err != nil {
		t.Fatalf("default executor: %v", err)
	}
	if res.Detail["distance"] != 2000 {
		t.Fatalf("default executor detail = %v", res.Detail)
	}
}

var _ = json.Marshal
