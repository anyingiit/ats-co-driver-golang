package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"ats-co-driver/internal/plugin/httpapi"
	"ats-co-driver/internal/plugin/ipc"
	"ats-co-driver/internal/plugin/metrics"
	"ats-co-driver/internal/plugin/state"
)

type connSet struct {
	mu sync.Mutex
	cs []*ipc.Conn
}

func (s *connSet) add(c *ipc.Conn) { s.mu.Lock(); s.cs = append(s.cs, c); s.mu.Unlock() }
func (s *connSet) send(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cs {
		_ = c.WriteFrame(ipc.TypePress, b)
	}
}

func main() {
	ipcAddr := flag.String("ipc", "", "IPC endpoint unix:/path or tcp:host:port (default env CODRIVER_PLUGIN_IPC)")
	httpAddr := flag.String("http", "127.0.0.1:25555", "plugin HTTP/WS listen address")
	home := flag.String("home", "", "plugin user data root (CODRIVER_PLUGIN_HOME)")
	testMode := flag.Bool("test-mode", false, "test mode (also CODRIVER_TEST_MODE=1)")
	panicEvery := flag.Uint64("panic-every", 0, "test-only panic every N telemetry frames")
	flag.Parse()
	if *ipcAddr == "" {
		*ipcAddr = os.Getenv("CODRIVER_PLUGIN_IPC")
	}
	if *ipcAddr == "" {
		*ipcAddr = "unix:/tmp/ats-codriver-plugin.sock"
	}
	if *home == "" {
		*home = os.Getenv("CODRIVER_PLUGIN_HOME")
	}
	if !*testMode {
		*testMode = os.Getenv("CODRIVER_TEST_MODE") == "1"
	}
	m := &metrics.Metrics{}
	st := state.New()
	cs := &connSet{}
	srv, err := ipc.Listen(*ipcAddr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ipc listen:", err)
		os.Exit(1)
	}
	if *home != "" {
		os.MkdirAll(*home, 0o755)
		if f, err := os.OpenFile(*home+"/plugin.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(f, "plugin-sidecar starting")
			f.Close()
		}
	}
	fmt.Fprintln(os.Stderr, "plugin-sidecar listening", *ipcAddr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// L2 parent-death protection (ADR-037 §6): the supervisor passes a stdin
	// pipe + CODRIVER_LIFELINE=1; EOF means the supervisor is gone, so cancel
	// the run context and exit gracefully (code 0) instead of lingering.
	watchLifeline(stop)
	go func() {
		for {
			conn, err := srv.Accept()
			if err != nil {
				return
			}
			m.Sessions.Add(1)
			cs.add(conn)
			go func(c *ipc.Conn) {
				defer c.Close()
				for {
					typ, payload, err := c.ReadFrame()
					if err != nil {
						return
					}
					func() {
						defer func() {
							if r := recover(); r != nil {
								m.Panics.Add(1)
								fmt.Fprintln(os.Stderr, "recovered sidecar panic:", r)
							}
						}()
						switch typ {
						case ipc.TypeTelemetry:
							m.Received.Add(1)
							if *testMode && *panicEvery > 0 && m.Received.Load()%*panicEvery == 0 {
								panic("test panic injection")
							}
							st.SetTelemetry(payload)
							m.Samples.Add(1)
						case ipc.TypeEvent:
							if bytes.Contains(payload, []byte("config")) {
								st.SetConfig(payload)
								m.Configs.Add(1)
							} else {
								st.AddEvent(payload)
								m.Events.Add(1)
							}
						case ipc.TypeDash:
							st.Broadcast(payload)
						case ipc.TypeLog:
							m.Logs.Add(1)
						}
					}()
				}
			}(conn)
		}
	}()
	press := func(b []byte) { cs.send(b) }
	httpapi.New(*httpAddr, st, m, *home, press).Run(ctx)
}
