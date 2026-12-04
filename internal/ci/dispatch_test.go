package ci

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// ---- DefaultDeps / RealFS / RealRunner (production wiring) ----

func TestDefaultDepsAndRealImplementations(t *testing.T) {
	d := DefaultDeps()
	if d.Stdout == nil || d.Stderr == nil || d.FS == nil || d.Runner == nil || d.Env == nil {
		t.Fatal("default deps incomplete")
	}
	if d.GOOS == "" || d.GOARCH == "" || d.Root == "" {
		t.Fatalf("host info: %+v", d)
	}
	if d.Self == "" {
		t.Fatal("self path")
	}
	if td, err := d.TempDir("", "x-"); err != nil || td == "" {
		t.Fatal("tempdir")
	}
	dir := t.TempDir()
	fs := RealFS{}
	p := dir + "/a/b.txt"
	_ = os.MkdirAll(dir+"/a", 0o755)
	if err := fs.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := fs.ReadFile(p); err != nil || string(b) != "x" {
		t.Fatalf("read %v %s", err, b)
	}
	if _, err := fs.Stat(p); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadDir(dir + "/a"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Chmod(p, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = fs.MkdirAll(dir+"/c", 0o755)
	if err := fs.Rename(dir+"/c", dir+"/d"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Symlink(p, dir+"/link"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Remove(dir + "/link"); err != nil {
		t.Fatal(err)
	}
	if err := fs.RemoveAll(dir + "/d"); err != nil {
		t.Fatal(err)
	}
	r := RealRunner{}
	res := r.Run(context.Background(), "sh", []string{"-c", "echo hi; echo err >&2"}, "", nil)
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, "hi") || !strings.Contains(res.Stderr, "err") {
		t.Fatalf("runner: %+v", res)
	}
	res = r.Run(context.Background(), "sh", []string{"-c", "exit 7"}, "", nil)
	if res.ExitCode != 7 {
		t.Fatalf("exit code: %d", res.ExitCode)
	}
	res = r.Run(context.Background(), "/definitely-not-a-binary", nil, "", nil)
	if res.ExitCode != -1 || res.Err == nil {
		t.Fatalf("missing binary: %+v", res)
	}
	res = r.Run(context.Background(), "sh", []string{"-c", "pwd"}, dir, os.Environ())
	if !strings.Contains(res.Stdout, dir) {
		t.Fatalf("dir: %q", res.Stdout)
	}
	var sb strings.Builder
	proc, err := r.Start(context.Background(), "sh", []string{"-c", "echo started"}, "", nil, &sb, &sb)
	if err != nil {
		t.Fatal(err)
	}
	if code, werr := proc.Wait(); code != 0 || werr != nil {
		t.Fatalf("wait %d %v", code, werr)
	}
	if !strings.Contains(sb.String(), "started") {
		t.Fatalf("start output = %q", sb.String())
	}
	if _, err := r.Start(context.Background(), "/definitely-not-a-binary", nil, "", nil, nil, nil); err == nil {
		t.Fatal("start missing binary")
	}
	if _, err := r.LookPath("sh"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.LookPath("definitely-not-a-binary"); err == nil {
		t.Fatal("lookpath miss")
	}
	proc2, err := r.Start(context.Background(), "sh", []string{"-c", "sleep 5"}, "", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := proc2.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	_, _ = proc2.Wait()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nhi"))
			_ = conn.Close()
		}
	}()
	status, body, err := realHTTPGet("http://"+ln.Addr().String(), 2*time.Second)
	if err != nil || status != 200 || string(body) != "hi" {
		t.Fatalf("http: %d %q %v", status, body, err)
	}
	if _, _, err := realHTTPGet("http://127.0.0.1:1", 200*time.Millisecond); err == nil {
		t.Fatal("expected dial error")
	}
}

func TestCmdAccessors(t *testing.T) {
	d, fs, runner := testDeps(t)
	runner.respond = func(string) Result { return Result{ExitCode: 0, Stdout: "  value \n"} }
	c := NewCmd(d)
	if c.Err() != nil || c.Failed() {
		t.Fatal("clean cmd")
	}
	if c.Done(0) != 0 || c.Done(5) != 5 {
		t.Fatal("Done")
	}
	c.P("%s", "x")
	c.PL("y")
	c.PE("%s", "z")
	c.PEL("w")
	if got := c.GoEnv("GOOS"); got != "value" {
		t.Fatalf("GoEnv = %q", got)
	}
	runner.respond = func(string) Result { return Result{ExitCode: 1} }
	if got := c.GoEnv("GOOS"); got != "" {
		t.Fatalf("GoEnv failure = %q", got)
	}
	_ = fs.WriteFile("/repo/f", []byte("x"), 0o644)
	if !c.Exists("/repo/f") || !c.IsFile("/repo/f") || c.IsDir("/repo/f") {
		t.Fatal("file predicates")
	}
	_ = fs.MkdirAll("/repo/d", 0o755)
	if !c.IsDir("/repo/d") || c.IsFile("/repo/d") {
		t.Fatal("dir predicates")
	}
	if got := c.ListDirNames("/repo"); len(got) == 0 {
		t.Fatal("ListDirNames")
	}
	if got := c.Glob("/repo/missing/*.go"); len(got) != 0 {
		t.Fatalf("glob = %v", got)
	}
	_ = fs.WriteFile("/repo/globbed.go", []byte("x"), 0o644)
	if got := c.Glob("/repo/*.go"); len(got) != 1 {
		t.Fatalf("glob hit = %v", got)
	}
	if got := c.Glob("["); len(got) != 0 {
		t.Fatalf("bad glob = %v", got)
	}
	if got := c.Glob("["); got != nil {
		t.Fatalf("bad glob = %v", got)
	}
	if got := c.CommandPath(); got != "/repo/codriver-ci" {
		t.Fatalf("command path = %q", got)
	}
	c2 := NewCmd(d)
	c2.Self = ""
	if got := c2.CommandPath(); got != "codriver-ci" {
		t.Fatalf("default command path = %q", got)
	}
	c3 := NewCmd(d)
	c3.Failf("boom %d", 1)
	if !c3.Failed() || c3.Err() == nil || c3.Done(0) != ExitFail {
		t.Fatal("sticky")
	}
	c3.Failf("second")
	if c3.Err().Error() != "boom 1" {
		t.Fatalf("kept first error: %v", c3.Err())
	}
	c4 := NewCmd(d)
	runner.respond = func(string) Result { return Result{ExitCode: 3, Stderr: "bad"} }
	c4.RunRes("x")
	if c4.Failed() {
		t.Fatal("RunRes should not record")
	}
	c4.Run("x")
	if !c4.Failed() {
		t.Fatal("Run should record")
	}
	c5 := NewCmd(d)
	runner.respond = func(string) Result { return Result{ExitCode: -1, Err: errors.New("exec boom")} }
	c5.Run("x")
	if !c5.Failed() {
		t.Fatal("Run exec error")
	}
	c6 := NewCmd(d)
	c6.fail(errors.New("x"))
	if got := c6.RunIn("/", nil, "x"); got.ExitCode != -1 {
		t.Fatalf("RunIn after sticky = %+v", got)
	}
	c7 := NewCmd(d)
	runner.respond = func(string) Result { return Result{} }
	_ = c7.RunIn("/repo", []string{"A=B"}, "echo")
	c7.WriteJSON("/repo/j.json", Obj("a", 1), 2)
	c7.WriteJSONLine("/repo/j2.json", Obj("a", 1), 2)
	if b, _ := fs.ReadFile("/repo/j.json"); string(b) != "{\n  \"a\": 1\n}" {
		t.Fatalf("json = %q", b)
	}
	if b, _ := fs.ReadFile("/repo/j2.json"); !strings.HasSuffix(string(b), "\n") {
		t.Fatalf("json line = %q", b)
	}
}

// ---- dispatch ----

func TestDispatch(t *testing.T) {
	d, _, _ := testDeps(t)
	var out, errb strings.Builder
	d.Stdout = &out
	d.Stderr = &errb
	if code := Main(nil, d); code != ExitOK || !strings.Contains(out.String(), "usage:") {
		t.Fatalf("no args: %d %q", code, out.String())
	}
	out.Reset()
	if code := Main([]string{"help"}, d); code != ExitOK {
		t.Fatalf("help: %d", code)
	}
	out.Reset()
	if code := Main([]string{"--help"}, d); code != ExitOK {
		t.Fatalf("--help: %d", code)
	}
	out.Reset()
	if code := Main([]string{"-h"}, d); code != ExitOK {
		t.Fatalf("-h: %d", code)
	}
	out.Reset()
	if code := Main([]string{"--version"}, d); code != ExitOK || !strings.Contains(out.String(), ToolVersion) {
		t.Fatalf("--version: %d %q", code, out.String())
	}
	out.Reset()
	if code := Main([]string{"version"}, d); code != ExitOK || !strings.Contains(out.String(), ToolVersion) {
		t.Fatalf("version: %d %q", code, out.String())
	}
	out.Reset()
	if code := Main([]string{"nosuch"}, d); code != ExitUsage || !strings.Contains(errb.String(), "unknown command") {
		t.Fatalf("unknown: %d %q", code, errb.String())
	}
	if code := Main(nil, nil); code != ExitOK {
		t.Fatalf("nil deps: %d", code)
	}
}

func TestVerifyCommand(t *testing.T) {
	d, _, runner := testDeps(t)
	runner.respond = func(string) Result { return Result{ExitCode: 0} }
	code, out, _ := runCmd(t, d, "verify")
	if code != ExitOK || !strings.Contains(out, "[verify] OK") {
		t.Fatalf("verify: %d %s", code, out)
	}
	d2, _, r2 := testDeps(t)
	r2.respond = func(line string) Result {
		if strings.HasPrefix(line, "go vet") {
			return Result{ExitCode: 1, Stdout: "bad"}
		}
		return Result{ExitCode: 0}
	}
	code, _, errOut := runCmd(t, d2, "verify")
	if code != ExitFail || !strings.Contains(errOut, "bad") {
		t.Fatalf("verify fail: %d %s", code, errOut)
	}
}

var _ = time.Second
