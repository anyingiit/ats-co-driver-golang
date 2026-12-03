package dashboard

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/server/persistence"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/server/suggest"
	"ats-co-driver/internal/server/telemetry"
	"ats-co-driver/internal/server/tiles"
	"ats-co-driver/internal/server/voice"
)

// City is one searchable map city.
type City struct {
	Name    string     `json:"name"`
	Rank    float64    `json:"rank"`
	Capital float64    `json:"capital"`
	LngLat  [2]float64 `json:"lngLat"`
}

// Company is one searchable company.
type Company struct {
	Token string `json:"token,omitempty"`
	Name  string `json:"name,omitempty"`
}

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
	TileGen     *tiles.Generator
	Voices      []string
	Clock       Clock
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
	cities    []City
	companies []Company
	mu        sync.Mutex
	startedAt time.Time
	port      int
	voiceSink []string
}

// New builds the dashboard API.
func New(cfg Config) *Server {
	if cfg.Clock == nil {
		cfg.Clock = wallClock{}
	}
	s := &Server{cfg: cfg, startedAt: cfg.Clock.Now(), Tiles: tiles.NewCache(4000)}
	if cfg.DataDir == "" && cfg.Home != "" {
		cfg.DataDir = filepath.Join(cfg.Home, "data")
	}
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
	s.loadWorld()
	s.Hub = NewHub(s.hello, s.handleClientMessage)
	return s
}

func defaultExecutor(ctx context.Context, req routing.Request) (routing.Result, error) {
	time.Sleep(2 * time.Millisecond)
	return routing.Result{Kind: req.Kind, Stops: req.Stops, Final: req.Final, Detail: map[string]any{"distance": len(req.Stops) * 1000, "duration": len(req.Stops) * 60}}, nil
}

func (s *Server) loadWorld() {
	if s.cfg.ParserDir != "" {
		if b, err := os.ReadFile(filepath.Join(s.cfg.ParserDir, "usa-cities.json")); err == nil {
			var raw []map[string]any
			if json.Unmarshal(b, &raw) == nil {
				for _, c := range raw {
					city := City{}
					if v, ok := c["name"].(string); ok {
						city.Name = v
					}
					if v, ok := c["rank"].(float64); ok {
						city.Rank = v
					}
					if v, ok := c["capital"].(float64); ok {
						city.Capital = v
					}
					if xy, ok := c["lngLat"].([]any); ok && len(xy) == 2 {
						city.LngLat = [2]float64{xy[0].(float64), xy[1].(float64)}
					} else {
						x, _ := c["x"].(float64)
						y, _ := c["y"].(float64)
						ll := nav.ToLngLatGame(nav.GameXZ{X: x, Y: y}, nav.MapUSA)
						city.LngLat = [2]float64{ll.Lng, ll.Lat}
					}
					s.cities = append(s.cities, city)
				}
				sort.SliceStable(s.cities, func(i, j int) bool { return s.cities[i].Name < s.cities[j].Name })
				if b, err := os.ReadFile(filepath.Join(s.cfg.ParserDir, "usa-companies.json")); err == nil {
					var raw []map[string]any
					if json.Unmarshal(b, &raw) == nil {
						for _, c := range raw {
							tok, _ := c["token"].(string)
							s.companies = append(s.companies, Company{Token: tok, Name: tok})
						}
					}
				}
				return
			}
		}
	}
	if s.cfg.ParserDir != "" {
		if md, err := mapdata.LoadAll(s.cfg.ParserDir); err == nil {
			for _, c := range md.Cities {
				s.cities = append(s.cities, City{Name: c.Name})
			}
		}
	}
}

func (s *Server) hello() map[string]any {
	return protocol.Hello(s.Persist.LoadSettings(), nil, nil)
}

func (s *Server) handleClientMessage(m map[string]any) {
	typ, _ := m["type"].(string)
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
	static := NewStatic(StaticConfig{WebDir: s.cfg.WebDir, MaplibreDir: s.cfg.MapLibreDir, SpriteDir: s.cfg.SpriteDir})
	mux.Handle("/", static)
	return mux
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{
		"bounds":       metaBounds(s),
		"mapMPerGameM": 19.75531804889954,
		"laneM":        4.5,
	})
}

// PluginConnected is a test seam for /api/meta and /api/connect.
var PluginConnected bool

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	urls := []string{}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
					urls = append(urls, "http://"+ipnet.IP.String()+":"+fmt.Sprint(s.port))
					break
				}
			}
			if len(urls) > 0 {
				break
			}
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"urls": urls, "plugin": PluginConnected})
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
	if ip := net.ParseIP(host); ip == nil || ip.To4() == nil {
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
	apiJSON(w, http.StatusOK, s.cities)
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
		merged, err := s.Persist.SaveSettings(body)
		if err != nil {
			apiError(w, http.StatusInternalServerError, "write-failed")
			return
		}
		s.Hub.Broadcast(protocol.Message("settings", merged))
		apiJSON(w, http.StatusOK, merged)
	default:
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
	}
}

