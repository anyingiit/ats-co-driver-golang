package ci

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestParseCoverLineVariants covers every parse outcome.
func TestParseCoverLineVariants(t *testing.T) {
	for _, tc := range []struct {
		line    string
		wantOK  bool
		wantLoc string
	}{
		{"internal/a.go:1.1,2.2 1 1", true, "internal/a.go:1.1,2.2"},
		{"onefield", false, ""},
		{"internal/a.go:1.1,2.2 x 1", false, ""},
		{"internal/a.go:1.1,2.2 1 x", false, ""},
	} {
		loc, n, cnt, ok := parseCoverLine(tc.line)
		if ok != tc.wantOK {
			t.Fatalf("%q ok=%v", tc.line, ok)
		}
		if ok && (loc != tc.wantLoc || n != 1 || cnt != 1) {
			t.Fatalf("%q -> %q %d %d", tc.line, loc, n, cnt)
		}
	}
}

// TestAppendPlatformSubdirs covers the non-directory skip and covdata folding.
func TestAppendPlatformSubdirs(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/root/plain.txt", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/root/a/x.out", []byte("mode: set\n"), 0o644)
	_ = fs.WriteFile("/repo/root/b/covcounters.1", []byte("x"), 0o644)
	files, covdirs := appendPlatformSubdirs(NewCmd(d), "/repo/root", nil, nil)
	if len(files) != 1 || len(covdirs) != 1 {
		t.Fatalf("files=%v covdirs=%v", files, covdirs)
	}
}

// TestDefaultDepsFallbackDisarmed covers NewCmd filling missing seams.
func TestNewCmdFillsSeams(t *testing.T) {
	d := &Deps{Stdout: nil, Stderr: nil}
	c := NewCmd(d)
	if c.Rand == nil || c.Now == nil || c.Sleep == nil || c.Env == nil || c.FS == nil || c.Runner == nil {
		t.Fatal("seams not filled")
	}
	if err := c.Rand(make([]byte, 4)); err != nil {
		t.Fatalf("rand: %v", err)
	}
	c.Sleep(0)
	_ = c.Env("PATH")
	_ = c.Now()
}

// TestRealHTTPGetReadFailure covers the body-read error branch.
func TestRealHTTPGetReadFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "50")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("short"))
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
	if _, _, err := realHTTPGet(srv.URL, 2*time.Second); err == nil {
		t.Fatal("expected read error")
	}
}

// TestRealRunnerStartEnv covers the explicit-env Start branch plus Wait non-exit error.
func TestRealRunnerStartEnv(t *testing.T) {
	r := RealRunner{}
	var b strings.Builder
	proc, err := r.Start(context.Background(), "sh", []string{"-c", "echo hi"}, "", []string{"PATH=/bin:/usr/bin"}, &b, &b)
	if err != nil {
		t.Fatal(err)
	}
	if code, werr := proc.Wait(); code != 0 || werr != nil {
		t.Fatalf("wait %d %v", code, werr)
	}
	if !strings.Contains(b.String(), "hi") {
		t.Fatalf("output %q", b.String())
	}
}

// TestReadDirEntriesFail covers the ReadDir error assignment.
func TestReadDirEntriesFailDirect(t *testing.T) {
	d, fs, _ := testDeps(t)
	fs.failOp("readdir", "/repo/x", errors.New("boom"))
	if got := NewCmd(d).ReadDirEntries("/repo/x"); got != nil {
		t.Fatalf("got %v", got)
	}
}

// TestGateCoverageReportMergeAndSort covers the merge loop and gap ties.
func TestGateCoverageReportMergeAndSort(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/merged.out", []byte("mode: set\n"+
		"internal/aa/a.go:1.1,2.2 2 1\n"+
		"internal/bb/a.go:1.1,2.2 2 1\n"+
		"internal/aa/a.go:3.1,4.2 1 0\n"), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-func.txt", []byte(""), 0o644)
	_ = fs.WriteFile("/repo/rep/p4-coverage-packages.txt", []byte(""), 0o644)
	if code := gateCoverageReport(NewCmd(d), "/repo/rep", "/repo/merged.out", false, 0); code != ExitOK {
		t.Fatalf("report: %d", code)
	}
}

// TestKnownDiffStatusWarnPath covers the pending-approval warn branch.
func TestKnownDiffStatusWarnPath(t *testing.T) {
	d, fs, _ := testDeps(t)
	ledger := `{"unregistered":0,"entries":[` +
		`{"id":"k","category":"KNOWN-DIFF","status":"pending-approval","leadApproval":"L"},` +
		`{"id":"g1","category":"GAP-CLOSED"},{"id":"g2","category":"GAP-CLOSED"},` +
		`{"id":"g3","category":"GAP-CLOSED"},{"id":"g4","category":"GAP-CLOSED"},` +
		`{"id":"g5","category":"GAP-CLOSED"},{"id":"g6","category":"GAP-CLOSED"},` +
		`{"id":"g7","category":"GAP-CLOSED"},` +
		`{"id":"f","category":"FINAL-VERIFY","status":"pass"}]}`
	_ = fs.WriteFile("/repo/led.json", []byte(ledger), 0o644)
	code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json")
	if code != ExitFail || !strings.Contains(out, "not approved") {
		t.Fatalf("%d %s", code, out)
	}
}

var _ = net.IPv4len
