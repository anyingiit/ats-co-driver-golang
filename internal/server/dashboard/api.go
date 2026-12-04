package dashboard

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/server/persistence"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/server/suggest"
	"ats-co-driver/internal/server/telemetry"
	"ats-co-driver/internal/server/tiles"
	"ats-co-driver/internal/server/voice"
	"ats-co-driver/internal/sys"
)

// Config configures the dashboard server.
type Config struct {
	Version     string
	Home        string
	DataDir     string
	WebDir      string
	MapLibreDir string
	SpriteDir   string
	TileDir     string
	ParserDir   string
	GeoJSONPath string
	GameDocs    string
	Port        int
	TileGen     *tiles.Generator
	Voices      []string
	Clock       Clock
	// LAN is the P6 LAN discovery capability port (ADR-026); nil = host sys.
	// It replaces the direct net.Interfaces/net.ParseIP use in lanURLs (W1c).
	LAN sys.LANNetwork
	// MapData/ NavGraph carry the loaded parser world used to answer the
	// legacy dashboard endpoints (cities/search/suggest/plan).
	MapData  *mapdata.MappedData
	NavGraph *routing.NavGraph
	// Camera is the optional rear-camera HTTP API (capture endpoints). It is
	// mounted under /camera/ and /api/camera when non-nil; nil keeps the
	// feature disabled (the routes 404) so builds without the capture module
	// and tests that do not care about the camera behave exactly as before.
	Camera http.Handler
}

// Clock is an injectable clock.
type Clock interface{ Now() time.Time }

// Server is the dashboard HTTP/WS API composition.
type Server struct {
	cfg       Config
	Persist   *persistence.Store
	Tel       *telemetry.Store
	Routes    *routing.Manager
	Suggest   *suggest.Orchestrator
	Tiles     *tiles.Cache
	TileGen   *tiles.Generator
	Voice     *voice.Director
	Hub       *Hub
	world     *world
	mu        sync.Mutex
	startedAt time.Time
	port      int
	plugin    bool
	voiceSink []string
	// legacy traffic state (P5 parity): route model, suggestions and job window.
	legacy    *legacyState
	companies []Company
}

// New builds the dashboard API.
func New(cfg Config) *Server {
	if cfg.Clock == nil {
		cfg.Clock = wallClock{}
	}
	if cfg.LAN == nil {
		cfg.LAN = sys.New()
	}
	s := &Server{cfg: cfg, startedAt: cfg.Clock.Now(), Tiles: tiles.NewCache(4000), port: cfg.Port}
	if cfg.DataDir == "" && cfg.Home != "" {
		cfg.DataDir = filepath.Join(cfg.Home, "data")
	}
	s.cfg = cfg
	s.Persist = persistence.New(cfg.Home)
	s.Tel = telemetry.New()
	s.Routes = routing.New(defaultExecutor)
	s.Suggest = suggest.NewOrchestrator(suggest.ModeAsk)
	s.Voice = voice.NewDirector(voice.SinkFunc(func(text string) error {
		s.mu.Lock()
		s.voiceSink = append(s.voiceSink, text)
		s.mu.Unlock()
		return nil
	}), cfg.Clock, "device")
	s.world = buildWorld(cfg)
	for _, c := range s.world.companies {
		s.companies = append(s.companies, Company{Token: c.Token, Name: s.world.companyNameFor(c.Token)})
	}
	s.legacy = newLegacyState(s, s.world, cfg.GameDocs)
	s.Hub = NewHub(s.hello, s.handleClientMessage)
	return s
}

// SetPort records the listening port (0 before start / ephemeral resolved).
func (s *Server) SetPort(p int) {
	s.mu.Lock()
	s.port = p
	s.mu.Unlock()
}

// SetPluginConnected records plugin WebSocket connectivity (REQ-UIAPI §2.4).
func (s *Server) SetPluginConnected(v bool) {
	s.mu.Lock()
	s.plugin = v
	s.mu.Unlock()
	s.legacy.setConnected(v)
}

