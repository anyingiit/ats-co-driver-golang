// Command ats-co-driver is the single product binary (subcommand dispatch).
package main

import (
	"context"
	"os"

	"ats-co-driver/internal/cli"
)

func main() {
	ctx := context.Background()
	os.Exit(cli.Main(ctx, os.Args[1:], cli.Deps{Version: "1.0.4", Stdout: os.Stdout, Stderr: os.Stderr, RunServer: runServer}))
}
