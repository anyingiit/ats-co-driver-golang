package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"ats-co-driver/internal/cli"
	"ats-co-driver/internal/server/dashboard"
)

// runServer is the minimal W8a server wiring: the dashboard static/page
// handler on --port / CODRIVER_PORT (default 8080). Full server lifecycle
// (tiles, WS, telemetry, graceful shutdown) is implemented by the server WPs.
func runServer(_ context.Context, p cli.Parsed) (int, error) {
	port := 8080
	if v := os.Getenv("CODRIVER_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			port = n
		}
	}
	if v, ok := p.Flags["port"]; ok && v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 65535 {
			return 2, fmt.Errorf("invalid --port %q", v)
		}
		port = n
	}
	cfg := dashboard.StaticConfig{
		WebDir:      os.Getenv("CODRIVER_WEB_DIR"),
		MaplibreDir: os.Getenv("CODRIVER_MAPLIBRE_DIR"),
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return 1, fmt.Errorf("listen :%d: %w", port, err)
	}
	actual := ln.Addr().(*net.TCPAddr).Port
	fmt.Printf("%s ready: open http://127.0.0.1:%d\n", time.Now().Format("15:04:05"), actual)
	if err := http.Serve(ln, dashboard.NewStatic(cfg)); err != nil {
		return 1, fmt.Errorf("serve: %w", err)
	}
	return 0, nil
}
