// Package cli parses the ats-co-driver command line and dispatches subcommands.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

// Parsed is the result of command-line parsing.
type Parsed struct {
	Command string
	Tool    string
	Args    []string
	Flags   map[string]string
	Help    bool
	Version bool
}

// ErrUsage marks invalid command lines.
var ErrUsage = errors.New("usage")

// Parse parses args (after program name).
func Parse(args []string) (Parsed, error) {
	p := Parsed{Flags: map[string]string{}}
	if len(args) == 0 {
		p.Command = "launcher"
		return p, nil
	}
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--help" || a == "-h" {
			p.Help = true
			i++
			continue
		}
		if a == "--version" {
			p.Version = true
			i++
			continue
		}
		if len(a) > 2 && a[:2] == "--" {
			key := a[2:]
			val := ""
			if isBoolFlag(key) {
				p.Flags[key] = "1"
				i++
				continue
			}
			if j := indexByte(key, '='); j >= 0 {
				val = key[j+1:]
				key = key[:j]
				i++
			} else if i+1 < len(args) && len(args[i+1]) > 0 && args[i+1][0] != '-' {
				val = args[i+1]
				i += 2
			} else {
				i++
			}
			p.Flags[key] = val
			continue
		}
		break
	}
	if i >= len(args) {
		p.Command = "launcher"
		return p, nil
	}
	switch args[i] {
	case "launcher", "supervise", "server", "version", "help":
		p.Command = args[i]
	case "tools":
		if i+1 >= len(args) {
			return p, ErrUsage
		}
		p.Command = "tools"
		p.Tool = args[i+1]
		p.Args = args[i+2:]
	default:
		return p, fmt.Errorf("%w: unknown subcommand %q", ErrUsage, args[i])
	}
	return p, nil
}

var boolFlags = map[string]bool{"headless": true, "no-browser": true, "no-plugin": true, "skip-prepare": true, "legacy-launcher": true, "help": true, "version": true}

func isBoolFlag(key string) bool { return boolFlags[key] }

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// Deps dispatches parsed commands; tests inject fake runners.
type Deps struct {
	Version      string
	Stdout       io.Writer
	Stderr       io.Writer
	RunLauncher  func(ctx context.Context, p Parsed) (int, error)
	RunSupervise func(ctx context.Context, p Parsed) (int, error)
	RunServer    func(ctx context.Context, p Parsed) (int, error)
	RunTools     func(ctx context.Context, p Parsed) (int, error)
}

const helpText = "ATS Co-Driver\n\n" +
	"Usage: ats-co-driver [command] [flags]\n\n" +
	"Commands:\n" +
	"  launcher (default)  start everything: plugin sidecar, first-run setup, dashboard;\n" +
	"                      close the window/terminal to stop (the single switch)\n" +
	"  supervise           start everything explicitly (same chain as the default)\n" +
	"  server              run only the dashboard server (diagnostics/harness)\n" +
	"  tools parser|generator <args>\n" +
	"  version\n" +
	"  help\n\n" +
	"Flags:\n" +
	"  --legacy-launcher   use the pre-supervisor interactive launcher (P5 comparison/CI)\n" +
	"  --headless          legacy headless server harness (CODRIVER_HEADLESS=1)\n" +
	"  --port N            dashboard port (default 8080)\n" +
	"  --no-browser        do not open a browser\n" +
	"  --no-plugin         skip the game plugin step\n" +
	"  --skip-prepare      skip the first-run preparation step\n" +
	"  --help, -h          show this help\n" +
	"  --version           print the version"

// Main parses and runs; returns the process exit code. A panic in any command
// runner is recovered and mapped to exit code 1.
func Main(ctx context.Context, args []string, deps Deps) (code int) {
	if deps.Stdout == nil {
		deps.Stdout = io.Discard
	}
	if deps.Stderr == nil {
		deps.Stderr = io.Discard
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(deps.Stderr, "panic: %v\n", r)
			code = 1
		}
	}()
	p, err := Parse(args)
	if err != nil {
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}
	if p.Help {
		fmt.Fprintln(deps.Stdout, helpText)
		return 0
	}
	if p.Version || p.Command == "version" {
		fmt.Fprintln(deps.Stdout, "ATS Co-Driver "+deps.Version)
		return 0
	}
	if p.Command == "help" {
		fmt.Fprintln(deps.Stdout, helpText)
		return 0
	}
	switch p.Command {
	case "launcher":
		if deps.RunLauncher == nil {
			return 1
		}
		code, err = deps.RunLauncher(ctx, p)
	case "supervise":
		if deps.RunSupervise == nil {
			return 1
		}
		code, err = deps.RunSupervise(ctx, p)
	case "server":
		if deps.RunServer == nil {
			return 1
		}
		code, err = deps.RunServer(ctx, p)
	case "tools":
		if deps.RunTools == nil {
			return 1
		}
		code, err = deps.RunTools(ctx, p)
	}
	if err != nil {
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}
	return code
}

// RunWithSignals runs Main with SIGINT/SIGTERM handling. When a signal
// interrupts the command, the returned exit code is 130 (REQ-LAUNCH-GO-008).
func RunWithSignals(args []string, deps Deps) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	code := Main(ctx, args, deps)
	if ctx.Err() != nil && code == 0 {
		return 130
	}
	return code
}

// ParsePort returns the configured port (0 only allowed with TEST_MODE).
func ParsePort(flags map[string]string, getenv func(string) string) (int, error) {
	v, ok := flags["port"]
	if !ok {
		return 8080, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 65535 {
		return 0, fmt.Errorf("%w: invalid port %q", ErrUsage, v)
	}
	if n == 0 && getenv("CODRIVER_TEST_MODE") == "" {
		return 0, fmt.Errorf("%w: --port 0 requires CODRIVER_TEST_MODE=1", ErrUsage)
	}
	if n == 0 {
		return -1, nil
	}
	return n, nil
}

// HelpText returns the usage text.
func HelpText() string { return helpText }