func (s *Server) handleMapDLC(w http.ResponseWriter, r *http.Request) {
	apiJSON(w, http.StatusOK, map[string]any{"owned": []string{}, "detected": false, "mode": "owned"})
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
	var body struct {
		Text string `json:"text"`
	}
	if err := apiDecode(r, &body); err != nil {
		apiError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		apiError(w, http.StatusBadRequest, "empty-text")
		return
	}
	_, _ = s.Voice.Say(body.Text, true)
	apiJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleFavourites(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apiJSON(w, http.StatusOK, s.Persist.Favourites())
	case http.MethodPost:
		var body struct {
			Name string  `json:"name"`
			Lat  float64 `json:"lat"`
			Lng  float64 `json:"lng"`
		}
		if err := apiDecode(r, &body); err != nil {
			apiError(w, http.StatusBadRequest, "invalid-json")
			return
		}
		if body.Name == "" {
			apiError(w, http.StatusBadRequest, "name-required")
			return
		}
		f, err := s.Persist.AddFavourite(body.Name, body.Lat, body.Lng)
		if err != nil {
			apiError(w, http.StatusInternalServerError, "write-failed")
			return
		}
		apiJSON(w, http.StatusOK, f)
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
	ok, err := s.Persist.DeleteFavourite(id)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "write-failed")
		return
	}
	if !ok {
		apiError(w, http.StatusNotFound, "not-found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	res := []map[string]any{}
	if q != "" {
		for _, c := range s.cities {
			if strings.Contains(strings.ToLower(c.Name), q) || strings.Contains(strings.ToLower(c.Token), q) {
				res = append(res, map[string]any{"type": "city", "token": c.Token, "name": c.Name})
			}
		}
	}
	apiJSON(w, http.StatusOK, res)
}

func (s *Server) handleJobEarliest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	var body struct {
		JobKey string `json:"jobKey"`
		Minute int64  `json:"minute"`
	}
	if err := apiDecode(r, &body); err != nil || body.JobKey == "" {
		apiError(w, http.StatusBadRequest, "invalid-body")
		return
	}
	if err := s.Persist.SetJobWindow(body.JobKey, body.Minute); err != nil {
		apiError(w, http.StatusInternalServerError, "write-failed")
		return
	}
	apiJSON(w, http.StatusOK, s.Persist.JobWindows())
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apiJSON(w, http.StatusOK, s.Routes.Route())
	case http.MethodPost:
		var body routing.Request
		if err := apiDecode(r, &body); err != nil {
			apiError(w, http.StatusBadRequest, "invalid-json")
			return
		}
		if body.Kind == "" {
			body.Kind = "route"
		}
		res, err := s.Routes.Submit(r.Context(), body)
		if err != nil {
			apiError(w, http.StatusInternalServerError, "route-failed")
			return
		}
		apiJSON(w, http.StatusOK, res)
	case http.MethodDelete:
		res, err := s.Routes.Submit(r.Context(), routing.Request{Kind: "clear"})
		if err != nil {
			apiError(w, http.StatusInternalServerError, "route-failed")
			return
		}
		apiJSON(w, http.StatusOK, res)
	default:
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
	}
}

func (s *Server) handleRouteSub(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		apiError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/route/stop/")
	res, err := s.Routes.Submit(r.Context(), routing.Request{Kind: "remove", Final: id})
	if err != nil {
		apiError(w, http.StatusInternalServerError, "route-failed")
		return
	}
	apiJSON(w, http.StatusOK, res)
}

func (s *Server) handleSuggestionAccept(w http.ResponseWriter, r *http.Request) {
	cur := s.Suggest.Accept()
	apiJSON(w, http.StatusOK, map[string]any{"suggestion": cur})
}

func (s *Server) handleSuggestionDismiss(w http.ResponseWriter, r *http.Request) {
	s.Suggest.Dismiss(s.cfg.Clock.Now())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	apiJSON(w, http.StatusOK, map[string]any{"suggestion": s.Suggest.Current()})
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

// AddCity adds a searchable city (tests).
func metaBounds(s *Server) []float64 {
	minLng, minLat, maxLng, maxLat := 180.0, 90.0, -180.0, -90.0
	for _, c := range s.cities {
		if c.LngLat[0] < minLng {
			minLng = c.LngLat[0]
		}
		if c.LngLat[0] > maxLng {
			maxLng = c.LngLat[0]
		}
		if c.LngLat[1] < minLat {
			minLat = c.LngLat[1]
		}
		if c.LngLat[1] > maxLat {
			maxLat = c.LngLat[1]
		}
	}
	if minLng > maxLng {
		return []float64{}
	}
	return []float64{minLng, minLat, maxLng, maxLat}
}

func (s *Server) AddCity(c City) { s.cities = append(s.cities, c) }

// Cities returns the searchable cities.
func (s *Server) Cities() []City { return s.cities }

// VoiceSink returns the phrases sent through /api/voice/test.
func (s *Server) VoiceSink() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.voiceSink...)
}

// BroadcastState sends a state snapshot to all dashboard clients.
func (s *Server) BroadcastState(st protocol.DashboardState) {
	s.Hub.Broadcast(protocol.StateMessage(st))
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
