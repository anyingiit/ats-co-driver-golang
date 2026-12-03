package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/version"
)

func main() {
	if len(os.Args) >= 3 && os.Args[1] == "--fingerprint" {
		fp, err := launcher.Fingerprint(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "fingerprint:", err)
			os.Exit(1)
		}
		fmt.Println(fp)
		return
	}
	home := os.Getenv("CODRIVER_HOME")
	if home == "" {
		fmt.Fprintln(os.Stderr, "CODRIVER_HOME required")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	l, err := launcher.NewDefaultLauncher(launcher.DefaultConfig{
		Version:   version.Version,
		Home:      home,
		Port:      0,
		NoBrowser: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "assemble:", err)
		os.Exit(1)
	}
	code, err := l.Run(ctx)
	fmt.Fprintf(os.Stderr, "SMOKE launcher code=%d err=%v addr=%s\n", code, err, l.Addr())
	os.Exit(code)
}