// PluginConnected reports the plugin connectivity observed by the bridge.
func (s *Server) PluginConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.plugin
}

func (s *Server) portValue() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.port
}

func defaultExecutor(ctx context.Context, req routing.Request) (routing.Result, error) {
	time.Sleep(2 * time.Millisecond)
	return routing.Result{Kind: req.Kind, Stops: req.Stops, Final: req.Final, Detail: map[string]any{"distance": len(req.Stops) * 1000, "duration": len(req.Stops) * 60}}, nil
}

func (s *Server) hello() map[string]any {
	s.mu.Lock()
	settings := s.Persist.LoadSettings()
	s.mu.Unlock()
	return protocol.Hello(settings, s.legacy.routeForClient(), s.legacy.suggestionForWire())
}

func (s *Server) handleClientMessage(m map[string]any) {
	typ, _ := m["type"].(string)
	if typ == "" {
		// legacy clients send {"action": "..."} (and bare {"press": ...}) without a type.
		if action, ok := m["action"].(string); ok {
			switch action {
			case "engine":
				if EngineAction != nil {
					EngineAction()
				}
			case "refuel":
				if RefuelAction != nil {
					RefuelAction()
				} else {
					s.legacy.startRefuel()
				}
			}
		}
		if key, ok := m["press"].(string); ok {
			hold := 0
			if v, ok := m["hold"].(float64); ok {
				hold = int(protocol.Clamp(v, 0, 6000))
			}
			if PluginSink != nil {
				PluginSink(key, hold)
			}
		}
		return
	}
	switch typ {
	case "press":
		key, _ := m["key"].(string)
		hold := 0
		if v, ok := m["hold"].(float64); ok {
			hold = int(protocol.Clamp(v, 0, 6000))
		}
		if PluginSink != nil {
			PluginSink(key, hold)
		}
	case "action:engine":
		if EngineAction != nil {
			EngineAction()
		}
	case "action:refuel":
		if RefuelAction != nil {
			RefuelAction()
		} else {
			s.legacy.startRefuel()
		}
	}
}

// Test seams for plugin forwarding (P4-W6; the real bridge is wired by app).
var (
	PluginSink   func(key string, holdMS int)
	EngineAction func()
	RefuelAction func()
)

// Handler returns the HTTP handler for all dashboard routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/meta", s.handleMeta)
	mux.HandleFunc("/api/connect", s.handleConnect)
	mux.HandleFunc("/api/qr.svg", s.handleQR)
	mux.HandleFunc("/api/cities", s.handleCities)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/mapdlc", s.handleMapDLC)
	mux.HandleFunc("/api/voices", s.handleVoices)
	mux.HandleFunc("/api/voice/test", s.handleVoiceTest)
	mux.HandleFunc("/api/favourites", s.handleFavourites)
	mux.HandleFunc("/api/favourites/", s.handleFavouriteByID)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/job/earliest", s.handleJobEarliest)
	mux.HandleFunc("/api/route", s.handleRoute)
	mux.HandleFunc("/api/route/", s.handleRouteSub)
	mux.HandleFunc("/api/suggestion/accept", s.handleSuggestionAccept)
	mux.HandleFunc("/api/suggestion/dismiss", s.handleSuggestionDismiss)
	mux.HandleFunc("/api/suggest", s.handleSuggest)
	mux.HandleFunc("/tiles/", s.handleTiles)
	mux.HandleFunc("/sprites", s.handleSprites)
	mux.HandleFunc("/sprites/", s.handleSprites)
	mux.HandleFunc("/ws", s.Hub.ServeHTTP)
	// Rear-view mirror camera (optional). A nil Camera keeps the default
	// http.NotFoundHandler so every camera path 404s: the feature is opt-in at
	// composition time and never changes dashboard behaviour when unset.
	camera := s.cfg.Camera
	if camera == nil {
		camera = http.NotFoundHandler()
	}
	mux.Handle("/api/camera", camera)
	mux.Handle("/api/camera/", camera)
	mux.Handle("/camera/", camera)
	static := NewStatic(StaticConfig{WebDir: s.cfg.WebDir, MaplibreDir: s.cfg.MapLibreDir, SpriteDir: s.cfg.SpriteDir})
	mux.Handle("/", static)
	return mux
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	bounds := []float64{}
	if s.world.hasBounds {
		bounds = []float64{s.world.bounds[0], s.world.bounds[1], s.world.bounds[2], s.world.bounds[3]}
	}
	apiJSON(w, http.StatusOK, map[string]any{
		"bounds":       bounds,
		"mapMPerGameM": 19.75531804889954,
		"laneM":        4.5,
	})
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"urls": s.lanURLs(), "plugin": s.PluginConnected()})
}

