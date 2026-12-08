// Package server is the P4-W6 server composition root: config, startup phases,
// runtime lifecycle (ready line, 10 Hz snapshot ticker, graceful shutdown) and
// the dashboard HTTP/WS API (REQ-TEL/UIAPI/LAUNCH; 06-go-design/server.md).
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/server/dashboard"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/server/telemetry"
	"ats-co-driver/internal/server/tiles"
	"ats-co-driver/internal/sys"
)

// Config configures the runtime.
type Config struct {
	Version     string
	Home        string
	DataDir     string
	WebDir      string
	MapLibreDir string
	SpriteDir   string
	TileDir     string
	ParserDir   string
	GraphDir    string
	GameDocs    string
	Voices      []string
	Port        int
	PluginWS    string
	GameLogPath string
	DLCInterval time.Duration
	GeoJSONPath string
	Stat        func(string) (os.FileInfo, error)
	// System is the P6 capability layer (ADR-026); nil = sys.New() host system.
	// Listener allocation, TCP dialing and the DLC file stat go through its
	// ports (Network/FS), replacing the old ListenerFactory/Dialer/PortAllocator
	// seams and the direct os.Stat call (P6-W1c).
	System        *sys.System
	StateInterval time.Duration
	ReadyWriter   io.Writer
	Clock         dashboard.Clock
	// Camera is the optional rear-camera HTTP API (internal/server/camera).
	// nil disables the feature: the dashboard routes 404 and no capture
	// backend is ever created (privacy default).
	Camera http.Handler
}

// Runtime is one server instance.
type Runtime struct {
	cfg         Config
	system      *sys.System
	API         *dashboard.Server
	httpSrv     *http.Server
	addr        string
	mu          sync.Mutex
	started     bool
	cancel      context.CancelFunc
	bridge      *telemetry.Bridge
	wg          sync.WaitGroup
	ready       string
	dlcRebuilds int64
	dlcCancel   context.CancelFunc
	mapDataMu   sync.RWMutex
	mapData     *mapdata.MappedData
}

// New builds a Runtime without listening.
func New(cfg Config) *Runtime {
	if cfg.StateInterval <= 0 {
		cfg.StateInterval = 100 * time.Millisecond
	}
	if cfg.ReadyWriter == nil {
		cfg.ReadyWriter = os.Stdout
	}
	if cfg.System == nil {
		cfg.System = sys.New()
	}
	if cfg.GeoJSONPath == "" && cfg.Home != "" {
		candidate := filepath.Join(cfg.Home, "map", "gen", "usa-map.geojson")
		if _, err := cfg.System.Ports().FS.Stat(candidate); err == nil {
			cfg.GeoJSONPath = candidate
		}
	}
	// The launcher builds sprites under HOME/map/sprites. Deriving the default
	// here keeps `server --home` self-contained: without it /sprites 404s and
	// the map renders roads without any icons.
	if cfg.SpriteDir == "" && cfg.Home != "" {
		candidate := filepath.Join(cfg.Home, "map", "sprites")
		if info, err := cfg.System.Ports().FS.Stat(candidate); err == nil && info.IsDir() {
			cfg.SpriteDir = candidate
		}
	}
	var rt *Runtime
	var navGraph *routing.NavGraph
	if cfg.ParserDir != "" {
		if ng, err := routing.LoadNavGraph(cfg.ParserDir, cfg.GraphDir); err == nil {
			navGraph = &ng
		}
	}
	var md *mapdata.MappedData
	if cfg.ParserDir != "" {
		if loaded, err := mapdata.LoadAll(cfg.ParserDir); err == nil {
			md = loaded
		}
	}
	api := dashboard.New(dashboard.Config{
		Version: cfg.Version, Home: cfg.Home, DataDir: cfg.DataDir,
		WebDir: cfg.WebDir, MapLibreDir: cfg.MapLibreDir, SpriteDir: cfg.SpriteDir,
		TileDir: cfg.TileDir, ParserDir: cfg.ParserDir, Voices: cfg.Voices, Clock: cfg.Clock,
		GeoJSONPath: cfg.GeoJSONPath, GameDocs: cfg.GameDocs, Port: cfg.Port,
		MapData: md, NavGraph: navGraph, Camera: cfg.Camera,
	})
	if cfg.GeoJSONPath != "" {
		api.TileGen = tiles.NewGenerator(cfg.GeoJSONPath, tiles.DefaultPlan())
	}
	if navGraph != nil {
		api.Routes = routing.New(routing.NewNavExecutor(*navGraph, nav.Fastest))
	}
	rt = &Runtime{cfg: cfg, system: cfg.System, API: api, mapData: md}
	if cfg.PluginWS != "" {
		rt.bridge = telemetry.NewBridge(cfg.PluginWS)
		rt.bridge.SetNetwork(cfg.System)
	}
	return rt
}

