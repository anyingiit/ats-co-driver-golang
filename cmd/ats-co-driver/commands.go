package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ats-co-driver/internal/cli"
	gencli "ats-co-driver/internal/generator/cli"
	pl "ats-co-driver/internal/launcher"
	parsercli "ats-co-driver/internal/parser/cli"
)

const parserHelp = "ATS Co-Driver parser\nUsage: ats-co-driver tools parser -i <game-dir> -o <out-dir> [-m defs|icons|all] [--no-includeDlc] [--dryRun]"

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func newSetupServer(home string) http.Handler {
	status := pl.NewStatus(version)
	return pl.NewSetupServer(pl.SetupDeps{
		Status:   status,
		IsAtsDir: func(string) bool { return false },
		OpenLogs: func() {},
		Page:     nil,
		Icon:     nil,
	}).Handler()
}

// runLauncher: setup-page mode (default) + headless server handoff (P5 harness).
// Full interactive first-run flow is owned by W5b (task-141).
func runLauncher(ctx context.Context, p cli.Parsed) (int, error) {
	home := flagOr(p, "home", defaultHome())
	headless := p.Flags["headless"] == "1" || os.Getenv("CODRIVER_HEADLESS") != ""
	if headless {
		return runHeadless(ctx, p, home)
	}
	port := 8080
	if v := flagOr(p, "port", envOr("CODRIVER_PORT", "")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 65535 {
			return 2, fmt.Errorf("launcher: invalid --port %q", v)
		}
		port = n
	}
	if port == 0 {
		fp, err := freePort()
		if err != nil {
			return 1, err
		}
		port = fp
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return 1, err
	}
	srv := &http.Server{Handler: newSetupServer(home)}
	go func() { _ = srv.Serve(ln) }()
	fmt.Fprintf(os.Stdout, "setup: open http://%s/\n", ln.Addr().String())
	<-ctx.Done()
	shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shCtx)
	return 0, nil
}

func runHeadless(ctx context.Context, p cli.Parsed, home string) (int, error) {
	self, err := os.Executable()
	if err != nil {
		return 1, err
	}
	args := []string{"server"}
	for _, k := range []string{"port", "web-dir", "maplibre-dir", "plugin-ws", "data-dir", "game-docs", "sprite-dir", "tile-dir", "map-dir"} {
		if v, ok := p.Flags[k]; ok && v != "" {
			args = append(args, "--"+k, v)
		}
	}
	if _, ok := p.Flags["port"]; !ok && os.Getenv("CODRIVER_PORT") == "" {
		port, perr := freePort()
		if perr != nil {
			return 1, perr
		}
		args = append(args, "--port", strconv.Itoa(port))
		os.Setenv("CODRIVER_TEST_MODE", "1")
	}
	cmd := exec.Command(self, args...)
	cmd.Env = append(os.Environ(), "CODRIVER_HOME="+home)
	out, _ := cmd.StdoutPipe()
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return 1, err
	}
	ready := make(chan struct{}, 1)
	exit := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			line := sc.Text()
			fmt.Fprintln(os.Stdout, line)
			if strings.Contains(line, "ready: open") {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}
	}()
	go func() { exit <- cmd.Wait() }()
	select {
	case <-ready:
	case err := <-exit:
		if err != nil {
			return 1, fmt.Errorf("launcher: server exited before ready: %w", err)
		}
		return 0, nil
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Signal(syscall.SIGTERM)
		return 1, errors.New("launcher: server did not become ready (30s)")
	case <-ctx.Done():
	}
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exit:
		if err == nil {
			return 0, nil
		}
		return 1, nil
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		return 1, errors.New("launcher: server did not exit within 5s")
	}
}

func runTools(ctx context.Context, p cli.Parsed) (int, error) {
	switch p.Tool {
	case "parser":
		if len(p.Args) == 0 || hasArg(p.Args, "--help") || hasArg(p.Args, "-h") {
			fmt.Fprintln(os.Stdout, parserHelp)
			return 0, nil
		}
		if _, errs := parsercli.ParseOptions(p.Args); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(os.Stderr, "parser:", e)
			}
			return parsercli.ExitCode(errs), nil
		}
		fmt.Fprintln(os.Stderr, "parser: pipeline integration pending P4-W3b (task-137)")
		return 2, nil
	case "generator":
		return gencli.New(os.Stdout, os.Stderr).Run(p.Args), nil
	default:
		fmt.Fprintf(os.Stderr, "unknown tool %q (want parser|generator)\n", p.Tool)
		return 2, nil
	}
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}
