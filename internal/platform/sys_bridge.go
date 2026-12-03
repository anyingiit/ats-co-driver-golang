package platform

import (
	"context"

	"ats-co-driver/internal/sys"
)

// SysExec adapts the internal/sys command runner to the v1 platform.Exec port.
type SysExec struct{ Runner sys.CommandRunner }

// Run implements Exec through the sys capability port.
func (e SysExec) Run(name string, args ...string) (string, int, error) {
	if e.Runner == nil {
		return "", -1, sys.ErrUnsupported
	}
	res := e.Runner.Run(context.Background(), sys.Spec{Name: name, Args: args})
	return res.Stdout, res.ExitCode, res.Err
}

// NewWithSystem builds a v1-compatible Runtime whose kind/home/exec come from
// the P6 sys platform layer (ADR-026). Existing platform.New behavior remains
// unchanged for P4/P5 tests; new code should prefer this constructor.
func NewWithSystem(s *sys.System, cfg Config) *Runtime {
	if s != nil {
		if cfg.Kind == "" {
			cfg.Kind = Kind(s.Kind())
		}
		if cfg.Home == "" {
			if home, err := s.HomeDir(); err == nil {
				cfg.Home = home
			}
		}
		if cfg.Env == nil {
			cfg.Env = map[string]string{}
			for _, kv := range s.Environ() {
				for i := 0; i < len(kv); i++ {
					if kv[i] == '=' {
						cfg.Env[kv[:i]] = kv[i+1:]
						break
					}
				}
			}
		}
		if cfg.Exec == nil {
			cfg.Exec = SysExec{Runner: s.Ports().Exec}
		}
	}
	return New(cfg)
}
