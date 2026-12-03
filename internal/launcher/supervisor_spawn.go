package launcher

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"ats-co-driver/internal/sys"
)

// launcherOSExecutable is a test seam for the executable lookup.
var launcherOSExecutable = os.Executable

// spawnServerViaSupervisor starts the server child through the P6
// ServerSupervisor port (ADR-026): stdout is scanned for the ready line and the
// exit code is forwarded to the handoff loop. StopServer sends SIGTERM and
// waits up to the frozen 5s budget.
func (l *DefaultLauncher) spawnServerViaSupervisor(ctx context.Context) (<-chan string, <-chan int, error) {
	sup := l.cfg.Supervisor
	if sup == nil {
		sup = NewServerSupervisor(sys.New())
	}
	spec := sys.Spec{}
	if l.cfg.ServerSpec != nil {
		var err error
		spec, err = l.cfg.ServerSpec()
		if err != nil {
			return nil, nil, err
		}
	} else {
		self, err := launcherOSExecutable()
		if err != nil {
			return nil, nil, err
		}
		spec = sys.Spec{
			Name: self,
			Args: []string{"server"},
			Env: mergeEnv(map[string]string{
				"CODRIVER_HOME":      l.cfg.Home,
				"CODRIVER_GAME_DOCS": l.resolveGameDocs(),
			}),
			Dir: filepath.Dir(self),
		}
	}
	pr, pw := io.Pipe()
	spec.Stdout, spec.Stderr = pw, pw
	p, err := sup.StartServer(ctx, spec)
	if err != nil {
		_ = pw.Close()
		return nil, nil, err
	}
	ready := make(chan string, 1)
	exit := make(chan int, 1)
	go func() {
		defer pr.Close()
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			line := sc.Text()
			if l.cfg.Stdout != nil {
				_, _ = io.WriteString(l.cfg.Stdout, line+string(rune(10)))
			}
			if strings.Contains(line, "ready: open") {
				select {
				case ready <- line:
				default:
				}
			}
		}
	}()
	go func() { exit <- sys.ExitCode(p.Wait()); _ = pw.Close() }()
	l.stopFn = func() { _ = sup.StopServer(p, handoffTermTimeout) }
	return ready, exit, nil
}
