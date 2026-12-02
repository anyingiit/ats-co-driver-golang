// Command ats-co-driver is the single product binary (subcommand dispatch).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ats-co-driver/internal/assets"
	"ats-co-driver/internal/cli"
)

// Build metadata: injected with -X main.version / main.commit / main.buildTime
// by scripts/build.sh (build-manifest.json records the same values).
var (
	version   = "dev"
	commit    = "unknown"
	buildTime = ""
)

func main() {
	if err := assets.Verify(); err != nil {
		fmt.Fprintln(os.Stderr, "ats-co-driver: assets:", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	deps := cli.Deps{Version: version, Stdout: os.Stdout, Stderr: os.Stderr,
		RunLauncher: runLauncher, RunServer: runServer, RunTools: runTools}
	os.Exit(cli.Main(ctx, os.Args[1:], deps))
}