// lanURLs mirrors the legacy private-IPv4 discovery order (real NICs first,
// virtual adapters last, 192.168.* preferred) using the listening port.
func (s *Server) lanURLs() []string {
	type cand struct {
		addr  string
		score int
	}
	var list []cand
	ifaces, err := s.cfg.LAN.LocalIPv4s()
	if err != nil {
		return []string{}
	}
	for _, iface := range ifaces {
		if !isPrivateIPv4(iface.Addr) {
			continue
		}
		lower := strings.ToLower(iface.Name)
		virtual := strings.Contains(lower, "vethernet") || strings.Contains(lower, "virtualbox") ||
			strings.Contains(lower, "vmware") || strings.Contains(lower, "wsl") ||
			strings.Contains(lower, "hyper-v") || strings.Contains(lower, "loopback") ||
			strings.Contains(lower, "tailscale") || strings.Contains(lower, "zerotier") ||
			strings.Contains(lower, "vpn") || strings.Contains(lower, "bluetooth")
		score := 0
		if !virtual {
			score += 2
		}
		if strings.HasPrefix(iface.Addr, "192.168.") {
			score++
		}
		list = append(list, cand{addr: iface.Addr, score: score})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	port := s.portValue()
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, fmt.Sprintf("http://%s:%d", c.addr, port))
	}
	return out
}

// parseIPv4 parses a strict dotted-quad IPv4 literal (no net package needed;
// W1c keeps business packages free of the net import). Leading zeros, IPv6 and
// hostnames are rejected, matching net.ParseIP(...).To4() use sites.
func parseIPv4(addr string) ([4]byte, bool) {
	var p [4]byte
	parts := strings.Split(addr, ".")
	if len(parts) != 4 {
		return p, false
	}
	for i, part := range parts {
		if part == "" || len(part) > 3 || (len(part) > 1 && part[0] == '0') {
			return p, false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			return p, false
		}
		p[i] = byte(n)
	}
	return p, true
}

func isPrivateIPv4(addr string) bool {
	p, ok := parseIPv4(addr)
	if !ok {
		return false
	}
	return p[0] == 10 || (p[0] == 192 && p[1] == 168) || (p[0] == 172 && p[1] >= 16 && p[1] <= 31)
}

func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	target := r.URL.Query().Get("u")
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		apiError(w, http.StatusBadRequest, "invalid-target")
		return
	}
	host := u.Hostname()
	if _, ok := parseIPv4(host); !ok {
		apiError(w, http.StatusBadRequest, "invalid-target")
		return
	}
	m, err := QRMatrix([]byte(target))
	if err != nil {
		apiError(w, http.StatusBadRequest, "qr-failed")
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = io.WriteString(w, QRSVG(m))
}

