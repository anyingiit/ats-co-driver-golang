package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/internal/cli"
)

// Test seams (P4-G4b): home lookup and the runtime lifecycle are injected so
// runServer branches (validate/start/shutdown errors) can be tested directly.
var (
	userHomeDir = os.UserHomeDir
	serverRun   = runServerRuntime
)

// runServerRuntime is the production server lifecycle: validate, start, wait
// for ctx cancellation, then graceful shutdown. When the supervisor started
// this process it also watches the stdin lifeline (ADR-037 §6): parent death
// closes stdin, which cancels ctx here and triggers the same graceful shutdown.
func runServerRuntime(ctx context.Context, cfg appserver.Config) error {
	ctx, stopLifeline := watchParentLifeline(ctx)
	defer stopLifeline()
	rt := appserver.New(cfg)
	if err := rt.Validate(); err != nil {
		fmt.Fprintln(stderrW, "ats-co-driver:", err)
		return err
	}
	if err := rt.Start(ctx); err != nil {
		fmt.Fprintln(stderrW, "ats-co-driver: start:", err)
		return err
	}
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return rt.Shutdown(shutdownCtx)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func defaultHome() string {
	if v := os.Getenv("CODRIVER_HOME"); v != "" {
		return v
	}
	home, err := userHomeDir()
	if err != nil {
		return ".ats-co-driver"
	}
	return home + "/.ats-co-driver"
}

func flagOr(p cli.Parsed, key, def string) string {
	if v, ok := p.Flags[key]; ok && v != "" {
		return v
	}
	return def
}

// runServer wires the parsed server CLI/env contract (ADR-013) to the runtime:
// ready line, --port/CODRIVER_* env, plugin WS injection and graceful shutdown
// on ctx cancellation (SIGINT/SIGTERM handled by cli.Main's caller).
func runServer(ctx context.Context, p cli.Parsed) (int, error) {
	port := 8080
	if v := flagOr(p, "port", envOr("CODRIVER_PORT", "")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 65535 {
			return 2, fmt.Errorf("invalid --port %q", v)
		}
		port = n
	}
	if port == 0 {
		if os.Getenv("CODRIVER_TEST_MODE") == "" {
			return 2, fmt.Errorf("--port 0 requires CODRIVER_TEST_MODE=1")
		}
		fp, err := freePort()
		if err != nil {
			return 1, err
		}
		port = fp
	}
	home := flagOr(p, "home", defaultHome())
	config := appserver.Config{
		Version:     version,
		Home:        home,
		DataDir:     flagOr(p, "data-dir", envOr("CODRIVER_DATA_DIR", "")),
		WebDir:      flagOr(p, "web-dir", envOr("CODRIVER_WEB_DIR", "")),
		MapLibreDir: flagOr(p, "maplibre-dir", envOr("CODRIVER_MAPLIBRE_DIR", "")),
		SpriteDir:   flagOr(p, "sprite-dir", envOr("CODRIVER_SPRITE_DIR", "")),
		TileDir:     flagOr(p, "tile-dir", envOr("CODRIVER_TILE_DIR", "")),
		ParserDir:   flagOr(p, "map-dir", envOr("CODRIVER_MAP_DIR", "")),
		GameDocs:    flagOr(p, "game-docs", envOr("CODRIVER_GAME_DOCS", "")),
		GraphDir:    flagOr(p, "graph-dir", envOr("CODRIVER_GRAPH_DIR", "")),
		Port:        port,
		PluginWS:    flagOr(p, "plugin-ws", envOr("CODRIVER_PLUGIN_WS", "ws://127.0.0.1:25555/ws")),
	}
	// Rear-view camera: optional, opt-in (CODRIVER_CAMERA_ENABLED=1) and never
	// fatal - a capture backend that cannot start leaves /camera/* reporting
	// the error instead of blocking server startup.
	if handler, manager, cerr := newCameraHandler(osGetenv); cerr == nil && handler != nil {
		config.Camera = handler
		defer func() { _ = manager.Close() }()
	}
	if err := serverRun(ctx, config); err != nil {
		return 1, err
	}
	return 0, nil
}
