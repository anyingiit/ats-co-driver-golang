// Command ats-co-driver is the single product binary (subcommand dispatch).
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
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

// Test seams (P4-G4b): main is a thin wrapper over run so the full dispatch
// (assets verify + cli.Main + exit code) is covered without os.Exit.
var (
	verifyAssets           = assets.Verify
	exitFn                 = os.Exit
	mainStdout   io.Writer = os.Stdout
	mainStderr   io.Writer = os.Stderr
	mainArgs     []string
)

func run(ctx context.Context, args []string) int {
	if err := verifyAssets(); err != nil {
		fmt.Fprintln(mainStderr, "ats-co-driver: assets:", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	deps := cli.Deps{Version: version, Stdout: mainStdout, Stderr: mainStderr,
		RunLauncher: runLauncher, RunSupervise: runSuperviseCommand, RunServer: runServer, RunTools: runTools}
	return cli.Main(ctx, args, deps)
}

func main() {
	// ScreenCaptureKit (the rear-camera backend) needs the process to be
	// connected to the WindowServer from the main thread. Pinning the main
	// goroutine guarantees platform init/capture never migrates off it; the
	// camera module is still opt-in and captures nothing unless enabled.
	runtime.LockOSThread()
	args := mainArgs
	if args == nil {
		args = os.Args[1:]
	}
	exitFn(run(context.Background(), args))
}