func (s *Server) handleCities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	cities := s.world.cities
	if cities == nil {
		cities = []City{}
	}
	apiJSON(w, http.StatusOK, cities)
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apiJSON(w, http.StatusOK, s.Persist.LoadSettings())
	case http.MethodPut:
		var body map[string]any
		if err := apiDecode(r, &body); err != nil {
			apiError(w, http.StatusBadRequest, "invalid-json")
			return
		}
		beforeMode := strVal(s.Persist.LoadSettings()["mapDlc"])
		merged, err := s.Persist.SaveSettings(body)
		if err != nil {
			apiError(w, http.StatusInternalServerError, "write-failed")
			return
		}
		s.Hub.Broadcast(map[string]any{"type": "settings", "settings": merged})
		s.legacy.onSettingsChanged(merged)
		if strVal(merged["mapDlc"]) != beforeMode {
			// legacy applyOwnedDlcs: reload map data, tell dashboards, replan.
			s.Hub.Broadcast(map[string]any{"type": "mapdata"})
			if err := s.legacy.replan(); err != nil && err.Error() != "No position from the game yet" {
				_ = err
			}
		}
		apiJSON(w, http.StatusOK, merged)
	default:
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
	}
}

func (s *Server) handleMapDLC(w http.ResponseWriter, r *http.Request) {
	settings := s.Persist.LoadSettings()
	mode, _ := settings["mapDlc"].(string)
	if mode == "" {
		mode = "owned"
	}
	apiJSON(w, http.StatusOK, map[string]any{"owned": []string{}, "detected": false, "mode": mode})
}

func (s *Server) handleVoices(w http.ResponseWriter, r *http.Request) {
	voices := s.cfg.Voices
	if len(voices) == 0 {
		voices = DefaultVoices
	}
	apiJSON(w, http.StatusOK, voices)
}

func (s *Server) handleVoiceTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	// Legacy: ignores the body text, speaks a fixed lane-guidance sample and
	// returns an empty JSON object.
	_ = apiDecode(r, &map[string]any{})
	_, _ = s.Voice.Say("In 400 metres, keep right towards I-5 N · Burlington. Use the two right lanes.", true)
	apiJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleFavourites(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apiJSON(w, http.StatusOK, s.Persist.Favourites())
	case http.MethodPost:
		var body struct {
			Name   string     `json:"name"`
			LngLat [2]float64 `json:"lngLat"`
		}
		if err := apiDecode(r, &body); err != nil {
			apiError(w, http.StatusBadRequest, "invalid-json")
			return
		}
		_, err := s.Persist.AddFavourite(body.Name, body.LngLat[1], body.LngLat[0])
		if err != nil {
			apiError(w, http.StatusInternalServerError, "write-failed")
			return
		}
		apiJSON(w, http.StatusOK, s.Persist.Favourites())
	default:
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
	}
}

func (s *Server) handleFavouriteByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/favourites/")
	if _, err := s.Persist.RemoveFavourite(id); err != nil && !errors.Is(err, persistence.ErrNotFound) {
		apiError(w, http.StatusInternalServerError, "write-failed")
		return
	}
	apiJSON(w, http.StatusOK, s.Persist.Favourites())
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	res := []map[string]any{}
	if len(q) < 2 {
		apiJSON(w, http.StatusOK, res)
		return
	}
	// legacy: cities (map order) -> companies (map order) -> favourites unshifted.
	cities := s.world.cityOrder
	if len(cities) == 0 {
		for _, c := range s.world.searchCity {
			cities = append(cities, c)
		}
		sort.Slice(cities, func(i, j int) bool { return cities[i].Token < cities[j].Token })
	}
	for _, c := range cities {
		if strings.Contains(strings.ToLower(c.Name), q) {
			lngLat := toLngLat(c.X, c.Y)
			res = append(res, map[string]any{"kind": "city", "name": c.Name, "detail": c.State, "lngLat": lngLat})
		}
	}
	rows := s.world.companyRows
	if len(rows) == 0 {
		for _, c := range s.world.companies {
			rows = append(rows, companyRow{Token: c.Token, X: c.X, Y: c.Y})
		}
	}
	for _, c := range rows {
		if c.NodeUID != 0 && len(s.world.usableNodes) > 0 && !s.world.usableNodes[c.NodeUID] {
			continue // company in a state you don't own (legacy usableNodes filter)
		}
		name := s.world.companyNameFor(c.Token)
		city := s.world.cityName(c.CityToken)
		if strings.Contains(strings.ToLower(name), q) ||
			(city != "" && strings.Contains(strings.ToLower(name+" "+city), q)) {
			detail := city
			if detail == "" {
				detail = c.CityToken
			}
			lngLat := toLngLat(c.X, c.Y)
			res = append(res, map[string]any{"kind": "company", "name": name, "detail": detail, "lngLat": lngLat})
			if len(res) > 60 {
				break
			}
		}
	}
	for _, f := range s.Persist.Favourites() {
		if strings.Contains(strings.ToLower(f.Name), q) {
			res = append([]map[string]any{{"kind": "favourite", "name": f.Name, "detail": "Favourite", "lngLat": f.LngLat}}, res...)
		}
	}
	if len(res) > 40 {
		res = res[:40]
	}
	apiJSON(w, http.StatusOK, res)
}

