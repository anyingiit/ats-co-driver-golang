package launcher

import (
	"bytes"
	"context"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

func TestDefaultLauncherSpawnViaSupervisor(t *testing.T) {
	var out bytes.Buffer
	l, err := NewDefaultLauncher(DefaultConfig{
		Version: "test", Home: t.TempDir(), Stdout: &out, Stderr: &out,
		ReadAsset:  func(string) ([]byte, error) { return []byte("<html></html>"), nil },
		Sleep:      func(context.Context, time.Duration) error { return nil },
		Supervisor: NewServerSupervisor(sys.NewForTest(sys.KindDarwin, nil, nil)),
		ServerSpec: func() (sys.Spec, error) {
			return sys.Spec{Name: "sh", Args: []string{"-c", "echo 'ready: open http://127.0.0.1:1'; sleep 30"}}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var code int
	var runErr error
	go func() {
		code, runErr = l.handoff(context.Background())
		close(done)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-done:
			t.Fatalf("handoff exited early: code=%d err=%v", code, runErr)
		default:
		}
		if st := l.Status().Snapshot(); len(st["steps"].([]map[string]any)) > 0 {
			for _, s := range st["steps"].([]map[string]any) {
				if s["id"] == "server" && s["state"] == "ok" {
					goto ready
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server step did not become ok")
ready:
	if l.stopFn == nil {
		t.Fatal("stopFn not wired")
	}
	l.stopFn()
	select {
	case <-done:
		if runErr != nil {
			t.Fatalf("handoff err=%v (code=%d)", runErr, code)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("handoff did not finish after supervisor stop")
	}
}
