package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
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

// Test seams (P4-G4b): process/listener/IO/exec are injected so headless and
// setup errors can be exercised without spawning real server binaries.
var (
	osExecutable                 = os.Executable
	listenTCP                    = net.Listen
	getenv                       = os.Getenv
	setenv                       = os.Setenv
	stdoutW            io.Writer = os.Stdout
	stderrW            io.Writer = os.Stderr
	serverReadyTimeout           = 30 * time.Second
	serverExitTimeout            = 5 * time.Second
)

const parserHelp = "ATS Co-Driver parser\nUsage: ats-co-driver tools parser -i <game-dir> -o <out-dir> [-m defs|icons|all] [--no-includeDlc] [--dryRun]"

func freePort() (int, error) {
	ln, err := listenTCP("tcp", "127.0.0.1:0")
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
	headless := p.Flags["headless"] == "1" || getenv("CODRIVER_HEADLESS") != ""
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
	ln, err := listenTCP("tcp", fmt.Sprintf("127.0.0.1:%d", port))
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
	self, err := osExecutable()
	if err != nil {
		return 1, err
	}
	args := []string{"server"}
	for _, k := range []string{"port", "web-dir", "maplibre-dir", "plugin-ws", "data-dir", "game-docs", "sprite-dir", "tile-dir", "map-dir"} {
		if v, ok := p.Flags[k]; ok && v != "" {
			args = append(args, "--"+k, v)
		}
	}
	if _, ok := p.Flags["port"]; !ok && getenv("CODRIVER_PORT") == "" {
		port, perr := freePort()
		if perr != nil {
			return 1, perr
		}
		args = append(args, "--port", strconv.Itoa(port))
		os.Setenv("CODRIVER_TEST_MODE", "1")
	}
	proc, err := newServerProcess(self, args, append(os.Environ(), "CODRIVER_HOME="+home))
	if err != nil {
		return 1, err
	}
	out, _ := proc.StdoutPipe()
	if err := proc.Start(); err != nil {
		return 1, err
	}
	ready := make(chan struct{}, 1)
	exit := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			line := sc.Text()
			fmt.Fprintln(stdoutW, line)
			if strings.Contains(line, "ready: open") {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}
	}()
	go func() { exit <- proc.Wait() }()
	select {
	case <-ready:
	case err := <-exit:
		if err != nil {
			return 1, fmt.Errorf("launcher: server exited before ready: %w", err)
		}
		return 0, nil
	case <-time.After(serverReadyTimeout):
		_ = proc.Signal(syscall.SIGTERM)
		return 1, errors.New("launcher: server did not become ready (30s)")
	case <-ctx.Done():
	}
	_ = proc.Signal(syscall.SIGTERM)
	select {
	case err := <-exit:
		if err == nil {
			return 0, nil
		}
		return 1, nil
	case <-time.After(serverExitTimeout):
		_ = proc.Kill()
		return 1, errors.New("launcher: server did not exit within 5s")
	}
}

func runTools(ctx context.Context, p cli.Parsed) (int, error) {
	switch p.Tool {
	case "parser":
		if len(p.Args) == 0 || hasArg(p.Args, "--help") || hasArg(p.Args, "-h") {
			fmt.Fprintln(stdoutW, parserHelp)
			return 0, nil
		}
		if _, errs := parsercli.ParseOptions(p.Args); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderrW, "parser:", e)
			}
			return parsercli.ExitCode(errs), nil
		}
		fmt.Fprintln(stderrW, "parser: pipeline integration pending P4-W3b (task-137)")
		return 2, nil
	case "generator":
		return gencli.New(os.Stdout, os.Stderr).Run(p.Args), nil
	default:
		fmt.Fprintf(os.Stderr, "unknown tool %q (want parser|generator)\n", p.Tool)
		return 2, nil
	}
}

// serverProcess abstracts the child server binary for headless mode tests.
type serverProcess interface {
	StdoutPipe() (io.ReadCloser, error)
	Start() error
	Wait() error
	Signal(os.Signal) error
	Kill() error
}

type execServerProcess struct{ cmd *exec.Cmd }

func (p execServerProcess) StdoutPipe() (io.ReadCloser, error) { return p.cmd.StdoutPipe() }
func (p execServerProcess) Start() error                       { return p.cmd.Start() }
func (p execServerProcess) Wait() error                        { return p.cmd.Wait() }
func (p execServerProcess) Signal(sig os.Signal) error         { return p.cmd.Process.Signal(sig) }
func (p execServerProcess) Kill() error                        { return p.cmd.Process.Kill() }

var newServerProcess = func(self string, args, env []string) (serverProcess, error) {
	cmd := exec.Command(self, args...)
	cmd.Env = env
	cmd.Stderr = stderrW
	return execServerProcess{cmd}, nil
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}