// Handler returns the dashboard HTTP handler.
func (r *Runtime) Handler() http.Handler { return r.API.Handler() }

// Start listens on 127.0.0.1:<port> (0 = ephemeral), starts the 10 Hz snapshot
// ticker and prints the ready line (ADR-013).
func (r *Runtime) Start(ctx context.Context) error {
	if r.system == nil {
		r.system = sys.New()
	}
	// P6-W1c: listener creation and ephemeral port allocation go through the
	// internal/sys Network port (ADR-026); the old ListenerFactory and
	// PortAllocator seams are removed.
	ln, err := r.system.Ports().Network.ListenLoopback(r.cfg.Port)
	if err != nil {
		return err
	}
	r.httpSrv = &http.Server{Handler: r.Handler()}
	addr := ln.Addr().String()
	if p, ok := portOf(addr); ok {
		r.API.SetPort(p)
		r.cfg.Port = p
	}
	r.mu.Lock()
	r.addr = addr
	r.mu.Unlock()
	runCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	if r.bridge != nil {
		r.bridge.SetFrameHandler(func(raw []byte) { _ = r.FeedFrame(raw) })
		r.bridge.SetStateHandler(func(connected bool) {
			r.API.SetPluginConnected(connected)
		})
		go r.bridge.Run(runCtx)
	}
	if r.cfg.GameLogPath != "" {
		interval := r.cfg.DLCInterval
		if interval <= 0 {
			interval = 30 * time.Second
		}
		watchCtx, watchCancel := context.WithCancel(runCtx)
		r.dlcCancel = watchCancel
		// Capture the initial game-log stat before Start returns so a change
		// made immediately after startup is always observed; otherwise the
		// watcher goroutine could baseline the already-modified file and miss
		// the rebuild (flaky end-to-end DLC tests, P6-W1b-5 fix).
		ready := make(chan struct{})
		go r.watchDLC(watchCtx, interval, ready)
		<-ready
	}
	r.wg.Add(2)
	go func() {
		defer r.wg.Done()
		_ = r.httpSrv.Serve(ln)
	}()
	go func() {
		defer r.wg.Done()
		ticker := time.NewTicker(r.cfg.StateInterval)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				r.API.BroadcastState()
			}
		}
	}()
	ready := fmt.Sprintf("ready: open http://%s/", addr)
	r.mu.Lock()
	r.started = true
	r.ready = ready
	r.mu.Unlock()
	_, _ = io.WriteString(r.cfg.ReadyWriter, ready+"\n")
	return nil
}

// Addr returns host:port of the listener (or configured port before start).
func (r *Runtime) Addr() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.addr != "" {
		return r.addr
	}
	return fmt.Sprintf("127.0.0.1:%d", r.cfg.Port)
}

// ReadyLine returns the stdout ready line printed at startup.
func (r *Runtime) ReadyLine() string { r.mu.Lock(); defer r.mu.Unlock(); return r.ready }

// Started reports whether Start succeeded.
func (r *Runtime) Started() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.started }

// FeedFrame ingests one plugin telemetry frame and broadcasts a changed pos.
func (r *Runtime) FeedFrame(raw []byte) error {
	if err := r.API.Tel.Ingest(raw); err != nil {
		return err
	}
	r.API.IngestLegacy(raw)
	return nil
}

// Snapshot builds the current dashboard state.
func (r *Runtime) Snapshot() protocol.DashboardState {
	return r.API.Tel.Snapshot(r.API.Persist.LoadSettings())
}

// BroadcastStateNow sends one state snapshot immediately.
func (r *Runtime) BroadcastStateNow() {
	r.API.BroadcastState()
}