// cityTokenOf resolves the city token for a company (mapdata.Company has no
// cityToken field in the Go view, so it is derived from the node's company
// record raw data when available; empty otherwise).
func cityTokenOf(w *world, c *mapdata.Company) string {
	return ""
}

func (s *Server) handleJobEarliest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	key := s.legacy.jobKey()
	if key == "" {
		apiError(w, http.StatusConflict, "No active job")
		return
	}
	var body struct {
		Earliest *float64 `json:"earliest"`
	}
	if err := apiDecode(r, &body); err != nil {
		apiError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if body.Earliest != nil {
		_ = s.Persist.SetJobWindow(key, int64(math.Round(*body.Earliest)))
	} else {
		_ = s.Persist.DeleteJobWindow(key)
	}
	apiJSON(w, http.StatusOK, map[string]any{"earliest": s.Persist.JobWindow(key)})
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apiJSON(w, http.StatusOK, s.legacy.routeForClient())
	case http.MethodPost:
		var body struct {
			LngLat []float64      `json:"lngLat"`
			Name   string         `json:"name"`
			Kind   string         `json:"kind"`
			Mode   string         `json:"mode"`
			Stops  []routing.Stop `json:"stops"`
			Final  string         `json:"final"`
		}
		if err := apiDecode(r, &body); err != nil {
			apiError(w, http.StatusBadRequest, "invalid-json")
			return
		}
		if len(body.Stops) > 0 || body.Final != "" {
			req := routing.Request{Kind: body.Kind, Stops: body.Stops, Final: body.Final}
			if req.Kind == "" {
				req.Kind = "route"
			}
			res, err := s.Routes.Submit(r.Context(), req)
			if err != nil {
				apiError(w, http.StatusInternalServerError, "route-failed")
				return
			}
			apiJSON(w, http.StatusOK, res)
			return
		}
		if len(body.LngLat) != 2 {
			apiError(w, http.StatusBadRequest, "invalid-body")
			return
		}
		dest, err := s.legacy.addDestination(body.LngLat, body.Name, body.Kind, body.Mode)
		if err != nil {
			apiError(w, http.StatusBadRequest, err.Error())
			return
		}
		_ = dest
		if err := s.legacy.replan(); err != nil {
			apiError(w, http.StatusConflict, err.Error())
			return
		}
		apiJSON(w, http.StatusOK, s.legacy.routeForClient())
	case http.MethodDelete:
		if len(s.world.graph) == 0 {
			if _, err := s.Routes.Submit(r.Context(), routing.Request{Kind: "clear"}); err != nil {
				apiError(w, http.StatusInternalServerError, "route-failed")
				return
			}
			apiJSON(w, http.StatusOK, nil)
			return
		}
		s.legacy.clearRoute(false)
		apiJSON(w, http.StatusOK, s.legacy.routeForClient())
	default:
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
	}
}

