package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"ats-co-driver/internal/server/dashboard"
)

// runServer is the minimal W8a server wiring: the dashboard static/page
// handler on CODRIVER_PORT (default 8080). Full server lifecycle (tiles, WS,
// telemetry, graceful shutdown) is implemented by the server WPs.
func runServer() int {
	port := os.Getenv("CODRIVER_PORT")
	if port == "" {
		port = "8080"
	}
	cfg := dashboard.StaticConfig{
		WebDir:      os.Getenv("CODRIVER_WEB_DIR"),
		MaplibreDir: os.Getenv("CODRIVER_MAPLIBRE_DIR"),
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ats-co-driver server: listen :%s: %v\n", port, err)
		return 1
	}
	fmt.Printf("%s ready: open http://127.0.0.1:%s\n", time.Now().Format("15:04:05"), port)
	if err := http.Serve(ln, dashboard.NewStatic(cfg)); err != nil {
		fmt.Fprintf(os.Stderr, "ats-co-driver server: %v\n", err)
		return 1
	}
	return 0
}