// Shutdown stops the ticker, HTTP server and closes the listener (<= ctx).
func (r *Runtime) Shutdown(ctx context.Context) error {
	if r.cancel != nil {
		r.cancel()
	}
	if r.bridge != nil {
		r.bridge.Close()
	}
	if r.dlcCancel != nil {
		r.dlcCancel()
	}
	var err error
	if r.httpSrv != nil {
		err = r.httpSrv.Shutdown(ctx)
	}
	r.wg.Wait()
	r.mu.Lock()
	r.started = false
	r.mu.Unlock()
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// SetPluginConnected updates plugin connectivity as seen by /api/meta.
func (r *Runtime) SetPluginConnected(v bool) { r.API.SetPluginConnected(v) }

// PluginWSURL returns the configured plugin WS URL.
func (r *Runtime) PluginWSURL() string { return r.cfg.PluginWS }

// Version returns the configured product version.
func (r *Runtime) Version() string { return r.cfg.Version }

// BridgeMetrics returns plugin bridge counters (nil bridge = zero values).
func (r *Runtime) BridgeMetrics() telemetry.BridgeMetrics {
	if r.bridge == nil {
		return telemetry.BridgeMetrics{}
	}
	return r.bridge.Metrics()
}

// DLCRebuilds returns the DLC hot-reload counter (REQ-MAP-028/029).
func (r *Runtime) DLCRebuilds() int64 { return atomic.LoadInt64(&r.dlcRebuilds) }

// MapData returns the latest reloaded parser data set (REQ-MAP-028/029).
func (r *Runtime) MapData() *mapdata.MappedData {
	r.mapDataMu.RLock()
	defer r.mapDataMu.RUnlock()
	return r.mapData
}

// watchDLC watches the game log for DLC changes. The baseline stat is taken
// before ready is closed so Start can return only after the watcher can observe
// subsequent changes.
func (r *Runtime) watchDLC(ctx context.Context, interval time.Duration, ready chan<- struct{}) {
	var lastMod time.Time
	var lastSize int64
	// P6-W1c: default DLC stat goes through the internal/sys FileSystem port;
	// Config.Stat stays as the explicit test injection seam.
	stat := r.system.Ports().FS.Stat
	if r.cfg.Stat != nil {
		stat = r.cfg.Stat
	}
	if info, err := stat(r.cfg.GameLogPath); err == nil {
		lastMod = info.ModTime()
		lastSize = info.Size()
	}
	if ready != nil {
		close(ready)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			info, err := stat(r.cfg.GameLogPath)
			if err != nil || (info.ModTime().Equal(lastMod) && info.Size() == lastSize) {
				continue
			}
			lastMod = info.ModTime()
			lastSize = info.Size()
			atomic.AddInt64(&r.dlcRebuilds, 1)
			if r.API.TileGen != nil {
				r.API.TileGen.Rebuild()
			}
			if r.cfg.ParserDir != "" {
				if md, err := mapdata.LoadAll(r.cfg.ParserDir); err == nil {
					r.mapDataMu.Lock()
					r.mapData = md
					r.mapDataMu.Unlock()
				}
			}
			r.API.Hub.Broadcast(map[string]any{"type": "mapdata", "reason": "dlc-changed"})
		}
	}
}

// portOf extracts the TCP port from a listener address ("host:port").
func portOf(addr string) (int, bool) {
	i := strings.LastIndexByte(addr, ':')
	if i < 0 || i == len(addr)-1 {
		return 0, false
	}
	n, err := strconv.Atoi(addr[i+1:])
	if err != nil || n < 0 || n > 65535 {
		return 0, false
	}
	return n, true
}

// Validate is a startup sanity check (map/tile dirs optional in W6).
func (r *Runtime) Validate() error {
	if r.cfg.Home == "" {
		return errors.New("server: Home (CODRIVER_HOME) is required")
	}
	if r.cfg.Port < 0 || r.cfg.Port > 65535 {
		return fmt.Errorf("server: invalid port %d", r.cfg.Port)
	}
	if !strings.HasPrefix(r.cfg.PluginWS, "ws://") && r.cfg.PluginWS != "" {
		return fmt.Errorf("server: CODRIVER_PLUGIN_WS must be a ws:// URL")
	}
	return nil
}
