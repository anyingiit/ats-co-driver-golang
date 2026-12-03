package launcher

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

func TestServerSupervisorLifecycle(t *testing.T) {
	s := sys.NewForTest(sys.KindDarwin, nil, nil)
	sup := NewServerSupervisor(s)
	var out strings.Builder
	p, err := sup.StartServer(context.Background(), sys.Spec{Name: "sh", Args: []string{"-c", "sleep 30"}, Stdout: &out})
	if err != nil {
		t.Fatal(err)
	}
	if p.PID() == 0 {
		t.Fatal("no pid")
	}
	if err := sup.StopServer(p, 2*time.Second); err != nil {
		t.Fatal(err)
	}
	if NewProcessSupervisor(s) == nil {
		t.Fatal("process supervisor")
	}
	// nil supervisor errors.
	var nilSup *ServerSupervisor
	if _, err := nilSup.StartServer(context.Background(), sys.Spec{Name: "sh"}); err == nil {
		t.Fatal("nil start")
	}
	if err := nilSup.StopServer(nil, time.Second); err == nil {
		t.Fatal("nil stop")
	}
	if err := nilSup.WaitPortRelease(1, time.Second); err == nil {
		t.Fatal("nil wait port")
	}
}

func TestServerSupervisorPortRelease(t *testing.T) {
	s := sys.NewForTest(sys.KindDarwin, nil, nil)
	sup := NewServerSupervisor(s)
	port, err := s.Ports().Network.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := s.Ports().Network.ListenLoopback(port)
	if err != nil {
		t.Fatal(err)
	}
	// Occupied port -> ErrPortBusy after the short timeout.
	if err := sup.WaitPortRelease(port, 30*time.Millisecond); !errors.Is(err, ErrPortBusy) {
		t.Fatalf("busy: %v", err)
	}
	_ = ln.Close()
	if err := sup.WaitPortRelease(port, time.Second); err != nil {
		t.Fatalf("release: %v", err)
	}
}
