package ci

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestGateP6AllFailGates drives every gate's failure branch with a runner that fails
// everything and an empty repo (no docs, no coverage file).
func TestGateP6AllFailGates(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = func(string) Result { return Result{ExitCode: 1, Stderr: "boom"} }
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-race")
	_ = code
	for _, want := range []string{"FAIL", "race FAIL", "skipped (use --with-coverage)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	b, _ := fs.ReadFile("/repo/tests/reports/p6-gate.json")
	for _, want := range []string{"\"G1\": \"fail\"", "\"G2\": \"fail\"", "\"G8\": \"fail\"", "\"G9\": \"fail\""} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("missing %s in %s", want, b)
		}
	}
	// race failure branch
	if !strings.Contains(out, "race FAIL") {
		t.Fatalf("race fail: %s", out)
	}
}

func TestGateP6RacePassAndPerf(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	// simulate the built binary existing so the perf probe runs
	_ = fs.WriteFile("/tmp/test-tmp/bin/ats-co-driver", []byte("bin"), 0o755)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-race", "--skip-tests")
	if code != ExitOK {
		t.Fatalf("race pass: %d %s", code, out)
	}
	if _, err := fs.ReadFile("/repo/tests/reports/p6-perf.json"); err != nil {
		t.Fatal("perf report missing")
	}
}

func TestGateP6TempDirFailure(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	d.TempDir = func(string, string) (string, error) { return "", errors.New("temp boom") }
	if code, _, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports"); code != ExitFail {
		t.Fatal("temp failure")
	}
}

func TestGateP6DefaultReportDir(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	code, _, _ := runCmd(t, d, "gate-p6", "--dry-run")
	if code != ExitOK {
		t.Fatalf("default report dir: %d", code)
	}
}

// TestRealProcessSignalBeforeStart covers the nil-Process guard.
func TestRealProcessSignalBeforeStart(t *testing.T) {
	p := &realProcess{}
	if err := p.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
}

// TestRealHTTPGetReadError covers the body-read error branch.
func TestRealHTTPGetReadError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("short"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			return
		}
		conn, _, err := hj.Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer srv.Close()
	if _, _, err := realHTTPGet(srv.URL, 2*1e9); err == nil {
		t.Fatal("expected read error")
	}
}

// TestRealRunnerWaitNonExitError covers the non-ExitError Wait branch.
func TestRealRunnerWaitNonExitError(t *testing.T) {
	r := RealRunner{}
	proc, err := r.Start(context.Background(), "sh", []string{"-c", "sleep 30"}, "", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = proc.Signal(os.Kill)
	if code, _ := proc.Wait(); code != -1 && code != 137 {
		t.Fatalf("wait code = %d", code)
	}
}

// TestListenAndNetworkSeams exercises the injected Listen seam.
func TestListenAndNetworkSeams(t *testing.T) {
	d, _, _ := testDeps(t)
	ln, err := d.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		_ = ln.Close()
	}
	_ = net.IPv4len
}

// TestDefaultDepsPublicWiring covers the remaining DefaultDeps fields.
func TestDefaultDepsPublicWiring(t *testing.T) {
	d := DefaultDeps()
	if d.Now().IsZero() {
		t.Fatal("Now")
	}
	d.Sleep(0)
	if d.HTTPGet == nil || d.Listen == nil {
		t.Fatal("seams")
	}
	if d.FS == nil || d.Runner == nil {
		t.Fatal("ports")
	}
}
