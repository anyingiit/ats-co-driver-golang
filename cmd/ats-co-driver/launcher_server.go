package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"ats-co-driver/internal/cli"
)

var (
	osPipe         = os.Pipe
	serverStopWait = 5 * time.Second
	// signalProcess/killProcess are test seams over *os.Process termination.
	// Why: Windows process-termination semantics differ (os.Process.Signal sends
	// a console interrupt instead of SIGTERM, shell children cannot be reaped
	// the unix way), so the supervision *logic* (graceful signal -> 5 s wait ->
	// force kill -> reap) must be provable without a Windows VM. Production
	// behaviour is unchanged: the defaults are the os/exec calls themselves.
	signalProcess = func(p *os.Process, sig os.Signal) error { return p.Signal(sig) }
	killProcess   = func(p *os.Process) error { return p.Kill() }
)

// launcherServer spawns the coarse server subcommand for the launcher handoff
// (REQ-LAUNCH-SERVER-002/003/004): the same binary, no Node runtime, stdout and
// stderr teed to <home>/logs/server.log and the launcher stdout, "ready: open"
// detection and SIGTERM -> 5 s -> Kill supervision.
type launcherServer struct {
	home       string
	port       int
	programDir string
	extraArgs  []string
	extraEnv   []string

	mu   sync.Mutex
	cmd  *exec.Cmd
	done chan struct{}
}

// spawn starts the server child and returns its ready lines and exit code.
func (s *launcherServer) spawn(ctx context.Context, gameDocs string) (<-chan string, <-chan int, error) {
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	default:
	}
	self, err := osExecutable()
	if err != nil {
		return nil, nil, err
	}
	args := []string{"server", "--home", s.home, "--data-dir", filepath.Join(s.home, "data"), "--port", strconv.Itoa(s.port)}
	if !containsArg(s.extraArgs, "--map-dir") {
		// The launcher built the map under <HOME>/map; the legacy server.mjs
		// derived that itself, the Go server takes it as a flag.
		args = append(args, "--map-dir", filepath.Join(s.home, "map", "parser"))
	}
	if !containsArg(s.extraArgs, "--sprite-dir") {
		// Without the sprite directory the dashboard 404s /sprites and the map
		// renders roads with no company/facility icons.
		args = append(args, "--sprite-dir", filepath.Join(s.home, "map", "sprites"))
	}
	if !containsArg(s.extraArgs, "--tile-dir") {
		args = append(args, "--tile-dir", filepath.Join(s.home, "map", "gen"))
	}
	if gameDocs != "" {
		args = append(args, "--game-docs", gameDocs)
	}
	args = append(args, s.extraArgs...)
	env := handoffEnv(os.Environ(), map[string]string{
		"CODRIVER_HOME":        s.home,
		"CODRIVER_PROGRAM_DIR": s.programDir,
		"CODRIVER_PORT":        strconv.Itoa(s.port),
		"CODRIVER_GAME_DOCS":   gameDocs,
	})
	env = append(env, s.extraEnv...)
	cmd := launcherServerCmd(self, args, env)
	pr, pw, err := osPipe()
	if err != nil {
		return nil, nil, err
	}
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		_ = pr.Close()
		return nil, nil, err
	}
	_ = pw.Close()
	ready := make(chan string, 1)
	exit := make(chan int, 1)
	done := make(chan struct{})
	readerDone := make(chan struct{})
	s.mu.Lock()
	s.cmd = cmd
	s.done = done
	s.mu.Unlock()
	go func() {
		teeServerOutput(pr, s.home, ready)
		close(readerDone)
	}()
	go func() {
		waitErr := cmd.Wait()
		code := 0
		if waitErr != nil {
			code = 1
			var ee *exec.ExitError
			if errors.As(waitErr, &ee) {
				code = ee.ExitCode()
			}
		}
		close(done)
		exit <- code
	}()
	return ready, exit, nil
}

// stop terminates the server child: SIGTERM, then Kill after 5 s.
func (s *launcherServer) stop() {
	s.mu.Lock()
	cmd, done := s.cmd, s.done
	s.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	if done != nil {
		select {
		case <-done:
			return
		default:
		}
	}
	_ = signalProcess(cmd.Process, syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(serverStopWait):
		_ = killProcess(cmd.Process)
		if done != nil {
			<-done
		}
	}
}

// teeServerOutput copies the child's combined output to server.log and the
// launcher stdout (one line at a time) and reports ready lines.
func teeServerOutput(r io.ReadCloser, home string, ready chan<- string) {
	defer func() { _ = r.Close() }()
	logPath := filepath.Join(home, "logs", "server.log")
	var file *os.File
	if mkErr := os.MkdirAll(filepath.Dir(logPath), 0o755); mkErr != nil {
		fmt.Fprintln(stderrW, "launcher: server log dir:", mkErr)
	} else if f, ferr := os.OpenFile(logPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644); ferr != nil {
		fmt.Fprintln(stderrW, "launcher: server log:", ferr)
	} else {
		file = f
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if file != nil {
			_, _ = fmt.Fprintln(file, line)
		}
		_, _ = fmt.Fprintln(stdoutW, line)
		if strings.Contains(line, "ready: open") {
			select {
			case ready <- line:
			default:
			}
		}
	}
	if file != nil {
		_ = file.Close()
	}
}

// launcherServerCmd is a test seam for the handoff server child.
var launcherServerCmd = func(self string, args, env []string) *exec.Cmd {
	cmd := exec.Command(self, args...)
	cmd.Env = env
	return cmd
}

// handoffServerFlags are the launcher flags forwarded to the server child.
var handoffServerFlags = []string{"web-dir", "maplibre-dir", "sprite-dir", "tile-dir", "map-dir", "graph-dir", "plugin-ws"}

// handoffForwardArgs builds the extra server argv for explicitly-set flags.
func handoffForwardArgs(p cli.Parsed) []string {
	var args []string
	for _, key := range handoffServerFlags {
		if v, ok := p.Flags[key]; ok && v != "" {
			args = append(args, "--"+key, v)
		}
	}
	return args
}

// handoffForwardEnv injects the P1 CODRIVER_* variables the server understands.
func handoffForwardEnv(p cli.Parsed) []string {
	var env []string
	if v := flagOr(p, "web-dir", envOr("CODRIVER_WEB_DIR", "")); v != "" {
		env = append(env, "CODRIVER_WEB_DIR="+v)
	}
	if v := flagOr(p, "maplibre-dir", envOr("CODRIVER_MAPLIBRE_DIR", "")); v != "" {
		env = append(env, "CODRIVER_MAPLIBRE_DIR="+v)
	}
	if v := flagOr(p, "piper-exe", envOr("CODRIVER_PIPER_EXE", "")); v != "" {
		env = append(env, "CODRIVER_PIPER_EXE="+v)
	}
	return env
}

// containsArg reports whether args already carries the given flag.
func containsArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// handoffEnv replaces the given keys in a copy of base.
func handoffEnv(base []string, pairs map[string]string) []string {
	out := make([]string, 0, len(base))
	for _, entry := range base {
		key := entry
		if i := strings.IndexByte(entry, '='); i >= 0 {
			key = entry[:i]
		}
		if _, ok := pairs[key]; ok {
			continue
		}
		out = append(out, entry)
	}
	for k, v := range pairs {
		out = append(out, k+"="+v)
	}
	return out
}