func (s *Server) handleRouteSub(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && strings.TrimPrefix(r.URL.Path, "/api/route/") == "job" {
		if err := s.legacy.routeJob(); err != nil {
			apiError(w, http.StatusNotFound, "No active job")
			return
		}
		apiJSON(w, http.StatusOK, s.legacy.routeForClient())
		return
	}
	if r.Method != http.MethodDelete {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	if len(s.world.graph) == 0 {
		if _, err := s.Routes.Submit(r.Context(), routing.Request{Kind: "clear"}); err != nil {
			apiError(w, http.StatusInternalServerError, "route-failed")
			return
		}
		apiJSON(w, http.StatusOK, nil)
		return
	}
	apiJSON(w, http.StatusOK, s.legacy.routeForClient())
}

func (s *Server) handleSuggestionAccept(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	s.legacy.acceptSuggestion()
	apiJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleSuggestionDismiss(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	s.legacy.dismissSuggestion()
	apiJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	var body struct {
		Kind string `json:"kind"`
	}
	_ = apiDecode(r, &body)
	shown, err := s.legacy.manualSuggest(body.Kind)
	if err != nil {
		apiError(w, http.StatusNotFound, "Nothing found nearby")
		return
	}
	apiJSON(w, http.StatusOK, shown)
}

func (s *Server) handleTiles(w http.ResponseWriter, r *http.Request) {
	if s.TileGen != nil {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tiles/"), "/")
		if len(parts) == 3 {
			z, err1 := strconv.Atoi(parts[0])
			x, err2 := strconv.Atoi(parts[1])
			y, err3 := strconv.Atoi(strings.TrimSuffix(parts[2], ".pbf"))
			if err1 == nil && err2 == nil && err3 == nil {
				if data, err := s.TileGen.Generate(z, x, y); err == nil && len(data) > 0 {
					sum := sha256.Sum256(data)
					etag := fmt.Sprintf("%x", sum[:8])
					w.Header().Set("Content-Type", "application/x-protobuf")
					w.Header().Set("ETag", "\""+etag+"\"")
					if r.Header.Get("If-None-Match") == "\""+etag+"\"" {
						w.WriteHeader(http.StatusNotModified)
						return
					}
					_, _ = w.Write(data)
					return
				}
			}
		}
	}
	s.Tiles.Handler(s.cfg.TileDir).ServeHTTP(w, r)
}

func (s *Server) handleSprites(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SpriteDir == "" {
		http.NotFound(w, r)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/sprites")
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		name = "sprites.json"
	}
	http.ServeFile(w, r, filepath.Join(s.cfg.SpriteDir, filepath.Base(name)))
}

// Cities returns the searchable cities (tests).
func (s *Server) Cities() []City { return s.world.cities }

// AddCity adds a city at runtime (tests).
func (s *Server) AddCity(c City) {
	s.world.cities = append(s.world.cities, c)
	if c.Token != "" {
		s.world.searchCity[c.Token] = &searchCity{Token: c.Token, Name: c.Name, State: c.Country}
	}
}

// VoiceSink returns the phrases sent through /api/voice/test.
func (s *Server) VoiceSink() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.voiceSink...)
}

// BroadcastState sends one legacy state snapshot to all dashboard clients.
// The optional argument keeps the P4 DashboardState call shape accepted.
func (s *Server) BroadcastState(_ ...protocol.DashboardState) {
	s.Hub.Broadcast(s.legacy.snapshot())
}

// IngestLegacy forwards one plugin frame to the legacy state machine
// (state/pos/route/suggestion, REQ-TEL/REQ-UIAPI).
func (s *Server) IngestLegacy(raw []byte) {
	s.legacy.ingest(raw)
}

func apiJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func apiError(w http.ResponseWriter, status int, msg string) {
	apiJSON(w, status, protocol.ErrorEnvelope{Error: msg})
}

func apiDecode(r *http.Request, out any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(out)
}

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }
